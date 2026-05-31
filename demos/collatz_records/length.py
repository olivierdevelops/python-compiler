# Total number of Collatz steps to reach 1 (the "stopping time").

from step import collatz_step


def collatz_length(n: int) -> int:
    count: int = 0
    m: int = n
    while m != 1:
        m = collatz_step(m)
        count += 1
    return count
