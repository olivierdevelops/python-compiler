# Documentation

This is a **static, ahead-of-time Python → C transpiler**. It parses a typed,
annotated subset of Python, type-checks it, lowers it to a language-agnostic
typed IR, and renders C that compiles with `zig cc` (or any C11 compiler) and
runs.

These docs explain *how the project was built* against the roadmap in
[`../TODO.md`](../TODO.md), with worked samples at every step.

## Read in this order

0. **[usage.md](usage.md)** — start here if you just want to *use* the tool:
   build the `py2` CLI, its four modes (`build` / `run` / `compile` / `parse`),
   building single files and multi-file projects straight to a native
   executable (the `build` command invokes the C toolchain for you), and
   troubleshooting.

1. **[architecture.md](architecture.md)** — the pipeline (Python → AST → IR →
   C), the VHCO layering, and the one-method backend "seam" that lets a new
   target language plug in. Includes a full end-to-end trace of one program.

2. **[how-todos-were-accomplished.md](how-todos-were-accomplished.md)** — the
   main document. Walks the 15 TODO.md layers one by one: what was built for
   each, where it lives, and a before/after example. Also states plainly
   which layers are out of scope for a static AOT compiler and why.

3. **[compiler-internals.md](compiler-internals.md)** — the moving parts in
   detail: the expression lexer, the Pratt parser, the type checker's
   promotion rules, the AST→IR lowering, and the C code generator. Each with
   concrete input→output traces.

4. **[capabilities-and-limitations.md](capabilities-and-limitations.md)** — the
   detailed "what can and can't this compile?" guide: every supported feature
   with a Python→C example, three complete walkthroughs, and the full
   catalogue of rejected constructs with their **exact diagnostics**. Start
   here to gauge whether your program fits the subset.

5. **[typed-subset-reference.md](typed-subset-reference.md)** — the exhaustive
   list of every type, operator, and statement the compiler accepts and how
   each lowers to C, anchored to a single runnable language-tour demo. The
   formal companion to the page above.

6. **[testing-and-verification.md](testing-and-verification.md)** — the Go
   unit + golden test suite and the CPython-equivalence harness that proves
   every demo's compiled C produces the same output as real Python in a venv.

## Related top-level docs

- **[../SUBSET.md](../SUBSET.md)** — the authoritative layer-by-layer status
  table (Done / Partial / Out-of-scope-by-design) with rationale.
- **[../demos/README.md](../demos/README.md)** — 20 demo folders (17 runnable
  multi-function projects + 2 parse-only + 1 error),
  the `build.sh` regen/verify script, and the `verify_with_venv.sh` harness.

## The 60-second tour

```sh
# Python -> JSON AST (Capy front-end)
go run . demos/parse_classes/source.py

# Python -> C (full compile pipeline, single file)
go run . compile demos/language_tour/source.py

# compile a multi-file project (follows main.py's imports automatically)
go run . compile demos/rsa_textbook/main.py > program.c

# regenerate + verify every demo's C (compiles, runs)
bash demos/build.sh

# prove compiled C == CPython for every runnable demo, using a real venv
bash demos/verify_with_venv.sh

# unit + golden test suite
go test ./... -count=1
```
