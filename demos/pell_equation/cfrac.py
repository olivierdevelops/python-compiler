# Length of the period of the continued-fraction expansion of sqrt(D). The
# period closes when the partial quotient first equals 2*a0.

from isqrt import isqrt


def cf_period(D: int) -> int:
    a0: int = isqrt(D)
    if a0 * a0 == D:
        return 0
    m: int = 0
    d: int = 1
    a: int = a0
    length: int = 0
    while a != 2 * a0:
        m = d * a - m
        d = (D - m * m) // d
        a = (a0 + m) // d
        length += 1
    return length
