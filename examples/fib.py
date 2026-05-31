import os
from collections import OrderedDict


@staticmethod
def fib(n):
    if n < 2:
        return n
    total = 0
    for i in range(n):
        total += fib(i)
    return total


class Counter(Base):
    count = 0

    def bump(self, by):
        try:
            self.count += by
        except TypeError as e:
            print(e)
        finally:
            return self.count


with open("out.txt") as fh:
    fh.write("done")

print(fib(10))
