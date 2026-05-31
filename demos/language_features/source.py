# New language features tour: the seven additions that extend the typed
# subset — conditional expressions, chained comparisons, default and keyword
# arguments, `global`, the numeric built-ins (abs/min/max/int/float), and
# tuple unpacking. Runs in CPython and compiles to standalone C with the
# same output.

# ----- conditional (ternary) expression: A if C else B -----
def sign(n: int) -> int:
    return -1 if n < 0 else (1 if n > 0 else 0)

# ----- chained comparison: a <= b < c desugars to (a <= b) and (b < c) -----
def in_unit(x: float) -> bool:
    return 0.0 <= x < 1.0

def is_sorted3(a: int, b: int, c: int) -> bool:
    return a <= b <= c

# ----- default arguments: omitted parameters fall back to their defaults --
def clamp(x: int, lo: int = 0, hi: int = 100) -> int:
    return min(max(x, lo), hi)

# ----- keyword arguments: pass by name, in any order -----
def window(value: float, lo: float = 0.0, hi: float = 1.0) -> float:
    return value if lo <= value <= hi else hi

# ----- numeric built-ins: abs / min / max / int / float -----
def stats(a: int, b: int, c: float) -> float:
    smallest: int = min(a, b)
    largest: int = max(a, b, 7)
    spread: int = abs(a - b)
    return float(smallest + largest + spread) + c

def truncate(x: float) -> int:
    return int(x)              # toward-zero truncation, like C and CPython

# ----- `global`: rebind a module-level variable from inside a function -----
hits: int = 0

def record() -> None:
    global hits
    hits = hits + 1

# ----- tuple unpacking: simultaneous assignment, including swaps -----
def gcd(a: int, b: int) -> int:
    x: int = a
    y: int = b
    while y != 0:
        x, y = y, x % y
    return x

def main() -> None:
    print(sign(-8), sign(0), sign(8))
    print(in_unit(0.5), in_unit(1.5))
    print(is_sorted3(1, 2, 3), is_sorted3(3, 2, 1))
    print(clamp(150), clamp(-5), clamp(42), clamp(42, hi=10))
    print(window(0.7), window(2.0), window(0.3, lo=0.4))
    print(stats(3, 9, 1.5))
    print(truncate(3.9), truncate(-3.9))

    record()
    record()
    record()
    print(hits)

    a: int = 1
    b: int = 2
    a, b = b, a
    print(a, b)
    print(gcd(48, 36))

main()
