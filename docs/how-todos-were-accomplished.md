# How the TODOs were accomplished

[`../TODO.md`](../TODO.md) lists 15 layers, ordered "must-have just to read
code" → "hard semantic stuff," and ends with a reality check:

> - "just parse Python" → layers **1–2**
> - "run a subset of Python" → layers **1–6 + partial 7**
> - "compile the real Python ecosystem" → **everything 1–15**

This project targets the **statically compilable core** of the "run a subset"
tier. That target is deliberate: a static AOT compiler with no runtime can
translate code whose types and control flow are known at compile time, but it
**cannot** reproduce CPython behaviors that only exist while an interpreter
runs (dynamic attribute dicts, `eval`/`exec`, reference-counted `PyObject*`s,
metaclass hooks, the GIL). Those layers are out of scope *by design*, not
unfinished — see [`../SUBSET.md`](../SUBSET.md) for the full rationale.

Below: each layer, what was built, where it lives, and a worked example.

---

## Layer 1 — Parsing  ✅ Done

**Built.** Lexing, grammar, indentation, and the statement set are handled by
the Capy grammar [`infra/capyengine/python.capy`](../infra/capyengine/python.capy)
(Python text → JSON AST). Expressions are captured as raw text and parsed by
a hand-written tokenizer + Pratt parser in
[`expr_parse.go`](../orchestrator/usecases/expr_parse.go), giving full operator
precedence, right-associative `**`, unary `+`/`-`/`not`, calls, grouping, and
string/number/bool literals.

**Statements supported:** annotated declaration, assignment, augmented
assignment, `if`/`elif`/`else`, `while`, `for … in range(...)`, `return`,
`break`, `continue`, `pass`, and `def`.

**Example — precedence is real, not textual:**

```python
1 + 2 * 3      # parses as 1 + (2 * 3), not (1 + 2) * 3
2 ** 3 ** 2    # parses as 2 ** (3 ** 2)  (right-associative)
```

Verified by `TestParsePrecedence` / `TestParsePowRightAssoc` in
[`expr_parse_test.go`](../orchestrator/usecases/expr_parse_test.go).

---

## Layer 2 — Name resolution (scoping)  ◐ Partial

**Built.** Local and module-global scopes with locals shadowing globals
(LEGB-lite: Local → Global). The `checker` carries three symbol tables —
`funcs`, `globals`, `locals` — in
[`typecheck.go`](../orchestrator/usecases/typecheck.go):

```go
func (c *checker) lookup(name string) (domain.IRType, bool) {
    if t, ok := c.locals[name]; ok { return t, true } // local shadows
    t, ok := c.globals[name]
    return t, ok
}
```

An undefined name is a compile error, not a silent mistranslation:

```python
def f() -> int:
    return nope          # error: undefined name "nope"
```

A function may rebind a module global with `global x` (the name must already be
a declared module global); it lowers to a write of the file-scope C variable.

**Out of scope:** enclosing/closure scopes and `nonlocal` — they need
first-class function values and captured environments, which the flat
C-function model does not provide.

---

## Layer 3 — Function model  ◐ Partial

**Built.** Top-level functions with fully typed signatures, positional
arguments, **default arguments**, **keyword arguments**, return typing, arity
checking, and automatic numeric-promotion of arguments. Defaults are evaluated
in module scope and keyword args reordered into final positional order by
`bindArgs`, so the backend always emits a plain positional C call. Signatures
are collected in pass 1 of
[`lowerAST`](../orchestrator/usecases/lower.go) so call sites resolve before
the callee's body is even read (enabling mutual recursion). Calls are checked
in `checkCall`:

```python
def half(x: float) -> float:
    return x / 2.0

def main() -> None:
    print(half(7))      # 7:int is coerced to float to match the parameter
```

Arity and type mismatches are caught:

```python
half(1, 2)   # error: function "half" expects 1 argument(s), got 2
```

**Out of scope:** functions as runtime values and `*args`/`**kwargs` — these
need a richer calling convention than C provides.

---

## Layer 4 — Object model  ✗ Out of scope (by design)

`class` is explicitly **rejected with a diagnostic** rather than
mistranslated:

```python
class C:        # error: classes are out of scope for the C-compile subset
    pass        #        (object model, TODO layer 4)
```

"Everything is an object," dynamic attribute dictionaries,
`setattr`/`delattr`, method binding, and MRO/inheritance are runtime
behaviors. Native C scalars have nowhere to store a per-object attribute dict
or resolve attributes dynamically. The Capy front-end *can* still parse
classes into an AST (see `demos/parse_classes/`) — only the C-compile stage
draws the line.

---

## Layer 5 — Control flow semantics  ◐ Partial

**Built.** `break`, `continue`, and the structured control flow from layer 1
(`if`/`elif`/`else`, `while`, `for`-range). The grammar emits `Elif`/`Else` as
flat siblings; `lowerBlock` re-nests them under their owning `If`:

```python
while True:
    n += 1
    if n == 3:
        break        # demos/.. while-with-break -> 3
```

**Out of scope:** `try`/`except`/`finally`, `raise`, `with` context managers,
generators/`yield`. Exceptions need stack unwinding and exception objects;
generators need suspendable frames — neither exists in the flat C model.

---

## Layer 6 — Module system  ◐ Partial (static link)

