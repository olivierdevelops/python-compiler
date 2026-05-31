# Small integer helpers used by the primality test: absolute value and the
# 2-adic decomposition n = 2^s * d (odd d) that Miller-Rabin needs.

def absval(x: int) -> int:
    if x < 0:
        return -x
    return x


def odd_part(n: int) -> int:
    d: int = n
    while d % 2 == 0:
        d = d // 2
    return d


def two_power(n: int) -> int:
    s: int = 0
    m: int = n
    while m % 2 == 0:
        m = m // 2
        s += 1
    return s
