# Modular arithmetic primitives: fast exponentiation and the modular inverse
# via the extended Euclidean algorithm.

def mod_pow(base: int, exp: int, mod: int) -> int:
    result: int = 1
    base = base % mod
    while exp > 0:
        if exp % 2 == 1:
            result = result * base % mod
        exp = exp // 2
        base = base * base % mod
    return result

# Returns x such that (a * x) % m == 1.
def mod_inverse(a: int, m: int) -> int:
    old_r: int = a
    r: int = m
    old_s: int = 1
    s: int = 0
    while r != 0:
        q: int = old_r // r
        tr: int = old_r - q * r
        old_r = r
        r = tr
        ts: int = old_s - q * s
        old_s = s
        s = ts
    if old_s < 0:
        old_s = old_s + m
    return old_s
