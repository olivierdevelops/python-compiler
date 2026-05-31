# Language tour: every construct the typed subset supports, in one file.
# Runs in CPython and compiles to standalone C with identical output.

# ----- arithmetic operators: + - * / // % ** -----
def arith(a: int, b: int) -> int:
    return a + b - a * b // 2 + a % b

def floats(x: float, y: float) -> float:
    return (x + y) / 2.0          # true division is always float

def powers(base: int, exp: int) -> int:
    return base ** exp            # int ** int -> __ipow

# ----- comparisons + boolean and/or/not -----
def between(x: int, lo: int, hi: int) -> bool:
    return x >= lo and x <= hi and not (x == lo)

# ----- augmented assignment on an int target: += -= *= //= %= -----
def aug_int() -> int:
    n: int = 100
    n += 5        # 105
    n -= 1        # 104
    n *= 2        # 208
    n //= 3       # 69
    n %= 50       # 19
    return n

# ----- augmented assignment on a float target: += -= *= /= **= -----
def aug_float() -> float:
    x: float = 10.0
    x += 6.0      # 16.0
    x -= 1.0      # 15.0
    x *= 4.0      # 60.0
    x /= 5.0      # 12.0
    x **= 0.5     # sqrt -> 3.4641...
    return x

def aug_pow() -> int:
    p: int = 2
    p **= 10      # 1024
    return p

# ----- control flow: if/elif/else, while, break, continue, pass, for-range -----
def classify(score: int) -> str:
    if score >= 90:
        return "A"
    elif score >= 80:
        return "B"
    elif score >= 70:
        return "C"
    else:
        return "F"

def first_multiple(limit: int, k: int) -> int:
    i: int = 1
    while True:
        if i % k != 0:
            i += 1
            continue
        if i > limit:
            break
        return i
    return -1

def noop() -> None:
    pass

def triangle(n: int) -> int:
    total: int = 0
    for i in range(1, n + 1):
        for j in range(i):
            total += 1
    return total

# ----- recursion + mutual recursion -----
def fib(n: int) -> int:
    if n < 2:
        return n
    return fib(n - 1) + fib(n - 2)

def is_even(n: int) -> bool:
    if n == 0:
        return True
    return is_odd(n - 1)

def is_odd(n: int) -> bool:
    if n == 0:
        return False
    return is_even(n - 1)

def main() -> None:
    noop()
    print(arith(7, 3))
    print(floats(3.0, 4.0))
    print(powers(2, 8))
    print(between(5, 1, 10))
    print(aug_int())
    print(aug_float())
    print(aug_pow())
    print(classify(85))
    print(first_multiple(100, 7))
    print(triangle(5))
    print(fib(10))
    print(is_even(10), is_odd(10))

main()
