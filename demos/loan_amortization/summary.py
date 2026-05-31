# The effective annual rate implied by monthly compounding:
#   EAR = (1 + r)^12 - 1.

from rate import pow_pos


def effective_annual(r: float) -> float:
    return pow_pos(1.0 + r, 12) - 1.0
