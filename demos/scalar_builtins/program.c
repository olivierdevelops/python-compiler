#include <stdio.h>
#include <stdlib.h>
#include <math.h>
#include <string.h>

static long __ipow(long base, long exp) {
    long r = 1;
    while (exp-- > 0) r *= base;
    return r;
}

static long __imin(long a, long b) { return a < b ? a : b; }

static long __imax(long a, long b) { return a > b ? a : b; }

static long __powmod(long base, long exp, long mod) {
    if (mod == 1) return 0;
    long r = 1 % mod;
    base %= mod;
    while (exp > 0) {
        if (exp & 1) r = (r * base) % mod;
        base = (base * base) % mod;
        exp >>= 1;
    }
    return r;
}

int rsa_encrypt(int message, int e, int n);
double hypot_like(double a, double b);
int to_nearest(double x);
int both_truthy(int n, const char* s);
int tag_score(const char* letter, const char* word);
double normalize(int lo, int hi, double raw);
int main(void);

int rsa_encrypt(int message, int e, int n) {
    return __powmod(message, e, n);
}

double hypot_like(double a, double b) {
    return pow(((a * a) + (b * b)), 0.5);
}

int to_nearest(double x) {
    return ((int)rint(x));
}

int both_truthy(int n, const char* s) {
    return (((n) != 0) && ((s)[0] != '\0'));
}

int tag_score(const char* letter, const char* word) {
    return (((int)(unsigned char)(letter)[0]) + ((int)strlen(word)));
}

double normalize(int lo, int hi, double raw) {
    int span = abs((hi - lo));
    int clamped = __imin(__imax(((int)(raw)), lo), hi);
    return ((double)(((double)(clamped))) / (double)(((double)(span))));
}

int main(void) {
    int cipher = rsa_encrypt(65, 17, 3233);
    printf("%d\n", cipher);
    printf("%d\n", rsa_encrypt(cipher, 2753, 3233));
    printf("%d\n", __ipow(2, 10));
    printf("%f\n", hypot_like(3.0, 4.0));
    printf("%d %d %d\n", to_nearest(2.5), to_nearest(3.5), to_nearest(2.4));
    printf("%d %d %d\n", both_truthy(1, "x"), both_truthy(0, "x"), both_truthy(1, ""));
    printf("%d\n", tag_score("A", "Ada"));
    printf("%f\n", normalize(0, 100, 42.9));
    return 0;
}
