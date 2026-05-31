package orchfeatures

import (
	"strings"
	"testing"

	"pythoncompiler/domain"
)

func emit(t *testing.T, mod domain.IRModule) string {
	t.Helper()
	src, err := MakeCBackend().Emit(mod)
	if err != nil {
		t.Fatalf("Emit: %v", err)
	}
	return src
}

func TestEmitGlobalAndMain(t *testing.T) {
	mod := domain.IRModule{
		Globals: []domain.IRGlobal{
			{Name: "g", Type: domain.TypeInt, Init: &domain.IntLit{Text: "5"}},
		},
		Funcs: []domain.IRFunc{
			{Name: "main", Ret: domain.TypeVoid, Body: []domain.IRStmt{
				{Kind: domain.StmtExpr, Expr: &domain.Call{Callee: "print", Args: []domain.IRExpr{
					&domain.Name{Ident: "g", Ty: domain.TypeInt},
				}, Ty: domain.TypeVoid}},
			}},
		},
	}
	src := emit(t, mod)
	for _, want := range []string{
		"#include <stdio.h>",
		"int g = 5;",
		"int main(",
		`printf("%d\n", g);`,
		"return 0;",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("missing %q in:\n%s", want, src)
		}
	}
}

func TestEmitForwardPrototypes(t *testing.T) {
	mod := domain.IRModule{Funcs: []domain.IRFunc{
		{Name: "a", Ret: domain.TypeInt, Params: []domain.IRParam{{Name: "x", Type: domain.TypeInt}}, Body: []domain.IRStmt{
			{Kind: domain.StmtReturn, Expr: &domain.Call{Callee: "b", Ty: domain.TypeInt}},
		}},
		{Name: "b", Ret: domain.TypeInt, Body: []domain.IRStmt{
			{Kind: domain.StmtReturn, Expr: &domain.IntLit{Text: "1"}},
		}},
	}}
	src := emit(t, mod)
	// prototype for b must appear before its definition (mutual recursion).
	proto := strings.Index(src, "int b(void);")
	def := strings.Index(src, "int b(void) {")
	if proto < 0 || def < 0 || proto >= def {
		t.Fatalf("forward prototype not emitted before definition:\n%s", src)
	}
}

func TestEmitFloorDivisionUsesSlash(t *testing.T) {
	mod := domain.IRModule{Funcs: []domain.IRFunc{
		{Name: "main", Ret: domain.TypeVoid, Body: []domain.IRStmt{
			{Kind: domain.StmtDeclare, Name: "n", Type: domain.TypeInt, Expr: &domain.Binary{
				Op: "//", L: &domain.IntLit{Text: "7"}, R: &domain.IntLit{Text: "2"}, Ty: domain.TypeInt,
			}},
		}},
	}}
	src := emit(t, mod)
	if strings.Contains(src, "7 // 2") {
		t.Fatalf("`//` rendered as C line comment:\n%s", src)
	}
	if !strings.Contains(src, "(7 / 2)") {
		t.Fatalf("floor division not rendered as single slash:\n%s", src)
	}
}

func TestEmitIntPowHelper(t *testing.T) {
	mod := domain.IRModule{Funcs: []domain.IRFunc{
		{Name: "main", Ret: domain.TypeVoid, Body: []domain.IRStmt{
			{Kind: domain.StmtDeclare, Name: "p", Type: domain.TypeInt, Expr: &domain.Binary{
				Op: "**", L: &domain.IntLit{Text: "2"}, R: &domain.IntLit{Text: "8"}, Ty: domain.TypeInt,
			}},
		}},
	}}
	src := emit(t, mod)
	if !strings.Contains(src, "__ipow(2, 8)") {
		t.Errorf("int power not lowered to __ipow:\n%s", src)
	}
	if !strings.Contains(src, "static long __ipow") {
		t.Errorf("__ipow helper not emitted:\n%s", src)
	}
}

func TestEmitFloatPowUsesMath(t *testing.T) {
	mod := domain.IRModule{Funcs: []domain.IRFunc{
		{Name: "main", Ret: domain.TypeVoid, Body: []domain.IRStmt{
			{Kind: domain.StmtDeclare, Name: "p", Type: domain.TypeFloat, Expr: &domain.Binary{
				Op: "**", L: &domain.FloatLit{Text: "2.0"}, R: &domain.FloatLit{Text: "3.0"}, Ty: domain.TypeFloat,
			}},
		}},
	}}
	src := emit(t, mod)
	if !strings.Contains(src, "#include <math.h>") {
		t.Errorf("math.h not included for float pow:\n%s", src)
	}
	if !strings.Contains(src, "pow(2.0, 3.0)") {
		t.Errorf("float pow not lowered to pow():\n%s", src)
	}
}

