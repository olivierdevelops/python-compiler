# Driver: the famous n=27 trajectory, plus record-holding starts under 100 and
# under 1000.

from length import collatz_length
from peak import collatz_peak
from records import longest_under, max_length_under


def main() -> None:
    print(collatz_length(27), collatz_peak(27))            # 111 9232
    print(collatz_length(97), collatz_peak(97))
    print(longest_under(100), max_length_under(100))       # 97 118
    print(longest_under(1000), max_length_under(1000))     # 871 178


main()
