# Integer square root by Newton's method, plus a perfect-square test. Pell's
# equation has no nontrivial solution when D is a perfect square, so we skip
# those.

def isqrt(n: int) -> int:
    if n < 2:
        return n
    x: int = n
    y: int = (x + 1) // 2
    while y < x:
        x = y
        y = (x + n // x) // 2
    return x


def is_square(n: int) -> bool:
    r: int = isqrt(n)
    return r * r == n
