# py2 — Python that compiles to a single C file

**A static, ahead-of-time transpiler that turns a typed subset of Python into
standalone C.** No interpreter. No runtime. No garbage collector. You point it
at a `.py` file and get back one portable `.c` file (or a native binary) that
runs anywhere a C compiler runs — from a Raspberry Pi to a Windows laptop, with
zero dependencies.

[Get started in 60 seconds](usage.md){ .md-button .md-button--primary }
[See the demos](demos.md){ .md-button }
[How it works](architecture.md){ .md-button }

---

## The idea in one picture

You write ordinary, type-annotated Python. The compiler reads it, checks the
types, and rewrites it as C that produces the **exact same output** as CPython.

```mermaid
flowchart LR
    A[main.py<br/>typed Python] -->|Capy front-end| B[JSON AST]
    B -->|parse + type-check| C[typed IR]
    C -->|C backend| D[program.c]
    D -->|zig cc| E[native binary]
    style A fill:#e8eaf6,stroke:#3f51b5,color:#1a237e
    style E fill:#e8f5e9,stroke:#43a047,color:#1b5e20
```

The whole thing is a **batch compiler**, not a runtime — when your program runs,
there is no Python left in it. It's just C.

---

## See it for yourself

The same program, three ways. Notice the C is plain and readable — no hidden
machinery, no `PyObject`, just scalars and `printf`.

=== "Python (what you write)"

    ```python
    def half(x: float) -> float:
        return x / 2

    def main() -> None:
        print(half(7))

    main()
    ```

=== "C (what you get)"

    ```c
    #include <stdio.h>

    double half(double x);
    int main(void);

    double half(double x) {
        return ((double)(x) / (double)(2));
    }

    int main(void) {
        printf("%f\n", half((double)(7)));
        return 0;
    }
    ```

=== "Output (identical to CPython)"

    ```text
    3.500000
    ```

    CPython prints `3.5`; C spells the same value `3.500000`. Every demo is
    automatically checked to confirm the two agree — see
    [Testing &amp; verification](testing-and-verification.md).

---

## The one big idea: *no runtime, scalar-only*

This is the design choice that makes everything else fall out. **Every Python
value compiles to a flat C scalar** — there is no heap, no boxing, no object
header, no reference counting.

<div class="grid cards" markdown>

-   :material-numeric: __`int` → `long`__

    A Python `int` is a machine integer. Programs are written to stay in 32-bit
    range so the standalone C matches CPython's big-integer math exactly.

-   :material-decimal: __`float` → `double`__

    IEEE-754 doubles, the same ones CPython uses. The *same* numerical code runs
    in both worlds, so results agree to a tiny tolerance.

-   :material-format-quote-close: __`str` → `const char*`__

    String literals become C string literals. No allocation, no string objects.

-   :material-flash: __`bool` → `int`__

    `True`/`False` are `1`/`0`, exactly as C would write them.

</div>

The payoff: the output is **dependency-free, auditable C**. You can read every
line, drop it into an existing C project, or cross-compile it to a platform that
has never heard of Python.

---

## What you can actually compile

A real, type-annotated subset — enough to write substantial programs:

<div class="grid cards" markdown>

-   :material-function-variant: __Functions__

    Positional, default, and keyword arguments; recursion and mutual recursion;
    forward references (call before definition).

-   :material-code-braces: __Control flow__

    `if`/`elif`/`else`, `while` with `break`/`continue`, `for ... in range(...)`,
    ternary expressions, chained comparisons.

-   :material-calculator: __Full operator set__

    Arithmetic, comparison, boolean (`and`/`or`/`not`), and all seven augmented
    assignments including `//=`, `%=`, `**=`.

-   :material-package-variant-closed: __Multi-file projects__

    Point it at `main.py` and it follows the `import` graph automatically — even
    circular imports — and emits **one** self-contained `.c` file.

-   :material-tools: __Scalar built-ins__

    `print`, `abs`, `min`, `max`, `int`, `float`, `round`, `pow` (incl. 3-arg
    modular), `bool`, `len`, `ord` — each lowered to a pure C expression.

-   :material-earth: __Cross-compilation__

    Because the output is portable C, one `zig cc` invocation retargets a single
    Python file to Linux, Windows, or ARM — statically linked, no sysroot.

</div>

!!! note "Where the line is"
    Anything that needs a runtime — lists, dicts, classes-as-objects,
    exceptions, dynamic typing — is **out of scope by design**, not unfinished.
    The [Capabilities &amp; limitations](capabilities-and-limitations.md) page
    documents exactly what's in, what's out, and the precise error you get when
    you step over the boundary.

---

## Where to go next

<div class="grid cards" markdown>

-   :material-rocket-launch: __[Quickstart](usage.md)__

    Build the `py2` CLI and compile, build-and-run, or cross-compile your first
    program in a minute.

-   :material-sitemap: __[How it works](architecture.md)__

    The four-stage pipeline, the backend "seam" that could target Rust or WASM,
    and a full end-to-end trace of one program.

-   :material-flask: __[Demos &amp; walkthroughs](demos.md)__

    Seventeen runnable programs — RSA, Miller–Rabin, Runge–Kutta, Monte-Carlo π —
    each proven to match CPython output.

-   :material-book-open-variant: __[Reference](typed-subset-reference.md)__

    Every type, operator, and statement the compiler accepts, and exactly how
    each lowers to C.

-   :material-map-marker-path: __[Roadmap &amp; status](roadmap.md)__

    What's done, what's partial, what's out of scope by design — and the
    directions the project can grow.

</div>
