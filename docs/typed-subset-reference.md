# The typed subset — complete language reference

This is the authoritative, exhaustive list of what the compiler accepts and
how each construct lowers to C. Everything here is demonstrated in one runnable
file, [`demos/language_tour/source.py`](../demos/language_tour/source.py),
whose compiled C is proven equal to CPython by the venv verifier.

If a Python program uses **only** the constructs on this page, it compiles to
standalone C and runs. Anything else is rejected with a diagnostic at the
subset boundary (see [`../SUBSET.md`](../SUBSET.md)) — never silently
mistranslated.

---

## Types

| Python annotation | IR type | C type | `print` format |
|-------------------|---------|--------|----------------|
| `int` | `int` | `int` | `%d` |
| `float` | `float` | `double` | `%f` |
| `bool` | `bool` | `int` (`1`/`0`) | `%d` |
| `str` | `str` | `const char*` | `%s` |
| `None` (return only) | `void` | `void` | — |

Annotations are **required** on every parameter, every local declaration, and
every function's return. There is no type inference: an unannotated local is an
error, not a guess.

---

## Operators

### Arithmetic

| Op | Rule | Result | C lowering |
|----|------|--------|------------|
| `+` `-` `*` | int side promoted if the other is float | `int`/`float` | same operator |
| `/` | **always** float division (both sides → float) | `float` | `(double)a / (double)b` |
| `//` | ints only | `int` | `a / b` (literal `//` would start a C comment) |
| `%` | ints only | `int` | `a % b` |
| `**` | `int**int`→`int`; otherwise both → float | `int`/`float` | `__ipow(a,b)` / `pow(a,b)` |

### Comparison and boolean

| Op | Result | C lowering |
|----|--------|------------|
| `== != < <= > >=` | `bool` | same operator |
| `and` / `or` | `bool` | `&&` / `\|\|` |
| `not` | `bool` | `!` |

**Chained comparisons** desugar as in Python: `a < b < c` becomes
`(a < b) and (b < c)` (the middle operand should be side-effect-free).

### Unary

`+x`, `-x`, `not x`. `**` binds tighter than unary minus, so `-x ** 2` is
`-(x ** 2)`, matching Python.

### Conditional (ternary) expression

`A if C else B` is the lowest-precedence expression, lowered to C's
`(C ? A : B)`. It nests right (`a if c else b if d else e`), and the two arms
must share a type — numeric arms are balanced with the usual `int`→`float`
promotion, so `1 if c else 2.0` is `float`.

---

## Statements

| Python | Lowers to | Guard / note |
|--------|-----------|--------------|
| `x: T = e` | declaration | error if `x` already declared |
| `x = e` | assignment | error if `x` is undeclared (no inference) |
| `a, b = e1, e2` | tuple-unpacking assignment | targets must be declared; RHS evaluated into temps first, so swaps work |
| `global x` | (nothing) | `x` must be a declared module global; lets a function rebind it |
| `x OP= e` | augmented assignment | target must be numeric — see below |
| `if` / `elif` / `else` | nested `if` | condition must be numeric/bool; flat `elif`/`else` re-nested during lowering |
| `while e:` | `while` | condition must be numeric/bool |
| `while True:` | `while (1)` | the idiomatic infinite loop |
| `break` / `continue` | `break` / `continue` | only inside a loop |
| `pass` | (nothing) | a no-op statement |
| `for i in range(...)` | counted `for` | 1–3 **int** bounds: `range(stop)`, `range(start, stop)`, `range(start, stop, step)` |
| `return e` / `return` | `return` | `e` coerced to the declared return type; bare `return` only in `-> None` |
| `def f(...) -> T:` | a C function | top-level only; fully typed signature |

### Augmented assignment — all seven operators

The target must already be declared and numeric. `//=` and `%=` additionally
require an `int` target (same rule as their binary forms).

| Python | C lowering | Notes |
|--------|-----------|-------|
| `x += e` | `x += e` | pass-through |
| `x -= e` | `x -= e` | pass-through |
| `x *= e` | `x *= e` | pass-through |
| `x /= e` | `x /= e` | float target (true division) |
| `x //= e` | `x /= e` | int floor division; literal `//=` would be a C comment |
| `x %= e` | `x %= e` | int only |
| `x **= e` | `x = __ipow(x, e)` or `x = pow(x, e)` | C has no `**=`; the int/float form is chosen from the target's type |

The IR statement carries the target's type so the backend can pick `__ipow`
vs `pow` for `**=`, and so `scanModule` pulls in the `__ipow` helper or
`<math.h>` exactly when needed.

---

## Functions and scope

- **Top-level functions only**, with fully typed positional parameters and a
  typed return. Arity and argument types are checked at each call site;
  `int` arguments are promoted to `float` parameters automatically.
