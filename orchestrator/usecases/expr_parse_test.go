package orchusecases

import (
	"testing"

	"pythoncompiler/domain"
)

func TestLexExpr(t *testing.T) {
	toks, err := lexExpr(`x + 12 * 3.5 // foo("a", _b) ** 2`)
	if err != nil {
		t.Fatalf("lexExpr: %v", err)
	}
	want := []token{
		{tName, "x"},
		{tOp, "+"},
		{tInt, "12"},
		{tOp, "*"},
		{tFloat, "3.5"},
		{tOp, "//"},
		{tName, "foo"},
		{tOp, "("},
		{tString, "a"},
		{tOp, ","},
		{tName, "_b"},
		{tOp, ")"},
		{tOp, "**"},
		{tInt, "2"},
		{tEOF, ""},
	}
	if len(toks) != len(want) {
		t.Fatalf("got %d tokens, want %d: %#v", len(toks), len(want), toks)
	}
	for i := range want {
		if toks[i] != want[i] {
			t.Errorf("token %d = %#v, want %#v", i, toks[i], want[i])
		}
	}
}

func TestLexNumberUnderscore(t *testing.T) {
	toks, err := lexExpr("1_000_000")
	if err != nil {
		t.Fatalf("lexExpr: %v", err)
	}
	if toks[0].kind != tInt || toks[0].text != "1000000" {
		t.Errorf("got %#v, want int 1000000", toks[0])
	}
}

func TestLexKeywords(t *testing.T) {
	toks, _ := lexExpr("a and b or not True")
	kinds := []tokKind{tName, tKeyword, tName, tKeyword, tKeyword, tKeyword, tEOF}
	for i, k := range kinds {
		if toks[i].kind != k {
			t.Errorf("token %d kind = %d, want %d (%#v)", i, toks[i].kind, k, toks[i])
		}
	}
}

func TestLexUnterminatedString(t *testing.T) {
	if _, err := lexExpr(`"oops`); err == nil {
		t.Fatal("expected error for unterminated string")
	}
}

func TestParsePrecedence(t *testing.T) {
	// 1 + 2 * 3 must parse as 1 + (2 * 3)
	e, err := parseExpr("1 + 2 * 3")
	if err != nil {
		t.Fatalf("parseExpr: %v", err)
	}
	add, ok := e.(*domain.Binary)
	if !ok || add.Op != "+" {
		t.Fatalf("root is not +: %#v", e)
	}
	mul, ok := add.R.(*domain.Binary)
	if !ok || mul.Op != "*" {
		t.Fatalf("right is not *: %#v", add.R)
	}
}

func TestParsePowRightAssoc(t *testing.T) {
	// 2 ** 3 ** 2 must be 2 ** (3 ** 2)
	e, err := parseExpr("2 ** 3 ** 2")
	if err != nil {
		t.Fatalf("parseExpr: %v", err)
	}
	outer := e.(*domain.Binary)
	if outer.Op != "**" {
		t.Fatalf("root op = %q", outer.Op)
	}
	if inner, ok := outer.R.(*domain.Binary); !ok || inner.Op != "**" {
		t.Fatalf("right is not nested **: %#v", outer.R)
	}
}

func TestParseUnaryMinus(t *testing.T) {
	e, err := parseExpr("-x")
	if err != nil {
		t.Fatalf("parseExpr: %v", err)
	}
	u, ok := e.(*domain.Unary)
	if !ok || u.Op != "-" {
		t.Fatalf("not unary minus: %#v", e)
	}
}

func TestParseCall(t *testing.T) {
	e, err := parseExpr("fib(n - 1, 2)")
	if err != nil {
		t.Fatalf("parseExpr: %v", err)
	}
	c, ok := e.(*domain.Call)
	if !ok || c.Callee != "fib" {
		t.Fatalf("not a call: %#v", e)
	}
	if len(c.Args) != 2 {
		t.Fatalf("got %d args, want 2", len(c.Args))
	}
}

func TestParseParenGrouping(t *testing.T) {
	// (1 + 2) * 3 root must be *
	e, err := parseExpr("(1 + 2) * 3")
	if err != nil {
		t.Fatalf("parseExpr: %v", err)
	}
	if b, ok := e.(*domain.Binary); !ok || b.Op != "*" {
		t.Fatalf("root op not *: %#v", e)
	}
}

