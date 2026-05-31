package orchusecases

import (
	"strings"
	"testing"

	"pythoncompiler/domain"
)

func TestAssignable(t *testing.T) {
	cases := []struct {
		got, want        domain.IRType
		wantOk, wantProm bool
	}{
		{domain.TypeInt, domain.TypeInt, true, false},
		{domain.TypeInt, domain.TypeFloat, true, true},
		{domain.TypeBool, domain.TypeFloat, true, true},
		{domain.TypeBool, domain.TypeInt, true, false},
		{domain.TypeInt, domain.TypeBool, true, false},
		{domain.TypeStr, domain.TypeInt, false, false},
		{domain.TypeFloat, domain.TypeInt, false, false},
	}
	for _, c := range cases {
		ok, prom := assignable(c.got, c.want)
		if ok != c.wantOk || prom != c.wantProm {
			t.Errorf("assignable(%s,%s) = (%v,%v), want (%v,%v)",
				c.got, c.want, ok, prom, c.wantOk, c.wantProm)
		}
	}
}

// typeOf parses and checks an expression in a checker seeded with locals.
func typeOf(t *testing.T, locals map[string]domain.IRType, src string) (domain.IRExpr, domain.IRType) {
	t.Helper()
	ck := newChecker()
	if locals != nil {
		ck.locals = locals
	}
	e, err := parseExpr(src)
	if err != nil {
		t.Fatalf("parse %q: %v", src, err)
	}
	ty, err := ck.check(e)
	if err != nil {
		t.Fatalf("check %q: %v", src, err)
	}
	return e, ty
}

func TestCheckLiteralTypes(t *testing.T) {
	cases := map[string]domain.IRType{
		"42":      domain.TypeInt,
		"3.14":    domain.TypeFloat,
		"True":    domain.TypeBool,
		`"hello"`: domain.TypeStr,
	}
	for src, want := range cases {
		if _, ty := typeOf(t, nil, src); ty != want {
			t.Errorf("%q typed as %s, want %s", src, ty, want)
		}
	}
}

func TestCheckTrueDivisionIsFloat(t *testing.T) {
	e, ty := typeOf(t, nil, "7 / 2")
	if ty != domain.TypeFloat {
		t.Fatalf("7/2 typed %s, want float", ty)
	}
	// both operands must be wrapped in Coerce -> float
	b := e.(*domain.Binary)
	if _, ok := b.L.(*domain.Coerce); !ok {
		t.Errorf("left operand not coerced: %#v", b.L)
	}
	if _, ok := b.R.(*domain.Coerce); !ok {
		t.Errorf("right operand not coerced: %#v", b.R)
	}
}

func TestCheckFloorDivisionInts(t *testing.T) {
	if _, ty := typeOf(t, nil, "7 // 2"); ty != domain.TypeInt {
		t.Fatalf("7//2 typed %s, want int", ty)
	}
}

func TestCheckMixedArithPromotes(t *testing.T) {
	e, ty := typeOf(t, map[string]domain.IRType{"x": domain.TypeInt, "y": domain.TypeFloat}, "x + y")
	if ty != domain.TypeFloat {
		t.Fatalf("int+float typed %s, want float", ty)
	}
	b := e.(*domain.Binary)
	if _, ok := b.L.(*domain.Coerce); !ok {
		t.Errorf("int side not promoted: %#v", b.L)
	}
}

func TestCheckIntPowStaysInt(t *testing.T) {
	if _, ty := typeOf(t, nil, "2 ** 10"); ty != domain.TypeInt {
		t.Fatalf("2**10 typed %s, want int", ty)
	}
}

func TestCheckFloatPow(t *testing.T) {
	if _, ty := typeOf(t, map[string]domain.IRType{"b": domain.TypeFloat}, "b ** 2"); ty != domain.TypeFloat {
		t.Fatalf("float**int typed %s, want float", ty)
	}
}

func TestCheckComparisonIsBool(t *testing.T) {
	if _, ty := typeOf(t, nil, "1 < 2"); ty != domain.TypeBool {
		t.Fatalf("comparison typed %s, want bool", ty)
	}
}

func TestCheckUndefinedName(t *testing.T) {
	ck := newChecker()
	e, _ := parseExpr("nope")
	if _, err := ck.check(e); err == nil || !strings.Contains(err.Error(), "undefined") {
		t.Fatalf("expected undefined-name error, got %v", err)
	}
}

func TestCheckStringArithRejected(t *testing.T) {
	ck := newChecker()
	ck.locals = map[string]domain.IRType{"s": domain.TypeStr}
	e, _ := parseExpr("s + s")
	if _, err := ck.check(e); err == nil {
		t.Fatal("expected error adding strings")
	}
}

func TestCheckCallArity(t *testing.T) {
	ck := newChecker()
	ck.funcs["f"] = funcSig{params: []domain.IRParam{{Name: "a", Type: domain.TypeInt}}, ret: domain.TypeInt}
	e, _ := parseExpr("f(1, 2)")
	if _, err := ck.check(e); err == nil || !strings.Contains(err.Error(), "argument") {
		t.Fatalf("expected arity error, got %v", err)
	}
}

func TestCheckCallCoercesArg(t *testing.T) {
	ck := newChecker()
	ck.funcs["f"] = funcSig{params: []domain.IRParam{{Name: "a", Type: domain.TypeFloat}}, ret: domain.TypeFloat}
	e, _ := parseExpr("f(3)")
	if _, err := ck.check(e); err != nil {
		t.Fatalf("check: %v", err)
	}
	call := e.(*domain.Call)
	if _, ok := call.Args[0].(*domain.Coerce); !ok {
		t.Errorf("int arg not coerced to float: %#v", call.Args[0])
	}
}

func TestCheckLocalsShadowGlobals(t *testing.T) {
	ck := newChecker()
	ck.globals = map[string]domain.IRType{"x": domain.TypeStr}
	ck.locals = map[string]domain.IRType{"x": domain.TypeInt}
	if ty, ok := ck.lookup("x"); !ok || ty != domain.TypeInt {
		t.Fatalf("lookup x = (%s,%v), want (int,true)", ty, ok)
	}
}
