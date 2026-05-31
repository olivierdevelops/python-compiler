# The compiled subset — what this transpiler does, and why it stops where it does

This project is a **static, ahead-of-time Python → C transpiler**. It parses
a *typed, annotated subset* of Python, type-checks it, lowers it to a
language-agnostic typed IR (`domain.IRModule`), and renders C. There is no
runtime, no interpreter, no Python objects at runtime — every value compiles
to a native C scalar (`int`, `double`, `const char*`).

That model is a deliberate choice, and it draws a hard line. A static AOT
compiler can translate code whose types and control flow are knowable at
compile time. It *cannot* reproduce CPython's runtime object model, because
that model is defined by behaviors that only exist while a Python interpreter
is running (dynamic attribute dictionaries, `eval`, reference-counted
`PyObject*`s, metaclass hooks, the GIL). Those are not "not done yet" — they
are out of scope **by design** for this target.

This document maps every layer in [TODO.md](TODO.md) to its status here.

## Status legend

- **Done** — implemented and covered by tests (`go test ./...`).
- **Partial** — a useful slice is implemented; the rest is out of scope.
- **Out of scope (by design)** — fundamentally incompatible with a static
  AOT C transpiler that has no runtime. Would require shipping a Python
  runtime, which is a different project.

---

## Layer-by-layer

### 1. Parsing layer — **Done**
Lexing, grammar, indentation, and statement set are handled by the Capy
`python.capy` library (source → JSON AST). Expressions (arithmetic, boolean
logic, comparisons, calls, precedence, `**` right-assoc, unary, the
**conditional expression** `A if C else B`, and **chained comparisons**
`a < b < c`) are parsed by a hand-written tokenizer + Pratt parser in
[`orchestrator/usecases/expr_parse.go`](orchestrator/usecases/expr_parse.go).
Statements covered: assignment, **tuple-unpacking assignment** (`a, b = b, a`),
annotated declaration, augmented assignment, `if/elif/else`, `while`,
`for ... in range(...)`, `return`, `break`, `continue`, `pass`, `global`,
function definitions. Tests: `expr_parse_test.go`.

### 2. Name resolution — **Partial**
Implemented: local scope and module-global scope, with locals shadowing
globals (LEGB-lite: Local then Global). See the `checker` symbol tables in
[`orchestrator/usecases/typecheck.go`](orchestrator/usecases/typecheck.go).
A function may rebind a module global with the `global` statement; the named
variable must be a declared module global (a typo is a diagnostic, not a silent
no-op), and the assignment lowers to a write of the file-scope C variable. Out
of scope: enclosing/closure scopes and `nonlocal` — these need first-class
function *values* and captured environments, which a flat C function model does
not provide (so `nonlocal` is explicitly rejected).

### 3. Function model — **Partial**
Implemented: top-level functions with fully typed signatures, positional
arguments, **default arguments** (`def f(x: int, lo: int = 0)`), **keyword
arguments** (`f(hi=10)`, in any order), return typing, argument-count checking,
and numeric-promotion coercion of arguments (`int` → `float`). Defaults are
evaluated in module scope and filled into final positional order by the checker
(`bindArgs`), so the backend always sees a plain positional argument list and
C's calling convention is enough. Functions compile to C functions with forward
prototypes (so mutual recursion works). Out of scope: functions as runtime
values and `*args`/`**kwargs` — these require a runtime calling convention
richer than C's.

### 4. Object model — **Out of scope (by design)**
`class` is explicitly rejected with a diagnostic. "Everything is an object,"
dynamic attribute dictionaries, `setattr`/`delattr`, method binding, MRO and
inheritance are runtime behaviors. A static C transpiler with native scalars
has no place to store a per-object attribute dict or resolve attributes
dynamically.

### 5. Control flow semantics — **Partial**
Implemented: `break`, `continue` (and `if`/`while`/`for`-range from layer 1).
Out of scope: `try/except/finally`, `raise`, `with` context managers,
generators/`yield`. Exceptions need stack unwinding and exception objects;
generators need suspendable frames — neither exists in the flat C model.

### 6. Module system — **Implemented (build-time Python-like imports)**
The compiler **follows the entry file's local `import` graph statically** and
links every module into **one C translation unit while preserving each module's
own namespace**. `compile main.py` reads every sibling `.py` module that is
(transitively) imported, orders dependencies before their importers via a
post-order DFS, and de-duplicates diamond imports
(`orchestrator/usecases/bundle.go`).

