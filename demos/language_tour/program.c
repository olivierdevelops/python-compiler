#include <stdio.h>
#include <math.h>

static long __ipow(long base, long exp) {
    long r = 1;
    while (exp-- > 0) r *= base;
    return r;
}

int arith(int a, int b);
double floats(double x, double y);
int powers(int base, int exp);
int between(int x, int lo, int hi);
int aug_int(void);
double aug_float(void);
int aug_pow(void);
const char* classify(int score);
int first_multiple(int limit, int k);
void noop(void);
int triangle(int n);
int fib(int n);
int is_even(int n);
int is_odd(int n);
int main(void);

int arith(int a, int b) {
    return (((a + b) - ((a * b) / 2)) + (a % b));
}

double floats(double x, double y) {
    return ((double)((x + y)) / (double)(2.0));
}

int powers(int base, int exp) {
    return __ipow(base, exp);
}

int between(int x, int lo, int hi) {
    return (((x >= lo) && (x <= hi)) && (!(x == lo)));
}

int aug_int(void) {
    int n = 100;
    n += 5;
    n -= 1;
    n *= 2;
    n /= 3;
    n %= 50;
    return n;
}

double aug_float(void) {
    double x = 10.0;
    x += 6.0;
    x -= 1.0;
    x *= 4.0;
    x /= 5.0;
    x = pow(x, 0.5);
    return x;
}

int aug_pow(void) {
    int p = 2;
    p = __ipow(p, 10);
    return p;
}

const char* classify(int score) {
    if ((score >= 90)) {
        return "A";
    } else if ((score >= 80)) {
        return "B";
    } else if ((score >= 70)) {
        return "C";
    } else {
        return "F";
    }
}

int first_multiple(int limit, int k) {
    int i = 1;
    while (1) {
        if (((i % k) != 0)) {
            i += 1;
            continue;
        }
        if ((i > limit)) {
            break;
        }
        return i;
    }
    return (-1);
}

void noop(void) {
    ;
}

int triangle(int n) {
    int total = 0;
    for (int i = 1; i < (n + 1); i += 1) {
        for (int j = 0; j < i; j += 1) {
            total += 1;
        }
    }
    return total;
}

int fib(int n) {
    if ((n < 2)) {
        return n;
    }
    return (fib((n - 1)) + fib((n - 2)));
}

int is_even(int n) {
    if ((n == 0)) {
        return 1;
    }
    return is_odd((n - 1));
}

int is_odd(int n) {
    if ((n == 0)) {
        return 0;
    }
    return is_even((n - 1));
}

int main(void) {
    noop();
    printf("%d\n", arith(7, 3));
    printf("%f\n", floats(3.0, 4.0));
    printf("%d\n", powers(2, 8));
    printf("%d\n", between(5, 1, 10));
    printf("%d\n", aug_int());
    printf("%f\n", aug_float());
    printf("%d\n", aug_pow());
    printf("%s\n", classify(85));
    printf("%d\n", first_multiple(100, 7));
    printf("%d\n", triangle(5));
    printf("%d\n", fib(10));
    printf("%d %d\n", is_even(10), is_odd(10));
    return 0;
}
