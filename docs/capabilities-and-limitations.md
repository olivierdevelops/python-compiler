# Capabilities & limitations — what this compiler can and can't do

This is the single, detailed answer to *"what can I actually compile?"* It pairs
every supported feature with a real Python→C example, walks three complete
programs end to end, and then catalogues what is rejected — each with the
**exact diagnostic** the compiler prints. Nothing here is hypothetical: every
code block was produced by the current binary.

If you want the terse status table, see [`../SUBSET.md`](../SUBSET.md). If you
want the formal grammar of accepted constructs, see
[typed-subset-reference.md](typed-subset-reference.md). If you just want to run
the tool, see [usage.md](usage.md). This page sits between them: the *practical*
map of the boundary, with worked examples on both sides.

---

## The one-sentence mental model

> It is a **static, ahead-of-time translator** from a *typed, annotated subset*
> of Python to standalone C. Every value becomes a native C scalar
> (`int`, `double`, `const char*`); there is **no runtime**, no interpreter,
> no Python objects. If a construct's type and control flow are knowable at
> compile time, it can be translated. If it only has meaning while a Python
> interpreter is running, it cannot.

That single line predicts almost every yes/no on this page. Recursion? Knowable
statically → **yes**. A list whose length grows at runtime? Needs a heap object
→ **no**. `print(x)`? Type-derived `printf` → **yes**. `getattr(obj, name)`?
Needs a live attribute dict → **no**.

---

## Part 1 — What it CAN do

### 1.1 Types

| Python annotation | C type | `print` format | Notes |
|-------------------|--------|----------------|-------|
| `int` | `int` | `%d` | **32-bit** — see the overflow note in §3.4 |
| `float` | `double` | `%f` | IEEE-754 double |
| `bool` | `int` (`1`/`0`) | `%d` | prints `1`/`0`, not `True`/`False` |
| `str` | `const char*` | `%s` | string **literals** only; immutable, no concatenation |
| `None` | `void` | — | return type only |

Annotations are **mandatory** on every parameter, every local's first
assignment, and every return. There is no inference — see §2.2.

### 1.2 Operators

All of these compile, with Python's typing rules enforced at compile time:

```python
def arithmetic(a: int, b: float) -> float:
    return a + b - a * b        # int side promoted to float automatically

def division(a: int, b: int) -> float:
    return a / b                # `/` is ALWAYS float division (Python rule)

def floor_and_mod(a: int, b: int) -> int:
    return a // b + a % b       # `//` and `%` are int-only

def power(base: int, exp: int) -> int:
    return base ** exp          # int**int -> integer pow helper

def logic(x: int) -> bool:
    return x > 0 and x < 10 and not (x == 5)
```

- Arithmetic `+ - * / // % **`, with `int`→`float` promotion when operands mix.
- `/` is **always** float division (both sides cast to `double`), matching
  Python 3 — even `6 / 2` yields `3.0`.
- `//` and `%` require **int** operands.
- `**` is `int**int → int` (via an emitted `__ipow` helper) or float `pow`.
- Comparisons `== != < <= > >=` and boolean `and / or / not` → `&& || !`.
- All seven augmented assignments: `+= -= *= /= //= %= **=`.

### 1.3 Control flow

```python
def grade(score: int) -> str:
    if score >= 90:
        return "A"
    elif score >= 80:
        return "B"
    else:
        return "F"

def first_multiple_over(limit: int, k: int) -> int:
    i: int = k
    while True:                 # `while True` is idiomatic and supported
        if i > limit:
            break
        if i % k != 0:
            continue            # (unreachable here, just showing the keyword)
        i += k
    return i

def triangle(n: int) -> int:
    total: int = 0
    for i in range(1, n + 1):   # range(stop) / range(start, stop) / range(start, stop, step)
        total += i
    return total
```

Supported: `if`/`elif`/`else`, `while` (incl. `while True`),
`for VAR in range(...)` with 1–3 integer args, `break`, `continue`, `pass`.

### 1.4 Functions

```python
def is_even(n: int) -> bool:      # calls is_odd, defined LATER — fine
    if n == 0:
        return True
    return is_odd(n - 1)

def is_odd(n: int) -> bool:       # mutual recursion works
    if n == 0:
        return False
    return is_even(n - 1)
```

