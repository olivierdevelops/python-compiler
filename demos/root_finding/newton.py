# Newton's method: x <- x - f(x)/f'(x), which converges quadratically here.

from poly import f, fprime


def newton(x0: float, iters: int) -> float:
    x: float = x0
    i: int = 0
    while i < iters:
        x = x - f(x) / fprime(x)
        i += 1
    return x
