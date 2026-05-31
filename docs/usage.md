# Usage guide — compiling Python to C

This is a **static, ahead-of-time Python → C transpiler**. You give it a typed,
annotated subset of Python; it gives you back standalone C that compiles with
any C11 compiler and runs with no Python runtime attached.

This guide is the practical "how do I actually use it" reference. For *what* the
subset includes, see [typed-subset-reference.md](typed-subset-reference.md) and
[../SUBSET.md](../SUBSET.md).

---

## 1. Prerequisites

- **Go** (1.21+) — to build/run the transpiler.
- **A C compiler** — **`zig cc`** is recommended (`brew install zig`): it is a
  drop-in clang that also **cross-compiles** the emitted C to any target from a
  single host toolchain (see §8). Any C11 compiler (`cc`, `gcc`, `clang`) works
  too if you only target the host.
- **Python 3** (optional) — only if you want to run the CPython-equivalence
  checks.

No third-party Go modules are required; the Capy front-end is vendored in.

---

## 2. Build the CLI

From the repository root:

```sh
go build -o py2 .
```

This produces a single binary, `py2`. You can also skip the build and use
`go run .` anywhere `./py2` appears below — both are equivalent.

```sh
./py2 --help-ish   # bad args print usage:
# usage: py2 [build | run | compile | parse] <file.py> [-o out]
#   build (default)   transpile the program (following imports) and link a native executable
#   run               transpile, link to a temp binary, and run it (forwards its exit code)
#   compile, --emit-c emit the generated C source to stdout
#   parse             emit the JSON AST of a single file
#   -o out            output path for the built executable (build mode)
```

---

## 3. The four modes

The CLI takes one input file and runs in one of four modes.

| Command | Mode | Output | Use it to… |
|---------|------|--------|------------|
| `py2 <file.py>` / `py2 build <file.py>` | **build** | native executable on disk | go straight from Python to a runnable binary |
| `py2 run <file.py>` | **run** | the program's own stdout/stderr | build to a temp binary and run it in one step (forwards its exit code) |
| `py2 compile <file.py>` / `py2 --emit-c <file.py>` | **compile** | C source on stdout | get the compilable C for the whole program (follows imports) |
| `py2 parse <file.py>` | **parse** | JSON AST on stdout | inspect how the front-end sees a single file |

**Build mode is the default and the easy path**: `py2` invokes the C
toolchain for you (`zig cc`, falling back to `cc`) and writes a native
executable — you never run `zig cc` by hand. The binary is named after the
entry file (e.g. `main.py` → `./main`); override with `-o`:

```sh
./py2 build program.py              # -> ./program  (then: ./program)
./py2 build program.py -o app       # -> ./app
./py2 run   program.py              # build to a temp binary and run it now
./py2 compile program.py > out.c    # compile -> C source on stdout
./py2 parse   program.py > ast.json # parse   -> JSON AST (one file)
```

Build mode prints a one-line `built <path> (via <toolchain>)` confirmation to
**stderr**; `compile` and `parse` write their result to **stdout** so you can
redirect with `>`. The exit code is `0` on success and non-zero on error (e.g.
a type error, an unsupported construct, or a missing C compiler), which makes
it easy to use in scripts and `make`.

---

## 4. Compile and run a single file

Here is the complete loop for one self-contained program.

`hello.py`:

```python
def fib(n: int) -> int:
    if n < 2:
        return n
    return fib(n - 1) + fib(n - 2)

def main() -> None:
    print(fib(10))      # 55

main()
```

Build and run in one step:

```sh
./py2 build hello.py    # -> built ./hello (via zig cc)
./hello
# 55
```

`py2` transpiles to C and links the executable for you — there is no separate
`zig cc` step. If you want the intermediate C (e.g. to inspect or cross-compile
it, see §8), use `compile` instead:

```sh
./py2 compile hello.py > hello.c
zig cc -std=c11 hello.c -lm -o hello   # or: cc -std=c11 hello.c -lm -o hello
./hello
```

Notes:

- Build mode passes **`-lm`** (the math library) automatically, so
  floating-point power (`**`) and the like link cleanly.
- The bare **`main()`** call at the bottom is what makes the file *also* run
  under CPython (`python3 hello.py`). The transpiler tolerates that module-level
  call and uses the `main` function as the C `int main(void)` entry point — so
  the *same source* runs in both worlds. (Without a `main` function, the
  emitted C is a library with no entry point and is compile-only.)

---

## 5. Build a multi-file project

