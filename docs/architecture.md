# Architecture

## The pipeline

A `.py` file becomes C through four stages, each with a single responsibility:

```
  Python source
      │
      │  (1) Capy front-end:  python.capy grammar
      ▼
  JSON AST              { "type":"Module", "body":[ … ] }
      │
      │  (2) lower + type-check:  expr parser + checker
      ▼
  typed IR module       domain.IRModule  (every node carries a type)
      │
      │  (3) backend:  Backend.Emit
      ▼
  C source              compiles with `zig cc -std=c11` (cross-compiles anywhere)
```

Stage 1 is **text → text** (Python → JSON), handled by the external Capy
transpiler driven by an embedded grammar (`infra/capyengine/python.capy`).
Capy ships *no* language of its own — the grammar file defines Python. The
adapter is [`infra/capyengine/capy_engine.go`](../infra/capyengine/capy_engine.go).

Stage 2 is where the real compiler lives: it parses the raw expression
strings the grammar captured (e.g. `"fib(n - 1) + fib(n - 2)"`), resolves
names, checks types, inserts numeric coercions, and builds a fully typed
`domain.IRModule`. Code:
[`orchestrator/usecases/expr_parse.go`](../orchestrator/usecases/expr_parse.go),
[`typecheck.go`](../orchestrator/usecases/typecheck.go),
[`lower.go`](../orchestrator/usecases/lower.go).

Stage 3 walks the typed IR and renders target text. The C backend is
[`orchestrator/features/cbackend.go`](../orchestrator/features/cbackend.go).

## The backend seam

The IR is the contract between "everything that understands Python" and
"everything that emits a target language." A backend is one interface,
declared by the use case that needs it
([`usecases/compile/compile.go`](../usecases/compile/compile.go)):

```go
type Backend interface {
    Name() string                                 // "c"
    Emit(mod domain.IRModule) (source string, err error)
}
```

Adding Rust (or LLVM, or WASM) means writing one more `Backend` over the same
`domain.IRModule`. Nothing in the parser, checker, or lowering changes. That
is the seam the whole design is organized around.

## VHCO layering

The repo follows the six-folder VHCO style in [`../.codestyle`](../.codestyle).
The golden rule: feature/use-case modules never import each other — only the
`orchestrator` imports across layers and wires concrete types together.

| Folder | Holds | Examples |
|--------|-------|----------|
| `domain/` | entities + the typed IR (no behavior, no deps) | `Source`, `IRModule`, `IRExpr` tree |
| `usecases/` | protocols a flow needs (owned by the consumer) | `compile.Backend`, `compile.ParseFn` |
| `features/` | capability structs | `parser` |
| `io/` | dumb views/viewmodels (enums → text) | `cli` view/viewmodel |
| `infra/` | adapters to the outside world | `capyengine`, `filesource` |
| `orchestrator/` | the only cross-layer importer; composes `*Impl` | `app.go`, `cbackend.go`, lowering |

Why the C backend lives in `orchestrator/features/` and not `infra/`: it
*consumes `domain`* (the IR), and the VHCO rule forbids `infra/` from
importing `domain`. The Capy engine, by contrast, is a pure string→string
adapter with no domain knowledge, so it sits in `infra/`.

## End-to-end trace

Take this program (`/tmp/ex.py`):

```python
def half(x: float) -> float:
    return x / 2

def main() -> None:
    print(half(7))
```

**Stage 1 — `go run . /tmp/ex.py`** produces the JSON AST. Note the grammar
captures expressions as *raw text* (`"x / 2"`, `"print(half(7))"`) — typing
them is the compiler's job, not the grammar's:

```json
{
  "type": "Module",
  "body": [
    { "type": "FunctionDef", "name": "half", "signature": "(x: float) -> float",
      "body": [ { "type": "Return", "value": "x / 2" } ] },
    { "type": "FunctionDef", "name": "main", "signature": "() -> None",
      "body": [ { "type": "Expr", "value": "print(half(7))" } ] }
  ]
}
```

**Stage 2 — lower + check.** Two passes over the module body:

- *Pass 1* reads every `FunctionDef` signature into a symbol table, so calls
  resolve regardless of definition order: `half: (float) -> float`,
  `main: () -> void`.
- *Pass 2* lowers each body. `"x / 2"` is tokenized and parsed to
  `Binary{Op:"/", L:Name("x"), R:IntLit("2")}`. The checker applies Python's
  rule that `/` is always float division, wrapping **both** operands in
  `Coerce → float`. `"print(half(7))"` becomes a `Call`; the argument `7`
  (int) is coerced to `float` to match `half`'s parameter.

**Stage 3 — `go run . --emit-c /tmp/ex.py`** renders C. Forward prototypes
come first (so any call order links); coercions become casts; `print` lowers
to a `printf` whose format string is derived from the argument type (`%f` for
float):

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

Compile and run: `zig cc -std=c11 /tmp/ex.py.c -lm -o ex && ./ex` → `3.500000`.
CPython prints `3.5` for the same source; the two are the same value, spelled
per each language's float convention (see
[testing-and-verification.md](testing-and-verification.md)).