func TestParseComparisonAndBool(t *testing.T) {
	e, err := parseExpr("a < b and c == d")
	if err != nil {
		t.Fatalf("parseExpr: %v", err)
	}
	and, ok := e.(*domain.Binary)
	if !ok || and.Op != "and" {
		t.Fatalf("root not and: %#v", e)
	}
}

func TestParseTernary(t *testing.T) {
	// `a if c else b` -> Ternary{C: c, Then: a, Else: b}
	e, err := parseExpr("1 if x else 2")
	if err != nil {
		t.Fatalf("parseExpr: %v", err)
	}
	tern, ok := e.(*domain.Ternary)
	if !ok {
		t.Fatalf("root not ternary: %#v", e)
	}
	if then, ok := tern.Then.(*domain.IntLit); !ok || then.Text != "1" {
		t.Errorf("then = %#v, want IntLit 1", tern.Then)
	}
	if name, ok := tern.C.(*domain.Name); !ok || name.Ident != "x" {
		t.Errorf("cond = %#v, want Name x", tern.C)
	}
}

func TestParseTernaryRightAssoc(t *testing.T) {
	// `a if c else b if d else e` nests the second ternary in the Else arm.
	e, err := parseExpr("1 if a else 2 if b else 3")
	if err != nil {
		t.Fatalf("parseExpr: %v", err)
	}
	outer, ok := e.(*domain.Ternary)
	if !ok {
		t.Fatalf("root not ternary: %#v", e)
	}
	if _, ok := outer.Else.(*domain.Ternary); !ok {
		t.Fatalf("else arm not nested ternary: %#v", outer.Else)
	}
}

func TestParseTernaryMissingElse(t *testing.T) {
	if _, err := parseExpr("1 if x"); err == nil {
		t.Fatal("expected error for ternary without else")
	}
}

func TestParseChainedComparison(t *testing.T) {
	// `a < b < c` desugars to (a < b) and (b < c).
	e, err := parseExpr("a < b < c")
	if err != nil {
		t.Fatalf("parseExpr: %v", err)
	}
	and, ok := e.(*domain.Binary)
	if !ok || and.Op != "and" {
		t.Fatalf("root not and: %#v", e)
	}
	l, ok := and.L.(*domain.Binary)
	if !ok || l.Op != "<" {
		t.Fatalf("left not <: %#v", and.L)
	}
	r, ok := and.R.(*domain.Binary)
	if !ok || r.Op != "<" {
		t.Fatalf("right not <: %#v", and.R)
	}
}

func TestParseKeywordArgs(t *testing.T) {
	e, err := parseExpr("f(1, b=2, c=3)")
	if err != nil {
		t.Fatalf("parseExpr: %v", err)
	}
	c, ok := e.(*domain.Call)
	if !ok {
		t.Fatalf("not a call: %#v", e)
	}
	if len(c.Args) != 3 || len(c.ArgNames) != 3 {
		t.Fatalf("args=%d names=%d, want 3/3", len(c.Args), len(c.ArgNames))
	}
	if c.ArgNames[0] != "" || c.ArgNames[1] != "b" || c.ArgNames[2] != "c" {
		t.Errorf("ArgNames = %#v, want [\"\" \"b\" \"c\"]", c.ArgNames)
	}
}

func TestParseKeywordVsEquality(t *testing.T) {
	// `f(a == b)` is a single positional comparison, not a keyword arg.
	e, err := parseExpr("f(a == b)")
	if err != nil {
		t.Fatalf("parseExpr: %v", err)
	}
	c := e.(*domain.Call)
	if len(c.Args) != 1 || c.ArgNames != nil {
		t.Fatalf("args=%d names=%#v, want 1 positional", len(c.Args), c.ArgNames)
	}
	if _, ok := c.Args[0].(*domain.Binary); !ok {
		t.Errorf("arg not a comparison: %#v", c.Args[0])
	}
}

func TestParsePositionalAfterKeyword(t *testing.T) {
	if _, err := parseExpr("f(a=1, 2)"); err == nil {
		t.Fatal("expected error for positional after keyword")
	}
}

func TestParseErrors(t *testing.T) {
	for _, src := range []string{"1 +", "(1 + 2", "None", ")", "1 2"} {
		if _, err := parseExpr(src); err == nil {
			t.Errorf("expected error for %q", src)
		}
	}
}
