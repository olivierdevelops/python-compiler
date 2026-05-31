package orchusecases

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"pythoncompiler/domain"
)

// lowerAST turns the parser's JSON AST document into a typed IR module. It
// runs two passes over the module body: pass 1 collects function
// signatures and module globals (so calls and globals resolve regardless
// of order), pass 2 lowers and type-checks each function body. Only the
// typed, annotation-required subset is accepted; anything outside it is a
// diagnostic rather than a silent mistranslation.
func lowerAST(jsonAST string) (domain.IRModule, error) {
	var mod struct {
		Body []json.RawMessage `json:"body"`
	}
	if err := json.Unmarshal([]byte(jsonAST), &mod); err != nil {
		return domain.IRModule{}, fmt.Errorf("malformed AST: %w", err)
	}

	ck := newChecker()
	var out domain.IRModule
	var funcNodes []json.RawMessage

	// Pass 1: signatures + globals.
	for _, raw := range mod.Body {
		typ, err := nodeType(raw)
		if err != nil {
			return domain.IRModule{}, err
		}
		switch typ {
		case "FunctionDef":
			name, sig, err := readSignature(raw)
			if err != nil {
				return domain.IRModule{}, err
			}
			if _, dup := ck.funcs[name]; dup {
				return domain.IRModule{}, fmt.Errorf("function %q is defined more than once", name)
			}
			ck.funcs[name] = sig
			funcNodes = append(funcNodes, raw)
		case "AnnAssign":
			g, err := ck.lowerGlobal(raw)
			if err != nil {
				return domain.IRModule{}, err
			}
			ck.globals[g.Name] = g.Type
			out.Globals = append(out.Globals, g)
		case "Assign":
			var n struct {
				Target string `json:"target"`
			}
			_ = json.Unmarshal(raw, &n)
			return domain.IRModule{}, fmt.Errorf("module-level variable %q must be type-annotated (e.g. `%s: int = ...`)", n.Target, n.Target)
		case "ClassDef":
			return domain.IRModule{}, fmt.Errorf("classes are out of scope for the C-compile subset (object model, TODO layer 4)")
		case "Import", "ImportFrom", "Decorator", "Expr", "Pass":
			// Tolerated at module scope; contributes no code.
		default:
			return domain.IRModule{}, fmt.Errorf("unsupported top-level statement %q", typ)
		}
	}

	// Pass 2: function bodies.
	for _, raw := range funcNodes {
		fn, err := ck.lowerFunc(raw)
		if err != nil {
			return domain.IRModule{}, err
		}
		out.Funcs = append(out.Funcs, fn)
	}
	return out, nil
}

func nodeType(raw json.RawMessage) (string, error) {
	var head struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(raw, &head); err != nil {
		return "", err
	}
	return head.Type, nil
}

// readSignature parses a FunctionDef's name and typed signature.
func readSignature(raw json.RawMessage) (string, funcSig, error) {
	var node struct {
		Name      string `json:"name"`
		Signature string `json:"signature"`
	}
	if err := json.Unmarshal(raw, &node); err != nil {
		return "", funcSig{}, err
	}
	params, defaults, ret, err := parseSignature(node.Signature)
	if err != nil {
		return "", funcSig{}, fmt.Errorf("function %q: %w", node.Name, err)
	}
	return node.Name, funcSig{params: params, defaults: defaults, ret: ret}, nil
}

func (c *checker) lowerGlobal(raw json.RawMessage) (domain.IRGlobal, error) {
	var n struct {
		Target     string `json:"target"`
		Annotation string `json:"annotation"`
		Value      string `json:"value"`
	}
	if err := json.Unmarshal(raw, &n); err != nil {
		return domain.IRGlobal{}, err
	}
	t, err := parseType(n.Annotation)
	if err != nil {
		return domain.IRGlobal{}, err
	}
	init, err := c.parseCheckCoerce(n.Value, t, fmt.Sprintf("global %q", n.Target))
	if err != nil {
		return domain.IRGlobal{}, err
	}
	return domain.IRGlobal{Name: n.Target, Type: t, Init: init}, nil
}

