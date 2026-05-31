# The composite trapezoidal rule, kept as a lower-order baseline to contrast
# with Simpson's quadratic accuracy.

from integrand import g


def trapezoid(a: float, b: float, n: int) -> float:
    h: float = (b - a) / n
    total: float = 0.5 * (g(a) + g(b))
    i: int = 1
    while i < n:
        total = total + g(a + i * h)
        i += 1
    return total * h
