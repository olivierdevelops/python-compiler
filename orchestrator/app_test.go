package orchestrator

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// emitC runs the compiler in compile mode on src and returns the generated
// C (or the stderr text on failure) plus the process exit code.
func emitC(t *testing.T, src string) (out string, code int) {
	t.Helper()
	app, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	dir := t.TempDir()
	py := filepath.Join(dir, "in.py")
	if err := os.WriteFile(py, []byte(src), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	var stdout, stderr bytes.Buffer
	code = app.Run(ModeCompile, py, "", &stdout, &stderr)
	if code != 0 {
		return stderr.String(), code
	}
	return stdout.String(), 0
}

// buildAndRun drives the full ModeRun path: transpile src, link it with the
// host C toolchain to a temp binary, execute it, and return its stdout plus
// the forwarded exit code. It skips if no C compiler is available.
func buildAndRun(t *testing.T, src string) (out string, code int) {
	t.Helper()
	if _, errZig := exec.LookPath("zig"); errZig != nil {
		if _, errCC := exec.LookPath("cc"); errCC != nil {
			t.Skip("no C compiler available (need zig or cc)")
		}
	}
	app, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	dir := t.TempDir()
	py := filepath.Join(dir, "in.py")
	if err := os.WriteFile(py, []byte(src), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	var stdout, stderr bytes.Buffer
	code = app.Run(ModeRun, py, "", &stdout, &stderr)
	if code != 0 {
		return stdout.String() + stderr.String(), code
	}
	return stdout.String(), 0
}

func TestRunModeExecutesAndForwardsExit(t *testing.T) {
	out, code := buildAndRun(t, "def main() -> None:\n    print(pow(2, 10), len(\"hi\"))\n\nmain()\n")
	if code != 0 {
		t.Fatalf("run exited %d; output:\n%s", code, out)
	}
	if out != "1024 2\n" {
		t.Fatalf("run stdout = %q, want %q", out, "1024 2\n")
	}
}

// compileAndRun writes C to a temp file, compiles it, runs the binary, and
// returns its stdout. It prefers `zig cc` (the toolchain the demo harness and
// docs use, which also cross-compiles), falling back to a plain `cc`. It skips
// the test if neither compiler is available.
func compileAndRun(t *testing.T, cSource string) string {
	t.Helper()
	var build *exec.Cmd
	dir := t.TempDir()
	cFile := filepath.Join(dir, "out.c")
	bin := filepath.Join(dir, "out")
	if err := os.WriteFile(cFile, []byte(cSource), 0o644); err != nil {
		t.Fatalf("write c: %v", err)
	}
	if zig, err := exec.LookPath("zig"); err == nil {
		build = exec.Command(zig, "cc", "-std=c11", "-o", bin, cFile, "-lm")
	} else if cc, err := exec.LookPath("cc"); err == nil {
		build = exec.Command(cc, "-std=c11", "-o", bin, cFile, "-lm")
	} else {
		t.Skip("no C compiler available (need zig or cc)")
	}
	if msg, err := build.CombinedOutput(); err != nil {
		t.Fatalf("compile failed: %v\n%s\nsource:\n%s", err, msg, cSource)
	}
	run := exec.Command(bin)
	var stdout bytes.Buffer
	run.Stdout = &stdout
	if err := run.Run(); err != nil {
		t.Fatalf("run failed: %v", err)
	}
	return stdout.String()
}

func TestEndToEndPrograms(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			"hello",
			"def main() -> None:\n    print(\"hello\")\n",
			"hello\n",
		},
		{
			"arithmetic and true division",
			"def main() -> None:\n    print(9 / 2)\n",
			"4.500000\n",
		},
		{
			"floor division and modulo",
			"def main() -> None:\n    print(9 // 2, 9 % 2)\n",
			"4 1\n",
		},
		{
			"integer power",
			"def main() -> None:\n    print(2 ** 8)\n",
			"256\n",
		},
		{
			"recursion",
			"def fib(n: int) -> int:\n    if n < 2:\n        return n\n    return fib(n - 1) + fib(n - 2)\n\ndef main() -> None:\n    print(fib(10))\n",
			"55\n",
		},
		{
			"for range accumulation",
			"def main() -> None:\n    total: int = 0\n    for i in range(1, 5):\n        total += i\n    print(total)\n",
			"10\n",
		},
		{
			"while with break",
			"def main() -> None:\n    n: int = 0\n    while True:\n        n += 1\n        if n == 3:\n            break\n    print(n)\n",
			"3\n",
		},
		{
			"globals and call",
			"base: int = 100\n\ndef bump(x: int) -> int:\n    return x + base\n\ndef main() -> None:\n    print(bump(5))\n",
			"105\n",
		},
		{
			"string return",
			"def label() -> str:\n    return \"ok\"\n\ndef main() -> None:\n    print(label())\n",
			"ok\n",
		},
		{
			"float promotion in args",
			"def half(x: float) -> float:\n    return x / 2.0\n\ndef main() -> None:\n    print(half(7))\n",
			"3.500000\n",
		},
		{
			"if elif else",
			"def sign(n: int) -> str:\n    if n > 0:\n        return \"pos\"\n    elif n < 0:\n        return \"neg\"\n    else:\n        return \"zero\"\n\ndef main() -> None:\n    print(sign(-4))\n",
			"neg\n",
		},
		{
			"all augmented operators on int",
			"def main() -> None:\n    n: int = 100\n    n += 5\n    n -= 1\n    n *= 2\n    n //= 3\n    n %= 50\n    print(n)\n",
			"19\n",
		},
		{
			"integer power augmented assign",
			"def main() -> None:\n    p: int = 2\n    p **= 10\n    print(p)\n",
			"1024\n",
		},
		{
			"ternary conditional expression",
			"def main() -> None:\n    x: int = 7\n    print(\"big\" if x > 5 else \"small\")\n",
			"big\n",
		},
		{
			"nested right-associative ternary",
			"def sign(n: int) -> int:\n    return -1 if n < 0 else (1 if n > 0 else 0)\n\ndef main() -> None:\n    print(sign(-3), sign(0), sign(4))\n",
			"-1 0 1\n",
		},
		{
			"ternary balances int and float arms",
			"def main() -> None:\n    print(1 if 1 < 2 else 2.0)\n",
			"1.000000\n",
		},
		{
			"chained comparison",
			"def main() -> None:\n    print(1 <= 2 <= 3, 3 <= 2 <= 1)\n",
			"1 0\n",
		},
		{
			"default arguments",
			"def clamp(x: int, lo: int = 0, hi: int = 10) -> int:\n    return min(max(x, lo), hi)\n\ndef main() -> None:\n    print(clamp(15), clamp(-2), clamp(7))\n",
			"10 0 7\n",
		},
		{
			"keyword arguments out of order",
			"def box(w: int, h: int, d: int = 1) -> int:\n    return w * h * d\n\ndef main() -> None:\n    print(box(h=3, w=2), box(2, 3, d=4))\n",
			"6 24\n",
		},
		{
			"builtin abs int and float",
			"def main() -> None:\n    print(abs(-4), abs(-2.5))\n",
			"4 2.500000\n",
		},
		{
			"builtin min max variadic",
			"def main() -> None:\n    print(min(5, 2, 8), max(5, 2, 8))\n",
			"2 8\n",
		},
		{
			"builtin int and float casts",
			"def main() -> None:\n    print(int(3.9), float(7))\n",
			"3 7.000000\n",
		},
		{
			"global rebind in function",
			"count: int = 0\n\ndef bump() -> None:\n    global count\n    count = count + 1\n\ndef main() -> None:\n    bump()\n    bump()\n    print(count)\n",
			"2\n",
		},
		{
			"tuple unpacking swap",
			"def main() -> None:\n    a: int = 1\n    b: int = 2\n    a, b = b, a\n    print(a, b)\n",
			"2 1\n",
		},
		{
			"tuple unpacking gcd loop",
			"def gcd(a: int, b: int) -> int:\n    x: int = a\n    y: int = b\n    while y != 0:\n        x, y = y, x % y\n    return x\n\ndef main() -> None:\n    print(gcd(48, 36))\n",
			"12\n",
		},
		{
			"user function shadows builtin name",
			"def min(x: int) -> int:\n    return x + 1\n\ndef main() -> None:\n    print(min(10))\n",
			"11\n",
		},
		{
			"builtin pow two and three arg",
			"def main() -> None:\n    print(pow(2, 10), pow(2, 10, 1000))\n",
			"1024 24\n",
		},
		{
			"builtin pow float",
			"def main() -> None:\n    print(pow(9.0, 0.5))\n",
			"3.000000\n",
		},
		{
			"builtin round",
			"def main() -> None:\n    print(round(2.4), round(2.5), round(3.5))\n",
			"2 2 4\n",
		},
		{
			"builtin bool numeric and str",
			"def main() -> None:\n    print(bool(0), bool(7), bool(\"\"), bool(\"x\"))\n",
			"0 1 0 1\n",
		},
		{
			"builtin len and ord on str",
			"def main() -> None:\n    print(len(\"hello\"), ord(\"A\"))\n",
			"5 65\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cSource, code := emitC(t, c.src)
			if code != 0 {
				t.Fatalf("compile failed (exit %d): %s", code, cSource)
			}
			got := compileAndRun(t, cSource)
			if got != c.want {
				t.Fatalf("output = %q, want %q\nC source:\n%s", got, c.want, cSource)
			}
		})
	}
}

