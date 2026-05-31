# Integer arithmetic helpers shared across the RSA package.

def gcd(a: int, b: int) -> int:
    while b != 0:
        t: int = a % b
        a = b
        b = t
    return a

def lcm(a: int, b: int) -> int:
    return a // gcd(a, b) * b
