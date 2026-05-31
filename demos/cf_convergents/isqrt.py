# Integer square root via Newton's method; the seed value a0 of a quadratic
# surd's continued fraction.

def isqrt(n: int) -> int:
    if n < 2:
        return n
    x: int = n
    y: int = (x + 1) // 2
    while y < x:
        x = y
        y = (x + n // x) // 2
    return x
