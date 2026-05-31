# Walk the amortization schedule month by month: remaining balance after k
# payments, and the total interest paid over the full term.

from payment import monthly_payment


def balance_after(principal: float, r: float, n: int, k: int) -> float:
    pay: float = monthly_payment(principal, r, n)
    bal: float = principal
    i: int = 0
    while i < k:
        interest: float = bal * r
        bal = bal + interest - pay
        i += 1
    return bal


def total_interest(principal: float, r: float, n: int) -> float:
    pay: float = monthly_payment(principal, r, n)
    return pay * n - principal
