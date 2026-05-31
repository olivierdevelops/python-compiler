# Parse-only demo. Imports, decorators, and try/except/finally are tolerated
# by the front-end (so real files parse) but are OUTSIDE the C-compile subset.
# Run WITHOUT --emit-c to see the AST.

import math
from os import path


# def memoize(fn):
#     return fn


# @memoize
def safe_divide(a: int, b: int) -> int:
    try:
        return a // b
    except ZeroDivisionError:
        return 0
    finally:
        path.exists("/tmp")
