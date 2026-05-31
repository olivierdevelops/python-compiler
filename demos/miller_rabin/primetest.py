# Deterministic Miller-Rabin for the range we exercise: the witness set
# {2, 3, 5, 7} is a proof of primality for every n below 3,215,031,751.

from witness import is_witness


def is_prime(n: int) -> bool:
    if n < 2:
        return False
    if n == 2 or n == 3:
        return True
    if n % 2 == 0:
        return False
    if is_witness(2, n):
        return False
    if is_witness(3, n):
        return False
    if is_witness(5, n):
        return False
    if is_witness(7, n):
        return False
    return True