func (c *checker) lowerFunc(raw json.RawMessage) (domain.IRFunc, error) {
	var node struct {
		Name      string            `json:"name"`
		Signature string            `json:"signature"`
		Body      []json.RawMessage `json:"body"`
	}
	if err := json.Unmarshal(raw, &node); err != nil {
		return domain.IRFunc{}, err
	}
	sig := c.funcs[node.Name]
	c.locals = map[string]domain.IRType{}
	for _, p := range sig.params {
		c.locals[p.Name] = p.Type
	}
	c.curRet = sig.ret
	body, err := c.lowerBlock(node.Body)
	if err != nil {
		return domain.IRFunc{}, fmt.Errorf("function %q: %w", node.Name, err)
	}
	return domain.IRFunc{Name: node.Name, Params: sig.params, Ret: sig.ret, Body: body}, nil
}

// parseSignature parses "(n: int, m: float = 1.0) -> int" into typed params,
// a parallel list of raw default-value texts ("" = required), and a return
// type. Every parameter must be annotated; once one parameter has a default,
// all following parameters must have one too (as in Python).
func parseSignature(sig string) ([]domain.IRParam, []string, domain.IRType, error) {
	ret := domain.TypeVoid
	if i := strings.Index(sig, "->"); i >= 0 {
		r, err := parseType(strings.TrimSpace(sig[i+2:]))
		if err != nil {
			return nil, nil, "", err
		}
		ret = r
		sig = sig[:i]
	}
	sig = strings.TrimSpace(sig)
	sig = strings.TrimPrefix(sig, "(")
	sig = strings.TrimSuffix(sig, ")")
	sig = strings.TrimSpace(sig)
	if sig == "" {
		return nil, nil, ret, nil
	}
	var params []domain.IRParam
	var defaults []string
	sawDefault := false
	for _, p := range splitTopLevelCommas(sig) {
		p = strings.TrimSpace(p)
		// Peel off a default value: the first top-level '=' that is not part
		// of a comparison operator. Parameter text is simple ("x: int = e"),
		// so a plain Index for "=" suffices after the annotation.
		decl, def := p, ""
		if eq := strings.Index(p, "="); eq >= 0 {
			decl = strings.TrimSpace(p[:eq])
			def = strings.TrimSpace(p[eq+1:])
		}
		name, typ, ok := strings.Cut(decl, ":")
		if !ok {
			return nil, nil, "", fmt.Errorf("parameter %q must be type-annotated", p)
		}
		t, err := parseType(strings.TrimSpace(typ))
		if err != nil {
			return nil, nil, "", err
		}
		if def == "" && sawDefault {
			return nil, nil, "", fmt.Errorf("non-default parameter %q follows a default parameter", strings.TrimSpace(name))
		}
		if def != "" {
			sawDefault = true
		}
		params = append(params, domain.IRParam{Name: strings.TrimSpace(name), Type: t})
		defaults = append(defaults, def)
	}
	return params, defaults, ret, nil
}

func parseType(name string) (domain.IRType, error) {
	switch name {
	case "int":
		return domain.TypeInt, nil
	case "float":
		return domain.TypeFloat, nil
	case "bool":
		return domain.TypeBool, nil
	case "str":
		return domain.TypeStr, nil
	case "None":
		return domain.TypeVoid, nil
	default:
		return "", fmt.Errorf("unsupported type %q (subset: int, float, bool, str)", name)
	}
}

// parseCheck parses raw expression text and type-checks it in the current
// scope, returning the typed tree.
func (c *checker) parseCheck(text string) (domain.IRExpr, error) {
	e, err := parseExpr(text)
	if err != nil {
		return nil, err
	}
	if _, err := c.check(e); err != nil {
		return nil, err
	}
	return e, nil
}

// parseCheckCoerce additionally coerces the result to want.
func (c *checker) parseCheckCoerce(text string, want domain.IRType, ctx string) (domain.IRExpr, error) {
	e, err := c.parseCheck(text)
	if err != nil {
		return nil, err
	}
	return c.coerce(e, want, ctx)
}