The compiler emits **one C translation unit**, but you don't assemble it
yourself: point `py2` at the **entry file** and the transpiler **follows its
`import` graph automatically**. It reads every
local module the entry transitively imports, orders dependencies before the
modules that use them (so `main.py`'s bottom-level `main()` call lands last),
and de-duplicates diamond imports — then lowers the whole program to one C file.

Imports that don't resolve to a sibling `.py` file (stdlib, third-party) are
left alone and ignored, exactly as a single-file program would treat them.

Given a package like:

```
myproj/
├── arithmetic.py     # def gcd(...), def lcm(...)
├── modular.py        # def mod_pow(...)
└── main.py           # from arithmetic import gcd ; from modular import mod_pow ; ... ; main()
```

Build it in one line — just name the entry file:

```sh
./py2 build myproj/main.py -o myproj/bin   # transpiles + links in one step
./myproj/bin
```

The transpiler walks `main.py`'s imports, pulls in `arithmetic.py` and
`modular.py`, lowers them to a single translation unit, and links the binary.
You no longer need to concatenate modules or run `zig cc` by hand. (Use
`py2 compile myproj/main.py > program.c` if you want the C itself.)

CPython, meanwhile, runs the same entry file normally so its real imports
resolve:

```sh
python3 myproj/main.py
```

Both should print the same thing — the *same source* runs in both worlds. The
bundled demos exercise exactly this — see §7.

Rules for multi-file projects:

- **Unique names across modules.** Everything lands in one C file, so two
  functions with the same name would collide. Give each function a unique name.
- **Modules contain only definitions** (functions + typed global constants).
  Only `main.py` should have the bottom-level `main()` call; helper modules must
  have no top-level side effects.
- **Mutual recursion is fine** — the backend emits forward prototypes for every
  function, so call order across modules doesn't matter.
- **Only local sibling modules are followed.** `from arithmetic import gcd`
  resolves to `arithmetic.py` next to the importer; `import math` (no local
  file) is ignored, just as in a single-file program.

---

## 6. What you can write (quick reference)

The compiled subset is *statically typed*. Annotate every parameter, return,
and local declaration.

- **Types:** `int`, `float`, `bool`, `str`, `None` (all native C scalars).
- **Operators:** `+ - * / // % **`, comparisons `== != < <= > >=`,
  boolean `and / or / not`.
- **Augmented assignment:** `+= -= *= /= //= %= **=`.
- **Control flow:** `if / elif / else`, `while` (incl. `while True`),
  `for VAR in range(...)` (1–3 args), `break`, `continue`, `pass`.
- **Functions:** top-level, fully typed signatures, positional args, recursion
  and mutual recursion.
- **Output:** `print(...)` lowers to `printf` with a type-derived format
  (`%d` for int/bool, `%f` for float, `%s` for str).
- **Scalar built-ins:** `abs`, `min`, `max`, `int`, `float`, `round`, `pow`
  (2-arg and 3-arg modular), `bool`, `len` (on `str`), `ord` (on `str`) — each
  lowers to a direct C expression. A user function of the same name shadows the
  built-in.

Out of scope by design (rejected or ignored, never silently mis-compiled):
classes, exceptions, generators, closures, lists/dicts/tuples, comprehensions,
decorators, and the import *runtime*. See [../SUBSET.md](../SUBSET.md) for the
full layer-by-layer map and the reasoning.

If you write something outside the subset, `py2` **rejects it with a
diagnostic** (line:col + message) rather than guessing — try
`demos/error_unannotated/` to see this.

### A note on integers

Python `int` lowers to C's 32-bit `int`. Keep intermediate products within
signed 32-bit range (≈ ±2.1×10⁹) if you want the C output to match CPython's
big-integer arithmetic exactly. The demos pick their moduli and bounds with
this in mind.

---

## 7. The demo harness

The `demos/` folder has 17 runnable programs (multi-file packages — including a
circular-import demo — plus single-file language, feature, and built-in tours),
with parse-only and error demos alongside. Three scripts drive everything:

```sh
bash demos/build.sh             # rebuild the CLI, regenerate every demo's
                                # program.c / program.out, and check they compile
                                # (zig cc -std=c11 -Wall) and run

bash demos/verify_with_venv.sh  # create a real CPython venv, run each demo in
                                # it, transpile+compile+run the same source, and
                                # assert the two outputs match

bash demos/crosscompile.sh demos/fib_fast_doubling/main.py   # see §8
```

`verify_with_venv.sh` ends with:

```
all 17 runnable demos: CPython output == compiled-C output
```

The C compiler defaults to **`zig cc`**; override with `CC=...` (e.g. `CC=cc`).
Zig's build cache lives in the gitignored `.zig-cache/`.

To compile any one demo by hand, follow the multi-file recipe in §5, or just
read its generated `program.c`. The smallest end-to-end example is
`demos/rsa_textbook/`.

---

## 8. Cross-compile to other platforms

The emitted C is plain and portable, so **one `zig cc` invocation retargets it
to any platform** — no system cross-toolchain, sysroot, or emulator. Zig bundles
the target libc (musl for Linux, mingw for Windows), so the result is a
statically linked, self-contained binary, even for a multi-module program.

Cross-compiling uses `compile` (to get the C) plus a targeted `zig cc`, since
the `build` command always targets the host. Pass a
[target triple](https://ziglang.org/documentation/master/#Targets)
(`<arch>-<os>-<abi>`) with `-target`:

```sh
./py2 compile myproj/main.py > program.c
zig cc -std=c11 -O2 -target x86_64-linux-musl  program.c -lm -o myproj.linux-x64
zig cc -std=c11 -O2 -target aarch64-linux-musl program.c -lm -o myproj.linux-arm64
zig cc -std=c11 -O2 -target x86_64-windows     program.c -lm -o myproj.win-x64.exe
```

`demos/crosscompile.sh` wraps `compile` + `zig cc` and, with no target, builds a
host/Linux-x64/Linux-arm64/Windows-x64 matrix into `demos/.cross/`:

```sh
bash demos/crosscompile.sh demos/fib_fast_doubling/main.py
#   [ok]  host                -> demos/.cross/main.host           Mach-O arm64
#   [ok]  x86_64-linux-musl   -> demos/.cross/main.linux-x64      ELF x86-64, static
#   [ok]  aarch64-linux-musl  -> demos/.cross/main.linux-arm64    ELF aarch64, static
#   [ok]  x86_64-windows      -> demos/.cross/main.win-x64.exe    PE32+ x86-64

# Or one explicit target + output path:
bash demos/crosscompile.sh demos/rsa_textbook/main.py aarch64-linux-musl rsa.arm
```

---

## 9. Inspect the AST (parse mode)

Use the `parse` subcommand to see the JSON the front-end produces. This works
for Python *beyond* the compile subset — handy for understanding parse coverage:

```sh
./py2 parse demos/parse_classes/source.py        # ClassDef etc. as JSON
./py2 parse demos/parse_imports_try/source.py     # import / @decorator / try-except
```

The AST is the contract between the Capy grammar front-end and the Go
type-checker/codegen; [compiler-internals.md](compiler-internals.md) documents
its shape.

---

## 10. Troubleshooting

| Symptom | Cause / fix |
|---------|-------------|
| `usage: py2 [build \| compile \| parse] <file.py> [-o out]` | wrong number of args — pass exactly one file |
| `could not build the executable` + `no C compiler found` | install Zig (`brew install zig`) or any `cc`; build mode needs a C toolchain on `PATH` |
| compile says **call to undefined function** | the entry file is reached but a sibling module wasn't — check the imported module name resolves to a real `.py` file next to the importer |
| error mentioning a **line:col** | a type error or unsupported construct; the message names the rule. The subset requires type annotations on every parameter |
| `zig`/`cc` complains about **undefined reference to `pow`/`sqrt`** | add `-lm` |
| C runs but output **differs from CPython** | almost always 32-bit integer overflow — shrink your operands/moduli (see §6) |
| `zig cc -Wall` suggests **parentheses around `==`** | cosmetic only; Python and C agree on the precedence, the result is correct |
| `zig: command not found` | install Zig (`brew install zig`), or fall back to a system compiler with `CC=cc` |

---

## 11. One-line cheat sheet

```sh
go build -o py2 .                               # build the CLI
./py2 build main.py            && ./main         # Python -> native binary -> run
./py2 build main.py -o app     && ./app          # ...with a custom output name
./py2 run   main.py                              # build to a temp binary and run now
./py2 parse   file.py > ast.json                 # parse  -> JSON AST (one file)
./py2 compile main.py > out.c                    # compile -> C (follows imports)
zig cc -std=c11 -target x86_64-linux-musl out.c -lm -o out.linux   # cross-compile
bash demos/crosscompile.sh main.py              # host+Linux+Windows matrix
bash demos/build.sh                             # regen + verify all demos
bash demos/verify_with_venv.sh                  # prove C == CPython
go test ./... -count=1                          # full Go test suite
```