- **Default arguments** (`def f(x: int, lo: int = 0)`) and **keyword arguments**
  (`f(hi=10)`, any order) are supported. The checker reorders keyword args and
  fills defaults into final positional order, so the emitted C call is plain
  positional. A non-default parameter may not follow a default one.
- All signatures are registered before any body is lowered, so **call order is
  irrelevant** and **mutual recursion** works (forward prototypes are emitted).
- Scope is **Local → Global** (locals shadow globals). Module-level globals
  must be annotated; a function may rebind one with `global x`. No closures or
  `nonlocal`.

---

## Built-in functions

`print(...)` is the I/O built-in. It lowers to a `printf` whose format string
is derived from each argument's type, joined by spaces and terminated with
`\n`:

```python
print("x", 1, 2.5, True)
```
```c
printf("%s %d %f %d\n", "x", 1, 2.5, 1);
```

The compile-time **scalar built-ins** lower to a direct C form chosen from the
statically-known argument/result types. Every one is a pure scalar → scalar
expression — none allocates or returns a container, which is exactly why each
fits the no-runtime subset. A user function of the same name shadows the
built-in.

| Python | Accepts | Result | C lowering |
|--------|---------|--------|------------|
| `abs(i)` / `abs(f)` | int / float | same | `abs(i)` / `fabs(f)` |
| `min(a, b, …)` | ≥2 numerics | balanced | `__imin(__imin(a, b), …)` / `fmin(…)` (left-folded) |
| `max(a, b, …)` | ≥2 numerics | balanced | `__imax(__imax(a, b), …)` / `fmax(…)` (left-folded) |
| `int(x)` | numeric | int | `((int)(x))` (truncates toward zero) |
| `float(x)` | numeric | float | `((double)(x))` |
| `round(x)` | numeric (1 arg) | int | `((int)rint(x))` — round-half-to-even, matches CPython |
| `pow(b, e)` | numerics | int / float | `__ipow(b, e)` (int,int) else `pow(b, e)` — mirrors `**` |
| `pow(b, e, m)` | ints | int | `__powmod(b, e, m)` (modular exponentiation, no overflow) |
| `bool(x)` | numeric / str | bool | `((x) != 0)` / `((s)[0] != '\0')` |
| `len(s)` | str | int | `((int)strlen(s))` |
| `ord(s)` | str (1 char) | int | `((int)(unsigned char)(s)[0])` |

Notes:

- **`round`** is one-argument only (no `ndigits`); it returns an `int` using
  banker's rounding, which C's `rint()` matches under the default mode.
- **Three-argument `pow`** requires `int` operands and a non-negative exponent;
  it computes `(b**e) % m` without intermediate overflow via a square-and-multiply
  helper. Two-argument `pow` follows the same int/float rule as the `**` operator.
- **`len`/`ord`** apply to `str` only — the subset has no other sized or
  indexable type. `ord` reads the first byte, so pass a one-character string to
  stay equivalent to CPython (which rejects longer strings).
- **`bool`** computes truthiness: a nonzero number, or a non-empty string.

Every other CPython built-in (`chr`, `hex`, `str`, `list`, `dict`, `sum`,
`sorted`, `type`, `isinstance`, `eval`, …) is **out of scope by design** — it
would have to build a string, a container, or an object, or embed an evaluator,
none of which exist without a runtime. See [`../SUBSET.md`](../SUBSET.md) §7 for
the complete status map of all 71 built-ins.

---

## The whole subset in one file

[`demos/language_tour/source.py`](../demos/language_tour/source.py)
exercises every row above — all seven augmented operators, the full operator
set, `if`/`elif`/`else`, `while`+`break`+`continue`, `pass`, `for`-range,
`str` returns, `not`, recursion, and mutual recursion — and its compiled C
produces output identical to CPython (`bash demos/verify_with_venv.sh`).

```sh
go run . --emit-c demos/language_tour/source.py   # see the generated C
python3 demos/language_tour/source.py             # the reference output
```

---

## Where this is enforced and tested

| Concern | Code | Test |
|---------|------|------|
| operator typing + coercion | [`typecheck.go`](../orchestrator/usecases/typecheck.go) | [`typecheck_test.go`](../orchestrator/usecases/typecheck_test.go) |
| statement lowering + subset guards | [`lower.go`](../orchestrator/usecases/lower.go) | [`lower_test.go`](../orchestrator/usecases/lower_test.go) |
| C rendering (incl. aug-assign ops) | [`cbackend.go`](../orchestrator/features/cbackend.go) | [`cbackend_test.go`](../orchestrator/features/cbackend_test.go) |
| end-to-end compile + run | [`app.go`](../orchestrator/app.go) | [`app_test.go`](../orchestrator/app_test.go) |
| CPython equivalence | — | [`demos/verify_with_venv.sh`](../demos/verify_with_venv.sh) |
