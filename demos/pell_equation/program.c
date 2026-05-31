#include <stdio.h>

static int isqrt__inited = 0;
static int cfrac__inited = 0;
static int pell__inited = 0;
static int check__inited = 0;
static int main__inited = 0;

void isqrt__init(void);
int isqrt__isqrt(int n);
int isqrt__is_square(int n);
void cfrac__init(void);
int cfrac__cf_period(int D);
void pell__init(void);
int pell__target_index(int D);
int pell__pell_x(int D);
int pell__pell_y(int D);
void check__init(void);
int check__verify_pell(int D, int x, int y);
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

int isqrt__is_square(int n) {
    int r = isqrt__isqrt(n);
    return ((r * r) == n);
}

void cfrac__init(void) {
    if (cfrac__inited) return;
    cfrac__inited = 1;
    isqrt__init();
}

int cfrac__cf_period(int D) {
    int a0 = isqrt__isqrt(D);
    if (((a0 * a0) == D)) {
        return 0;
    }
    int m = 0;
    int d = 1;
    int a = a0;
    int length = 0;
    while ((a != (2 * a0))) {
        m = ((d * a) - m);
        d = ((D - (m * m)) / d);
        a = ((a0 + m) / d);
        length += 1;
    }
    return length;
}

void pell__init(void) {
    if (pell__inited) return;
    pell__inited = 1;
    isqrt__init();
    cfrac__init();
}

int pell__target_index(int D) {
    int r = cfrac__cf_period(D);
    if (((r % 2) == 0)) {
        return (r - 1);
    }
    return ((2 * r) - 1);
}

int pell__pell_x(int D) {
    int k = pell__target_index(D);
    int a0 = isqrt__isqrt(D);
    int m = 0;
    int d = 1;
    int a = a0;
    int num1 = 1;
    int num = a0;
    int i = 0;
    while ((i < k)) {
        m = ((d * a) - m);
        d = ((D - (m * m)) / d);
        a = ((a0 + m) / d);
        int num2 = ((a * num) + num1);
        num1 = num;
        num = num2;
        i += 1;
    }
    return num;
}

int pell__pell_y(int D) {
    int k = pell__target_index(D);
    int a0 = isqrt__isqrt(D);
    int m = 0;
    int d = 1;
    int a = a0;
    int den1 = 0;
    int den = 1;
    int i = 0;
    while ((i < k)) {
        m = ((d * a) - m);
        d = ((D - (m * m)) / d);
        a = ((a0 + m) / d);
        int den2 = ((a * den) + den1);
        den1 = den;
        den = den2;
        i += 1;
    }
    return den;
}

void check__init(void) {
    if (check__inited) return;
    check__inited = 1;
}

int check__verify_pell(int D, int x, int y) {
    return (((x * x) - ((D * y) * y)) == 1);
}

void main__init(void) {
    if (main__inited) return;
    main__inited = 1;
    isqrt__init();
    cfrac__init();
    pell__init();
    check__init();
    main__main();
}

void main__main(void) {
    printf("%d %d\n", isqrt__isqrt(1000000), isqrt__is_square(1000000));
    printf("%d %d\n", cfrac__cf_period(7), cfrac__cf_period(13));
    printf("%d %d\n", pell__pell_x(2), pell__pell_y(2));
    printf("%d %d\n", pell__pell_x(13), pell__pell_y(13));
    printf("%d %d\n", pell__pell_x(61), pell__pell_y(61));
    printf("%d\n", check__verify_pell(13, pell__pell_x(13), pell__pell_y(13)));
}

int main(void) {
    main__init();
    return 0;
}
