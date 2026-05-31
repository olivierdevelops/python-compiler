# The Gauss error function via the Abramowitz & Stegun 7.1.26 rational-times-
# exponential approximation (max error ~1.5e-7).

from expf import exp_approx


def erf(x: float) -> float:
    sign: float = 1.0
    z: float = x
    if z < 0.0:
        sign = -1.0
        z = -z
    p: float = 0.3275911
    t: float = 1.0 / (1.0 + p * z)
    a1: float = 0.254829592
    a2: float = -0.284496736
    a3: float = 1.421413741
    a4: float = -1.453152027
    a5: float = 1.061405429
    poly: float = ((((a5 * t + a4) * t + a3) * t + a2) * t + a1) * t
    y: float = 1.0 - poly * exp_approx(-z * z)
    return sign * y