// lowerBlock lowers a list of AST statements, re-nesting the flat
// Elif/Else siblings emitted by the grammar back under their owning If.
func (c *checker) lowerBlock(stmts []json.RawMessage) ([]domain.IRStmt, error) {
	var out []domain.IRStmt
	var orelse *[]domain.IRStmt
	for _, raw := range stmts {
		typ, err := nodeType(raw)
		if err != nil {
			return nil, err
		}
		switch typ {
		case "Elif", "Else":
			if orelse == nil {
				return nil, fmt.Errorf("%s without a preceding if", typ)
			}
			next, err := c.attachElse(typ, raw, orelse)
			if err != nil {
				return nil, err
			}
			orelse = next
			continue
		case "Global", "Nonlocal":
			if err := c.checkGlobalDecl(typ, raw); err != nil {
				return nil, err
			}
			orelse = nil
			continue
		}
		// A bare expression statement may actually be a tuple-unpacking
		// assignment (`a, b = 1, 2`) — the grammar can't capture multiple
		// targets, so it arrives here as raw text we expand into temps.
		if typ == "Expr" {
			expanded, handled, err := c.maybeTupleUnpack(raw)
			if err != nil {
				return nil, err
			}
			if handled {
				out = append(out, expanded...)
				orelse = nil
				continue
			}
		}
		stmt, err := c.lowerStmt(typ, raw)
		if err != nil {
			return nil, err
		}
		out = append(out, stmt)
		if stmt.Kind == domain.StmtIf {
			orelse = &out[len(out)-1].Orelse
		} else {
			orelse = nil
		}
	}
	return out, nil
}

func (c *checker) attachElse(kind string, raw json.RawMessage, dst *[]domain.IRStmt) (*[]domain.IRStmt, error) {
	if kind == "Else" {
		var node struct {
			Body []json.RawMessage `json:"body"`
		}
		if err := json.Unmarshal(raw, &node); err != nil {
			return nil, err
		}
		body, err := c.lowerBlock(node.Body)
		if err != nil {
			return nil, err
		}
		*dst = body
		return nil, nil
	}
	var node struct {
		Test string            `json:"test"`
		Body []json.RawMessage `json:"body"`
	}
	if err := json.Unmarshal(raw, &node); err != nil {
		return nil, err
	}
	cond, err := c.parseCheck(node.Test)
	if err != nil {
		return nil, err
	}
	body, err := c.lowerBlock(node.Body)
	if err != nil {
		return nil, err
	}
	nested := domain.IRStmt{Kind: domain.StmtIf, Cond: cond, Body: body}
	*dst = []domain.IRStmt{nested}
	return &(*dst)[0].Orelse, nil
}

func (c *checker) lowerStmt(kind string, raw json.RawMessage) (domain.IRStmt, error) {
	switch kind {
	case "Return":
		return c.lowerReturn(raw)
	case "AnnAssign":
		return c.lowerDeclare(raw)
	case "Assign":
		return c.lowerAssign(raw)
	case "AugAssign":
		return c.lowerAug(raw)
	case "Expr":
		var n struct {
			Value string `json:"value"`
		}
		if err := json.Unmarshal(raw, &n); err != nil {
			return domain.IRStmt{}, err
		}
		e, err := c.parseCheck(n.Value)
		if err != nil {
			return domain.IRStmt{}, err
		}
		return domain.IRStmt{Kind: domain.StmtExpr, Expr: e}, nil
	case "If", "While":
		return c.lowerCondBlock(kind, raw)
	case "For":
		return c.lowerFor(raw)
	case "Break":
		return domain.IRStmt{Kind: domain.StmtBreak}, nil
	case "Continue":
		return domain.IRStmt{Kind: domain.StmtContinue}, nil
	case "Pass":
		return domain.IRStmt{Kind: domain.StmtPass}, nil
	default:
		return domain.IRStmt{}, fmt.Errorf("unsupported statement %q in the compile subset", kind)
	}
}

