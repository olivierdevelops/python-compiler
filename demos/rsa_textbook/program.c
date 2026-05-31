#include <stdio.h>

static int arithmetic__inited = 0;
static int modular__inited = 0;
static int keys__inited = 0;
static int cipher__inited = 0;
static int main__inited = 0;

void arithmetic__init(void);
int arithmetic__gcd(int a, int b);
int arithmetic__lcm(int a, int b);
void modular__init(void);
int modular__mod_pow(int base, int exp, int mod);
int modular__mod_inverse(int a, int m);
void keys__init(void);
int keys__carmichael(int p, int q);
int keys__private_exponent(int e, int p, int q);
void cipher__init(void);
int cipher__encrypt(int message, int e, int n);
int cipher__decrypt(int cipher, int d, int n);
int cipher__sign(int message, int d, int n);
int cipher__verify(int signature, int e, int n);
void main__init(void);
void main__main(void);

void arithmetic__init(void) {
    if (arithmetic__inited) return;
    arithmetic__inited = 1;
}

int arithmetic__gcd(int a, int b) {
    while ((b != 0)) {
        int t = (a % b);
        a = b;
        b = t;
    }
    return a;
}

int arithmetic__lcm(int a, int b) {
    return ((a / arithmetic__gcd(a, b)) * b);
}

void modular__init(void) {
    if (modular__inited) return;
    modular__inited = 1;
}

int modular__mod_pow(int base, int exp, int mod) {
    int result = 1;
    base = (base % mod);
    while ((exp > 0)) {
        if (((exp % 2) == 1)) {
            result = ((result * base) % mod);
        }
        exp = (exp / 2);
        base = ((base * base) % mod);
    }
    return result;
}

int modular__mod_inverse(int a, int m) {
    int old_r = a;
    int r = m;
    int old_s = 1;
    int s = 0;
    while ((r != 0)) {
        int q = (old_r / r);
        int tr = (old_r - (q * r));
        old_r = r;
        r = tr;
        int ts = (old_s - (q * s));
        old_s = s;
        s = ts;
    }
    if ((old_s < 0)) {
        old_s = (old_s + m);
    }
    return old_s;
}

void keys__init(void) {
    if (keys__inited) return;
    keys__inited = 1;
    arithmetic__init();
    modular__init();
}

int keys__carmichael(int p, int q) {
    return arithmetic__lcm((p - 1), (q - 1));
}

int keys__private_exponent(int e, int p, int q) {
    return modular__mod_inverse(e, keys__carmichael(p, q));
}

void cipher__init(void) {
    if (cipher__inited) return;
    cipher__inited = 1;
    modular__init();
}

int cipher__encrypt(int message, int e, int n) {
    return modular__mod_pow(message, e, n);
}

int cipher__decrypt(int cipher, int d, int n) {
    return modular__mod_pow(cipher, d, n);
}

int cipher__sign(int message, int d, int n) {
    return modular__mod_pow(message, d, n);
}

int cipher__verify(int signature, int e, int n) {
    return modular__mod_pow(signature, e, n);
}

void main__init(void) {
    if (main__inited) return;
    main__inited = 1;
    arithmetic__init();
    keys__init();
    cipher__init();
    main__main();
}

void main__main(void) {
    int p = 61;
    int q = 53;
    int n = (p * q);
    int lambda_n = keys__carmichael(p, q);
    int e = 17;
    int d = keys__private_exponent(e, p, q);
    printf("%d %d %d %d\n", n, lambda_n, e, d);
    printf("%d\n", arithmetic__gcd(e, lambda_n));
    int message = 2024;
    int cipher = cipher__encrypt(message, e, n);
    int decoded = cipher__decrypt(cipher, d, n);
    printf("%d %d\n", cipher, decoded);
    int signature = cipher__sign(message, d, n);
    int verified = cipher__verify(signature, e, n);
    printf("%d %d\n", signature, verified);
}

int main(void) {
    main__init();
    return 0;
}