- Top-level functions, fully typed positional parameters, typed return.
- **Definition order is irrelevant** — every signature is registered before any
  body is lowered, and forward prototypes are emitted, so forward references and
  mutual recursion both work.
- Argument **arity and types are checked at each call site**; `int` arguments
  are auto-promoted to `float` parameters.
- **Default arguments** and **keyword arguments**:

```python
def clamp(x: int, lo: int = 0, hi: int = 100) -> int:
    return min(max(x, lo), hi)

clamp(150)            # -> 100   (both defaults)
clamp(7, hi=10)       # -> 7     (keyword, in any order)
```

  Defaults are evaluated in module scope; the checker reorders keyword args and
  fills omitted parameters into final positional order, so the emitted C call is
  plain positional (`clamp(7, 0, 10)`). A default parameter may not be followed
  by a non-default one, and the usual errors are diagnosed: unknown keyword,
  duplicate value for an argument, positional-after-keyword, missing required
  argument.

### 1.5 `print`

The one runtime built-in. It lowers to a `printf` whose format string is built
from each argument's static type, joined by spaces, terminated with `\n`:

```python
print("x =", 42, 3.5, True)
```
```c
printf("%s %d %f %d\n", "x =", 42, 3.5, 1);
```

### 1.6 Module-level constants

```python
PI: float = 3.141592653589793
GREETING: str = "hello"
```

Typed module globals are emitted as file-scope C declarations. A global whose
initializer isn't a C compile-time constant (e.g. `SCALE: int = BASE * 2`) is
declared at file scope and **assigned inside the module's init function**, so it
still runs as a statement in import order.

### 1.7 Multi-file projects with real imports

Point `compile` at an entry file; it **follows the local `import` graph**,
pulls in every sibling `.py` module, orders dependencies before their importers,
de-duplicates diamond imports, and emits **one C translation unit** — while
keeping each module's namespace separate (names are mangled `<module>__<name>`).
Supported import forms: `import m`, `import m as n`, `import a, b`,
`from m import x`, `from . import m`. Module-qualified access `m.x` / `m.f()`
resolves at compile time. See the full walkthrough in §3.3.

Imports that don't resolve to a local file (`import math`, third-party) are
tolerated and ignored.

### 1.8 Conditional (ternary) expressions and chained comparisons

```python
def sign(n: int) -> int:
    return -1 if n < 0 else (1 if n > 0 else 0)   # nests right, like Python

def in_unit(x: float) -> bool:
    return 0.0 <= x < 1.0                          # chained comparison
```

A conditional expression `A if C else B` lowers to C's `(C ? A : B)`; the two
arms must share a type (numeric arms are balanced with the usual `int`→`float`
promotion, so `1 if c else 2.0` is `float`). A chained comparison `a < b < c`
desugars to `(a < b) and (b < c)` — for exact CPython equivalence the middle
operands should be side-effect-free (variables/literals), which is the normal
case.

### 1.9 Scalar built-in functions

```python
abs(-4)          # 4          -> abs(-4)
abs(-2.5)        # 2.5        -> fabs(-2.5)
min(3, 8, 1)     # 1          -> __imin(__imin(3, 8), 1)
max(3.0, 1.0)    # 3.0        -> fmax(3.0, 1.0)
int(3.9)         # 3          -> ((int)(3.9))   (truncates toward zero)
float(7)         # 7.0        -> ((double)(7))
round(2.5)       # 2          -> ((int)rint(2.5))    (round-half-to-even)
pow(2, 10)       # 1024       -> __ipow(2, 10)       (mirrors **)
pow(2, 10, 1000) # 24         -> __powmod(2, 10, 1000)  (modular, no overflow)
pow(9.0, 0.5)    # 3.0        -> pow(9.0, 0.5)
bool(0)          # False      -> ((0) != 0)
bool("hi")       # True       -> (("hi")[0] != '\0')
len("hello")     # 5          -> ((int)strlen("hello"))
ord("A")         # 65         -> ((int)(unsigned char)("A")[0])
```

Eleven scalar built-ins are recognised: `abs`, `min`, `max`, `int`, `float`,
`round`, `pow`, `bool`, `len`, and `ord`. Each lowers to a direct C form chosen
from the statically-known argument/result types — they are exactly the built-ins
that map to a pure *scalar → scalar* expression, which is why they fit a compiler
with no heap and no objects. Notes:

