# exp(x) by Taylor series. For negative arguments we reciprocate the positive
# expansion to avoid catastrophic cancellation, so the same code path runs in
# CPython and the compiled C with identical rounding.

def exp_pos(z: float) -> float:
    term: float = 1.0
    total: float = 1.0
    k: int = 1
    while k < 60:
        term = term * z / k
        total = total + term
        k += 1
    return total


def exp_approx(z: float) -> float:
    if z < 0.0:
        return 1.0 / exp_pos(-z)
    return exp_pos(z)
