# A single classical fourth-order Runge-Kutta step.

from field import deriv


def rk4_step(x: float, y: float, h: float) -> float:
    k1: float = deriv(x, y)
    k2: float = deriv(x + 0.5 * h, y + 0.5 * h * k1)
    k3: float = deriv(x + 0.5 * h, y + 0.5 * h * k2)
    k4: float = deriv(x + h, y + h * k3)
    return y + h * (k1 + 2.0 * k2 + 2.0 * k3 + k4) / 6.0
