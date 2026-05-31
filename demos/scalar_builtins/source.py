# Scalar built-in functions tour: the compile-time built-ins that lower to a
# pure scalar -> scalar C expression, in keeping with the no-runtime subset.
# Covered here: abs, min, max, int, float, round, bool, len, ord, and pow
# (two-argument and three-argument / modular). Runs in CPython and compiles to
# standalone C with the same output.

# ----- pow: two-argument mirrors **, three-argument is modular over ints ----
def rsa_encrypt(message: int, e: int, n: int) -> int:
    return pow(message, e, n)            # modular exponentiation, no overflow

def hypot_like(a: float, b: float) -> float:
    return pow(a * a + b * b, 0.5)       # float power via pow()

# ----- round: one-argument, round-half-to-even (banker's rounding) ----------
def to_nearest(x: float) -> int:
    return round(x)

# ----- bool: truthiness of a scalar (nonzero number / non-empty string) -----
def both_truthy(n: int, s: str) -> bool:
    return bool(n) and bool(s)

# ----- len / ord: string length and a single character's code point ---------
def tag_score(letter: str, word: str) -> int:
    return ord(letter) + len(word)       # ord(one char) + character count

# ----- abs / min / max / int / float: the numeric built-ins -----------------
def normalize(lo: int, hi: int, raw: float) -> float:
    span: int = abs(hi - lo)
    clamped: int = min(max(int(raw), lo), hi)
    return float(clamped) / float(span)

def main() -> None:
    # textbook RSA on small primes: p=61, q=53, n=3233, e=17, d=2753
    cipher: int = rsa_encrypt(65, 17, 3233)
    print(cipher)                        # 2790
    print(rsa_encrypt(cipher, 2753, 3233))  # 65 — round-trips back

    print(pow(2, 10))                    # 1024
    print(hypot_like(3.0, 4.0))          # 5.0

    print(to_nearest(2.5), to_nearest(3.5), to_nearest(2.4))  # 2 4 2

    print(both_truthy(1, "x"), both_truthy(0, "x"), both_truthy(1, ""))

    print(tag_score("A", "Ada"))         # ord('A')=65 + len("Ada")=3 -> 68

    print(normalize(0, 100, 42.9))       # 0.42

main()
