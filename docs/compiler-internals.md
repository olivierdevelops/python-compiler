# Compiler internals

The interesting work happens in stage 2 (lower + type-check) and stage 3
(code generation). This document traces each component with concrete
input → output examples.

---

## 1. Expression lexer

[`expr_parse.go`](../orchestrator/usecases/expr_parse.go) · `lexExpr`

The grammar hands the compiler expressions as raw strings. `lexExpr` turns
one into a token slice. Token kinds: `tInt`, `tFloat`, `tString`, `tName`,
`tOp`, `tKeyword`, `tEOF`. It handles multi-char operators (`**`, `//`, `==`,
`!=`, `<=`, `>=`) before single-char ones, string escapes, numeric
underscores, and reserves `and/or/not/True/False/None` as keywords.

```
lexExpr(`x + 12 * 3.5 // foo("a", _b) ** 2`)
 → [Name x] [Op +] [Int 12] [Op *] [Float 3.5] [Op //]
   [Name foo] [Op (] [String a] [Op ,] [Name _b] [Op )] [Op **] [Int 2] [EOF]
```

`1_000_000` lexes to a single `Int` with text `1000000` (underscores
stripped). An unterminated string is a lex error.

---

## 2. Pratt / recursive-descent parser

[`expr_parse.go`](../orchestrator/usecases/expr_parse.go) · `parseExpr`

Precedence is encoded as a ladder of parse functions, lowest-binding first:

```
parseOr → parseAnd → parseNot → parseCmp → parseAdd → parseMul
        → parseUnary → parsePow → parsePrimary
```

Consequences, all enforced by structure (not string tricks):

| Input | Tree |
|-------|------|
| `1 + 2 * 3` | `+(1, *(2, 3))` — `*` binds tighter than `+` |
| `2 ** 3 ** 2` | `**(2, **(3, 2))` — `**` is right-associative |
| `-x ** 2` | `-( **(x, 2) )` — `**` binds tighter than unary minus, as in Python |
| `a < b and c == d` | `and(<(a,b), ==(c,d))` |
| `fib(n - 1, 2)` | `Call{fib, [-(n,1), 2]}` |

The output is an untyped `domain.IRExpr` tree (`Ty` fields empty). `None` is
rejected here — it has no value in the compile subset.

---

## 3. Type checker

[`typecheck.go`](../orchestrator/usecases/typecheck.go) · `checker.check`

The checker walks the untyped tree, sets each node's `Ty`, and **inserts
`Coerce` nodes** where Python semantics require an implicit numeric
promotion. Types: `int`, `float`, `bool`, `str`, `void`.

### Promotion rule

```go
func assignable(got, want IRType) (ok, promote bool) {
    switch {
    case got == want:                         return true, false
    case want == float && (got == int || got == bool): return true, true  // promote
    case want == int && got == bool:          return true, false  // bool is an int in C
    case want == bool && got == int:          return true, false  // truthiness
    default:                                   return false, false
    }
}
```

### Operator typing (the Python-specific bits)

| Operator | Rule | Result |
|----------|------|--------|
| `/` | **always float division** — both sides coerced to float | `float` |
| `//` | ints only (subset) | `int` |
| `%` | ints only (subset) | `int` |
| `**` | `int**int` → `int` (helper); otherwise both → float | `int` or `float` |
| `+ - *` | `balanceNumeric` promotes the int side if the other is float | `int`/`float` |
| `== != < <= > >=` | operands balanced; result is boolean | `bool` |
| `and` `or` | operands must be numeric/bool | `bool` |

**Worked example — `7 / 2`:** the checker rewrites the node to
`Binary{Op:"/", L:Coerce(7→float), R:Coerce(2→float), Ty:float}`. That single
rewrite is why `print(7 / 2)` yields `3.5`, matching Python, instead of C's
integer `3`.

**Worked example — `x + y` with `x:int, y:float`:** `balanceNumeric` wraps
`x` in `Coerce → float`; the result type is `float`.

Errors are precise and contextual:

```python
"a" + "b"     # error: operator "+" needs numbers, got str and str
```

---

## 4. AST → IR lowering

[`lower.go`](../orchestrator/usecases/lower.go) · `lowerAST`

Two passes over the module body:

- **Pass 1 — signatures + globals.** Every `FunctionDef` signature is parsed
  and registered (`ck.funcs`), and module-level annotated globals are lowered.
  Registering *all* signatures first is what makes **call order irrelevant**
  and **mutual recursion** work. Module-level `Assign` without an annotation,
  and `ClassDef`, are rejected here.
- **Pass 2 — bodies.** Each function's locals are seeded from its parameters,
  `curRet` is set, and the body is lowered statement by statement.

`lowerBlock` performs the **elif/else re-nesting**: the grammar emits `Elif`
and `Else` as flat siblings of the `If`, and `lowerBlock` folds each back into
the preceding `If`'s `Orelse`, so a chain becomes properly nested IR.

Statement lowering enforces the subset's invariants:

| Python | Becomes | Guard |
|--------|---------|-------|
| `x: int = e` | `StmtDeclare` | error if `x` already declared |
| `x = e` | `StmtAssign` | error if `x` undeclared (no inference) |
| `x += e` (and `-= *= /= //= %= **=`) | `StmtAugAssign` | target must be numeric; `//=`/`%=` require an `int` target |
| `if/while e:` | `StmtIf`/`StmtWhile` | condition must be numeric/bool |
| `for i in range(...)` | `StmtForRange` | 1–3 int bounds; else error |
| `return e` | `StmtReturn` | `e` coerced to the declared return type |

```python
def f() -> None:
    x = 1        # error: assignment to undeclared variable "x"
                 #        (add a type annotation: `x: T = ...`)
```

---

## 5. C code generation

[`cbackend.go`](../orchestrator/features/cbackend.go) · `cBackend.Emit`

`Emit` first scans the module for facilities it needs (`<math.h>` for float
`pow`, an `__ipow` helper for integer power), emits includes + helpers, then
**forward prototypes for every function**, then the bodies.

Key renderings:

- **Types:** `int`/`bool` → `int`, `float` → `double`, `str` → `const char*`.
- **`main() -> None`** is special-cased to `int main(void)` + `return 0;`
  (C requires it).
- **`Coerce{To}`** → a C cast `(double)(x)`.
- **`print`** → `printf` with a per-argument format spec joined by spaces
  plus `\n`.
- **`//`** renders as a single `/` (integer division). This is load-bearing:
  emitting the literal `//` would produce a C line comment and silently delete
  the rest of the line.
- **`**`** → `__ipow(b,e)` for ints, `pow(b,e)` for floats.
- **`and`/`or`** → `&&`/`||`.
- **Augmented assignment** mirrors the binary rules: `+= -= *= /= %=` pass
  through to the same C operator, but `//=` is rewritten to `/=` (the same
  reason `//` becomes `/` — a literal `//=` would start a C comment), and
  `**=` is expanded to `x = __ipow(x, e)` for ints / `x = pow(x, e)` for
  floats (C has no `**=`). The IR carries the target's type so the backend
  picks the right power form and `scanModule` can pull in `__ipow`/`<math.h>`.

**Worked example — mutual recursion** (`/tmp/mut.py`):

```python
def is_even(n: int) -> bool:
    if n == 0:
        return True
    return is_odd(n - 1)

def is_odd(n: int) -> bool:
    if n == 0:
        return False
    return is_even(n - 1)

def main() -> None:
    print(is_even(10))
```

emits (note the prototypes preceding the definitions, and `True`/`False` →
`1`/`0`):

```c
#include <stdio.h>

int is_even(int n);
int is_odd(int n);
int main(void);

int is_even(int n) {
    if ((n == 0)) {
        return 1;
    }
    return is_odd((n - 1));
}

int is_odd(int n) {
    if ((n == 0)) {
        return 0;
    }
    return is_even((n - 1));
}

int main(void) {
    printf("%d\n", is_even(10));
    return 0;
}
```

`cc -std=c11 … && ./a.out` → `1`. (CPython prints `True`; same value, see
[testing-and-verification.md](testing-and-verification.md) for how the
equivalence check normalizes bool/float spelling.)

---

## Where each component is tested

| Component | Test file |
|-----------|-----------|
| lexer + parser | [`expr_parse_test.go`](../orchestrator/usecases/expr_parse_test.go) |
| type checker | [`typecheck_test.go`](../orchestrator/usecases/typecheck_test.go) |
| lowering | [`lower_test.go`](../orchestrator/usecases/lower_test.go) |
| C backend | [`cbackend_test.go`](../orchestrator/features/cbackend_test.go) |
| end-to-end compile+run | [`app_test.go`](../orchestrator/app_test.go) |
