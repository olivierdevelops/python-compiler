# Roadmap &amp; status

This page is the at-a-glance view of **what works today, what's partial, and
what's deliberately out of scope** — plus where the project can grow. It
summarizes the authoritative, layer-by-layer breakdown in
[SUBSET.md](../SUBSET.md) (mapped against the roadmap in [TODO.md](../TODO.md)).

!!! abstract "The guiding principle"
    py2 is a **static, ahead-of-time transpiler with no runtime**. Every value
    is a flat C scalar. That single decision is what draws the line below:
    anything knowable at compile time is fair game; anything that only exists
    *while a Python interpreter runs* (a live object graph, the GIL, `eval`) is
    out of scope **by design** — not unfinished.

## Status legend

| Badge | Meaning |
|:---:|---|
| :material-check-circle:{ style="color:#43a047" } **Done** | Implemented and covered by `go test ./...` |
| :material-progress-check:{ style="color:#fb8c00" } **Partial** | A useful slice ships; the rest is out of scope |
| :material-close-circle:{ style="color:#8e8e8e" } **By design** | Fundamentally needs a runtime — a different project |

---

## Where things stand

```mermaid
pie showData
    title 15 roadmap layers
    "Done / Implemented" : 4
    "Partial" : 5
    "Out of scope by design" : 6
```

| # | Layer | Status | In a sentence |
|:-:|-------|:------:|---------------|
| 1 | Parsing | :material-check-circle:{ style="color:#43a047" } **Done** | Full statement set + a hand-written Pratt expression parser (ternary, chained comparisons, tuple unpacking) |
| 2 | Name resolution | :material-progress-check:{ style="color:#fb8c00" } **Partial** | Local + module-global (LEGB-lite) with `global` rebinding; no closures/`nonlocal` |
| 3 | Function model | :material-progress-check:{ style="color:#fb8c00" } **Partial** | Typed signatures, positional/default/keyword args, mutual recursion; no first-class functions or `*args` |
| 4 | Object model (`class`) | :material-close-circle:{ style="color:#8e8e8e" } **By design** | A flat scalar model has nowhere to store per-object attribute dicts |
| 5 | Control flow | :material-progress-check:{ style="color:#fb8c00" } **Partial** | `if`/`while`/`for`-range/`break`/`continue`; no `try`/`raise`/`with`/generators |
| 6 | Module system | :material-check-circle:{ style="color:#43a047" } **Done** | Follows the import graph, mangles namespaces, emits one C unit |
| 7 | Built-in functions | :material-progress-check:{ style="color:#fb8c00" } **Partial** | Every built-in that lowers to a pure scalar→scalar C expression (11 of 71) |
| 8 | Mutability | :material-close-circle:{ style="color:#8e8e8e" } **By design** | Codegen fixes shape and identity at compile time |
| 9 | Dynamic class/func features | :material-close-circle:{ style="color:#8e8e8e" } **By design** | Decorators/metaclasses rewrite the program at runtime |
| 10 | Exceptions | :material-close-circle:{ style="color:#8e8e8e" } **By design** | Needs stack unwinding + exception objects |
| 11 | Memory &amp; identity (`is`) | :material-close-circle:{ style="color:#8e8e8e" } **By design** | Value semantics on scalars — no object identity to model |
| 12 | Iteration | :material-progress-check:{ style="color:#fb8c00" } **Partial** | `for x in range(...)`; no `__iter__`/`__next__` or generators |
| 13 | Import-time execution | :material-check-circle:{ style="color:#43a047" } **Done** | Build-time init functions reproduce Python's import order (incl. cycles) |
| 14 | Concurrency | :material-close-circle:{ style="color:#8e8e8e" } **By design** | Threads/`async`/GIL are runtime scheduling concerns |
| 15 | C-extension / C-API | :material-close-circle:{ style="color:#8e8e8e" } **By design** | `PyObject*`/refcounting presuppose *being* CPython |

For the full reasoning behind every row, see
[Capabilities &amp; limitations](capabilities-and-limitations.md) and
[How the TODOs were accomplished](how-todos-were-accomplished.md).

---

## What ships today

<div class="grid cards" markdown>

-   :material-language-python: __The typed subset__

    `int` / `float` / `bool` / `str`, the full operator set, all seven augmented
    assignments, `if`/`elif`/`else`, `while`/`for`-range with `break`/`continue`,
    ternary and chained comparisons, tuple unpacking.

-   :material-function-variant: __Functions &amp; modules__

    Typed functions with positional, default, and keyword args; mutual
    recursion; multi-file packages compiled to one C unit by following the
    import graph — circular imports included.

-   :material-tools: __11 scalar built-ins__

    `print`, `abs`, `min`, `max`, `int`, `float`, `round`, `pow` (incl. 3-arg
    modular), `bool`, `len`, `ord`.

-   :material-earth: __Toolchain &amp; targets__

    `build` / `run` / `compile` / `parse` modes, automatic `zig cc` linking, and
    one-command cross-compilation to Linux, Windows, and ARM.

</div>

---

## Roadmap — natural next steps

These all fit the no-runtime, scalar-only model, so they're the directions the
project can grow **without** becoming a Python interpreter:

- **More targets through the backend seam.** The IR is the contract; a backend
  is a single `Emit(domain.IRModule)` method. A **Rust**, **WASM**, or **LLVM IR**
  backend would reuse the entire parser, checker, and lowering unchanged. See
  [the backend seam](architecture.md#the-backend-seam).
- **Fixed-shape value aggregates.** Statically sized tuples / fixed-length
  arrays of scalars could lower to C structs/arrays — value types, still no
  heap.
- **More compile-time-foldable built-ins** that stay scalar→scalar.
- **Cross-compile presets** and a small portability matrix command built on the
  existing `zig cc` retargeting.

!!! note "Explicitly *not* on the roadmap"
    Lists/dicts/sets, classes-as-objects, exceptions, generators, dynamic
    typing, `eval`/`exec`, threads, and the CPython C-API. Each needs a shipped
    runtime (heap, object model, GC, scheduler) — that's a fundamentally
    different project, and the [no-runtime identity](index.md#the-one-big-idea-no-runtime-scalar-only)
    is the point.

---

## How status is kept honest

Everything marked **Done** or **Partial** is exercised by the test suite: unit
tests for the lexer/parser/checker/lowering, golden compile-and-run tests that
emit C and invoke `zig cc`, and a [CPython-equivalence harness](testing-and-verification.md)
that proves all 17 runnable demos produce byte-identical output to real Python.
If a claim here regressed, CI would catch it.
