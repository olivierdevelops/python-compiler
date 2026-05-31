# Convert an annual rate to a monthly one, plus an integer-power helper used to
# compound that rate over the life of the loan.

def monthly_rate(annual: float) -> float:
    return annual / 12.0


def pow_pos(base: float, n: int) -> float:
    result: float = 1.0
    i: int = 0
    while i < n:
        result = result * base
        i += 1
    return result
