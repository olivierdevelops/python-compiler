# The other half of the cycle: `is_odd` calls `evens.is_even`, while evens.py
# imports this module right back. The two files import each other.

import evens


def is_odd(n: int) -> int:
    if n == 0:
        return 0
    return evens.is_even(n - 1)
