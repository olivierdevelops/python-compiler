# Bisection: repeatedly halve a sign-changing bracket [lo, hi] around the root.

from poly import f


def bisect(lo: float, hi: float, iters: int) -> float:
    a: float = lo
    b: float = hi
    i: int = 0
    while i < iters:
        mid: float = (a + b) / 2.0
        if f(a) * f(mid) <= 0.0:
            b = mid
        else:
            a = mid
        i += 1
    return (a + b) / 2.0