func TestEndToEndErrors(t *testing.T) {
	cases := []struct {
		name, src, wantMsg string
	}{
		{
			"unannotated local",
			"def main() -> None:\n    x = 1\n    print(x)\n",
			"undeclared",
		},
		{
			"type mismatch in return",
			"def f() -> int:\n    return \"nope\"\n",
			"",
		},
		{
			"class rejected",
			"class C:\n    pass\n",
			"out of scope",
		},
		{
			"undefined function call",
			"def main() -> None:\n    print(nope(1))\n",
			"",
		},
		{
			"ternary without else",
			"def main() -> None:\n    print(1 if 1 < 2)\n",
			"else",
		},
		{
			"unexpected keyword argument",
			"def f(a: int) -> int:\n    return a\n\ndef main() -> None:\n    print(f(b=3))\n",
			"unexpected keyword argument",
		},
		{
			"positional after keyword",
			"def f(a: int, b: int) -> int:\n    return a + b\n\ndef main() -> None:\n    print(f(a=1, 2))\n",
			"positional argument after keyword",
		},
		{
			"missing required argument",
			"def f(a: int, b: int) -> int:\n    return a + b\n\ndef main() -> None:\n    print(f(1))\n",
			"missing required argument",
		},
		{
			"non-default after default parameter",
			"def f(a: int = 1, b: int) -> int:\n    return a + b\n",
			"non-default parameter",
		},
		{
			"global names no module variable",
			"def f() -> None:\n    global missing\n    missing = 1\n",
			"names no module-level variable",
		},
		{
			"tuple unpack arity mismatch",
			"def main() -> None:\n    a: int = 1\n    b: int = 2\n    a, b = 1, 2, 3\n    print(a)\n",
			"targets but",
		},
		{
			"tuple unpack undeclared target",
			"def main() -> None:\n    a: int = 1\n    a, b = 1, 2\n    print(a)\n",
			"must be declared first",
		},
		{
			"len of non-string",
			"def main() -> None:\n    print(len(5))\n",
			"len() needs a str",
		},
		{
			"ord of non-string",
			"def main() -> None:\n    print(ord(65))\n",
			"ord() needs a str",
		},
		{
			"pow wrong arity",
			"def main() -> None:\n    print(pow(2))\n",
			"pow() takes two or three arguments",
		},
		{
			"three-arg pow needs ints",
			"def main() -> None:\n    print(pow(2.0, 3, 5))\n",
			"three-argument pow() needs int",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, code := emitC(t, c.src)
			if code == 0 {
				t.Fatalf("expected non-zero exit, got 0; output:\n%s", out)
			}
			if c.wantMsg != "" && !strings.Contains(out, c.wantMsg) {
				t.Fatalf("stderr = %q, want substring %q", out, c.wantMsg)
			}
		})
	}
}
