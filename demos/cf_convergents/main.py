# Driver: partial quotients and convergents of sqrt(2) and sqrt(3), with the
# float value of each rational approximation.

from terms import sqrt_term
from convergent import conv_num, conv_den
from evaluate import ratio


def main() -> None:
    print(sqrt_term(2, 0), sqrt_term(2, 1), sqrt_term(2, 5))   # 1 2 2
    print(conv_num(2, 4), conv_den(2, 4))                       # 41 29
    print(conv_num(2, 8), conv_den(2, 8))                       # 1393 985
    print(ratio(conv_num(2, 8), conv_den(2, 8)))                # ~1.41421356
    print(conv_num(3, 6), conv_den(3, 6))
    print(ratio(conv_num(3, 6), conv_den(3, 6)))                # ~1.7320508


main()
