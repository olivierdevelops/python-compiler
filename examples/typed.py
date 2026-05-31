def fib(n: int) -> int:
    if n < 2:
        return n
    return fib(n - 1) + fib(n - 2)


def classify(x: int) -> int:
    if x < 0:
        return 0
    elif x == 0:
        return 1
    else:
        return 2


def sum_to(n: int) -> int:
    total: int = 0
    i: int = 0
    while i < n:
        total += i
        i += 1
    return total


def count_evens(n: int) -> int:
    c: int = 0
    for i in range(0, n, 2):
        c += 1
    return c


def main() -> None:
    print(fib(10))
    print(sum_to(100))
