# Error demo: the subset boundary. Parameters MUST be type-annotated -- there
# is no inference. `--emit-c` rejects this with a precise diagnostic instead of
# guessing a type.

def add(a, b):
    return a + b


def main() -> None:
    print(add(1, 2))


main()
