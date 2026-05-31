package orchusecases

import (
	"fmt"

	"pythoncompiler/domain"
)

// funcSig is a function's checked signature. defaults is parallel to params:
// a non-empty entry is the raw source text of that parameter's default value
// (`def f(x: int = 5)`), evaluated in module scope at each call site that
// omits the argument. An empty entry means the parameter is required.
type funcSig struct {
	params   []domain.IRParam
	defaults []string
	ret      domain.IRType
}

// checker carries the symbol tables used to type expressions: module-level
// function signatures and globals (visible everywhere) plus the current
// function's locals (LEGB-lite: local then global). It implements TODO
// layer 2 (name resolution) and the typing half of layer 3.
type checker struct {
	funcs   map[string]funcSig
	globals map[string]domain.IRType
	locals  map[string]domain.IRType
	curRet  domain.IRType // return type of the function being lowered
	unpackID int          // counter for unique tuple-unpacking temp names

	// res is set only on the multi-module program path. When non-nil,
	// name and call resolution go through the current module's namespace
	// (resolving imports and module-qualified access, and rewriting every
	// reference to its mangled <module>__<name> C identifier). When nil the
	// checker behaves exactly as the original single-module compiler.
	res *resolver
}

func newChecker() *checker {
	return &checker{
		funcs:   map[string]funcSig{},
		globals: map[string]domain.IRType{},
		locals:  map[string]domain.IRType{},
	}
}

// lookup resolves a name to its type, locals shadowing globals.
func (c *checker) lookup(name string) (domain.IRType, bool) {
	if t, ok := c.locals[name]; ok {
		return t, true
	}
	t, ok := c.globals[name]
	return t, ok
}

func isNumeric(t domain.IRType) bool {
	return t == domain.TypeInt || t == domain.TypeFloat || t == domain.TypeBool
}

// assignable reports whether a value of type got may be stored where want
// is expected, and whether an explicit numeric promotion is needed.
func assignable(got, want domain.IRType) (ok, promote bool) {
	switch {
	case got == want:
		return true, false
	case want == domain.TypeFloat && (got == domain.TypeInt || got == domain.TypeBool):
		return true, true // promote int/bool -> double
	case want == domain.TypeInt && got == domain.TypeBool:
		return true, false // bool is an int in C
	case want == domain.TypeBool && got == domain.TypeInt:
		return true, false // truthiness
	default:
		return false, false
	}
}

// coerce checks e against want, wrapping it in a Coerce when a numeric
// promotion is required.
func (c *checker) coerce(e domain.IRExpr, want domain.IRType, ctx string) (domain.IRExpr, error) {
	got := e.Type()
	ok, promote := assignable(got, want)
	if !ok {
		return nil, fmt.Errorf("%s: cannot use %s where %s is required", ctx, got, want)
	}
	if promote {
		return &domain.Coerce{X: e, To: want}, nil
	}
	return e, nil
}

// check types an expression in place and returns its type.
func (c *checker) check(e domain.IRExpr) (domain.IRType, error) {
	switch n := e.(type) {
	case *domain.IntLit:
		return domain.TypeInt, nil
	case *domain.FloatLit:
		return domain.TypeFloat, nil
	case *domain.BoolLit:
		return domain.TypeBool, nil
	case *domain.StrLit:
		return domain.TypeStr, nil
	case *domain.Name:
		if c.res != nil {
			t, mangled, err := c.res.resolveName(n.Ident, c.locals)
			if err != nil {
				return "", err
			}
			n.Ident = mangled
			n.Ty = t
			return t, nil
		}
		t, ok := c.lookup(n.Ident)
		if !ok {
			return "", fmt.Errorf("undefined name %q", n.Ident)
		}
		n.Ty = t
		return t, nil
	case *domain.Unary:
		return c.checkUnary(n)
	case *domain.Binary:
		return c.checkBinary(n)
	case *domain.Ternary:
		return c.checkTernary(n)
	case *domain.Call:
		return c.checkCall(n)
	default:
		return "", fmt.Errorf("internal: uncheckable expression %T", e)
	}
}

