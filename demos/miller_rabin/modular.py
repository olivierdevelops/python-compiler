# Fast modular exponentiation by repeated squaring. Inputs stay small enough
# (n < 46340) that every product fits in a signed 32-bit int, so the compiled
# C matches CPython exactly.

def mod_pow(base: int, exp: int, mod: int) -> int:
    result: int = 1
    b: int = base % mod
    e: int = exp
    while e > 0:
        if e % 2 == 1:
            result = result * b % mod
        e = e // 2
        b = b * b % mod
    return result
