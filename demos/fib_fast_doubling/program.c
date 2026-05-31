#include <stdio.h>

static int classic__inited = 0;
static int doubling__inited = 0;
static int lucas__inited = 0;
static int golden__inited = 0;
static int main__inited = 0;

void classic__init(void);
int classic__fib_iter(int n);
void doubling__init(void);
int doubling__fib_fast(int n);
void lucas__init(void);
int lucas__lucas_iter(int n);
void golden__init(void);
double golden__ratio(int num, int den);
void main__init(void);
void main__main(void);

void classic__init(void) {
    if (classic__inited) return;
    classic__inited = 1;
}

int classic__fib_iter(int n) {
    int a = 0;
    int b = 1;
    int i = 0;
    while ((i < n)) {
        int t = (a + b);
        a = b;
        b = t;
        i += 1;
    }
    return a;
}

void doubling__init(void) {
    if (doubling__inited) return;
    doubling__inited = 1;
}

int doubling__fib_fast(int n) {
    int a = 0;
    int b = 1;
    int bit = 1;
    while (((bit * 2) <= n)) {
        bit = (bit * 2);
    }
    while ((bit > 0)) {
        int c = (a * ((2 * b) - a));
        int d = ((a * a) + (b * b));
        if (((n % (bit * 2)) >= bit)) {
            a = d;
            b = (c + d);
        } else {
            a = c;
            b = d;
        }
        bit = (bit / 2);
    }
    return a;
}

void lucas__init(void) {
    if (lucas__inited) return;
    lucas__inited = 1;
}

int lucas__lucas_iter(int n) {
    int a = 2;
    int b = 1;
    int i = 0;
    while ((i < n)) {
        int t = (a + b);
        a = b;
        b = t;
        i += 1;
    }
    return a;
}

void golden__init(void) {
    if (golden__inited) return;
    golden__inited = 1;
}

double golden__ratio(int num, int den) {
    return ((double)(num) / (double)(den));
}

void main__init(void) {
    if (main__inited) return;
    main__inited = 1;
    classic__init();
    doubling__init();
    lucas__init();
    golden__init();
    main__main();
}

void main__main(void) {
    printf("%d %d %d\n", classic__fib_iter(10), classic__fib_iter(20), classic__fib_iter(45));
    printf("%d %d %d\n", doubling__fib_fast(10), doubling__fib_fast(20), doubling__fib_fast(31));
    printf("%d %d\n", classic__fib_iter(31), doubling__fib_fast(31));
    printf("%d %d %d\n", lucas__lucas_iter(10), lucas__lucas_iter(20), lucas__lucas_iter(31));
    printf("%d %d\n", classic__fib_iter(20), (classic__fib_iter(10) * lucas__lucas_iter(10)));
    printf("%f\n", golden__ratio(classic__fib_iter(31), classic__fib_iter(30)));
}

int main(void) {
    main__init();
    return 0;
}
