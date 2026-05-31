# Driver: compare the classic and fast-doubling Fibonacci, then demonstrate the
# Lucas identity and the golden-ratio limit.

from classic import fib_iter
from doubling import fib_fast
from lucas import lucas_iter
from golden import ratio


def main() -> None:
    print(fib_iter(10), fib_iter(20), fib_iter(45))
    print(fib_fast(10), fib_fast(20), fib_fast(31))
    print(fib_iter(31), fib_fast(31))                    # equal
    print(lucas_iter(10), lucas_iter(20), lucas_iter(31))
    print(fib_iter(20), fib_iter(10) * lucas_iter(10))   # F(2n)=F(n)L(n)
    print(ratio(fib_iter(31), fib_iter(30)))             # ~1.618


main()
