# Parse-only demo. Classes are OUTSIDE the C-compile subset (the object model
# needs a runtime), but the Capy front-end still parses them into a JSON AST.
# Run WITHOUT --emit-c to see the ClassDef / FunctionDef tree.

class Account:
    def __init__(self, balance: int) -> None:
        self.balance = balance

    def deposit(self, amount: int) -> None:
        self.balance = self.balance + amount

    def withdraw(self, amount: int) -> bool:
        if amount > self.balance:
            return False
        self.balance = self.balance - amount
        return True


class SavingsAccount(Account):
    def add_interest(self, rate: int) -> None:
        self.balance = self.balance + self.balance * rate // 100