Rather than flatten the files together, each module keeps its identity:

- Every module-level name is **mangled** to `<moduleID>__<name>`, so two modules
  may define `main`, `area`, or `PI` without colliding.
- **Module-qualified access** works: `import geo; geo.area(x)` and `geo.PI`
  resolve at compile time to the mangled C identifier (`geo__area`, `geo__PI`).
  `from pkg import x`, `import a, b [as c]`, and relative `from . import m` are
  all supported (`orchestrator/usecases/lower_program.go`).
- Each module lowers to a run-once **init function** `void <id>__init(void)`,
  guarded by a `static int <id>__inited` flag that is set **before** the body
  runs (register-before-execute). An `import` lowers to an init-call edge, and
  the C entry point `int main(void)` invokes `<entry>__init()` — the static
  analogue of running `python main.py`. This reproduces Python's import-time
  execution order, including a circular import observing a partially-initialized
  module (see §13 and `demos/circular_import/`).

A program with no local imports keeps the original single-file path (flat
lowering, `main` → C `int main`). Imports that don't resolve to a local `.py`
file (stdlib, third-party) are tolerated and ignored, exactly as in a
single-file program.

### 7. Built-in functions — **Partial**
The guiding rule: a built-in is implementable **iff** it lowers to a pure
*scalar → scalar* C expression. The subset has only flat C scalars
(`int`/`double`/`const char*`) and no heap, so any built-in that constructs or
returns a container, a freshly-allocated string, or an object cannot be
expressed without shipping a runtime.

**Implemented** (the I/O built-in plus the compile-time scalar built-ins). The
checker tags a call as built-in only when the name is not user-defined, so a
user function of the same name shadows it.

| Built-in | Accepts | Result | C lowering |
|----------|---------|--------|------------|
| `print(...)` | any scalars | — | `printf` with a type-derived format string |
| `abs(x)` | int / float | same | `abs` / `fabs` |
| `min(a, b, …)` | ≥2 numerics | balanced numeric | `__imin`/`__imax` or `fmin`/`fmax` (left-folded) |
| `max(a, b, …)` | ≥2 numerics | balanced numeric | as above |
| `int(x)` | numeric | int | `(int)` cast (truncates toward zero) |
| `float(x)` | numeric | float | `(double)` cast |
| `round(x)` | numeric (1 arg) | int | `(int)rint(x)` — half-to-even, matches CPython |
| `pow(b, e)` | numerics | int / float | `__ipow` (int,int) else `pow` — mirrors `**` |
| `pow(b, e, m)` | ints | int | `__powmod(b,e,m)` modular exponentiation |
| `bool(x)` | numeric / str | bool | `(x)!=0` / `(s)[0]!='\0'` (truthiness) |
| `len(s)` | str | int | `(int)strlen(s)` |
| `ord(s)` | str (1 char) | int | `(int)(unsigned char)(s)[0]` |

A complete status map of **all 71 CPython built-in functions** (plus the
built-in constants) follows. Everything not in the table above is rejected with
a diagnostic, never silently mistranslated.

**Out of scope — would need a runtime (heap, objects, or an embedded
parser/evaluator):**

| Category | Built-ins | Why a static scalar compiler can't |
|----------|-----------|-------------------------------------|
| Construct a **string** | `chr`, `hex`, `oct`, `bin`, `str`, `repr`, `ascii`, `format`, `input` | returning a freshly-built string needs heap-allocated storage; the subset's `str` is an immutable `const char*` to a compile-time literal |
| Construct a **container** | `list`, `dict`, `set`, `frozenset`, `tuple`, `bytes`, `bytearray`, `memoryview`, `range` (as a value), `slice` | no heap, no container types in the IR |
| Return a **pair/iterator** | `divmod`, `enumerate`, `zip`, `map`, `filter`, `reversed`, `iter`, `next`, `aiter`, `anext` | results are tuples or lazy iterator objects — no value type to hold them |
| **Reduce/scan** an iterable | `sum`, `all`, `any`, `min`/`max` over an iterable, `sorted` | need a runtime iterable to walk; only the fixed-arity `min`/`max` are in |
| **Introspection / objects** | `type`, `isinstance`, `issubclass`, `callable`, `hash`, `id`, `dir`, `vars`, `repr`, `object`, `super`, `property`, `classmethod`, `staticmethod`, `getattr`, `setattr`, `delattr`, `hasattr`, `globals`, `locals`, `format` | presuppose a live object graph / attribute model, which the flat scalar model has by design eliminated |
| **Dynamic code** | `eval`, `exec`, `compile`, `breakpoint`, `help` | would require embedding a Python parser + evaluator in the output — i.e. *being* a runtime |
| **I/O / system** | `open` | file objects and buffered I/O are runtime services |

