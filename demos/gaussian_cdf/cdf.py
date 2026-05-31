# The standard-normal cumulative distribution, expressed through erf:
#   Phi(x) = (1 + erf(x / sqrt(2))) / 2.

from erf import erf


def normal_cdf(x: float) -> float:
    return 0.5 * (1.0 + erf(x / 1.4142135623730951))
