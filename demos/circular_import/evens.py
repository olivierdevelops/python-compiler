# Half of a mutually recursive pair. `is_even` calls `odds.is_odd`, and odds.py
# imports this module right back — a genuine import cycle (evens imports odds,
# odds imports evens). Using the `import odds` form (not `from odds import ...`)
# means the name is only *looked up* at call time, by which point both modules
# have finished initializing — so CPython tolerates the cycle. The compiler
# reproduces the same outcome statically: each module's init runs once, and the
# cross-module calls are plain C calls between already-defined functions.

import odds


def is_even(n: int) -> int:
    if n == 0:
        return 1
    return odds.is_odd(n - 1)
