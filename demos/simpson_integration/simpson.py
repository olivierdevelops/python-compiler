# The composite Simpson's rule (n must be even): endpoints weight 1, odd
# interior nodes weight 4, even interior nodes weight 2, scaled by h/3.

from integrand import g


def simpson(a: float, b: float, n: int) -> float:
    h: float = (b - a) / n
    total: float = g(a) + g(b)
    i: int = 1
    while i < n:
        x: float = a + i * h
        if i % 2 == 1:
            total = total + 4.0 * g(x)
        else:
            total = total + 2.0 * g(x)
        i += 1
    return total * h / 3.0
