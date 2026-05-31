# Turn a rational convergent into a float and measure its absolute error
# against a reference value.

def ratio(num: int, den: int) -> float:
    return num / den


def abs_err(approx: float, actual: float) -> float:
    diff: float = approx - actual
    if diff < 0.0:
        return -diff
    return diff
