#include <stdio.h>

static int gcdmod__inited = 0;
static int poly__inited = 0;
static int rho__inited = 0;
static int factorize__inited = 0;
static int main__inited = 0;

void gcdmod__init(void);
int gcdmod__gcd(int a, int b);
int gcdmod__absdiff(int a, int b);
void poly__init(void);
int poly__g(int x, int c, int n);
void rho__init(void);
int rho__pollard(int n);
void factorize__init(void);
int factorize__cofactor(int n, int f);
int factorize__trial_factor(int n);
void main__init(void);
void main__main(void);

void gcdmod__init(void) {
    if (gcdmod__inited) return;
    gcdmod__inited = 1;
}

int gcdmod__gcd(int a, int b) {
    int x = a;
    int y = b;
    while ((y != 0)) {
        int t = (x % y);
        x = y;
        y = t;
    }
    return x;
}

int gcdmod__absdiff(int a, int b) {
    if ((a > b)) {
        return (a - b);
    }
    return (b - a);
}

void poly__init(void) {
    if (poly__inited) return;
    poly__inited = 1;
}

int poly__g(int x, int c, int n) {
    return (((x * x) + c) % n);
}

void rho__init(void) {
    if (rho__inited) return;
    rho__inited = 1;
    gcdmod__init();
    poly__init();
}

int rho__pollard(int n) {
    if (((n % 2) == 0)) {
        return 2;
    }
    int c = 1;
    while ((c < n)) {
        int x = 2;
        int y = 2;
        int d = 1;
        while ((d == 1)) {
            x = poly__g(x, c, n);
            y = poly__g(poly__g(y, c, n), c, n);
            d = gcdmod__gcd(gcdmod__absdiff(x, y), n);
        }
        if ((d != n)) {
            return d;
        }
        c += 1;
    }
    return n;
}

void factorize__init(void) {
    if (factorize__inited) return;
    factorize__inited = 1;
}

int factorize__cofactor(int n, int f) {
    return (n / f);
}

int factorize__trial_factor(int n) {
    if (((n % 2) == 0)) {
        return 2;
    }
    int f = 3;
    while (((f * f) <= n)) {
        if (((n % f) == 0)) {
            return f;
        }
        f += 2;
    }
    return n;
}

void main__init(void) {
    if (main__inited) return;
    main__inited = 1;
    rho__init();
    factorize__init();
    main__main();
}

void main__main(void) {
    int n1 = 8051;
    int f1 = rho__pollard(n1);
    printf("%d %d %d\n", n1, f1, factorize__cofactor(n1, f1));
    int n2 = 10403;
    int f2 = rho__pollard(n2);
    printf("%d %d %d\n", n2, f2, factorize__cofactor(n2, f2));
    int n3 = 1387;
    int f3 = rho__pollard(n3);
    printf("%d %d %d\n", n3, f3, factorize__cofactor(n3, f3));
    printf("%d %d\n", factorize__trial_factor(9991), factorize__trial_factor(9973));
}

int main(void) {
    main__init();
    return 0;
}
