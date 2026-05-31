# Fundamental solution of x^2 - D*y^2 = 1 from the continued fraction of
# sqrt(D). The convergent p_{r-1}/q_{r-1} solves "= 1" when the period r is
# even; when r is odd we take index 2r-1. We compute the convergent only up to
# that index, so no value ever exceeds the true x (which fits in 32 bits, even
# for D = 61).

from isqrt import isqrt
from cfrac import cf_period


def target_index(D: int) -> int:
    r: int = cf_period(D)
    if r % 2 == 0:
        return r - 1
    return 2 * r - 1


def pell_x(D: int) -> int:
    k: int = target_index(D)
    a0: int = isqrt(D)
    m: int = 0
    d: int = 1
    a: int = a0
    num1: int = 1
    num: int = a0
    i: int = 0
    while i < k:
        m = d * a - m
        d = (D - m * m) // d
        a = (a0 + m) // d
        num2: int = a * num + num1
        num1 = num
        num = num2
        i += 1
    return num


def pell_y(D: int) -> int:
    k: int = target_index(D)
    a0: int = isqrt(D)
    m: int = 0
    d: int = 1
    a: int = a0
    den1: int = 0
    den: int = 1
    i: int = 0
    while i < k:
        m = d * a - m
        d = (D - m * m) // d
        a = (a0 + m) // d
        den2: int = a * den + den1
        den1 = den
        den = den2
        i += 1
    return den
