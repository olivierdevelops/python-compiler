# Driver: continued-fraction periods and fundamental Pell solutions, including
# the famously large case D = 61.

from isqrt import isqrt, is_square
from cfrac import cf_period
from pell import pell_x, pell_y
from check import verify_pell


def main() -> None:
    print(isqrt(1000000), is_square(1000000))       # 1000 True
    print(cf_period(7), cf_period(13))               # 4 5
    print(pell_x(2), pell_y(2))                      # 3 2
    print(pell_x(13), pell_y(13))                    # 649 180
    print(pell_x(61), pell_y(61))                    # 1766319049 226153980
    print(verify_pell(13, pell_x(13), pell_y(13)))   # True


main()