- `min`/`max` take two or more arguments and left-fold.
- `round` is one-argument only (no `ndigits`) and returns an `int`.
- `pow` has a two-argument form (same int/float rule as `**`) and a
  three-argument modular form (`int` operands, non-negative exponent).
- `len`/`ord` apply to `str`; pass `ord` a one-character string to match CPython.

Defining a function with one of these names **shadows** the built-in — the user
function wins. Every other CPython built-in (`chr`, `hex`, `str`, `list`,
`dict`, `sum`, `sorted`, `type`, `eval`, …) is out of scope by design; see
[../SUBSET.md](../SUBSET.md) §7 for the full 71-built-in status map.

### 1.10 `global` rebinding

```python
hits: int = 0

def record() -> None:
    global hits
    hits = hits + 1
```

A function may rebind a module-level global by declaring it `global`. The named
variable must already be a declared module global (otherwise it is a
diagnostic), and the assignment lowers to a write of the file-scope C variable.
`nonlocal` is rejected (there are no nested functions in the subset).

### 1.11 Tuple-unpacking assignment

```python
a, b = b, a                 # simultaneous swap
x, y = y, x % y             # the whole RHS is evaluated before any write
```

Multiple targets are unpacked simultaneously: each value is evaluated into a
temp first, then the temps are written to the targets — so swaps and
gcd-style updates behave exactly as in Python. The targets must already be
declared (each `name: T = ...`), and the number of targets must equal the
number of values.

---

## Part 2 — Three complete walkthroughs

### 2.1 Walkthrough A — a single self-contained file

`temp.py`:

```python
def c_to_f(c: float) -> float:
    return c * 9.0 / 5.0 + 32.0

def main() -> None:
    print("freezing in F:", c_to_f(0.0))
    print("boiling in F:", c_to_f(100.0))

main()
```

Transpile:

```sh
./py2 compile temp.py
```

produces exactly:

```c
#include <stdio.h>

double c_to_f(double c);
int main(void);

double c_to_f(double c) {
    return (((double)((c * 9.0)) / (double)(5.0)) + 32.0);
}

int main(void) {
    printf("%s %f\n", "freezing in F:", c_to_f(0.0));
    printf("%s %f\n", "boiling in F:", c_to_f(100.0));
    return 0;
}
```

Notice three things the compiler did automatically: forward-declared both
functions (so call order never matters), made `/` true float division with
explicit `(double)` casts, and derived the `printf` format `"%s %f\n"` from the
argument types. Build and run:

```sh
./py2 compile temp.py > temp.c
zig cc -std=c11 temp.c -lm -o temp
./temp
# freezing in F: 32.000000
# boiling in F: 212.000000
```

CPython prints `32.0` / `212.0` — the *same value*, spelled per each language's
float convention. The bottom-level `main()` call is what lets the **same file**
also run under `python3 temp.py`; the transpiler uses the `main` function as the
C entry point.

### 2.2 Walkthrough B — reading a type error

The subset requires annotations. Take an under-annotated program:

```python
def f() -> int:
    x = 5        # no annotation on first assignment
    return x
```

```sh
./py2 compile noinfer.py
# error: could not compile the Python source
#   function "f": assignment to undeclared variable "x"
#   (add a type annotation on first use: `x: T = ...`)
# exit status 1
```

The compiler **never guesses** a type — it stops with a `line:col`-style
message and a non-zero exit code (so it composes with `make` and scripts). Fix
it by annotating the first use:

```python
def f() -> int:
    x: int = 5
    return x
```

This is the design contract: anything outside the subset is **rejected with a
diagnostic, never silently mistranslated**. §4 is the full catalogue of these.

### 2.3 Walkthrough C — a multi-file project with imports

`pkg/mathx.py`:

```python
def square(n: int) -> int:
    return n * n
```

`pkg/main.py`:

```python
import mathx

def main() -> None:
    print(mathx.square(7))

main()
```

Compile the **entry file** — the importer is found and pulled in automatically:

```sh
./py2 compile pkg/main.py
```

```c
#include <stdio.h>

static int mathx__inited = 0;
static int main__inited = 0;

void mathx__init(void);
int mathx__square(int n);
void main__init(void);
void main__main(void);

void mathx__init(void) {
    if (mathx__inited) return;
    mathx__inited = 1;
}

int mathx__square(int n) {
    return (n * n);
}

void main__init(void) {
    if (main__inited) return;
    main__inited = 1;
    mathx__init();          // `import mathx` becomes this init-call edge
    main__main();           // the bottom-level main() call
}

void main__main(void) {
    printf("%d\n", mathx__square(7));
}

int main(void) {
    main__init();           // entry point runs the entry module's init
    return 0;
}
```

