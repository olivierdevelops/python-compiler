# Driver: integrate y' = x - y from x=0 to x=1 and x=2 at two step sizes, and
# compare against the closed-form solution.

from integrate import integrate
from exact import exact


def main() -> None:
    print(integrate(0.0, 1.0, 0.1, 10))    # y(1), h=0.1
    print(integrate(0.0, 1.0, 0.05, 20))   # y(1), h=0.05
    print(exact(1.0))
    print(integrate(0.0, 1.0, 0.1, 20))    # y(2), h=0.1
    print(exact(2.0))


main()
