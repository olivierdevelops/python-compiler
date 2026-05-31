Here’s a clean dependency-style checklist of what you actually need to handle if your goal is: **parse Python → compile/translate reliably (eventually to C/Rust or a runtime model).**

I’ll order it from “must-have just to understand code” → “hard semantic stuff”.

---

## 1. Parsing layer (syntax only)

**DONE.** Capy `python.capy` lexes/parses source → JSON AST (indentation,
statements); a hand-written tokenizer + Pratt parser in `expr_parse.go` handles
expressions (arithmetic, boolean logic, comparisons, calls, precedence, `**`
right-assoc, unary). See SUBSET.md §1.

You must handle:

* Lexing (tokens: keywords, operators, literals)
* Grammar parsing (AST construction)
* Indentation rules
* Expressions:

  * arithmetic
  * boolean logic
  * comparisons
* Statements:

  * assignment
  * if/else
  * while/for
  * function/class definitions
  * return

---

## 2. Name resolution (scoping rules)

**PARTIAL.** Local + module-global scope with locals shadowing globals
(LEGB-lite), via the `checker` symbol tables in `typecheck.go`; cross-module
names resolve through the per-module namespace (§6). Out of scope:
enclosing/closure scopes, `nonlocal`, `global` rebinding (need closure
environments). See SUBSET.md §2.

You must implement:

* Local scope
* Global scope
* Enclosing scope (closures)
* `nonlocal`
* `global`
* Variable lookup rules (LEGB)

---

## 3. Function model

**PARTIAL.** Top-level functions with fully typed signatures, positional args,
return typing, arg-count checking, and `int`→`float` argument coercion; lowered
to C functions with forward prototypes (mutual recursion works). Out of scope:
functions as runtime values, keyword args, defaults, `*args`/`**kwargs`. See
SUBSET.md §3.

You need:

* function objects as runtime values
* call stack model
* argument passing:

  * positional
  * keyword
  * defaults
  * `*args`, `**kwargs`
* return behavior

---

## 4. Object model (VERY important)

**OUT OF SCOPE (by design).** `class` is rejected with a diagnostic. Dynamic
attribute dicts, `setattr`/`delattr`, method binding, MRO/inheritance are
runtime behaviors with no place in native-scalar C. See SUBSET.md §4.

Python is object-heavy, so you need:

* everything is an object
* attribute lookup (`obj.x`)
* attribute assignment
* dynamic attributes (`setattr`, `delattr`)
* method binding (`self`)
* class construction flow
* inheritance (MRO resolution)

---

## 5. Control flow semantics

**PARTIAL.** `break`, `continue` (plus `if`/`while`/`for`-range from §1) are
implemented. Out of scope: `try/except/finally`, `raise`, `with`,
generators/`yield` (need stack unwinding / suspendable frames). See SUBSET.md §5.

Must support:

* exceptions (`try/except/finally`)
* `raise`
* `break`, `continue`
* `with` (context managers)
* generator semantics (`yield`)

---

## 6. Module system (what you were exploring)

**DONE (build-time Python-like imports).** `compile main.py` follows the entry
file's local import graph automatically and links every module into **one C
translation unit while keeping each module's own namespace** — a multi-file
project compiles to a single binary that behaves like running `python main.py`.

How it's implemented:

* **Discovery** (`orchestrator/usecases/bundle.go`): `Modules(entry)` does a
  post-order DFS over the import graph, returning a `domain.Program` whose
  modules are ordered dependency-first with diamonds de-duplicated, each tagged
  with a stable, C-safe ID derived from its path (`arithmetic.py` → `arithmetic`,
  `pkg/util.py` → `pkg_util`).
* **Namespacing + resolution** (`orchestrator/usecases/lower_program.go`): every
  module-level name is mangled to `<id>__<name>`, so modules may reuse names
  (`main`, `PI`, `area`) freely. A per-module namespace + a program-wide export
  table resolve `import a, b [as c]`, `from x import y`, relative
  `from . import m`, and **module-qualified access** (`geo.area(x)` → `geo__area`,
  `geo.PI` → `geo__PI`) at compile time. The dotted-name front-end lives in
  `expr_parse.go`; the resolver hook is `res *resolver` in `typecheck.go`.
* **Init functions** (`orchestrator/features/cbackend.go` `EmitProgram`): each
  module lowers to a run-once `void <id>__init(void)` guarded by
  `static int <id>__inited`, set **before** the body runs. An `import` lowers to
  an init-call edge (`StmtInitModule`), and the C entry point
  `int main(void){ <entry>__init(); return 0; }` invokes the entry module's
  init. Module-level globals become file-scope decls plus an assignment inside
  init, so a non-constant `SCALE = BASE*2` runs as a statement (not an illegal
  C initializer). A program with no local imports keeps the legacy single-file
  path. Wired through `make_compile.go` (`ExecuteProgram`), the cli ViewModel
  (`OnCompileProgram`), and `app.go` (1 module → legacy, ≥2 → program path).

Verified: all 15 runnable demos match CPython, including `demos/circular_import/`
(two modules that import each other).

