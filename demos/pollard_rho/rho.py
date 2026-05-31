# Pollard's rho with Floyd cycle detection. If the chosen constant c leads to a
# degenerate cycle (gcd == n) we simply retry with the next c.

from gcdmod import gcd, absdiff
from poly import g


def pollard(n: int) -> int:
    if n % 2 == 0:
        return 2
    c: int = 1
    while c < n:
        x: int = 2
        y: int = 2
        d: int = 1
        while d == 1:
            x = g(x, c, n)
            y = g(g(y, c, n), c, n)
            d = gcd(absdiff(x, y), n)
        if d != n:
            return d
        c += 1
    return n