func (c *checker) checkUnary(n *domain.Unary) (domain.IRType, error) {
	xt, err := c.check(n.X)
	if err != nil {
		return "", err
	}
	switch n.Op {
	case "-":
		if !isNumeric(xt) {
			return "", fmt.Errorf("unary - needs a number, got %s", xt)
		}
		if xt == domain.TypeBool {
			xt = domain.TypeInt
		}
		n.Ty = xt
		return xt, nil
	case "not":
		if !isNumeric(xt) {
			return "", fmt.Errorf("not needs a boolean, got %s", xt)
		}
		n.Ty = domain.TypeBool
		return domain.TypeBool, nil
	default:
		return "", fmt.Errorf("unknown unary operator %q", n.Op)
	}
}

func (c *checker) checkBinary(n *domain.Binary) (domain.IRType, error) {
	lt, err := c.check(n.L)
	if err != nil {
		return "", err
	}
	rt, err := c.check(n.R)
	if err != nil {
		return "", err
	}
	switch n.Op {
	case "and", "or":
		if !isNumeric(lt) || !isNumeric(rt) {
			return "", fmt.Errorf("%q needs booleans, got %s and %s", n.Op, lt, rt)
		}
		n.Ty = domain.TypeBool
		return domain.TypeBool, nil
	case "==", "!=", "<", "<=", ">", ">=":
		if !isNumeric(lt) || !isNumeric(rt) {
			return "", fmt.Errorf("comparison %q needs numbers, got %s and %s", n.Op, lt, rt)
		}
		c.balanceNumeric(n, lt, rt)
		n.Ty = domain.TypeBool
		return domain.TypeBool, nil
	case "+", "-", "*":
		if !isNumeric(lt) || !isNumeric(rt) {
			return "", fmt.Errorf("operator %q needs numbers, got %s and %s", n.Op, lt, rt)
		}
		n.Ty = c.balanceNumeric(n, lt, rt)
		return n.Ty, nil
	case "/":
		if !isNumeric(lt) || !isNumeric(rt) {
			return "", fmt.Errorf("/ needs numbers, got %s and %s", lt, rt)
		}
		// Python true division always yields float.
		n.L = &domain.Coerce{X: n.L, To: domain.TypeFloat}
		n.R = &domain.Coerce{X: n.R, To: domain.TypeFloat}
		n.Ty = domain.TypeFloat
		return domain.TypeFloat, nil
	case "//":
		if lt != domain.TypeInt || rt != domain.TypeInt {
			return "", fmt.Errorf("// (floor division) needs ints in the subset, got %s and %s", lt, rt)
		}
		n.Ty = domain.TypeInt
		return domain.TypeInt, nil
	case "%":
		if lt != domain.TypeInt || rt != domain.TypeInt {
			return "", fmt.Errorf("%% needs ints in the subset, got %s and %s", lt, rt)
		}
		n.Ty = domain.TypeInt
		return domain.TypeInt, nil
	case "**":
		// int**int -> int (helper), otherwise float via pow().
		if lt == domain.TypeInt && rt == domain.TypeInt {
			n.Ty = domain.TypeInt
			return domain.TypeInt, nil
		}
		n.L = &domain.Coerce{X: n.L, To: domain.TypeFloat}
		n.R = &domain.Coerce{X: n.R, To: domain.TypeFloat}
		n.Ty = domain.TypeFloat
		return domain.TypeFloat, nil
	default:
		return "", fmt.Errorf("unknown operator %q", n.Op)
	}
}

// balanceNumeric promotes the int side to float when the other side is
// float, so both operands share a type, and returns that type.
func (c *checker) balanceNumeric(n *domain.Binary, lt, rt domain.IRType) domain.IRType {
	if lt == domain.TypeFloat || rt == domain.TypeFloat {
		if lt != domain.TypeFloat {
			n.L = &domain.Coerce{X: n.L, To: domain.TypeFloat}
		}
		if rt != domain.TypeFloat {
			n.R = &domain.Coerce{X: n.R, To: domain.TypeFloat}
		}
		return domain.TypeFloat
	}
	return domain.TypeInt
}