Residual gap (no static analogue):

* `from m import name` under a *cycle* is more permissive than CPython (CPython
  raises `ImportError` for a name in a partially-initialized module; the flat
  unit resolves it). The deferred-lookup `import m; m.f()` form matches CPython.
* `sys.modules` mutation, import caching introspection, dynamic imports
  (`importlib`, `__import__`).
* imports that don't resolve to a local `.py` (stdlib / third-party): tolerated
  and ignored.

---

## 7. Built-in runtime behaviors

**OUT OF SCOPE (by design), except `print`.** `print` lowers to `printf` with a
type-derived format string. `getattr`/`setattr`/`hasattr`, `globals()`/
`locals()`, `eval`/`exec`, `dir()`, `type`/`isinstance` all need a live object
graph (or an embedded interpreter) — i.e. shipping a runtime. See SUBSET.md §7.

Critical dynamic features:

* `getattr`, `setattr`, `hasattr`
* `globals()`, `locals()`
* `eval`, `exec`
* `dir()`
* introspection (`type`, `isinstance`)

---

## 8. Mutability rules (core difficulty)

**OUT OF SCOPE (by design).** Objects changing shape, functions being replaced,
classes being modified, modules mutated after import are runtime-mutation
behaviors; static C codegen fixes shape and identity at compile time. See
SUBSET.md §8.

You must allow:

* objects changing shape at runtime
* functions being replaced
* classes being modified
* modules being mutated after import

---

## 9. Function/class dynamic features

**OUT OF SCOPE (by design).** Decorators, monkey patching, class decorators,
metaclasses, dynamic class creation (`type(...)`) require rewriting the
program's own structure at runtime. Module-scope decorators are tolerated and
ignored. See SUBSET.md §9.

* decorators
* monkey patching
* class decorators
* metaclasses (very important)
* dynamic class creation (`type(...)`)

---

## 10. Exceptions model

**OUT OF SCOPE (by design).** Stack unwinding, propagation, exception objects,
and `try/except` ordering have no representation in the current IR (see §5).
See SUBSET.md §10.

* stack unwinding
* exception propagation
* exception objects
* try/catch ordering rules

---

## 11. Memory & identity model

**OUT OF SCOPE (by design).** `is`, reference equality, shared mutable objects,
and aliasing assume heap-allocated reference objects; the subset uses value
semantics on native scalars, so there is no object identity to model. See
SUBSET.md §11.

You need:

* object identity (`is`)
* reference equality
* shared mutable objects
* aliasing rules

---

## 12. Iteration model

**PARTIAL.** `for VAR in range(...)` (1–3 args) lowers to a counted C `for`
loop. Out of scope: the `__iter__`/`__next__` protocol, generators, lazy
evaluation over arbitrary iterables (need iterator objects). See SUBSET.md §12.

* iterators (`__iter__`, `__next__`)
* generators
* lazy evaluation

---

## 13. Import-time execution model

**DONE (build-time).** This is where your earlier work fits — and it now works,
entirely at compile time with no shipped runtime:

* **module code runs at "import time"** — each module's top-level statements
  become the ordered body of its `<id>__init()` function (globals, the entry's
  bottom-level `main()` call, and import edges, in source order).
* **side effects during import** run when init is first called, exactly once
  (the `<id>__inited` flag), in the right order.
* **ordering sensitivity / partial init** — the flag is set *before* the body
  runs (register-before-execute), so a circular import observes a
  partially-initialized module just as CPython does for the `import m; m.f()`
  form. Proven end-to-end in `demos/circular_import/`.

See §6 for the implementation files and the one residual divergence.

---

## 14. Concurrency (optional but real-world important)

**OUT OF SCOPE (by design).** No threads, GIL emulation, `async`/`await`, or
event loop — these are runtime scheduling concerns. See SUBSET.md §14.

* threads (GIL semantics if emulating CPython)
* async/await
* event loop behavior

---

## 15. C extension compatibility (if you care about `.so`)

**OUT OF SCOPE (by design).** CPython C-API (`PyObject*`), reference counting,
ABI compatibility, and `PyInit_*` presuppose *being* CPython; this transpiler
emits standalone C that does not link libpython. See SUBSET.md §15.

This is the hardest layer:

* CPython C API (`PyObject*`)
* reference counting
* ABI compatibility
* extension module initialization (`PyInit_*`)

---

## Reality check (important)

If your goal is:

### “just parse Python”

→ you only need **1–2**

### “run subset of Python”

→ need **1–6 + partial 7**

### “compile real Python ecosystem”

→ you must eventually handle **everything 1–15**

---

## Suggested attack order (practical)

If you want to build this incrementally:

1. AST parser (done quickly)
2. expressions + functions
3. scopes
4. simple objects
5. module system (your idea fits here)
6. imports + circular imports
7. exceptions
8. closures
9. classes + inheritance
10. dynamic features (`getattr`, `setattr`)
11. only then consider C/Rust output

---

If you want next step, I can compress this into a **minimal “first working compiler subset” (like 10% of Python that still feels real)** so you can actually start implementing without drowning in complexity.
