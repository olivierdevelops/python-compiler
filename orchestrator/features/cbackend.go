package orchfeatures

import (
	"fmt"
	"strings"

	"pythoncompiler/domain"
	"pythoncompiler/usecases/compile"
)

// cBackend is the C implementation of compile.Backend — the first target
// language. It walks the typed IR and renders C source. A second target
// (Rust, …) is added by writing another compile.Backend; nothing in the
// parser, lowering, or use case changes.
type cBackend struct{}

// MakeCBackend builds the C code-generation backend.
func MakeCBackend() compile.Backend { return cBackend{} }

func (cBackend) Name() string { return "c" }

func (b cBackend) Emit(mod domain.IRModule) (string, error) {
	needs := scanModule(mod)

	var sb strings.Builder
	writePrelude(&sb, needs)

	for _, g := range mod.Globals {
		e, err := b.expr(g.Init)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&sb, "%s %s = %s;\n", cType(g.Type), g.Name, e)
	}

	if len(mod.Funcs) > 0 {
		sb.WriteByte('\n')
		for _, fn := range mod.Funcs {
			fmt.Fprintf(&sb, "%s;\n", b.signature(fn))
		}
	}
	for _, fn := range mod.Funcs {
		sb.WriteByte('\n')
		if err := b.emitFunc(&sb, fn); err != nil {
			return "", err
		}
	}
	return sb.String(), nil
}

// EmitProgram renders a multi-module IRProgram to one C translation unit.
// Every module gets a run-once init function guarded by a static flag that
// is set *before* the body runs (register-before-execute), so a circular
// import observes a partially-initialized module exactly as CPython does.
// The C entry point invokes the entry module's init — the static analogue
// of running `python main.py`.
func (b cBackend) EmitProgram(prog domain.IRProgram) (string, error) {
	needs := scanProgram(prog)

	var sb strings.Builder
	writePrelude(&sb, needs)

	// File-scope declarations: module-level globals (zero-initialized; their
	// real initializers run as assignments inside the owning module's init)
	// and each module's run-once flag.
	sb.WriteByte('\n')
	for _, m := range prog.Modules {
		fmt.Fprintf(&sb, "static int %s__inited = 0;\n", m.ID)
		for _, g := range m.Globals {
			fmt.Fprintf(&sb, "%s %s;\n", cType(g.Type), g.Name)
		}
	}

	// Forward declarations: every module's init plus every function.
	sb.WriteByte('\n')
	for _, m := range prog.Modules {
		fmt.Fprintf(&sb, "void %s__init(void);\n", m.ID)
		for _, fn := range m.Funcs {
			fmt.Fprintf(&sb, "%s;\n", b.signature(fn))
		}
	}

	// Per-module init functions (register-before-execute), then the module's
	// own function definitions.
	for _, m := range prog.Modules {
		sb.WriteByte('\n')
		fmt.Fprintf(&sb, "void %s__init(void) {\n", m.ID)
		fmt.Fprintf(&sb, "    if (%s__inited) return;\n", m.ID)
		fmt.Fprintf(&sb, "    %s__inited = 1;\n", m.ID)
		if err := b.emitBlock(&sb, m.Init, 1); err != nil {
			return "", err
		}
		sb.WriteString("}\n")
		for _, fn := range m.Funcs {
			sb.WriteByte('\n')
			if err := b.emitFunc(&sb, fn); err != nil {
				return "", err
			}
		}
	}

	sb.WriteByte('\n')
	fmt.Fprintf(&sb, "int main(void) {\n    %s__init();\n    return 0;\n}\n", prog.Entry)
	return sb.String(), nil
}

func (b cBackend) signature(fn domain.IRFunc) string {
	params := make([]string, len(fn.Params))
	for i, p := range fn.Params {
		params[i] = cType(p.Type) + " " + p.Name
	}
	sig := "void"
	if len(params) > 0 {
		sig = strings.Join(params, ", ")
	}
	ret := cType(fn.Ret)
	if fn.Name == "main" && fn.Ret == domain.TypeVoid {
		ret = "int"
	}
	return fmt.Sprintf("%s %s(%s)", ret, fn.Name, sig)
}

