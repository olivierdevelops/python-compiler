# The integrand g(x) = 4 / (1 + x^2). Its integral from 0 to 1 is exactly pi,
# which makes it a clean accuracy benchmark.

def g(x: float) -> float:
    return 4.0 / (1.0 + x * x)
