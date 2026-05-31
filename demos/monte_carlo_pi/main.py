# Driver: a fully deterministic Monte Carlo estimate of pi. Because the RNG is
# reproducible, CPython and the compiled C agree on the exact hit count.

from sampler import inside_count
from estimate import pi_estimate


def main() -> None:
    n: int = 20000
    seed: int = 12345
    hits: int = inside_count(n, seed)
    print(hits, n)
    print(pi_estimate(hits, n))


main()
