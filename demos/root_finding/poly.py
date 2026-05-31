# The test function f(x) = x^3 - x - 2 and its derivative. The real root is
# near 1.5213797.

def f(x: float) -> float:
    return x * x * x - x - 2.0


def fprime(x: float) -> float:
    return 3.0 * x * x - 1.0