func TestEmitScalarBuiltins(t *testing.T) {
	mod := domain.IRModule{Funcs: []domain.IRFunc{
		{Name: "main", Ret: domain.TypeVoid, Body: []domain.IRStmt{
			// round(2.5) -> (int)rint(2.5)
			{Kind: domain.StmtDeclare, Name: "r", Type: domain.TypeInt, Expr: &domain.Call{
				Callee: "round", Builtin: "round", Ty: domain.TypeInt,
				Args: []domain.IRExpr{&domain.FloatLit{Text: "2.5"}},
			}},
			// pow(2, 10, 1000) -> __powmod(2, 10, 1000)
			{Kind: domain.StmtDeclare, Name: "m", Type: domain.TypeInt, Expr: &domain.Call{
				Callee: "pow", Builtin: "pow", Ty: domain.TypeInt,
				Args: []domain.IRExpr{&domain.IntLit{Text: "2"}, &domain.IntLit{Text: "10"}, &domain.IntLit{Text: "1000"}},
			}},
			// bool("") -> (("")[0] != '\0')
			{Kind: domain.StmtDeclare, Name: "b", Type: domain.TypeBool, Expr: &domain.Call{
				Callee: "bool", Builtin: "bool", Ty: domain.TypeBool,
				Args: []domain.IRExpr{&domain.StrLit{Val: ""}},
			}},
			// len("hi") -> (int)strlen("hi")
			{Kind: domain.StmtDeclare, Name: "l", Type: domain.TypeInt, Expr: &domain.Call{
				Callee: "len", Builtin: "len", Ty: domain.TypeInt,
				Args: []domain.IRExpr{&domain.StrLit{Val: "hi"}},
			}},
			// ord("A") -> (int)(unsigned char)("A")[0]
			{Kind: domain.StmtDeclare, Name: "o", Type: domain.TypeInt, Expr: &domain.Call{
				Callee: "ord", Builtin: "ord", Ty: domain.TypeInt,
				Args: []domain.IRExpr{&domain.StrLit{Val: "A"}},
			}},
		}},
	}}
	src := emit(t, mod)
	for _, want := range []string{
		"((int)rint(2.5))",
		"__powmod(2, 10, 1000)",
		"static long __powmod",
		"((\"\")[0] != '\\0')",
		"((int)strlen(\"hi\"))",
		"((int)(unsigned char)(\"A\")[0])",
		"#include <math.h>",   // pulled in by rint
		"#include <string.h>", // pulled in by strlen
	} {
		if !strings.Contains(src, want) {
			t.Errorf("missing %q in:\n%s", want, src)
		}
	}
}

func TestEmitAugAssignOps(t *testing.T) {
	mod := domain.IRModule{Funcs: []domain.IRFunc{
		{Name: "main", Ret: domain.TypeVoid, Body: []domain.IRStmt{
			{Kind: domain.StmtAugAssign, Name: "n", Op: "//=", Type: domain.TypeInt, Expr: &domain.IntLit{Text: "3"}},
			{Kind: domain.StmtAugAssign, Name: "n", Op: "%=", Type: domain.TypeInt, Expr: &domain.IntLit{Text: "5"}},
			{Kind: domain.StmtAugAssign, Name: "p", Op: "**=", Type: domain.TypeInt, Expr: &domain.IntLit{Text: "10"}},
			{Kind: domain.StmtAugAssign, Name: "x", Op: "**=", Type: domain.TypeFloat, Expr: &domain.FloatLit{Text: "0.5"}},
			{Kind: domain.StmtAugAssign, Name: "y", Op: "+=", Type: domain.TypeInt, Expr: &domain.IntLit{Text: "1"}},
		}},
	}}
	src := emit(t, mod)
	for _, want := range []string{
		"n /= 3;",                 // //= is integer division
		"n %= 5;",                 // %= unchanged
		"p = __ipow(p, 10);",      // int **= expands to helper
		"x = pow(x, 0.5);",        // float **= expands to pow
		"y += 1;",                 // ordinary aug op unchanged
		"static long __ipow",      // helper pulled in by int **=
		"#include <math.h>",       // math pulled in by float **=
	} {
		if !strings.Contains(src, want) {
			t.Errorf("missing %q in:\n%s", want, src)
		}
	}
	if strings.Contains(src, "n //= 3") {
		t.Errorf("`//=` emitted literally (would be a C comment):\n%s", src)
	}
}

func TestEmitPrintFormatSpecs(t *testing.T) {
	mod := domain.IRModule{Funcs: []domain.IRFunc{
		{Name: "main", Ret: domain.TypeVoid, Body: []domain.IRStmt{
			{Kind: domain.StmtExpr, Expr: &domain.Call{Callee: "print", Ty: domain.TypeVoid, Args: []domain.IRExpr{
				&domain.StrLit{Val: "x"},
				&domain.IntLit{Text: "1"},
				&domain.FloatLit{Text: "2.5"},
			}}},
		}},
	}}
	src := emit(t, mod)
	if !strings.Contains(src, `"%s %d %f\n"`) {
		t.Fatalf("print format string wrong:\n%s", src)
	}
}

func TestEmitStringType(t *testing.T) {
	mod := domain.IRModule{Funcs: []domain.IRFunc{
		{Name: "greet", Ret: domain.TypeStr, Body: []domain.IRStmt{
			{Kind: domain.StmtReturn, Expr: &domain.StrLit{Val: "hi"}},
		}},
	}}
	src := emit(t, mod)
	if !strings.Contains(src, "const char* greet(") {
		t.Errorf("str return type not rendered as const char*:\n%s", src)
	}
}

