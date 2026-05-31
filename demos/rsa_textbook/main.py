# Driver: derive a key from two small primes, then run encrypt/decrypt and
# sign/verify round-trips. Modulus 3233 = 61*53 keeps every product in 32-bit
# range, so the transpiled C matches CPython exactly.

from arithmetic import gcd
from keys import carmichael, private_exponent
from cipher import encrypt, decrypt, sign, verify


def main() -> None:
    p: int = 61
    q: int = 53
    n: int = p * q                       # 3233
    lambda_n: int = carmichael(p, q)
    e: int = 17
    d: int = private_exponent(e, p, q)

    print(n, lambda_n, e, d)
    print(gcd(e, lambda_n))              # 1 -> valid key

    message: int = 2024
    cipher: int = encrypt(message, e, n)
    decoded: int = decrypt(cipher, d, n)
    print(cipher, decoded)               # decoded == message

    signature: int = sign(message, d, n)
    verified: int = verify(signature, e, n)
    print(signature, verified)


main()
