# A single Miller-Rabin witness test: returns True when base `a` *proves* that
# `n` is composite, False when `a` is a (possibly lying) non-witness.

from modular import mod_pow
from numbers import odd_part, two_power


def is_witness(a: int, n: int) -> bool:
    if a % n == 0:
        return False
    d: int = odd_part(n - 1)
    s: int = two_power(n - 1)
    x: int = mod_pow(a, d, n)
    if x == 1 or x == n - 1:
        return False
    r: int = 1
    while r < s:
        x = x * x % n
        if x == n - 1:
            return False
        r += 1
    return True
