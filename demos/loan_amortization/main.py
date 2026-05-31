# Driver: a 30-year $200,000 mortgage at 6% APR. Print the monthly payment, the
# mid-term and final balances, lifetime interest, and the effective annual rate.

from rate import monthly_rate
from payment import monthly_payment
from schedule import balance_after, total_interest
from summary import effective_annual


def main() -> None:
    principal: float = 200000.0
    annual: float = 0.06
    n: int = 360
    r: float = monthly_rate(annual)

    print(monthly_payment(principal, r, n))      # ~1199.10
    print(balance_after(principal, r, n, 180))   # balance after 15 years
    print(balance_after(principal, r, n, 360))   # ~0 at term end
    print(total_interest(principal, r, n))       # lifetime interest
    print(effective_annual(r))                   # ~0.0617


main()