// checkTernary types Python's conditional expression. The condition must be
// numeric/boolean; the two arms must agree on a type (numeric arms are
// balanced with the usual int->float promotion, so `1 if c else 2.0` is float).
func (c *checker) checkTernary(n *domain.Ternary) (domain.IRType, error) {
	ct, err := c.check(n.C)
	if err != nil {
		return "", err
	}
	if !isNumeric(ct) {
		return "", fmt.Errorf("conditional expression condition must be numeric/boolean, got %s", ct)
	}
	tt, err := c.check(n.Then)
	if err != nil {
		return "", err
	}
	et, err := c.check(n.Else)
	if err != nil {
		return "", err
	}
	switch {
	case isNumeric(tt) && isNumeric(et):
		common := domain.TypeInt
		if tt == domain.TypeFloat || et == domain.TypeFloat {
			common = domain.TypeFloat
		}
		if n.Then, err = c.coerce(n.Then, common, "conditional then-branch"); err != nil {
			return "", err
		}
		if n.Else, err = c.coerce(n.Else, common, "conditional else-branch"); err != nil {
			return "", err
		}
		n.Ty = common
	case tt == et:
		n.Ty = tt
	default:
		return "", fmt.Errorf("conditional expression branches have different types: %s and %s", tt, et)
	}
	return n.Ty, nil
}

func (c *checker) checkCall(n *domain.Call) (domain.IRType, error) {
	if n.Callee == "print" {
		if hasKeywordArgs(n) {
			return "", fmt.Errorf("print() does not take keyword arguments in the subset")
		}
		for i, a := range n.Args {
			at, err := c.check(a)
			if err != nil {
				return "", err
			}
			if !isNumeric(at) && at != domain.TypeStr {
				return "", fmt.Errorf("print argument %d has unprintable type %s", i+1, at)
			}
		}
		n.Ty = domain.TypeVoid
		return domain.TypeVoid, nil
	}
	// Built-in functions (abs/min/max/int/float), unless shadowed by a
	// user-defined function of the same name.
	if _, ok := builtinArity[n.Callee]; ok && !c.isUserFunc(n.Callee) {
		return c.checkBuiltin(n)
	}
	var sig funcSig
	if c.res != nil {
		s, mangled, err := c.res.resolveCall(n.Callee)
		if err != nil {
			return "", err
		}
		n.Callee = mangled
		sig = s
	} else {
		s, ok := c.funcs[n.Callee]
		if !ok {
			return "", fmt.Errorf("call to undefined function %q", n.Callee)
		}
		sig = s
	}
	if err := c.bindArgs(n, sig); err != nil {
		return "", err
	}
	n.Ty = sig.ret
	return sig.ret, nil
}

// isUserFunc reports whether name is a user-defined function in the current
// scope (single-module funcs table, or the resolver's namespace). Used so a
// built-in name the program redefines resolves to the user's function.
func (c *checker) isUserFunc(name string) bool {
	if c.res != nil {
		e, ok := c.res.ns[name]
		return ok && e.kind == nsFunc
	}
	_, ok := c.funcs[name]
	return ok
}

func hasKeywordArgs(n *domain.Call) bool {
	for _, name := range n.ArgNames {
		if name != "" {
			return true
		}
	}
	return false
}

