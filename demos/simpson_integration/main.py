# Driver: integrate 4/(1+x^2) over [0,1] (which equals pi) with the trapezoidal
# and Simpson rules, and show how quickly Simpson converges.

from trapezoid import trapezoid
from simpson import simpson
from exactval import pi_value


def main() -> None:
    print(trapezoid(0.0, 1.0, 100))   # ~pi, first order
    print(simpson(0.0, 1.0, 100))     # ~pi, fourth order
    print(simpson(0.0, 1.0, 10))      # already very close
    print(pi_value())


main()
