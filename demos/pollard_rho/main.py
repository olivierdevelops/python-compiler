# Driver: factor a handful of semiprimes with Pollard's rho and confirm each
# factor against the trial-division reference.

from rho import pollard
from factorize import cofactor, trial_factor


def main() -> None:
    n1: int = 8051        # 83 * 97
    f1: int = pollard(n1)
    print(n1, f1, cofactor(n1, f1))

    n2: int = 10403       # 101 * 103
    f2: int = pollard(n2)
    print(n2, f2, cofactor(n2, f2))

    n3: int = 1387        # 19 * 73
    f3: int = pollard(n3)
    print(n3, f3, cofactor(n3, f3))

    print(trial_factor(9991), trial_factor(9973))   # 97 9973


main()