func (c *checker) lowerReturn(raw json.RawMessage) (domain.IRStmt, error) {
	var n struct {
		Value *string `json:"value"`
	}
	if err := json.Unmarshal(raw, &n); err != nil {
		return domain.IRStmt{}, err
	}
	if n.Value == nil {
		if c.curRet != domain.TypeVoid {
			return domain.IRStmt{}, fmt.Errorf("must return a %s", c.curRet)
		}
		return domain.IRStmt{Kind: domain.StmtReturn}, nil
	}
	if c.curRet == domain.TypeVoid {
		return domain.IRStmt{}, fmt.Errorf("returning a value from a function declared -> None")
	}
	e, err := c.parseCheckCoerce(*n.Value, c.curRet, "return")
	if err != nil {
		return domain.IRStmt{}, err
	}
	return domain.IRStmt{Kind: domain.StmtReturn, Expr: e}, nil
}

func (c *checker) lowerDeclare(raw json.RawMessage) (domain.IRStmt, error) {
	var n struct {
		Target     string `json:"target"`
		Annotation string `json:"annotation"`
		Value      string `json:"value"`
	}
	if err := json.Unmarshal(raw, &n); err != nil {
		return domain.IRStmt{}, err
	}
	t, err := parseType(n.Annotation)
	if err != nil {
		return domain.IRStmt{}, err
	}
	if _, exists := c.locals[n.Target]; exists {
		return domain.IRStmt{}, fmt.Errorf("variable %q is already declared", n.Target)
	}
	e, err := c.parseCheckCoerce(n.Value, t, fmt.Sprintf("declaration of %q", n.Target))
	if err != nil {
		return domain.IRStmt{}, err
	}
	c.locals[n.Target] = t
	return domain.IRStmt{Kind: domain.StmtDeclare, Name: n.Target, Type: t, Expr: e}, nil
}

func (c *checker) lowerAssign(raw json.RawMessage) (domain.IRStmt, error) {
	var n struct {
		Target string `json:"target"`
		Value  string `json:"value"`
	}
	if err := json.Unmarshal(raw, &n); err != nil {
		return domain.IRStmt{}, err
	}
	t, ok := c.lookup(n.Target)
	if !ok {
		return domain.IRStmt{}, fmt.Errorf("assignment to undeclared variable %q (add a type annotation on first use: `%s: T = ...`)", n.Target, n.Target)
	}
	e, err := c.parseCheckCoerce(n.Value, t, fmt.Sprintf("assignment to %q", n.Target))
	if err != nil {
		return domain.IRStmt{}, err
	}
	return domain.IRStmt{Kind: domain.StmtAssign, Name: n.Target, Expr: e}, nil
}

func (c *checker) lowerAug(raw json.RawMessage) (domain.IRStmt, error) {
	var n struct {
		Op     string `json:"op"`
		Target string `json:"target"`
		Value  string `json:"value"`
	}
	if err := json.Unmarshal(raw, &n); err != nil {
		return domain.IRStmt{}, err
	}
	t, ok := c.lookup(n.Target)
	if !ok {
		return domain.IRStmt{}, fmt.Errorf("augmented assignment to undeclared variable %q", n.Target)
	}
	if !isNumeric(t) {
		return domain.IRStmt{}, fmt.Errorf("augmented assignment needs a numeric target, %q is %s", n.Target, t)
	}
	if (n.Op == "//=" || n.Op == "%=") && t != domain.TypeInt {
		return domain.IRStmt{}, fmt.Errorf("operator %q needs an int target, %q is %s", n.Op, n.Target, t)
	}
	e, err := c.parseCheckCoerce(n.Value, t, fmt.Sprintf("augmented assignment to %q", n.Target))
	if err != nil {
		return domain.IRStmt{}, err
	}
	return domain.IRStmt{Kind: domain.StmtAugAssign, Name: n.Target, Op: n.Op, Expr: e, Type: t}, nil
}