// bindArgs reorders an argument list (positional + keyword) into final
// positional order against sig's parameters, filling omitted parameters from
// their defaults, type-checking and coercing each to the parameter type. On
// return n.Args is the final positional list and n.ArgNames is cleared.
func (c *checker) bindArgs(n *domain.Call, sig funcSig) error {
	slots := make([]domain.IRExpr, len(sig.params))
	filled := make([]bool, len(sig.params))
	pos := 0
	for i, a := range n.Args {
		kw := ""
		if i < len(n.ArgNames) {
			kw = n.ArgNames[i]
		}
		if kw == "" {
			if pos >= len(sig.params) {
				return fmt.Errorf("function %q expects %d argument(s), got more", n.Callee, len(sig.params))
			}
			slots[pos] = a
			filled[pos] = true
			pos++
			continue
		}
		idx := paramIndex(sig.params, kw)
		if idx < 0 {
			return fmt.Errorf("function %q got an unexpected keyword argument %q", n.Callee, kw)
		}
		if filled[idx] {
			return fmt.Errorf("function %q got multiple values for argument %q", n.Callee, kw)
		}
		slots[idx] = a
		filled[idx] = true
	}
	for i := range sig.params {
		if filled[i] {
			if _, err := c.check(slots[i]); err != nil {
				return err
			}
			coerced, err := c.coerce(slots[i], sig.params[i].Type, fmt.Sprintf("argument %d to %q", i+1, n.Callee))
			if err != nil {
				return err
			}
			slots[i] = coerced
			continue
		}
		if i >= len(sig.defaults) || sig.defaults[i] == "" {
			return fmt.Errorf("function %q is missing required argument %q", n.Callee, sig.params[i].Name)
		}
		de, err := c.evalDefault(sig.defaults[i], sig.params[i].Type)
		if err != nil {
			return fmt.Errorf("default for %q: %w", sig.params[i].Name, err)
		}
		slots[i] = de
	}
	n.Args = slots
	n.ArgNames = nil
	return nil
}

func paramIndex(params []domain.IRParam, name string) int {
	for i, p := range params {
		if p.Name == name {
			return i
		}
	}
	return -1
}

// evalDefault parses and checks a parameter's default-value text in module
// scope (no caller locals are visible), coercing it to the parameter type.
func (c *checker) evalDefault(text string, want domain.IRType) (domain.IRExpr, error) {
	saved := c.locals
	c.locals = map[string]domain.IRType{}
	defer func() { c.locals = saved }()
	return c.parseCheckCoerce(text, want, "default value")
}

// builtinArity lists the supported built-in functions. The value is the
// argument-count rule: a fixed count, -1 for "two or more" (min/max fold), or
// -2 for "variable, validated by the per-builtin checker" (pow takes 2 or 3).
var builtinArity = map[string]int{
	"abs":   1,
	"int":   1,
	"float": 1,
	"round": 1,
	"bool":  1,
	"len":   1,
	"ord":   1,
	"min":   -1,
	"max":   -1,
	"pow":   -2,
}

