# The RSA operations themselves: every one is a single modular exponentiation.
# Encryption/decryption and signing/verification are inverse pairs.

from modular import mod_pow


def encrypt(message: int, e: int, n: int) -> int:
    return mod_pow(message, e, n)


def decrypt(cipher: int, d: int, n: int) -> int:
    return mod_pow(cipher, d, n)


def sign(message: int, d: int, n: int) -> int:
    return mod_pow(message, d, n)


def verify(signature: int, e: int, n: int) -> int:
    return mod_pow(signature, e, n)
