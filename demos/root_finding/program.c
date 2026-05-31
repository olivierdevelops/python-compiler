#include <stdio.h>

static int poly__inited = 0;
static int bisection__inited = 0;
static int newton__inited = 0;
static int absf__inited = 0;
static int main__inited = 0;

void poly__init(void);
double poly__f(double x);
double poly__fprime(double x);
void bisection__init(void);
double bisection__bisect(double lo, double hi, int iters);
void newton__init(void);
double newton__newton(double x0, int iters);
void absf__init(void);
double absf__absf(double x);
void main__init(void);
void main__main(void);

void poly__init(void) {
    if (poly__inited) return;
    poly__inited = 1;
}

double poly__f(double x) {
    return ((((x * x) * x) - x) - 2.0);
}

double poly__fprime(double x) {
    return (((3.0 * x) * x) - 1.0);
}

void bisection__init(void) {
    if (bisection__inited) return;
    bisection__inited = 1;
    poly__init();
}

double bisection__bisect(double lo, double hi, int iters) {
    double a = lo;
    double b = hi;
    int i = 0;
    while ((i < iters)) {
        double mid = ((double)((a + b)) / (double)(2.0));
        if (((poly__f(a) * poly__f(mid)) <= 0.0)) {
            b = mid;
        } else {
            a = mid;
        }
        i += 1;
    }
    return ((double)((a + b)) / (double)(2.0));
}

void newton__init(void) {
    if (newton__inited) return;
    newton__inited = 1;
    poly__init();
}

double newton__newton(double x0, int iters) {
    double x = x0;
    int i = 0;
    while ((i < iters)) {
        x = (x - ((double)(poly__f(x)) / (double)(poly__fprime(x))));
        i += 1;
    }
    return x;
}

void absf__init(void) {
    if (absf__inited) return;
    absf__inited = 1;
}

double absf__absf(double x) {
    if ((x < 0.0)) {
        return (-x);
    }
    return x;
}

void main__init(void) {
    if (main__inited) return;
    main__inited = 1;
    poly__init();
    bisection__init();
    newton__init();
    absf__init();
    main__main();
}

void main__main(void) {
    double rb = bisection__bisect(1.0, 2.0, 50);
    double rn = newton__newton(1.5, 10);
    printf("%f\n", rb);
    printf("%f\n", rn);
    printf("%f\n", absf__absf(poly__f(rn)));
    printf("%f\n", absf__absf((rb - rn)));
}

int main(void) {
    main__init();
    return 0;
}
