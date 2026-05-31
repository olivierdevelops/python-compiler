# The textbook O(n) iterative Fibonacci, kept as a reference to validate the
# faster doubling routine against. Capped at n = 45 so F(n+1) < 2^31.

def fib_iter(n: int) -> int:
    a: int = 0
    b: int = 1
    i: int = 0
    while i < n:
        t: int = a + b
        a = b
        b = t
        i += 1
    return a