func (b cBackend) emitFunc(sb *strings.Builder, fn domain.IRFunc) error {
	isEntry := fn.Name == "main" && fn.Ret == domain.TypeVoid
	fmt.Fprintf(sb, "%s {\n", b.signature(fn))
	if err := b.emitBlock(sb, fn.Body, 1); err != nil {
		return err
	}
	if isEntry {
		sb.WriteString("    return 0;\n")
	}
	sb.WriteString("}\n")
	return nil
}

func (b cBackend) emitBlock(sb *strings.Builder, stmts []domain.IRStmt, depth int) error {
	for _, s := range stmts {
		if err := b.emitStmt(sb, s, depth); err != nil {
			return err
		}
	}
	return nil
}

func (b cBackend) emitStmt(sb *strings.Builder, s domain.IRStmt, depth int) error {
	ind := strings.Repeat("    ", depth)
	switch s.Kind {
	case domain.StmtReturn:
		if s.Expr == nil {
			fmt.Fprintf(sb, "%sreturn;\n", ind)
			return nil
		}
		e, err := b.expr(s.Expr)
		if err != nil {
			return err
		}
		fmt.Fprintf(sb, "%sreturn %s;\n", ind, e)
	case domain.StmtDeclare:
		e, err := b.expr(s.Expr)
		if err != nil {
			return err
		}
		fmt.Fprintf(sb, "%s%s %s = %s;\n", ind, cType(s.Type), s.Name, e)
	case domain.StmtAssign:
		e, err := b.expr(s.Expr)
		if err != nil {
			return err
		}
		fmt.Fprintf(sb, "%s%s = %s;\n", ind, s.Name, e)
	case domain.StmtAugAssign:
		e, err := b.expr(s.Expr)
		if err != nil {
			return err
		}
		switch s.Op {
		case "//=":
			// integer floor division — C's `/=` on ints
			fmt.Fprintf(sb, "%s%s /= %s;\n", ind, s.Name, e)
		case "**=":
			if s.Type == domain.TypeInt {
				fmt.Fprintf(sb, "%s%s = __ipow(%s, %s);\n", ind, s.Name, s.Name, e)
			} else {
				fmt.Fprintf(sb, "%s%s = pow(%s, %s);\n", ind, s.Name, s.Name, e)
			}
		default:
			fmt.Fprintf(sb, "%s%s %s %s;\n", ind, s.Name, s.Op, e)
		}
	case domain.StmtExpr:
		return b.emitExprStmt(sb, s.Expr, ind)
	case domain.StmtBreak:
		fmt.Fprintf(sb, "%sbreak;\n", ind)
	case domain.StmtContinue:
		fmt.Fprintf(sb, "%scontinue;\n", ind)
	case domain.StmtPass:
		fmt.Fprintf(sb, "%s;\n", ind)
	case domain.StmtInitModule:
		fmt.Fprintf(sb, "%s%s__init();\n", ind, s.Name)
	case domain.StmtIf:
		return b.emitIf(sb, s, depth)
	case domain.StmtWhile:
		cond, err := b.expr(s.Cond)
		if err != nil {
			return err
		}
		fmt.Fprintf(sb, "%swhile (%s) {\n", ind, cond)
		if err := b.emitBlock(sb, s.Body, depth+1); err != nil {
			return err
		}
		fmt.Fprintf(sb, "%s}\n", ind)
	case domain.StmtForRange:
		return b.emitFor(sb, s, depth)
	default:
		return fmt.Errorf("c backend: unhandled statement kind %q", s.Kind)
	}
	return nil
}

func (b cBackend) emitIf(sb *strings.Builder, s domain.IRStmt, depth int) error {
	ind := strings.Repeat("    ", depth)
	cond, err := b.expr(s.Cond)
	if err != nil {
		return err
	}
	fmt.Fprintf(sb, "%sif (%s) {\n", ind, cond)
	if err := b.emitBlock(sb, s.Body, depth+1); err != nil {
		return err
	}
	switch {
	case len(s.Orelse) == 1 && s.Orelse[0].Kind == domain.StmtIf:
		fmt.Fprintf(sb, "%s} else ", ind)
		var tmp strings.Builder
		if err := b.emitStmt(&tmp, s.Orelse[0], depth); err != nil {
			return err
		}
		sb.WriteString(strings.TrimLeft(tmp.String(), " "))
	case len(s.Orelse) > 0:
		fmt.Fprintf(sb, "%s} else {\n", ind)
		if err := b.emitBlock(sb, s.Orelse, depth+1); err != nil {
			return err
		}
		fmt.Fprintf(sb, "%s}\n", ind)
	default:
		fmt.Fprintf(sb, "%s}\n", ind)
	}
	return nil
}