Built-in **constants**: `True`/`False`/`None` are part of the typed subset
(`bool` / the `void` return). `NotImplemented`, `Ellipsis` (`...`), and
`__debug__` are out of scope — they are runtime singletons.

### 8. Mutability rules — **Out of scope (by design)**
Objects changing shape, functions being replaced, classes being modified, and
modules being mutated after import are all runtime-mutation behaviors. Static
C codegen fixes shape and identity at compile time.

### 9. Function/class dynamic features — **Out of scope (by design)**
Decorators, monkey patching, class decorators, metaclasses, and dynamic class
creation (`type(...)`) require executing code that rewrites the program's own
structure at runtime. Module-scope decorators are tolerated/ignored; none are
applied.

### 10. Exceptions model — **Out of scope (by design)**
Stack unwinding, propagation, exception objects, and `try/except` ordering
have no representation in the current IR. (See layer 5.)

### 11. Memory & identity model — **Out of scope (by design)**
`is`, reference equality, shared mutable objects, and aliasing assume
heap-allocated reference objects. The subset uses value semantics on native
scalars, so there is no object identity to model.

### 12. Iteration model — **Partial**
Implemented: `for VAR in range(...)` (1–3 args) lowered to a counted C `for`
loop. Out of scope: the `__iter__`/`__next__` protocol, generators, and lazy
evaluation over arbitrary iterables — these need iterator objects.

### 13. Import-time execution model — **Implemented (build-time, with one residual gap)**
Imports run at **build time**, not via a shipped runtime. Each module's
top-level code becomes the ordered body of its `<id>__init()` function:
typed global declarations turn into file-scope decls plus an assignment inside
init (so a module-level `SCALE = BASE * 2` runs as a statement, not an
illegal non-constant C initializer), bare expression statements (the entry's
bottom-level `main()` call) run in source order, and `import` statements emit
init-call edges. The run-once flag is set before the body executes, so a
circular import sees a partially-initialized module exactly as CPython does for
the deferred-lookup (`import m; m.f()`) form — verified end-to-end in
`demos/circular_import/`, where CPython and the compiled binary agree.

Residual gap: because all modules are flattened into one unit, the eager
binding form `from m import name` under a *cycle* is more permissive than
CPython (CPython raises `ImportError` for a name not yet defined in a
partially-initialized module; the compiler resolves it). Reads of a global that
has not yet run its initializer see C's zero value rather than raising
`AttributeError`. Dynamic `importlib`/`__import__`, `sys.modules` mutation, and
import caching introspection remain out of scope.

### 14. Concurrency — **Out of scope (by design)**
No threads, GIL emulation, `async`/`await`, or event loop. These are runtime
scheduling concerns.

### 15. C extension compatibility — **Out of scope (by design)**
The hardest layer, and the most clearly impossible here: CPython C-API
(`PyObject*`), reference counting, ABI compatibility, and `PyInit_*` module
initialization presuppose *being* CPython. This transpiler emits standalone C
that does not link against libpython.

---

## Where the line is

Mapped onto TODO.md's own "Reality check":

- **"Just parse Python"** (layers 1–2): **done** — and we go further, with
  type checking and codegen.
- **"Run a subset of Python"** (layers 1–6 + partial 7): this project targets
  the *statically typed* core of that tier — layers 1–3, parts of 5 and 12,
  plus the scalar built-ins from 7. The dynamic parts of 4–7 are out of scope
  because they require a runtime.
- **"Compile the real Python ecosystem"** (layers 1–15): explicitly **not** a
  goal. That requires reimplementing CPython's runtime (object model, GIL,
  GC, eval/exec, C-API/ABI), which is a fundamentally different undertaking
  than a static AOT transpiler.

Everything claimed **Done** or **Partial** above is exercised by the test
suite: unit tests for the lexer/parser/checker/lowering and golden
compile-and-run tests that emit C, invoke `zig cc` (falling back to `cc`), run
the binary, and assert stdout (`orchestrator/app_test.go`).
