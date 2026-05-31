# Closed-form solution y(x) = x - 1 + 2*exp(-x), with exp(-x) from a Taylor
# series so the reference runs identically in CPython and the compiled C.

def exp_neg(x: float) -> float:
    term: float = 1.0
    total: float = 1.0
    k: int = 1
    while k < 50:
        term = term * x / k
        total = total + term
        k += 1
    return 1.0 / total


def exact(x: float) -> float:
    return x - 1.0 + 2.0 * exp_neg(x)
