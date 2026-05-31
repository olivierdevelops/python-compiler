# Driver: error function, normal density, and normal CDF at a few points,
# including the 1.96 two-sigma quantile (~0.975).

from erf import erf
from pdf import normal_pdf
from cdf import normal_cdf


def main() -> None:
    print(erf(0.0), erf(1.0), erf(2.0))
    print(normal_pdf(0.0), normal_pdf(1.0))
    print(normal_cdf(0.0), normal_cdf(1.0), normal_cdf(1.96))
    print(normal_cdf(-1.0))


main()
