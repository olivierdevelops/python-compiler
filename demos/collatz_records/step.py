# One Collatz step: halve an even number, or 3n+1 an odd one. Starting values
# stay under 10,000 so the 3n+1 peaks never overflow a 32-bit int.

def collatz_step(n: int) -> int:
    if n % 2 == 0:
        return n // 2
    return 3 * n + 1
