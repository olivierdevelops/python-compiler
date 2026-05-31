package orchusecases

import (
	"strings"
	"testing"

	"pythoncompiler/domain"
)

func TestLowerGlobalsAndFunc(t *testing.T) {
	ast := `{"type":"Module","body":[
		{"type":"AnnAssign","target":"g","annotation":"int","value":"5"},
		{"type":"FunctionDef","name":"add","signature":"(a: int, b: int) -> int","body":[
			{"type":"AnnAssign","target":"c","annotation":"int","value":"a + b"},
			{"type":"Return","value":"c"}
		]}
	]}`
	mod, err := lowerAST(ast)
	if err != nil {
		t.Fatalf("lowerAST: %v", err)
	}
	if len(mod.Globals) != 1 || mod.Globals[0].Name != "g" || mod.Globals[0].Type != domain.TypeInt {
		t.Fatalf("globals = %#v", mod.Globals)
	}
	if len(mod.Funcs) != 1 {
		t.Fatalf("got %d funcs, want 1", len(mod.Funcs))
	}
	fn := mod.Funcs[0]
	if fn.Name != "add" || fn.Ret != domain.TypeInt || len(fn.Params) != 2 {
		t.Fatalf("func sig wrong: %#v", fn)
	}
	if len(fn.Body) != 2 || fn.Body[0].Kind != domain.StmtDeclare || fn.Body[1].Kind != domain.StmtReturn {
		t.Fatalf("body wrong: %#v", fn.Body)
	}
}

func TestLowerIfElseNesting(t *testing.T) {
	ast := `{"type":"Module","body":[
		{"type":"FunctionDef","name":"f","signature":"(n: int) -> int","body":[
			{"type":"AnnAssign","target":"r","annotation":"int","value":"0"},
			{"type":"If","test":"n > 0","body":[{"type":"AugAssign","op":"+=","target":"r","value":"1"}]},
			{"type":"Else","body":[{"type":"AugAssign","op":"+=","target":"r","value":"2"}]},
			{"type":"Return","value":"r"}
		]}
	]}`
	mod, err := lowerAST(ast)
	if err != nil {
		t.Fatalf("lowerAST: %v", err)
	}
	body := mod.Funcs[0].Body
	// declare, if(+else folded), return
	if len(body) != 3 {
		t.Fatalf("got %d stmts, want 3: %#v", len(body), body)
	}
	ifStmt := body[1]
	if ifStmt.Kind != domain.StmtIf || len(ifStmt.Orelse) != 1 {
		t.Fatalf("else not folded into if: %#v", ifStmt)
	}
}

func TestLowerForRange(t *testing.T) {
	ast := `{"type":"Module","body":[
		{"type":"FunctionDef","name":"f","signature":"() -> None","body":[
			{"type":"For","head":"i in range(1, 10, 2)","body":[
				{"type":"Expr","value":"print(i)"}
			]}
		]}
	]}`
	mod, err := lowerAST(ast)
	if err != nil {
		t.Fatalf("lowerAST: %v", err)
	}
	f := mod.Funcs[0].Body[0]
	if f.Kind != domain.StmtForRange || f.Name != "i" {
		t.Fatalf("for stmt wrong: %#v", f)
	}
}

func TestLowerErrors(t *testing.T) {
	cases := []struct {
		name, ast, want string
	}{
		{
			"module assign without annotation",
			`{"type":"Module","body":[{"type":"Assign","target":"x","value":"1"}]}`,
			"annotated",
		},
		{
			"class rejected",
			`{"type":"Module","body":[{"type":"ClassDef","name":"C","body":[]}]}`,
			"classes are out of scope",
		},
		{
			"redeclare local",
			`{"type":"Module","body":[{"type":"FunctionDef","name":"f","signature":"() -> None","body":[
				{"type":"AnnAssign","target":"x","annotation":"int","value":"1"},
				{"type":"AnnAssign","target":"x","annotation":"int","value":"2"}
			]}]}`,
			"already declared",
		},
		{
			"assign undeclared",
			`{"type":"Module","body":[{"type":"FunctionDef","name":"f","signature":"() -> None","body":[
				{"type":"Assign","target":"x","value":"1"}
			]}]}`,
			"undeclared",
		},
		{
			"return value from None func",
			`{"type":"Module","body":[{"type":"FunctionDef","name":"f","signature":"() -> None","body":[
				{"type":"Return","value":"1"}
			]}]}`,
			"None",
		},
		{
			"duplicate function",
			`{"type":"Module","body":[
				{"type":"FunctionDef","name":"f","signature":"() -> None","body":[]},
				{"type":"FunctionDef","name":"f","signature":"() -> None","body":[]}
			]}`,
			"more than once",
		},
		{
			"unsupported type",
			`{"type":"Module","body":[{"type":"AnnAssign","target":"x","annotation":"list","value":"0"}]}`,
			"unsupported type",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := lowerAST(c.ast)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", c.want)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error = %q, want substring %q", err.Error(), c.want)
			}
		})
	}
}

