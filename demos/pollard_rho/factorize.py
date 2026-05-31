# Cofactor extraction and a straightforward trial-division fallback, used to
# cross-check the factors that Pollard's rho returns.

def cofactor(n: int, f: int) -> int:
    return n // f


def trial_factor(n: int) -> int:
    if n % 2 == 0:
        return 2
    f: int = 3
    while f * f <= n:
        if n % f == 0:
            return f
        f += 2
    return n