func (c *checker) lowerCondBlock(kind string, raw json.RawMessage) (domain.IRStmt, error) {
	var n struct {
		Test string            `json:"test"`
		Body []json.RawMessage `json:"body"`
	}
	if err := json.Unmarshal(raw, &n); err != nil {
		return domain.IRStmt{}, err
	}
	cond, err := c.parseCheck(n.Test)
	if err != nil {
		return domain.IRStmt{}, err
	}
	if !isNumeric(cond.Type()) {
		return domain.IRStmt{}, fmt.Errorf("%s condition must be numeric/boolean, got %s", strings.ToLower(kind), cond.Type())
	}
	body, err := c.lowerBlock(n.Body)
	if err != nil {
		return domain.IRStmt{}, err
	}
	k := domain.StmtIf
	if kind == "While" {
		k = domain.StmtWhile
	}
	return domain.IRStmt{Kind: k, Cond: cond, Body: body}, nil
}

var forHeadRe = regexp.MustCompile(`^([A-Za-z_]\w*)\s+in\s+range\((.*)\)$`)

func (c *checker) lowerFor(raw json.RawMessage) (domain.IRStmt, error) {
	var n struct {
		Head string            `json:"head"`
		Body []json.RawMessage `json:"body"`
	}
	if err := json.Unmarshal(raw, &n); err != nil {
		return domain.IRStmt{}, err
	}
	m := forHeadRe.FindStringSubmatch(strings.TrimSpace(n.Head))
	if m == nil {
		return domain.IRStmt{}, fmt.Errorf("only `for VAR in range(...)` loops are supported, got %q", n.Head)
	}
	args := splitArgs(m[2])
	intBound := func(text string) (domain.IRExpr, error) {
		return c.parseCheckCoerce(text, domain.TypeInt, "range() bound")
	}
	s := domain.IRStmt{Kind: domain.StmtForRange, Name: m[1]}
	var err error
	switch len(args) {
	case 1:
		s.Start = &domain.IntLit{Text: "0"}
		s.Step = &domain.IntLit{Text: "1"}
		if s.Stop, err = intBound(args[0]); err != nil {
			return domain.IRStmt{}, err
		}
	case 2:
		s.Step = &domain.IntLit{Text: "1"}
		if s.Start, err = intBound(args[0]); err != nil {
			return domain.IRStmt{}, err
		}
		if s.Stop, err = intBound(args[1]); err != nil {
			return domain.IRStmt{}, err
		}
	case 3:
		if s.Start, err = intBound(args[0]); err != nil {
			return domain.IRStmt{}, err
		}
		if s.Stop, err = intBound(args[1]); err != nil {
			return domain.IRStmt{}, err
		}
		if s.Step, err = intBound(args[2]); err != nil {
			return domain.IRStmt{}, err
		}
	default:
		return domain.IRStmt{}, fmt.Errorf("range() takes 1-3 arguments, got %d", len(args))
	}
	c.locals[m[1]] = domain.TypeInt
	body, err := c.lowerBlock(n.Body)
	if err != nil {
		return domain.IRStmt{}, err
	}
	s.Body = body
	return s, nil
}

// checkGlobalDecl validates a `global`/`nonlocal` statement. It contributes
// no code (assignment to a module global already resolves through the global
// table) but the named variables must exist as module globals so a typo is a
// diagnostic rather than a silent no-op. On the multi-module path the resolver
// owns global visibility, so the declaration is accepted as-is.
func (c *checker) checkGlobalDecl(kind string, raw json.RawMessage) error {
	if kind == "Nonlocal" {
		return fmt.Errorf("`nonlocal` is out of scope (no nested functions in the subset)")
	}
	var n struct {
		Names string `json:"names"`
	}
	if err := json.Unmarshal(raw, &n); err != nil {
		return err
	}
	for _, name := range splitTopLevelCommas(n.Names) {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if !isIdent(name) {
			return fmt.Errorf("`global` expects plain names, got %q", name)
		}
		if c.res == nil {
			if _, ok := c.globals[name]; !ok {
				return fmt.Errorf("`global %s` names no module-level variable", name)
			}
		}
	}
	return nil
}

