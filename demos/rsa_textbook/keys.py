# RSA key derivation: the Carmichael totient of n = p*q and the private
# exponent that inverts the public exponent e.

from arithmetic import lcm
from modular import mod_inverse


def carmichael(p: int, q: int) -> int:
    return lcm(p - 1, q - 1)


def private_exponent(e: int, p: int, q: int) -> int:
    return mod_inverse(e, carmichael(p, q))
