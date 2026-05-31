# Numerator and denominator of the k-th convergent of sqrt(D), built from the
# partial quotients with the usual h/k recurrence. k is kept small so the
# numerators stay within a 32-bit int.

from terms import sqrt_term


def conv_num(D: int, k: int) -> int:
    h1: int = 1
    h0: int = sqrt_term(D, 0)
    j: int = 1
    while j <= k:
        a: int = sqrt_term(D, j)
        h2: int = a * h0 + h1
        h1 = h0
        h0 = h2
        j += 1
    return h0


def conv_den(D: int, k: int) -> int:
    k1: int = 0
    k0: int = 1
    j: int = 1
    while j <= k:
        a: int = sqrt_term(D, j)
        k2: int = a * k0 + k1
        k1 = k0
        k0 = k2
        j += 1
    return k0
