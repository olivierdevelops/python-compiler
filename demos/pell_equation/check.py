# Verify a candidate (x, y) actually solves x^2 - D*y^2 = 1. Only safe for
# small D where x^2 stays within a 32-bit int.

def verify_pell(D: int, x: int, y: int) -> bool:
    return x * x - D * y * y == 1
