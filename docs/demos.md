# Demos &amp; walkthroughs

These aren't toy snippets — they're **seventeen substantial, multi-function
programs** from number theory, cryptography, numerical analysis, and finance.
Each one is compiled to C and then **automatically checked to produce the exact
same output as CPython**. If the C and the Python ever disagreed, CI would fail.

Most demos are *multi-file Python packages*: a `main.py` driver plus several
library modules it imports from. You point the compiler at `main.py` and it does
the rest.

[Browse all demo sources on GitHub](../demos/){ .md-button }

---

## How a multi-file project becomes one C file

You don't list the modules. You name the entry point, and the compiler walks the
`import` graph for you — ordering dependencies before their users and
de-duplicating diamond imports — then emits a **single** translation unit.

```mermaid
flowchart TD
    M[main.py] -->|imports| A[arithmetic.py]
    M -->|imports| C[cipher.py]
    M -->|imports| K[keys.py]
    C --> Mod[modular.py]
    K --> Mod
    A --> Mod
    M & A & C & K & Mod ==>|compile main.py| OUT[program.c<br/>one self-contained unit]
    style OUT fill:#e8f5e9,stroke:#43a047,color:#1b5e20
    style M fill:#e8eaf6,stroke:#3f51b5,color:#1a237e
```

CPython runs the same `main.py` directly so its real `import`s resolve. The two
outputs are then compared token-for-token (floats numerically). That's the whole
correctness story: **same source, same answer, no runtime.**

---

## Walkthrough: Fibonacci, three ways

The `fib_fast_doubling` package computes Fibonacci numbers by the
`O(log n)` fast-doubling identities, then cross-checks the result against the
classic iterative version, the Lucas-number identity `F(2n) = F(n)·L(n)`, and
the golden-ratio limit.

=== "The fast-doubling core"

    ```python
    # F(2k)   = F(k) * (2*F(k+1) - F(k))
    # F(2k+1) = F(k)^2 + F(k+1)^2
    def fib_fast(n: int) -> int:
        a: int = 0    # F(0)
        b: int = 1    # F(1)
        bit: int = 1
        while bit * 2 <= n:
            bit = bit * 2
        while bit > 0:
            c: int = a * (2 * b - a)      # F(2k)
            d: int = a * a + b * b        # F(2k+1)
            if n % (bit * 2) >= bit:
                a = d
                b = c + d
            else:
                a = c
                b = d
            bit = bit // 2
        return a
    ```

=== "The driver (main.py)"

    ```python
    from classic import fib_iter
    from doubling import fib_fast
    from lucas import lucas_iter
    from golden import ratio

    def main() -> None:
        print(fib_iter(10), fib_iter(20), fib_iter(45))
        print(fib_fast(10), fib_fast(20), fib_fast(31))
        print(fib_iter(31), fib_fast(31))                  # equal
        print(lucas_iter(10), lucas_iter(20), lucas_iter(31))
        print(fib_iter(20), fib_iter(10) * lucas_iter(10)) # F(2n)=F(n)L(n)
        print(ratio(fib_iter(31), fib_iter(30)))           # ~1.618

    main()
    ```

=== "Output (CPython == compiled C)"

    ```text
    55 6765 1134903170
    55 6765 1346269
    1346269 1346269
    123 15127 3010349
    6765 6765
    1.618034
    ```

Four library modules and a driver compile down to one `program.c`. The
true-division on the last line (`fib_iter(31) / fib_iter(30)`) exercises the
float path; everything else stays in 32-bit integer range so the standalone C
matches CPython's arbitrary-precision arithmetic exactly.

---

## The full gallery

Every project is a multi-file package proven `== CPython`.

| Demo | Domain | What it computes |
|------|--------|------------------|
| **rsa_textbook** | cryptography | textbook RSA on n=3233: extended-Euclid inverse, square-and-multiply `mod_pow`, encrypt/decrypt + sign/verify round-trips |
| **miller_rabin** | primality | deterministic Miller–Rabin (witnesses 2,3,5,7); counts primes and finds the n-th prime |
| **pollard_rho** | factorization | Pollard's rho with Floyd cycle detection; splits semiprimes, cross-checked by trial division |
| **fib_fast_doubling** | algorithms | Fibonacci in `O(log n)`, validated against iteration, the Lucas identity, and the golden ratio |
| **collatz_records** | search | scans 1..1000 for the longest stopping time and the highest trajectory peak |
| **pell_equation** | Diophantine | fundamental solutions of x²−Dy²=1 from the continued fraction of √D |
| **cf_convergents** | number theory | best rational approximations to √2 and √3 from continued-fraction convergents |
| **monte_carlo_pi** | simulation | π by Monte Carlo with a from-scratch reproducible LCG |
| **gaussian_cdf** | statistics | the normal CDF Φ(x) via the Abramowitz–Stegun `erf` and a Taylor-series `exp` |
| **loan_amortization** | finance | annuity payment, running balance, lifetime interest, and effective annual rate of a 30-year mortgage |
| **rk4_ode** | numerics | a 4th-order Runge–Kutta integrator for y′ = x − y, compared to the closed form |
| **root_finding** | numerics | the real root of x³−x−2 by bisection and Newton–Raphson |
| **simpson_integration** | quadrature | ∫₀¹ 4/(1+x²) = π by composite Simpson vs the trapezoidal rule |
| **circular_import** | imports | two modules that **import each other** and call across the cycle |
| **language_tour** | reference | **every supported construct** in one file |
| **language_features** | reference | ternary, chained comparisons, default/keyword args, numeric built-ins, `global`, tuple unpacking |
| **scalar_builtins** | reference | `pow` (incl. 3-arg modular), `round`, `bool`, `len`, `ord`, plus `abs`/`min`/`max`/`int`/`float` |

Plus three that exercise the edges: two **parse-only** packages (`class`,
decorators, `try`/`except` — parsed to a JSON AST but outside the C subset) and
one **error** demo (`error_unannotated`) that's correctly *rejected* with a
diagnostic.

---

## Run them yourself

```sh
bash demos/build.sh             # regenerate + verify every demo's artifacts
bash demos/verify_with_venv.sh  # prove compiled C == CPython, in a real venv
bash demos/crosscompile.sh demos/fib_fast_doubling/main.py   # host + Linux + Windows
```

`verify_with_venv.sh` spins up a real CPython virtualenv, runs each `main.py` for
the reference output, compiles the C, runs it, and compares. It ends with:

```text
all 17 runnable demos: CPython output == compiled-C output
```

---

## One Python file → many platforms

Because the output is plain, portable C, a single `zig cc` invocation retargets
it anywhere — no system cross-toolchain, sysroot, or emulator:

```sh
bash demos/crosscompile.sh demos/fib_fast_doubling/main.py
#   [ok]  host                -> main.host        Mach-O arm64
#   [ok]  x86_64-linux-musl   -> main.linux-x64   ELF x86-64, static
#   [ok]  aarch64-linux-musl  -> main.linux-arm64 ELF aarch64, static
#   [ok]  x86_64-windows      -> main.win-x64.exe PE32+ x86-64
```

The Linux and Windows binaries are statically linked, so a multi-module Python
program ships as one self-contained executable with no runtime dependencies.
