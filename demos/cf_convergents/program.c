#include <stdio.h>

static int isqrt__inited = 0;
static int terms__inited = 0;
static int convergent__inited = 0;
static int evaluate__inited = 0;
static int main__inited = 0;

void isqrt__init(void);
int isqrt__isqrt(int n);
void terms__init(void);
int terms__sqrt_term(int D, int k);
void convergent__init(void);
int convergent__conv_num(int D, int k);
int convergent__conv_den(int D, int k);
void evaluate__init(void);
double evaluate__ratio(int num, int den);
double evaluate__abs_err(double approx, double actual);
void main__init(void);
void main__main(void);

void isqrt__init(void) {
    if (isqrt__inited) return;
    isqrt__inited = 1;
}

int isqrt__isqrt(int n) {
    if ((n < 2)) {
        return n;
    }
    int x = n;
    int y = ((x + 1) / 2);
    while ((y < x)) {
        x = y;
        y = ((x + (n / x)) / 2);
    }
    return x;
}

void terms__init(void) {
    if (terms__inited) return;
    terms__inited = 1;
    isqrt__init();
}

int terms__sqrt_term(int D, int k) {
    int a0 = isqrt__isqrt(D);
    if ((k == 0)) {
        return a0;
    }
    int m = 0;
    int d = 1;
    int a = a0;
    int i = 0;
    while ((i < k)) {
        m = ((d * a) - m);
        d = ((D - (m * m)) / d);
        a = ((a0 + m) / d);
        i += 1;
    }
    return a;
}

void convergent__init(void) {
    if (convergent__inited) return;
    convergent__inited = 1;
    terms__init();
}

int convergent__conv_num(int D, int k) {
    int h1 = 1;
    int h0 = terms__sqrt_term(D, 0);
    int j = 1;
    while ((j <= k)) {
        int a = terms__sqrt_term(D, j);
        int h2 = ((a * h0) + h1);
        h1 = h0;
        h0 = h2;
        j += 1;
    }
    return h0;
}

int convergent__conv_den(int D, int k) {
    int k1 = 0;
    int k0 = 1;
    int j = 1;
    while ((j <= k)) {
        int a = terms__sqrt_term(D, j);
        int k2 = ((a * k0) + k1);
        k1 = k0;
        k0 = k2;
        j += 1;
    }
    return k0;
}

void evaluate__init(void) {
    if (evaluate__inited) return;
    evaluate__inited = 1;
}

double evaluate__ratio(int num, int den) {
    return ((double)(num) / (double)(den));
}

double evaluate__abs_err(double approx, double actual) {
    double diff = (approx - actual);
    if ((diff < 0.0)) {
        return (-diff);
    }
    return diff;
}

void main__init(void) {
    if (main__inited) return;
    main__inited = 1;
    terms__init();
    convergent__init();
    evaluate__init();
    main__main();
}

void main__main(void) {
    printf("%d %d %d\n", terms__sqrt_term(2, 0), terms__sqrt_term(2, 1), terms__sqrt_term(2, 5));
    printf("%d %d\n", convergent__conv_num(2, 4), convergent__conv_den(2, 4));
    printf("%d %d\n", convergent__conv_num(2, 8), convergent__conv_den(2, 8));
    printf("%f\n", evaluate__ratio(convergent__conv_num(2, 8), convergent__conv_den(2, 8)));
    printf("%d %d\n", convergent__conv_num(3, 6), convergent__conv_den(3, 6));
    printf("%f\n", evaluate__ratio(convergent__conv_num(3, 6), convergent__conv_den(3, 6)));
}

int main(void) {
    main__init();
    return 0;
}