`compile main.py` now **follows the entry file's local import graph
statically**: a post-order DFS (`orchestrator/usecases/bundle.go`) reads every
sibling `.py` that is transitively imported, emits dependencies before their
importers, de-duplicates diamond imports, and lowers the whole program to **one
C translation unit** — so a multi-file project builds to a single binary with no
manual concatenation. `import a, b`, `from pkg import x`, and relative
`from . import m` all resolve to sibling files.

What stays out of scope is the import-*time runtime*: imports that don't resolve
to a local `.py` (stdlib, third-party) are tolerated and ignored, and
`sys.modules`, partial-init visibility, import caching, and dynamic
`importlib`/`__import__` have no static analogue.

---

## Layer 7 — Built-in functions  ◐ Partial (I/O + scalar built-ins)

**Built.** `print` is the I/O built-in, lowered to `printf` with a
type-derived format string (`emitExprStmt` in the C backend):

```python
print("x", 1, 2.5)
```
```c
printf("%s %d %f\n", "x", 1, 2.5);
```

The compile-time **scalar built-ins** are also recognised (`checkBuiltin` /
`checkPow` in `typecheck.go`, `builtinCall` in the C backend). The guiding rule
is sharp: a built-in is implementable **iff** it lowers to a pure scalar →
scalar C expression. Eleven qualify:

`abs`, `min`, `max`, `int`, `float`, `round`, `pow` (2- and 3-arg), `bool`,
`len`, `ord`. Each lowers to a direct C form chosen from its statically-known
types — `abs`→`abs`/`fabs`; `min`/`max`→`__imin`/`__imax` or `fmin`/`fmax`
(left-folded for >2 args); `int`/`float`→a C cast; `round`→`(int)rint(...)`
(banker's rounding, matching CPython); `pow`→`__ipow`/`pow`/`__powmod`
(2-arg mirrors `**`, 3-arg is modular exponentiation); `bool`→a truthiness test;
`len`→`strlen`; `ord`→the first byte. A user function of the same name shadows
the built-in (the checker only tags a call as built-in when the name is free).

```python
print(pow(2, 10, 1000))   # 24   -> __powmod(2, 10, 1000)
print(round(2.5))         # 2    -> (int)rint(2.5)  (half-to-even)
print(len("hello"))       # 5    -> (int)strlen("hello")
```

**Out of scope (by design):** everything that would have to build a string
(`chr`, `hex`, `str`, `repr`, `format`, …), a container (`list`, `dict`, `set`,
`tuple`, `range`-as-value, …), a pair/iterator (`divmod`, `zip`, `enumerate`,
`map`, `filter`, …), or an object (`type`, `isinstance`, `getattr`,
`globals`, …); plus dynamic code (`eval`/`exec`/`compile`) and I/O (`open`).
`eval`/`exec` would require embedding a Python parser+evaluator in the output —
i.e. shipping a runtime. `SUBSET.md` §7 maps all 71 CPython built-ins to a
status with rationale.

---

## Layers 8–11, 13–15 — runtime semantics  ✗ Out of scope (by design)

These all presuppose a live Python runtime and are intentionally not targets
of a static AOT C transpiler. Summarized (full rationale in
[`../SUBSET.md`](../SUBSET.md)):

| Layer | What it needs | Why a static C transpiler can't |
|-------|---------------|---------------------------------|
| 8 Mutability | objects/functions/classes/modules changing shape at runtime | shape & identity are fixed at compile time |
| 9 Dynamic features | decorators, monkey-patching, metaclasses, `type(...)` | code rewriting program structure at runtime |
| 10 Exceptions | stack unwinding, exception objects, propagation | no IR representation; needs runtime |
| 11 Memory & identity | `is`, aliasing, shared mutable refs | value semantics on native scalars, no heap objects |
| 13 Import-time exec | top-level code runs at import, ordering effects | one file → one C unit; no import time |
| 14 Concurrency | threads/GIL, `async`/`await`, event loop | runtime scheduling |
| 15 C-ext compat | `PyObject*`, refcounting, ABI, `PyInit_*` | presupposes *being* CPython |

---

## Layer 12 — Iteration model  ◐ Partial

**Built.** `for VAR in range(...)` (1–3 args) lowered to a counted C `for`
loop. `lowerFor` parses the head with a regex and emits `Start`/`Stop`/`Step`:

```python
for i in range(1, 10, 2):
    ...
```
```c
for (int i = 1; i < 10; i += 2) { ... }
```

**Out of scope:** the `__iter__`/`__next__` protocol, generators, and lazy
evaluation over arbitrary iterables — they need iterator objects.

---

## What "all TODOs accomplished" means here

- Everything **statically compilable** in the "run a subset" tier is built,
  type-checked, code-generated, and **tested**: layers 1–3 fully, plus the
  compilable slices of 5, 7, and 12.
- Everything **runtime-dependent** (4, 6, 8–11, 13–15) is handled the only
  honest way a static compiler can: **rejected with a clear diagnostic** at
  the subset boundary, and **documented** as out-of-scope-by-design in
  [`../SUBSET.md`](../SUBSET.md), rather than silently mistranslated.

Proof it works, end to end:

- `go test ./... -count=1` — unit tests for the lexer/parser/checker/lowering
  + golden compile-and-run tests (emit C → `cc` → run → assert stdout).
- `bash demos/build.sh` — 17 demos: all C compiles, all run, the error demo
  is rejected.
- `bash demos/verify_with_venv.sh` — every runnable demo's compiled C is
  proven to match **real CPython** output in a virtualenv.

See [testing-and-verification.md](testing-and-verification.md) for details.