// maybeTupleUnpack inspects a bare expression statement and, when it is a
// tuple-unpacking assignment (`a, b = e1, e2`), lowers it to a sequence of
// temp declarations followed by assignments (so swaps like `a, b = b, a`
// evaluate the whole right-hand side before any target is written). handled
// is false for an ordinary expression statement, which the caller lowers
// normally.
func (c *checker) maybeTupleUnpack(raw json.RawMessage) ([]domain.IRStmt, bool, error) {
	var n struct {
		Value string `json:"value"`
	}
	if err := json.Unmarshal(raw, &n); err != nil {
		return nil, false, err
	}
	targets, values, ok := tupleUnpackTargets(n.Value)
	if !ok {
		return nil, false, nil
	}
	stmts, err := c.lowerTupleUnpack(targets, values)
	if err != nil {
		return nil, false, err
	}
	return stmts, true, nil
}

func (c *checker) lowerTupleUnpack(targets, values []string) ([]domain.IRStmt, error) {
	if len(targets) != len(values) {
		return nil, fmt.Errorf("tuple unpacking has %d targets but %d values", len(targets), len(values))
	}
	c.unpackID++
	id := c.unpackID
	var stmts []domain.IRStmt
	temps := make([]string, len(targets))
	types := make([]domain.IRType, len(targets))
	for i, tgt := range targets {
		tt, ok := c.lookup(tgt)
		if !ok {
			return nil, fmt.Errorf("tuple-unpacking target %q must be declared first (`%s: T = ...`)", tgt, tgt)
		}
		e, err := c.parseCheckCoerce(values[i], tt, fmt.Sprintf("unpacking into %q", tgt))
		if err != nil {
			return nil, err
		}
		temp := fmt.Sprintf("__unpack%d_%d", id, i)
		c.locals[temp] = tt
		temps[i] = temp
		types[i] = tt
		stmts = append(stmts, domain.IRStmt{Kind: domain.StmtDeclare, Name: temp, Type: tt, Expr: e})
	}
	for i, tgt := range targets {
		stmts = append(stmts, domain.IRStmt{
			Kind: domain.StmtAssign,
			Name: tgt,
			Expr: &domain.Name{Ident: temps[i], Ty: types[i]},
		})
	}
	return stmts, nil
}

// tupleUnpackTargets reports whether text is a top-level assignment with two
// or more plain-identifier targets, returning the target names and the raw
// value expressions split at top level.
func tupleUnpackTargets(text string) (targets, values []string, ok bool) {
	eq := topLevelAssignIndex(text)
	if eq < 0 {
		return nil, nil, false
	}
	lhs := splitTopLevelCommas(text[:eq])
	if len(lhs) < 2 {
		return nil, nil, false
	}
	for i := range lhs {
		lhs[i] = strings.TrimSpace(lhs[i])
		if !isIdent(lhs[i]) {
			return nil, nil, false
		}
	}
	rhs := splitTopLevelCommas(text[eq+1:])
	for i := range rhs {
		rhs[i] = strings.TrimSpace(rhs[i])
	}
	return lhs, rhs, true
}

// topLevelAssignIndex returns the byte index of the first '=' that is a plain
// assignment at bracket depth 0 (skipping ==, !=, <=, >= and quoted text), or
// -1 if there is none.
func topLevelAssignIndex(s string) int {
	depth := 0
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == '\\' {
				i++
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case '=':
			if depth != 0 {
				continue
			}
			if i+1 < len(s) && s[i+1] == '=' { // ==
				i++
				continue
			}
			if i > 0 && (s[i-1] == '<' || s[i-1] == '>' || s[i-1] == '!') {
				continue
			}
			return i
		}
	}
	return -1
}

// splitTopLevelCommas splits s on commas at bracket depth 0, ignoring commas
// inside quotes or nested (), [], {}.
func splitTopLevelCommas(s string) []string {
	var out []string
	depth := 0
	var quote byte
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == '\\' {
				i++
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	out = append(out, s[start:])
	return out
}

// isIdent reports whether s is a single Python identifier.
func isIdent(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if r == '_' || unicode.IsLetter(r) {
			continue
		}
		if i > 0 && unicode.IsDigit(r) {
			continue
		}
		return false
	}
	return true
}

// splitArgs splits a comma-separated argument list at top level, ignoring
// commas nested inside parentheses (e.g. range(0, f(a, b))).
func splitArgs(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	var out []string
	depth, start := 0, 0
	for i, r := range s {
		switch r {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	out = append(out, strings.TrimSpace(s[start:]))
	return out
}
