# Euclid's gcd plus an absolute-difference helper. Pollard's rho leans on gcd
# to pull a factor out of the cycle it discovers.

def gcd(a: int, b: int) -> int:
    x: int = a
    y: int = b
    while y != 0:
        t: int = x % y
        x = y
        y = t
    return x


def absdiff(a: int, b: int) -> int:
    if a > b:
        return a - b
    return b - a
