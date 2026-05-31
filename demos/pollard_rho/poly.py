# The pseudo-random iteration function g(x) = (x^2 + c) mod n that drives the
# rho cycle. n stays below 46340 so x*x never overflows a 32-bit int.

def g(x: int, c: int, n: int) -> int:
    return (x * x + c) % n