Every name is mangled (`mathx__square`, `main__main`) so two modules could both
define `square` or `main` without colliding. Each module gets a **run-once init
function** guarded by a `static int …__inited` flag set *before* the body runs —
that ordering is what reproduces Python's import-time execution, including
circular imports observing a partially-initialized module (see
[`../demos/circular_import/`](../demos/circular_import/) and `SUBSET.md` §13).

CPython runs the same `pkg/main.py` with real imports resolving; both print `49`.

---

## Part 3 — Important behaviors & gotchas (still "can", with caveats)

### 3.1 `/` is always float — even on integers

`6 / 2` is `3.0`, not `3`, exactly as Python 3. Use `//` for integer floor
division. The compiler casts both operands to `double`.

### 3.2 bools print as `1`/`0`, floats as `%f`

C has no `True`/`False` literal and `%f` always shows six decimals. The CPython
equivalence harness normalizes *only* these two printing conventions (and
compares floats numerically within a small tolerance); everything else must
match token-for-token. See [testing-and-verification.md](testing-and-verification.md).

### 3.3 `-lm` for math

`**` on floats and anything using `<math.h>` needs `-lm` at link time. It's
harmless to always include it.

### 3.4 `int` is 32-bit — mind overflow

Python `int` is arbitrary-precision; C `int` here is **32-bit signed**
(≈ ±2.1×10⁹). Keep intermediate products in range if you want the C output to
match CPython's big-integer arithmetic exactly. The demos pick their moduli and
bounds with this in mind.

### 3.5 Cross-compilation is free

Because the emitted C is plain and portable, one `zig cc -target …` invocation
retargets it to Linux x86-64/ARM64 or Windows from a macOS host, statically
linked, no sysroot. See [usage.md §8](usage.md) and
[`../demos/crosscompile.sh`](../demos/crosscompile.sh).

---

## Part 4 — What it CANNOT do (with the exact diagnostics)

Everything below is **rejected at the subset boundary** with a `line:col`
message and a non-zero exit code — never silently mis-compiled. These are not
"not yet": they are out of scope **by design** for a static AOT C transpiler
with no runtime (full rationale per layer in [`../SUBSET.md`](../SUBSET.md)).

### 4.1 Classes & objects

```python
class Foo:
    pass
```
```
error: could not compile the Python source
  classes are out of scope for the C-compile subset (object model, TODO layer 4)
```

