# Lucas numbers L(n) share Fibonacci's recurrence with seeds 2, 1. They give a
# cheap check via the identity F(2n) = F(n) * L(n).

def lucas_iter(n: int) -> int:
    a: int = 2
    b: int = 1
    i: int = 0
    while i < n:
        t: int = a + b
        a = b
        b = t
        i += 1
    return a