// checkBuiltin types a built-in call and tags it so the backend emits the
// right C form. Each builtin lowers to a pure scalar→scalar C expression, in
// keeping with the no-runtime subset (no builtin allocates or returns a heap
// object). Argument count and types are validated per-builtin.
func (c *checker) checkBuiltin(n *domain.Call) (domain.IRType, error) {
	if hasKeywordArgs(n) {
		return "", fmt.Errorf("%s() does not take keyword arguments", n.Callee)
	}
	// Type every argument first; per-builtin rules below decide what is legal.
	for _, a := range n.Args {
		if _, err := c.check(a); err != nil {
			return "", err
		}
	}

	switch n.Callee {
	case "abs":
		if len(n.Args) != 1 {
			return "", fmt.Errorf("abs() takes exactly one argument, got %d", len(n.Args))
		}
		t := n.Args[0].Type()
		if !isNumeric(t) {
			return "", fmt.Errorf("abs() needs a numeric argument, got %s", t)
		}
		if t == domain.TypeBool {
			t = domain.TypeInt
		}
		n.Builtin, n.Ty = "abs", t
	case "int", "float":
		if len(n.Args) != 1 {
			return "", fmt.Errorf("%s() takes exactly one argument, got %d", n.Callee, len(n.Args))
		}
		if at := n.Args[0].Type(); !isNumeric(at) {
			return "", fmt.Errorf("%s() needs a numeric argument in the subset, got %s", n.Callee, at)
		}
		to := domain.TypeInt
		if n.Callee == "float" {
			to = domain.TypeFloat
		}
		n.Builtin, n.Ty = n.Callee, to
	case "round":
		// One-argument round only: returns an int (round-half-to-even, which
		// C's rint() matches under the default rounding mode).
		if len(n.Args) != 1 {
			return "", fmt.Errorf("round() takes exactly one argument in the subset, got %d", len(n.Args))
		}
		if at := n.Args[0].Type(); !isNumeric(at) {
			return "", fmt.Errorf("round() needs a numeric argument, got %s", at)
		}
		n.Builtin, n.Ty = "round", domain.TypeInt
	case "bool":
		// Truthiness of a scalar: nonzero number, or non-empty string.
		if len(n.Args) != 1 {
			return "", fmt.Errorf("bool() takes exactly one argument, got %d", len(n.Args))
		}
		if at := n.Args[0].Type(); !isNumeric(at) && at != domain.TypeStr {
			return "", fmt.Errorf("bool() needs a numeric or str argument in the subset, got %s", at)
		}
		n.Builtin, n.Ty = "bool", domain.TypeBool
	case "len":
		// String length only — the subset has no other sized containers.
		if len(n.Args) != 1 {
			return "", fmt.Errorf("len() takes exactly one argument, got %d", len(n.Args))
		}
		if at := n.Args[0].Type(); at != domain.TypeStr {
			return "", fmt.Errorf("len() needs a str argument in the subset, got %s", at)
		}
		n.Builtin, n.Ty = "len", domain.TypeInt
	case "ord":
		// First byte of a (one-character) string as its code point.
		if len(n.Args) != 1 {
			return "", fmt.Errorf("ord() takes exactly one argument, got %d", len(n.Args))
		}
		if at := n.Args[0].Type(); at != domain.TypeStr {
			return "", fmt.Errorf("ord() needs a str argument, got %s", at)
		}
		n.Builtin, n.Ty = "ord", domain.TypeInt
	case "min", "max":
		if len(n.Args) < 2 {
			return "", fmt.Errorf("%s() takes at least two arguments in the subset, got %d", n.Callee, len(n.Args))
		}
		common := domain.TypeInt
		for _, a := range n.Args {
			at := a.Type()
			if !isNumeric(at) {
				return "", fmt.Errorf("%s() needs numeric arguments, got %s", n.Callee, at)
			}
			if at == domain.TypeFloat {
				common = domain.TypeFloat
			}
		}
		for i, a := range n.Args {
			coerced, err := c.coerce(a, common, fmt.Sprintf("%s() argument %d", n.Callee, i+1))
			if err != nil {
				return "", err
			}
			n.Args[i] = coerced
		}
		n.Builtin, n.Ty = n.Callee, common
	case "pow":
		return c.checkPow(n)
	}
	return n.Ty, nil
}

// checkPow types the pow() builtin. Two-argument pow mirrors the ** operator
// (int**int -> int via __ipow, otherwise float via pow()). Three-argument pow
// is modular exponentiation over ints -> int (C helper __powmod).
func (c *checker) checkPow(n *domain.Call) (domain.IRType, error) {
	switch len(n.Args) {
	case 2:
		lt, rt := n.Args[0].Type(), n.Args[1].Type()
		if !isNumeric(lt) || !isNumeric(rt) {
			return "", fmt.Errorf("pow() needs numeric arguments, got %s and %s", lt, rt)
		}
		if lt == domain.TypeInt && rt == domain.TypeInt {
			n.Builtin, n.Ty = "pow", domain.TypeInt
			return domain.TypeInt, nil
		}
		for i := range n.Args {
			coerced, err := c.coerce(n.Args[i], domain.TypeFloat, fmt.Sprintf("pow() argument %d", i+1))
			if err != nil {
				return "", err
			}
			n.Args[i] = coerced
		}
		n.Builtin, n.Ty = "pow", domain.TypeFloat
		return domain.TypeFloat, nil
	case 3:
		for i, a := range n.Args {
			if a.Type() != domain.TypeInt {
				return "", fmt.Errorf("three-argument pow() needs int arguments, got %s for argument %d", a.Type(), i+1)
			}
		}
		n.Builtin, n.Ty = "pow", domain.TypeInt
		return domain.TypeInt, nil
	default:
		return "", fmt.Errorf("pow() takes two or three arguments, got %d", len(n.Args))
	}
}
