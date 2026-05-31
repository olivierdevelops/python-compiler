# Advance the RK4 step a fixed number of times to integrate from x0 to
# x0 + steps*h.

from rk4 import rk4_step


def integrate(x0: float, y0: float, h: float, steps: int) -> float:
    x: float = x0
    y: float = y0
    i: int = 0
    while i < steps:
        y = rk4_step(x, y, h)
        x = x + h
        i += 1
    return y
