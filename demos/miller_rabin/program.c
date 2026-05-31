#include <stdio.h>

static int modular__inited = 0;
static int numbers__inited = 0;
static int witness__inited = 0;
static int primetest__inited = 0;
static int main__inited = 0;

void modular__init(void);
int modular__mod_pow(int base, int exp, int mod);
void numbers__init(void);
int numbers__absval(int x);
int numbers__odd_part(int n);
int numbers__two_power(int n);
void witness__init(void);
int witness__is_witness(int a, int n);
void primetest__init(void);
int primetest__is_prime(int n);
void main__init(void);
int main__count_primes(int limit);
int main__nth_prime(int n);
void main__main(void);

void modular__init(void) {
    if (modular__inited) return;
    modular__inited = 1;
}

int modular__mod_pow(int base, int exp, int mod) {
    int result = 1;
    int b = (base % mod);
    int e = exp;
    while ((e > 0)) {
        if (((e % 2) == 1)) {
            result = ((result * b) % mod);
        }
        e = (e / 2);
        b = ((b * b) % mod);
    }
    return result;
}

void numbers__init(void) {
    if (numbers__inited) return;
    numbers__inited = 1;
}

int numbers__absval(int x) {
    if ((x < 0)) {
        return (-x);
    }
    return x;
}

int numbers__odd_part(int n) {
    int d = n;
    while (((d % 2) == 0)) {
        d = (d / 2);
    }
    return d;
}

int numbers__two_power(int n) {
    int s = 0;
    int m = n;
    while (((m % 2) == 0)) {
        m = (m / 2);
        s += 1;
    }
    return s;
}

void witness__init(void) {
    if (witness__inited) return;
    witness__inited = 1;
    modular__init();
    numbers__init();
}

int witness__is_witness(int a, int n) {
    if (((a % n) == 0)) {
        return 0;
    }
    int d = numbers__odd_part((n - 1));
    int s = numbers__two_power((n - 1));
    int x = modular__mod_pow(a, d, n);
    if (((x == 1) || (x == (n - 1)))) {
        return 0;
    }
    int r = 1;
    while ((r < s)) {
        x = ((x * x) % n);
        if ((x == (n - 1))) {
            return 0;
        }
        r += 1;
    }
    return 1;
}

void primetest__init(void) {
    if (primetest__inited) return;
    primetest__inited = 1;
    witness__init();
}

int primetest__is_prime(int n) {
    if ((n < 2)) {
        return 0;
    }
    if (((n == 2) || (n == 3))) {
        return 1;
    }
    if (((n % 2) == 0)) {
        return 0;
    }
    if (witness__is_witness(2, n)) {
        return 0;
    }
    if (witness__is_witness(3, n)) {
        return 0;
    }
    if (witness__is_witness(5, n)) {
        return 0;
    }
    if (witness__is_witness(7, n)) {
        return 0;
    }
    return 1;
}

void main__init(void) {
    if (main__inited) return;
    main__inited = 1;
    primetest__init();
    main__main();
}

int main__count_primes(int limit) {
    int c = 0;
    for (int k = 2; k < (limit + 1); k += 1) {
        if (primetest__is_prime(k)) {
            c += 1;
        }
    }
    return c;
}

int main__nth_prime(int n) {
    int found = 0;
    int k = 1;
    while ((found < n)) {
        k += 1;
        if (primetest__is_prime(k)) {
            found += 1;
        }
    }
    return k;
}

void main__main(void) {
    printf("%d %d\n", main__count_primes(100), main__count_primes(1000));
    printf("%d %d\n", primetest__is_prime(7919), primetest__is_prime(7917));
    printf("%d %d\n", main__nth_prime(100), main__nth_prime(168));
}

int main(void) {
    main__init();
    return 0;
}
