# Demos

Substantial, multi-function programs that show what the compiler does end to
end — not toy snippets. Most demos are **multi-file Python packages**: a
`main.py` driver plus several library modules it imports from. Each is fed
through the Capy front-end (`python.capy` → JSON AST) and, for the typed
subset, lowered to the language-agnostic IR and emitted as C. Generated
artifacts live beside the source.

**Seventeen are real, runnable programs** — classic algorithms in number
theory, cryptography, numerical analysis, and finance, a circular-import demo,
a language-features tour, and a scalar-built-ins tour — and **each one's compiled
C is proven to produce the same output as CPython** (see "Verify against
CPython"). The remaining three exercise the front-end's breadth and the subset
boundary.

Every integer program is written to stay within signed 32-bit range (moduli
and bounds chosen so no product overflows), which is what lets the standalone
C match CPython's big-integer arithmetic exactly. Float programs run the *same*
numerical code in both worlds, so results agree to within a small tolerance.

## How a multi-file project compiles

The compiler emits a single C translation unit, and it assembles that unit
itself: you point `compile` at the package's `main.py` and the transpiler
**follows its `import` graph automatically** — reading every local sibling
module, ordering dependencies before their users (so `main.py` lands last),
and de-duplicating diamond imports:

```
compile main.py  ──follows imports──▶  arithmetic.py + cipher.py + keys.py + modular.py + main.py  ->  program.c
```

CPython runs the same `main.py` directly so its real `import`s resolve. The two
outputs are then compared.

## Run them

```sh
bash demos/build.sh             # regenerate + verify every demo's artifacts
bash demos/verify_with_venv.sh  # prove compiled C == CPython, in a real venv
bash demos/crosscompile.sh demos/fib_fast_doubling/main.py   # build for host+Linux+Windows
```

The C is compiled with **`zig cc`** — a drop-in clang that ships its own libc
(musl/mingw) and cross-compiles to any target from one host toolchain. Override
with `CC=...` (e.g. `CC=cc`). Its build cache lives in the gitignored
`.zig-cache/`.

`build.sh` rebuilds the CLI and, for every folder, regenerates the committed
artifacts and checks them:

| Folder | Mode | Artifacts | Check |
|--------|------|-----------|-------|
| `<name>/` with `main.py` | `compile main.py` (follows imports) | `program.c`, `program.out` | C compiles with `zig cc -std=c11 -Wall`; runs |
| `<name>/` with `source.py` | `compile source.py` | `program.c`, `program.out` | single-file program; same compile+run |
| `parse_<name>/` | parse | `ast.json` | parses to a JSON AST |
| `error_<name>/` | `compile` | none | must be **rejected** with a diagnostic |

Do it by hand for any single demo:

```sh
python3 demos/rsa_textbook/main.py               # run the package in CPython
go run . compile demos/rsa_textbook/main.py      # whole package -> C (follows imports)
go run . compile demos/parse_classes/source.py   # (single file) Python -> C
go run .         demos/parse_classes/source.py   # Python -> JSON AST
```

## Cross-compiling (one Python file → many platforms)

Because the transpiler emits plain, portable C, a single `zig cc` invocation
retargets it to any platform — no system cross-toolchain, sysroot, or
emulator needed. `demos/crosscompile.sh` wraps `compile` + `zig cc`:

```sh
# Build a portability matrix (host, Linux x86_64/ARM64, Windows x86_64):
bash demos/crosscompile.sh demos/fib_fast_doubling/main.py
#   [ok]  host                -> demos/.cross/main.host           Mach-O arm64
#   [ok]  x86_64-linux-musl   -> demos/.cross/main.linux-x64      ELF x86-64, static
#   [ok]  aarch64-linux-musl  -> demos/.cross/main.linux-arm64    ELF aarch64, static
#   [ok]  x86_64-windows      -> demos/.cross/main.win-x64.exe    PE32+ x86-64

# Or one explicit target triple + output path:
bash demos/crosscompile.sh demos/rsa_textbook/main.py aarch64-linux-musl rsa.arm
```

The Linux/Windows binaries are statically linked (musl/mingw bundled by Zig),
so they run on a bare target with no runtime dependencies — the multi-module
program is one self-contained executable, exactly as on the host.

## The projects (Python → C, proven == CPython)

Each project below is a **multi-file package** — a `main.py` driver plus its
library modules (most have four; the circular-import demo has two).

| Folder | Domain | What it computes | Modules |
|--------|--------|------------------|---------|
| `rsa_textbook` | cryptography | textbook RSA on key n=3233: extended-Euclid modular inverse, square-and-multiply `mod_pow`, encrypt/decrypt + sign/verify round-trips | arithmetic, modular, keys, cipher |
| `miller_rabin` | primality | deterministic Miller–Rabin (witnesses 2,3,5,7); counts primes ≤100 and ≤1000 and finds the n-th prime | numbers, modular, witness, primetest |
| `pollard_rho` | factorization | Pollard's rho with Floyd cycle detection; splits semiprimes into factor × cofactor, cross-checked by trial division | gcdmod, poly, rho, factorize |
| `fib_fast_doubling` | algorithms | Fibonacci in O(log n) via the fast-doubling identities, validated against the iterative version, the Lucas identity, and the golden-ratio limit | classic, doubling, lucas, golden |
| `collatz_records` | search | scans 1..1000 for the longest stopping time and the highest trajectory peak (the n=27 case included) | step, length, peak, records |
| `pell_equation` | Diophantine | fundamental solutions of x²−Dy²=1 from the continued fraction of √D, including the large D=61 case | isqrt, cfrac, pell, check |
| `cf_convergents` | number theory | best rational approximations to √2 and √3 from their continued-fraction convergents | isqrt, terms, convergent, evaluate |
| `monte_carlo_pi` | simulation | π by Monte Carlo using a from-scratch reproducible LCG (small modulus so every product stays in 32-bit range) | lcg, scale, sampler, estimate |
| `gaussian_cdf` | statistics | the standard-normal CDF Φ(x) via the Abramowitz–Stegun `erf` approximation and a Taylor-series `exp` | expf, erf, pdf, cdf |
| `loan_amortization` | finance | the annuity monthly payment, mid-term and final balance, lifetime interest, and effective annual rate of a 30-year mortgage | rate, payment, schedule, summary |
| `rk4_ode` | numerics | a fourth-order Runge–Kutta integrator for y′=x−y, compared against the closed-form solution | field, rk4, integrate, exact |
| `root_finding` | numerics | the real root of x³−x−2 by both bisection and Newton–Raphson, with residual check | poly, absf, bisection, newton |
| `simpson_integration` | quadrature | ∫₀¹ 4/(1+x²) = π by composite Simpson vs the trapezoidal rule, showing convergence | integrand, trapezoid, simpson, exactval |
| `circular_import` | imports | two modules that **import each other** (`evens`↔`odds`) and call across the cycle; proves the build-time init-function model reproduces Python's import order for the deferred-lookup (`import m; m.f()`) form | evens, odds (+ `main`) |
| `language_tour` | reference | **every supported construct in one file**: all 7 augmented-assign operators, the full operator set, `if`/`elif`/`else`, `while`+`break`+`continue`, `pass`, `for`-range, `str` returns, `not`, recursion + mutual recursion | (single `source.py`) |
| `language_features` | reference | **the seven newest features in one file**: conditional (ternary) expressions, chained comparisons, default & keyword arguments, the numeric built-ins (`abs`/`min`/`max`/`int`/`float`), `global` rebinding, and tuple-unpacking assignment | (single `source.py`) |
| `scalar_builtins` | reference | **the scalar built-in functions in one file**: `pow` (2-arg and 3-arg modular, incl. a textbook RSA round-trip), `round`, `bool`, `len`, `ord`, plus `abs`/`min`/`max`/`int`/`float` | (single `source.py`) |

## Verify against CPython (real venv)

```sh
bash demos/verify_with_venv.sh
```

This creates a real CPython **virtualenv** (`demos/.venv`, gitignored). For
each multi-file project it runs `python main.py` (real imports resolve) for the
reference output, then runs `compile main.py` (which follows the same imports)
to produce one translation unit, compiles and runs the C, and compares.
Single-file demos go through directly.

The comparison normalizes only the two languages' printing conventions:

- Python prints bools as `True`/`False`; C (and this compiler) use `1`/`0`.
- Python's float `repr` (`3.141592653589793`) spells the same value
  differently from C's `%f` (`3.141593`). Floats are compared **numerically**
  with a `max(1e-6, 1e-9·|value|)` tolerance; everything else must match
  token-for-token.

It ends with:

```
all 17 runnable demos: CPython output == compiled-C output
```

## Front-end breadth (parse-only)

These use Python features **outside** the C-compile subset; the front-end
still parses them into a JSON AST (run with the `parse` subcommand).

- `parse_classes/` — `class` with methods and inheritance → `ClassDef` AST.
- `parse_imports_try/` — `import`, `@decorator`, `try`/`except`/`finally`.

## The subset boundary (error)

- `error_unannotated/` — an unannotated parameter. `py2` rejects it with a
  diagnostic rather than guessing a type; the subset requires annotations.

## Notes

- `print(x)` lowers to a `printf` with a type-derived format: `%d` for
  `int`/`bool`, `%f` for `float`, `%s` for `str`.
- `and`/`or` map to `&&`/`||`; `zig cc -Wall` may suggest extra parentheses
  around an `==` — the result is correct, Python and C share the relevant
  precedence.
- The compiled subset has no function pointers or lists, and the only built-ins
  are `print` plus the scalar helpers (`abs`/`min`/`max`/`int`/`float`/`round`/
  `pow`/`bool`/`len`/`ord`). The older demos predate some of these and still
  define their own helpers (`absf`, integer `pow_pos`, etc.); `scalar_builtins`
  shows the built-in forms.