func (b cBackend) emitFor(sb *strings.Builder, s domain.IRStmt, depth int) error {
	ind := strings.Repeat("    ", depth)
	start, err := b.expr(s.Start)
	if err != nil {
		return err
	}
	stop, err := b.expr(s.Stop)
	if err != nil {
		return err
	}
	step, err := b.expr(s.Step)
	if err != nil {
		return err
	}
	fmt.Fprintf(sb, "%sfor (int %s = %s; %s < %s; %s += %s) {\n",
		ind, s.Name, start, s.Name, stop, s.Name, step)
	if err := b.emitBlock(sb, s.Body, depth+1); err != nil {
		return err
	}
	fmt.Fprintf(sb, "%s}\n", ind)
	return nil
}

// emitExprStmt renders a bare expression statement. print(...) is the one
// runtime built-in: it lowers to a single printf with a type-derived
// format string.
func (b cBackend) emitExprStmt(sb *strings.Builder, e domain.IRExpr, ind string) error {
	if call, ok := e.(*domain.Call); ok && call.Callee == "print" {
		var fmtParts, args []string
		for _, a := range call.Args {
			fmtParts = append(fmtParts, formatSpec(a.Type()))
			txt, err := b.expr(a)
			if err != nil {
				return err
			}
			args = append(args, txt)
		}
		format := strings.Join(fmtParts, " ") + "\\n"
		line := fmt.Sprintf("%sprintf(\"%s\"", ind, format)
		if len(args) > 0 {
			line += ", " + strings.Join(args, ", ")
		}
		line += ");\n"
		sb.WriteString(line)
		return nil
	}
	txt, err := b.expr(e)
	if err != nil {
		return err
	}
	fmt.Fprintf(sb, "%s%s;\n", ind, txt)
	return nil
}

func formatSpec(t domain.IRType) string {
	switch t {
	case domain.TypeFloat:
		return "%f"
	case domain.TypeStr:
		return "%s"
	default:
		return "%d"
	}
}

// expr renders a typed expression node to C text.
func (b cBackend) expr(e domain.IRExpr) (string, error) {
	switch n := e.(type) {
	case *domain.IntLit:
		return n.Text, nil
	case *domain.FloatLit:
		return n.Text, nil
	case *domain.BoolLit:
		if n.Val {
			return "1", nil
		}
		return "0", nil
	case *domain.StrLit:
		return "\"" + n.Val + "\"", nil
	case *domain.Name:
		return n.Ident, nil
	case *domain.Coerce:
		x, err := b.expr(n.X)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s)(%s)", cType(n.To), x), nil
	case *domain.Unary:
		x, err := b.expr(n.X)
		if err != nil {
			return "", err
		}
		op := n.Op
		if op == "not" {
			op = "!"
		}
		return fmt.Sprintf("(%s%s)", op, x), nil
	case *domain.Binary:
		return b.binary(n)
	case *domain.Ternary:
		cond, err := b.expr(n.C)
		if err != nil {
			return "", err
		}
		then, err := b.expr(n.Then)
		if err != nil {
			return "", err
		}
		els, err := b.expr(n.Else)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s ? %s : %s)", cond, then, els), nil
	case *domain.Call:
		if n.Builtin != "" {
			return b.builtinCall(n)
		}
		args := make([]string, len(n.Args))
		for i, a := range n.Args {
			t, err := b.expr(a)
			if err != nil {
				return "", err
			}
			args[i] = t
		}
		return fmt.Sprintf("%s(%s)", n.Callee, strings.Join(args, ", ")), nil
	default:
		return "", fmt.Errorf("c backend: cannot render expression %T", e)
	}
}