func TestParseSignatureDefaults(t *testing.T) {
	params, defaults, ret, err := parseSignature("(x: int, lo: int = 0, hi: int = 10) -> int")
	if err != nil {
		t.Fatalf("parseSignature: %v", err)
	}
	if ret != domain.TypeInt || len(params) != 3 {
		t.Fatalf("params=%#v ret=%v", params, ret)
	}
	want := []string{"", "0", "10"}
	if len(defaults) != 3 {
		t.Fatalf("defaults = %#v, want len 3", defaults)
	}
	for i, w := range want {
		if defaults[i] != w {
			t.Errorf("defaults[%d] = %q, want %q", i, defaults[i], w)
		}
	}
}

func TestParseSignatureNonDefaultAfterDefault(t *testing.T) {
	if _, _, _, err := parseSignature("(a: int = 1, b: int) -> int"); err == nil {
		t.Fatal("expected error for non-default parameter after a default")
	}
}

func TestTupleUnpackTargets(t *testing.T) {
	targets, values, ok := tupleUnpackTargets("a, b = b, x % y")
	if !ok {
		t.Fatal("expected tuple-unpack detection")
	}
	if len(targets) != 2 || targets[0] != "a" || targets[1] != "b" {
		t.Errorf("targets = %#v", targets)
	}
	if len(values) != 2 || values[0] != "b" || values[1] != "x % y" {
		t.Errorf("values = %#v", values)
	}
}

func TestTupleUnpackNotAssignment(t *testing.T) {
	// A bare comparison is not a tuple unpack.
	if _, _, ok := tupleUnpackTargets("a == b"); ok {
		t.Error("a == b wrongly treated as tuple unpack")
	}
	// A single-target assignment is not a tuple unpack either.
	if _, _, ok := tupleUnpackTargets("a = 1"); ok {
		t.Error("single assignment wrongly treated as tuple unpack")
	}
}

func TestSplitTopLevelCommas(t *testing.T) {
	got := splitTopLevelCommas(`f(a, b), "x,y", c`)
	want := []string{`f(a, b)`, ` "x,y"`, ` c`}
	if len(got) != len(want) {
		t.Fatalf("got %d parts %#v, want %d", len(got), got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("part %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestLowerTupleUnpackAndGlobal(t *testing.T) {
	ast := `{"type":"Module","body":[
		{"type":"AnnAssign","target":"hits","annotation":"int","value":"0"},
		{"type":"FunctionDef","name":"f","signature":"() -> None","body":[
			{"type":"Global","names":"hits"},
			{"type":"Assign","target":"hits","value":"hits + 1"},
			{"type":"AnnAssign","target":"a","annotation":"int","value":"1"},
			{"type":"AnnAssign","target":"b","annotation":"int","value":"2"},
			{"type":"Expr","value":"a, b = b, a"}
		]}
	]}`
	mod, err := lowerAST(ast)
	if err != nil {
		t.Fatalf("lowerAST: %v", err)
	}
	body := mod.Funcs[0].Body
	// global is a no-op (dropped); then assign, declare a, declare b, then the
	// unpack expands to 2 temp declares + 2 assigns.
	var decls, assigns int
	for _, s := range body {
		switch s.Kind {
		case domain.StmtDeclare:
			decls++
		case domain.StmtAssign:
			assigns++
		}
	}
	// a, b, __unpack_0, __unpack_1 = 4 declares; hits=, a=, b= = 3 assigns
	if decls != 4 {
		t.Errorf("declares = %d, want 4 (a, b, two temps)", decls)
	}
	if assigns != 3 {
		t.Errorf("assigns = %d, want 3 (hits, a, b)", assigns)
	}
}

func TestLowerNonlocalRejected(t *testing.T) {
	ast := `{"type":"Module","body":[
		{"type":"FunctionDef","name":"f","signature":"() -> None","body":[
			{"type":"Nonlocal","names":"x"}
		]}
	]}`
	if _, err := lowerAST(ast); err == nil || !strings.Contains(err.Error(), "nonlocal") {
		t.Fatalf("expected nonlocal rejection, got %v", err)
	}
}

func TestLowerMalformedJSON(t *testing.T) {
	if _, err := lowerAST("not json"); err == nil {
		t.Fatal("expected error for malformed AST")
	}
}
