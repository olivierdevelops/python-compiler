# Testing & verification

There are three independent layers of proof that the compiler works:

1. **Go unit + golden tests** — `go test ./...`
2. **Demo regen/verify** — `bash demos/build.sh`
3. **CPython equivalence** — `bash demos/verify_with_venv.sh`

---

## 1. Go test suite

`go test ./... -count=1` (all green). Five test files, each targeting one
stage:

| File | Covers |
|------|--------|
| [`expr_parse_test.go`](../orchestrator/usecases/expr_parse_test.go) | tokenizer + parser: precedence, right-assoc `**`, unary, calls, grouping, and lex/parse error cases |
| [`typecheck_test.go`](../orchestrator/usecases/typecheck_test.go) | `assignable`, literal typing, `/`→float coercion, mixed-arith promotion, int vs float `**`, undefined-name and arity errors, locals-shadow-globals |
| [`lower_test.go`](../orchestrator/usecases/lower_test.go) | `lowerAST` on hand-written JSON ASTs: globals+funcs, if/else folding, for-range, and 7 error cases (unannotated, class rejected, redeclare, etc.) |
| [`cbackend_test.go`](../orchestrator/features/cbackend_test.go) | `Emit` on hand-built IR: prototypes-before-defs, `//`→`/`, `__ipow`, `pow`+`math.h`, print format specs, `str`→`const char*`, elif chains |
| [`app_test.go`](../orchestrator/app_test.go) | **golden compile-and-run**: 11 programs through the full pipeline + 4 error cases |

### The golden compile-and-run test

[`app_test.go`](../orchestrator/app_test.go) is the strongest unit-level
check. For each `{python, wantStdout}` case it: writes a temp `.py`, runs
`App.Run(ModeCompile)` to get C, invokes `cc -std=c11 … -lm`, runs the binary,
and asserts stdout. It skips gracefully if `cc` is absent
(`exec.LookPath("cc")`). A sample of the table:

| Program | Asserted stdout |
|---------|-----------------|
| `print(9 / 2)` | `4.500000` |
| `print(9 // 2, 9 % 2)` | `4 1` |
| `print(2 ** 8)` | `256` |
| `fib(10)` (recursion) | `55` |
| `while True: … break` | `3` |
| globals + call | `105` |
| `if/elif/else` returning `str` | `neg` |

The error table asserts the pipeline **rejects** bad input with a non-zero
exit and a matching message (unannotated local, return type mismatch, class,
undefined function).

---

## 2. `demos/build.sh` — regenerate & verify every demo

Iterates `demos/*/`, classifies by folder prefix, regenerates the committed
artifacts, and fails (non-zero exit) if any demo misbehaves:

- `<name>/` → emit C, compile with `cc -std=c11 -Wall`, and run if it has
  `main`, capturing `program.c` / `program.out`.
- `parse_*/` → emit the JSON AST.
- `error_*/` → must be **rejected** by `--emit-c`.

17 demo folders; all C compiles, all runnable demos run, the error demo is
rejected.

---

## 3. `demos/verify_with_venv.sh` — CPython equivalence

This is the headline check: **the C we emit produces the same output as real
Python.** For every runnable demo it:

1. runs `source.py` in a real CPython **virtualenv** (`demos/.venv`, created
   on first run, gitignored) → reference output;
2. transpiles the same file to C, compiles with `cc`, runs the binary →
   actual output;
3. compares the two.

The *same source file* runs in both worlds because each ends with a bare
`main()` call: CPython executes it, while the compiler tolerates the
module-level call (it contributes no code) and still uses `main` as the C
entry point.

### Why the comparison normalizes, and what it does not

The two languages spell some values differently even when the value is
identical:

- **Bools:** Python prints `True`/`False`; C (and this compiler) use `1`/`0`.
- **Floats:** Python's `repr` (`1.414213562373095`) differs from C's `%f`
  (`1.414214`).

So the comparator maps `True`/`False` → `1`/`0`, compares floats
**numerically** with a `max(1e-6, 1e-9·|value|)` tolerance, and requires
everything else to match **exactly**. A genuine divergence (wrong number,
wrong integer) is a `DIFF` and fails the run. This normalization is about
*print formatting*, not about hiding mismatches.

### Result

```
all 14 runnable demos: CPython output == compiled-C output
```

A few representative rows (full table printed by the script):

| demo | cpython | compiled-c | verdict |
|------|---------|-----------|---------|
| `rsa_textbook` | `… 1414 2024 1658 2024` | `… 1414 2024 1658 2024` | MATCH |
| `miller_rabin` | `669 True False False True` | `669 1 0 0 1` | MATCH |
| `collatz_records` | `6171 261 27114424` | `6171 261 27114424` | MATCH |
| `simpson_integration` | `3.1415926139392147` | `3.141593` | MATCH |
| `gaussian_cdf` | `0.8413447460685428` | `0.841345` | MATCH |

---

## Reproduce everything

```sh
go test ./... -count=1          # unit + golden
bash demos/build.sh             # 17 demos regen + verify
bash demos/verify_with_venv.sh  # CPython == compiled-C (creates a venv)
```

All three exit `0`.
