# Driver for the circular-import demo. The entry module imports both halves of
# the cycle and exercises the mutual recursion. CPython and the compiled C
# binary agree: parity by ping-ponging between two modules that import each
# other.

import evens
import odds


def main() -> None:
    print(evens.is_even(0), evens.is_even(1), evens.is_even(10), evens.is_even(7))
    print(odds.is_odd(0), odds.is_odd(1), odds.is_odd(10), odds.is_odd(7))


main()
