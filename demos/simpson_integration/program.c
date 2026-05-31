#include <stdio.h>

static int integrand__inited = 0;
static int trapezoid__inited = 0;
static int simpson__inited = 0;
static int exactval__inited = 0;
static int main__inited = 0;

void integrand__init(void);
double integrand__g(double x);
void trapezoid__init(void);
double trapezoid__trapezoid(double a, double b, int n);
void simpson__init(void);
double simpson__simpson(double a, double b, int n);
void exactval__init(void);
double exactval__pi_value(void);
void main__init(void);
void main__main(void);

void integrand__init(void) {
    if (integrand__inited) return;
    integrand__inited = 1;
}

double integrand__g(double x) {
    return ((double)(4.0) / (double)((1.0 + (x * x))));
}

void trapezoid__init(void) {
    if (trapezoid__inited) return;
    trapezoid__inited = 1;
    integrand__init();
}

double trapezoid__trapezoid(double a, double b, int n) {
    double h = ((double)((b - a)) / (double)(n));
    double total = (0.5 * (integrand__g(a) + integrand__g(b)));
    int i = 1;
    while ((i < n)) {
        total = (total + integrand__g((a + ((double)(i) * h))));
        i += 1;
    }
    return (total * h);
}

void simpson__init(void) {
    if (simpson__inited) return;
    simpson__inited = 1;
    integrand__init();
}

double simpson__simpson(double a, double b, int n) {
    double h = ((double)((b - a)) / (double)(n));
    double total = (integrand__g(a) + integrand__g(b));
    int i = 1;
    while ((i < n)) {
        double x = (a + ((double)(i) * h));
        if (((i % 2) == 1)) {
            total = (total + (4.0 * integrand__g(x)));
        } else {
            total = (total + (2.0 * integrand__g(x)));
        }
        i += 1;
    }
    return ((double)((total * h)) / (double)(3.0));
}

void exactval__init(void) {
    if (exactval__inited) return;
    exactval__inited = 1;
}

double exactval__pi_value(void) {
    return 3.141592653589793;
}

void main__init(void) {
    if (main__inited) return;
    main__inited = 1;
    trapezoid__init();
    simpson__init();
    exactval__init();
    main__main();
}

void main__main(void) {
    printf("%f\n", trapezoid__trapezoid(0.0, 1.0, 100));
    printf("%f\n", simpson__simpson(0.0, 1.0, 100));
    printf("%f\n", simpson__simpson(0.0, 1.0, 10));
    printf("%f\n", exactval__pi_value());
}

int main(void) {
    main__init();
    return 0;
}
