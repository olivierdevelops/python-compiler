# Draw n points in the unit square and count how many land inside the quarter
# circle x^2 + y^2 <= 1.

from lcg import next_state
from scale import unit


def inside_count(n: int, seed: int) -> int:
    s: int = seed
    count: int = 0
    i: int = 0
    while i < n:
        s = next_state(s)
        x: float = unit(s)
        s = next_state(s)
        y: float = unit(s)
        if x * x + y * y <= 1.0:
            count += 1
        i += 1
    return count
