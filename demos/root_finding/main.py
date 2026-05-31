# Driver: locate the root of x^3 - x - 2 by both bisection and Newton, then
# confirm the residual is essentially zero and the two methods agree.

from poly import f
from bisection import bisect
from newton import newton
from absf import absf


def main() -> None:
    rb: float = bisect(1.0, 2.0, 50)
    rn: float = newton(1.5, 10)
    print(rb)
    print(rn)
    print(absf(f(rn)))       # ~0
    print(absf(rb - rn))     # ~0


main()
