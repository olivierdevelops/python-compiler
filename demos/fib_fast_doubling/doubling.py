# Fast-doubling Fibonacci: walk the bits of n from high to low, using
#   F(2k)   = F(k) * (2*F(k+1) - F(k))
#   F(2k+1) = F(k)^2 + F(k+1)^2
# Capped at n = 31 so every intermediate square stays within a 32-bit int.

def fib_fast(n: int) -> int:
    a: int = 0    # F(0)
    b: int = 1    # F(1)
    bit: int = 1
    while bit * 2 <= n:
        bit = bit * 2
    while bit > 0:
        c: int = a * (2 * b - a)      # F(2k)
        d: int = a * a + b * b        # F(2k+1)
        if n % (bit * 2) >= bit:
            a = d
            b = c + d
        else:
            a = c
            b = d
        bit = bit // 2
    return a
