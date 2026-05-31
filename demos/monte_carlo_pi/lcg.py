# A small linear congruential generator. The modulus (65537, prime) and
# multiplier (75) are tiny on purpose: 75 * state never overflows a 32-bit int,
# so the pseudo-random stream is bit-identical in CPython and the compiled C.

def next_state(s: int) -> int:
    return (75 * s + 74) % 65537
