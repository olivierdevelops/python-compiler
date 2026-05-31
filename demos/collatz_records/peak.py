# The highest value a Collatz trajectory reaches before collapsing to 1.

from step import collatz_step


def collatz_peak(n: int) -> int:
    high: int = n
    m: int = n
    while m != 1:
        m = collatz_step(m)
        if m > high:
            high = m
    return high
