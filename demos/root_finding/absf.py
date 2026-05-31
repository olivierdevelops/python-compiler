# Floating-point absolute value (there is no builtin abs in the compiled
# subset, so we define our own).

def absf(x: float) -> float:
    if x < 0.0:
        return -x
    return x
