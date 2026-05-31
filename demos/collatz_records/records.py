# Record search: the starting value below a limit with the longest stopping
# time, and that record length itself.

from length import collatz_length


def longest_under(limit: int) -> int:
    best_start: int = 1
    best_len: int = 0
    k: int = 1
    while k <= limit:
        l: int = collatz_length(k)
        if l > best_len:
            best_len = l
            best_start = k
        k += 1
    return best_start


def max_length_under(limit: int) -> int:
    best_len: int = 0
    k: int = 1
    while k <= limit:
        l: int = collatz_length(k)
        if l > best_len:
            best_len = l
        k += 1
    return best_len