// builtinCall renders a tagged built-in call (abs/min/max/int/float). The
// checker has already balanced argument types and recorded the result type in
// n.Ty, so the int vs. float C form is a direct read of that type.
func (b cBackend) builtinCall(n *domain.Call) (string, error) {
	args := make([]string, len(n.Args))
	for i, a := range n.Args {
		t, err := b.expr(a)
		if err != nil {
			return "", err
		}
		args[i] = t
	}
	switch n.Builtin {
	case "int":
		return fmt.Sprintf("((int)(%s))", args[0]), nil
	case "float":
		return fmt.Sprintf("((double)(%s))", args[0]), nil
	case "abs":
		if n.Ty == domain.TypeFloat {
			return fmt.Sprintf("fabs(%s)", args[0]), nil
		}
		return fmt.Sprintf("abs(%s)", args[0]), nil
	case "round":
		// One-argument round -> int, half-to-even via rint() (default mode).
		if n.Args[0].Type() == domain.TypeFloat {
			return fmt.Sprintf("((int)rint(%s))", args[0]), nil
		}
		return fmt.Sprintf("((int)(%s))", args[0]), nil
	case "bool":
		// Truthiness: non-empty string, or nonzero number.
		if n.Args[0].Type() == domain.TypeStr {
			return fmt.Sprintf("((%s)[0] != '\\0')", args[0]), nil
		}
		return fmt.Sprintf("((%s) != 0)", args[0]), nil
	case "len":
		return fmt.Sprintf("((int)strlen(%s))", args[0]), nil
	case "ord":
		return fmt.Sprintf("((int)(unsigned char)(%s)[0])", args[0]), nil
	case "pow":
		if len(args) == 3 {
			return fmt.Sprintf("__powmod(%s, %s, %s)", args[0], args[1], args[2]), nil
		}
		if n.Ty == domain.TypeInt {
			return fmt.Sprintf("__ipow(%s, %s)", args[0], args[1]), nil
		}
		return fmt.Sprintf("pow(%s, %s)", args[0], args[1]), nil
	case "min", "max":
		fn := map[bool]map[string]string{
			true:  {"min": "fmin", "max": "fmax"},
			false: {"min": "__imin", "max": "__imax"},
		}[n.Ty == domain.TypeFloat][n.Builtin]
		acc := args[0]
		for _, a := range args[1:] {
			acc = fmt.Sprintf("%s(%s, %s)", fn, acc, a)
		}
		return acc, nil
	default:
		return "", fmt.Errorf("c backend: unknown builtin %q", n.Builtin)
	}
}

func (b cBackend) binary(n *domain.Binary) (string, error) {
	l, err := b.expr(n.L)
	if err != nil {
		return "", err
	}
	r, err := b.expr(n.R)
	if err != nil {
		return "", err
	}
	if n.Op == "**" {
		if n.Ty == domain.TypeInt {
			return fmt.Sprintf("__ipow(%s, %s)", l, r), nil
		}
		return fmt.Sprintf("pow(%s, %s)", l, r), nil
	}
	op := n.Op
	switch op {
	case "and":
		op = "&&"
	case "or":
		op = "||"
	case "//":
		op = "/" // int floor division; operands are int-typed
	}
	return fmt.Sprintf("(%s %s %s)", l, op, r), nil
}

func cType(t domain.IRType) string {
	switch t {
	case domain.TypeInt, domain.TypeBool:
		return "int"
	case domain.TypeFloat:
		return "double"
	case domain.TypeStr:
		return "const char*"
	default:
		return "void"
	}
}

// moduleNeeds tracks which optional C facilities the output requires.
type moduleNeeds struct {
	math    bool // pow()/fabs()/fmin()/fmax()/rint() -> <math.h>
	stdlib  bool // abs() -> <stdlib.h>
	cstring bool // strlen() -> <string.h>
	ipow    bool // integer power helper
	imin    bool // integer min helper
	imax    bool // integer max helper
	powmod  bool // modular exponentiation helper (3-arg pow)
}

