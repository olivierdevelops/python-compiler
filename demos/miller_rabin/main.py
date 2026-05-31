# Driver: use the deterministic Miller-Rabin test to count primes and locate
# the n-th prime, then spot-check a couple of known (non-)primes.

from primetest import is_prime


def count_primes(limit: int) -> int:
    c: int = 0
    for k in range(2, limit + 1):
        if is_prime(k):
            c += 1
    return c


def nth_prime(n: int) -> int:
    found: int = 0
    k: int = 1
    while found < n:
        k += 1
        if is_prime(k):
            found += 1
    return k


def main() -> None:
    print(count_primes(100), count_primes(1000))   # 25 168
    print(is_prime(7919), is_prime(7917))           # True False
    print(nth_prime(100), nth_prime(168))           # 541 997


main()
