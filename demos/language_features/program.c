#include <stdio.h>
#include <stdlib.h>

static long __imin(long a, long b) { return a < b ? a : b; }

static long __imax(long a, long b) { return a > b ? a : b; }
int hits = 0;

int sign(int n);
int in_unit(double x);
int is_sorted3(int a, int b, int c);
int clamp(int x, int lo, int hi);
double window(double value, double lo, double hi);
double stats(int a, int b, double c);
int truncate(double x);
void record(void);
int gcd(int a, int b);
int main(void);

int sign(int n) {
    return ((n < 0) ? (-1) : ((n > 0) ? 1 : 0));
}

int in_unit(double x) {
    return ((0.0 <= x) && (x < 1.0));
}

int is_sorted3(int a, int b, int c) {
    return ((a <= b) && (b <= c));
}

int clamp(int x, int lo, int hi) {
    return __imin(__imax(x, lo), hi);
}

double window(double value, double lo, double hi) {
    return (((lo <= value) && (value <= hi)) ? value : hi);
}

double stats(int a, int b, double c) {
    int smallest = __imin(a, b);
    int largest = __imax(__imax(a, b), 7);
    int spread = abs((a - b));
    return (((double)(((smallest + largest) + spread))) + c);
}

int truncate(double x) {
    return ((int)(x));
}

void record(void) {
    hits = (hits + 1);
}

int gcd(int a, int b) {
    int x = a;
    int y = b;
    while ((y != 0)) {
        int __unpack1_0 = y;
        int __unpack1_1 = (x % y);
        x = __unpack1_0;
        y = __unpack1_1;
    }
    return x;
}

int main(void) {
    printf("%d %d %d\n", sign((-8)), sign(0), sign(8));
    printf("%d %d\n", in_unit(0.5), in_unit(1.5));
    printf("%d %d\n", is_sorted3(1, 2, 3), is_sorted3(3, 2, 1));
    printf("%d %d %d %d\n", clamp(150, 0, 100), clamp((-5), 0, 100), clamp(42, 0, 100), clamp(42, 0, 10));
    printf("%f %f %f\n", window(0.7, 0.0, 1.0), window(2.0, 0.0, 1.0), window(0.3, 0.4, 1.0));
    printf("%f\n", stats(3, 9, 1.5));
    printf("%d %d\n", truncate(3.9), truncate((-3.9)));
    record();
    record();
    record();
    printf("%d\n", hits);
    int a = 1;
    int b = 2;
    int __unpack2_0 = b;
    int __unpack2_1 = a;
    a = __unpack2_0;
    b = __unpack2_1;
    printf("%d %d\n", a, b);
    printf("%d\n", gcd(48, 36));
    return 0;
}
