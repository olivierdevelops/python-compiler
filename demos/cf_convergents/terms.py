# The k-th partial quotient a_k of the continued fraction of sqrt(D), produced
# by the standard quadratic-surd recurrence.

from isqrt import isqrt


def sqrt_term(D: int, k: int) -> int:
    a0: int = isqrt(D)
    if k == 0:
        return a0
    m: int = 0
    d: int = 1
    a: int = a0
    i: int = 0
    while i < k:
        m = d * a - m
        d = (D - m * m) // d
        a = (a0 + m) // d
        i += 1
    return a