Dynamic attribute dictionaries, method binding, MRO/inheritance, `setattr`,
`isinstance` — all need a live object graph. Native C scalars have nowhere to
store a per-object attribute dict. *(The front-end still **parses** classes to a
JSON AST in `parse` mode — see `demos/parse_classes/`. It's codegen that stops.)*

### 4.2 Exceptions

```python
def f() -> int:
    try:
        return 1
    except Exception:
        return 0
```
```
error: could not compile the Python source
  function "f": unsupported statement "Try" in the compile subset
```

`try/except/finally`, `raise`, and `with` need stack unwinding and exception
objects, which the flat C model has no representation for.

### 4.3 Generators / `yield`

```python
def g() -> int:
    yield 1
```
```
error: could not compile the Python source
  function "g": unexpected "1" after expression
```

Generators need suspendable frames. There is no coroutine machinery in the
emitted C.

### 4.4 Closures / nested functions

```python
def outer() -> int:
    x: int = 1
    def inner() -> int:
        return x
    return inner()
```
```
error: could not compile the Python source
  function "outer": unsupported statement "FunctionDef" in the compile subset
```

Closures need first-class function values and captured environments; C functions
are flat. `nonlocal` is out for the same reason. (Module-level `global`
rebinding *is* supported — see §1.10 — because a module global is just a
file-scope C variable.)

### 4.5 Decorators

```python
@deco
def f() -> int:
    return 1
```

A decorator rewrites a function at runtime. At module scope decorators are
*tolerated and ignored* in parse mode, but a decorated function in the compile
path fails (here because `deco`'s parameter is unannotated, illustrating that
the decorator is never applied). Monkey-patching, metaclasses, and
`type(...)`-built classes are likewise out.

### 4.6 Lists, dicts, tuples, sets, comprehensions

```python
def f() -> int:
    xs: list = [1, 2, 3]
    return xs[0]
```
```
error: could not compile the Python source
  function "f": unsupported type "list" (subset: int, float, bool, str)
```

These are heap container objects; the subset is scalar-only. (Tuple
*unpacking* between scalar targets — `a, b = b, a` — **is** supported as
simultaneous assignment; see §1.11. What's rejected is tuple/list/dict
*values*.)

### 4.7 f-strings & string concatenation

```python
def f() -> str:
    name: str = "world"
    return f"hello {name}"
```
```
error: could not compile the Python source
  function "f": unexpected "hello {name}" after expression
```

`str` is an immutable `const char*` literal. There's no string runtime, so
`"a" + "b"` fails too:

```
error: could not compile the Python source
  function "f": operator "+" needs numbers, got str and str
```

### 4.8 Unannotated code

```python
def f(x) -> int:
    return x
```
```
error: could not compile the Python source
  function "f": parameter "x" must be type-annotated
```

Every parameter, local, and return needs a type. This is the most common error
when porting existing Python — it's deliberate, so the compiler never invents a
type. (Try `demos/error_unannotated/`.)

### 4.9 The rest of the runtime

Out of scope by design, each because it presupposes a running interpreter:

| Category | Examples | Why impossible here |
|----------|----------|---------------------|
| Introspection | `getattr`, `setattr`, `hasattr`, `dir`, `vars`, `type`, `isinstance` | need a live object graph |
| Dynamic eval | `eval`, `exec`, `compile`, `__import__`, `importlib` | would embed a Python interpreter in the output |
| Identity | `is`, `id()`, object aliasing | value semantics on scalars; no object identity |
| Concurrency | threads, `async`/`await`, GIL, event loop | runtime scheduling concerns |
| C extensions | `PyObject*`, refcounting, `PyInit_*`, the C-API/ABI | presuppose *being* CPython |
| String/container builders | `chr`, `hex`, `str`, `repr`, `list`, `dict`, `set`, `tuple`, `range`-as-value | return a heap-allocated string/container; the subset has only flat scalars |
| Iterables/reducers | `sum`, `sorted`, `zip`, `map`, `filter`, `enumerate`, `divmod` | need a runtime iterable or a tuple result |
| Most stdlib | `os`, `sys`, `json`, `collections`, … | no runtime to back them; only `print` plus the scalar built-ins (`abs`/`min`/`max`/`int`/`float`/`round`/`pow`/`bool`/`len`/`ord`, §1.9) are built in |

---

## Part 5 — The decision checklist

Ask these in order; the first "no" tells you it won't compile as-is:

1. Is every parameter, local, and return **type-annotated** with
   `int`/`float`/`bool`/`str`/`None`?
2. Are all values **scalars** — no lists, dicts, tuples, sets, or custom
   objects?
3. Is all control flow `if/elif/else`, `while`, `for…range`, `break`,
   `continue`, `pass`, `return` — no `try`, `with`, `yield`, `async`?
4. Are all functions **top-level** (no nesting, no closures, no decorators)?
   Defaults and keyword arguments are fine.
5. Are the only built-ins you call **`print`** and the scalar helpers
   **`abs`/`min`/`max`/`int`/`float`/`round`/`pow`/`bool`/`len`/`ord`**?
6. Do integer intermediates stay within **32-bit** range?
7. For multi-file: does every cross-module reference go through a **local
   sibling** `import`, with **unique** function names across modules?

All yes → it compiles to standalone C that runs identically to CPython (modulo
the bool/float printing conventions in §3.2). Any no → either restructure to the
subset, or accept that the construct belongs to the dynamic Python that needs a
runtime — a different project, by design.

---

## See also

- [`../SUBSET.md`](../SUBSET.md) — layer-by-layer status table with rationale.
- [typed-subset-reference.md](typed-subset-reference.md) — formal accepted-syntax
  reference, anchored to `demos/language_tour/source.py`.
- [usage.md](usage.md) — the practical CLI / compile / cross-compile guide.
- [`../demos/README.md`](../demos/README.md) — 17 runnable proven-equivalent
  programs plus parse-only and error demos.
