# The standard-normal probability density, phi(x) = exp(-x^2/2) / sqrt(2*pi).

from expf import exp_approx


def normal_pdf(x: float) -> float:
    c: float = 0.3989422804014327      # 1 / sqrt(2*pi)
    return c * exp_approx(-0.5 * x * x)
