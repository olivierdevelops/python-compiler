# Map an LCG state onto a float in [0, 1).

def unit(s: int) -> float:
    return s / 65537.0