func TestEmitTernary(t *testing.T) {
	mod := domain.IRModule{Funcs: []domain.IRFunc{
		{Name: "main", Ret: domain.TypeVoid, Body: []domain.IRStmt{
			{Kind: domain.StmtDeclare, Name: "r", Type: domain.TypeInt, Expr: &domain.Ternary{
				C:    &domain.Binary{Op: "<", L: &domain.IntLit{Text: "1"}, R: &domain.IntLit{Text: "2"}, Ty: domain.TypeBool},
				Then: &domain.IntLit{Text: "10"},
				Else: &domain.IntLit{Text: "20"},
				Ty:   domain.TypeInt,
			}},
		}},
	}}
	src := emit(t, mod)
	if !strings.Contains(src, "((1 < 2) ? 10 : 20)") {
		t.Errorf("ternary not rendered as C conditional:\n%s", src)
	}
}

func TestEmitBuiltinAbs(t *testing.T) {
	mod := domain.IRModule{Funcs: []domain.IRFunc{
		{Name: "main", Ret: domain.TypeVoid, Body: []domain.IRStmt{
			{Kind: domain.StmtDeclare, Name: "i", Type: domain.TypeInt, Expr: &domain.Call{
				Callee: "abs", Builtin: "abs", Ty: domain.TypeInt,
				Args: []domain.IRExpr{&domain.IntLit{Text: "-4"}},
			}},
			{Kind: domain.StmtDeclare, Name: "f", Type: domain.TypeFloat, Expr: &domain.Call{
				Callee: "abs", Builtin: "abs", Ty: domain.TypeFloat,
				Args: []domain.IRExpr{&domain.FloatLit{Text: "-2.5"}},
			}},
		}},
	}}
	src := emit(t, mod)
	for _, want := range []string{"#include <stdlib.h>", "#include <math.h>", "abs(-4)", "fabs(-2.5)"} {
		if !strings.Contains(src, want) {
			t.Errorf("missing %q in:\n%s", want, src)
		}
	}
}

func TestEmitBuiltinMinMaxFold(t *testing.T) {
	mod := domain.IRModule{Funcs: []domain.IRFunc{
		{Name: "main", Ret: domain.TypeVoid, Body: []domain.IRStmt{
			{Kind: domain.StmtDeclare, Name: "m", Type: domain.TypeInt, Expr: &domain.Call{
				Callee: "min", Builtin: "min", Ty: domain.TypeInt,
				Args: []domain.IRExpr{&domain.IntLit{Text: "3"}, &domain.IntLit{Text: "8"}, &domain.IntLit{Text: "1"}},
			}},
		}},
	}}
	src := emit(t, mod)
	if !strings.Contains(src, "__imin(__imin(3, 8), 1)") {
		t.Errorf("variadic min not left-folded to __imin:\n%s", src)
	}
	if !strings.Contains(src, "static long __imin") {
		t.Errorf("__imin helper not emitted:\n%s", src)
	}
}

func TestEmitBuiltinIntFloatCast(t *testing.T) {
	mod := domain.IRModule{Funcs: []domain.IRFunc{
		{Name: "main", Ret: domain.TypeVoid, Body: []domain.IRStmt{
			{Kind: domain.StmtDeclare, Name: "i", Type: domain.TypeInt, Expr: &domain.Call{
				Callee: "int", Builtin: "int", Ty: domain.TypeInt,
				Args: []domain.IRExpr{&domain.FloatLit{Text: "3.9"}},
			}},
			{Kind: domain.StmtDeclare, Name: "f", Type: domain.TypeFloat, Expr: &domain.Call{
				Callee: "float", Builtin: "float", Ty: domain.TypeFloat,
				Args: []domain.IRExpr{&domain.IntLit{Text: "7"}},
			}},
		}},
	}}
	src := emit(t, mod)
	for _, want := range []string{"((int)(3.9))", "((double)(7))"} {
		if !strings.Contains(src, want) {
			t.Errorf("missing %q in:\n%s", want, src)
		}
	}
}

func TestEmitIfElseChain(t *testing.T) {
	mod := domain.IRModule{Funcs: []domain.IRFunc{
		{Name: "main", Ret: domain.TypeVoid, Body: []domain.IRStmt{
			{Kind: domain.StmtIf,
				Cond: &domain.Binary{Op: "<", L: &domain.IntLit{Text: "1"}, R: &domain.IntLit{Text: "2"}, Ty: domain.TypeBool},
				Body: []domain.IRStmt{{Kind: domain.StmtPass}},
				Orelse: []domain.IRStmt{{Kind: domain.StmtIf,
					Cond: &domain.Binary{Op: ">", L: &domain.IntLit{Text: "1"}, R: &domain.IntLit{Text: "2"}, Ty: domain.TypeBool},
					Body: []domain.IRStmt{{Kind: domain.StmtPass}},
				}},
			},
		}},
	}}
	src := emit(t, mod)
	if !strings.Contains(src, "} else if (") {
		t.Errorf("elif chain not rendered:\n%s", src)
	}
}
