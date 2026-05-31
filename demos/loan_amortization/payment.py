# The fixed monthly payment for a fully amortizing loan:
#   pay = P * r * (1+r)^n / ((1+r)^n - 1).

from rate import pow_pos


def monthly_payment(principal: float, r: float, n: int) -> float:
    factor: float = pow_pos(1.0 + r, n)
    return principal * r * factor / (factor - 1.0)