// writePrelude emits the includes and static helpers a module requires.
func writePrelude(sb *strings.Builder, needs moduleNeeds) {
	sb.WriteString("#include <stdio.h>\n")
	if needs.stdlib {
		sb.WriteString("#include <stdlib.h>\n")
	}
	if needs.math {
		sb.WriteString("#include <math.h>\n")
	}
	if needs.cstring {
		sb.WriteString("#include <string.h>\n")
	}
	if needs.ipow {
		sb.WriteString("\nstatic long __ipow(long base, long exp) {\n")
		sb.WriteString("    long r = 1;\n")
		sb.WriteString("    while (exp-- > 0) r *= base;\n")
		sb.WriteString("    return r;\n}\n")
	}
	if needs.imin {
		sb.WriteString("\nstatic long __imin(long a, long b) { return a < b ? a : b; }\n")
	}
	if needs.imax {
		sb.WriteString("\nstatic long __imax(long a, long b) { return a > b ? a : b; }\n")
	}
	if needs.powmod {
		sb.WriteString("\nstatic long __powmod(long base, long exp, long mod) {\n")
		sb.WriteString("    if (mod == 1) return 0;\n")
		sb.WriteString("    long r = 1 % mod;\n")
		sb.WriteString("    base %= mod;\n")
		sb.WriteString("    while (exp > 0) {\n")
		sb.WriteString("        if (exp & 1) r = (r * base) % mod;\n")
		sb.WriteString("        base = (base * base) % mod;\n")
		sb.WriteString("        exp >>= 1;\n")
		sb.WriteString("    }\n")
		sb.WriteString("    return r;\n}\n")
	}
}

func scanModule(mod domain.IRModule) moduleNeeds {
	var n moduleNeeds
	var walk func(e domain.IRExpr)
	walk = func(e domain.IRExpr) {
		switch x := e.(type) {
		case *domain.Binary:
			if x.Op == "**" {
				if x.Ty == domain.TypeInt {
					n.ipow = true
				} else {
					n.math = true
				}
			}
			walk(x.L)
			walk(x.R)
		case *domain.Unary:
			walk(x.X)
		case *domain.Coerce:
			walk(x.X)
		case *domain.Ternary:
			walk(x.C)
			walk(x.Then)
			walk(x.Else)
		case *domain.Call:
			switch x.Builtin {
			case "abs":
				if x.Ty == domain.TypeFloat {
					n.math = true
				} else {
					n.stdlib = true
				}
			case "min":
				if x.Ty == domain.TypeFloat {
					n.math = true
				} else {
					n.imin = true
				}
			case "max":
				if x.Ty == domain.TypeFloat {
					n.math = true
				} else {
					n.imax = true
				}
			case "round":
				if len(x.Args) == 1 && x.Args[0].Type() == domain.TypeFloat {
					n.math = true // rint()
				}
			case "len":
				n.cstring = true // strlen()
			case "pow":
				if len(x.Args) == 3 {
					n.powmod = true
				} else if x.Ty == domain.TypeInt {
					n.ipow = true
				} else {
					n.math = true
				}
			}
			for _, a := range x.Args {
				walk(a)
			}
		}
	}
	var walkStmts func(ss []domain.IRStmt)
	walkStmts = func(ss []domain.IRStmt) {
		for _, s := range ss {
			for _, e := range []domain.IRExpr{s.Expr, s.Cond, s.Start, s.Stop, s.Step} {
				if e != nil {
					walk(e)
				}
			}
			if s.Kind == domain.StmtAugAssign && s.Op == "**=" {
				if s.Type == domain.TypeInt {
					n.ipow = true
				} else {
					n.math = true
				}
			}
			walkStmts(s.Body)
			walkStmts(s.Orelse)
		}
	}
	for _, g := range mod.Globals {
		if g.Init != nil {
			walk(g.Init)
		}
	}
	for _, fn := range mod.Funcs {
		walkStmts(fn.Body)
	}
	return n
}

// scanProgram aggregates the optional-facility needs across every module of
// a program: each module's init body, its function bodies, and any global
// initializers (program globals are zero-initialized, so their real
// initializers live in the init body and are covered there).
func scanProgram(prog domain.IRProgram) moduleNeeds {
	var n moduleNeeds
	merge := func(mn moduleNeeds) {
		n.math = n.math || mn.math
		n.stdlib = n.stdlib || mn.stdlib
		n.cstring = n.cstring || mn.cstring
		n.ipow = n.ipow || mn.ipow
		n.imin = n.imin || mn.imin
		n.imax = n.imax || mn.imax
		n.powmod = n.powmod || mn.powmod
	}
	for _, m := range prog.Modules {
		merge(scanModule(domain.IRModule{Globals: m.Globals, Funcs: m.Funcs}))
		merge(scanModule(domain.IRModule{Funcs: []domain.IRFunc{{Body: m.Init}}}))
	}
	return n
}
