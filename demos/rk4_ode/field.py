# The right-hand side of the ODE y' = x - y. With y(0) = 1 the exact solution
# is y(x) = x - 1 + 2*exp(-x), which we compare the integrator against.

def deriv(x: float, y: float) -> float:
    return x - y
