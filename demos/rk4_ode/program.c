#include <stdio.h>

static int field__inited = 0;
static int rk4__inited = 0;
static int integrate__inited = 0;
static int exact__inited = 0;
static int main__inited = 0;

void field__init(void);
double field__deriv(double x, double y);
void rk4__init(void);
double rk4__rk4_step(double x, double y, double h);
void integrate__init(void);
double integrate__integrate(double x0, double y0, double h, int steps);
void exact__init(void);
double exact__exp_neg(double x);
double exact__exact(double x);
void main__init(void);
void main__main(void);

void field__init(void) {
    if (field__inited) return;
    field__inited = 1;
}

double field__deriv(double x, double y) {
    return (x - y);
}

void rk4__init(void) {
    if (rk4__inited) return;
    rk4__inited = 1;
    field__init();
}

double rk4__rk4_step(double x, double y, double h) {
    double k1 = field__deriv(x, y);
    double k2 = field__deriv((x + (0.5 * h)), (y + ((0.5 * h) * k1)));
    double k3 = field__deriv((x + (0.5 * h)), (y + ((0.5 * h) * k2)));
    double k4 = field__deriv((x + h), (y + (h * k3)));
    return (y + ((double)((h * (((k1 + (2.0 * k2)) + (2.0 * k3)) + k4))) / (double)(6.0)));
}

void integrate__init(void) {
    if (integrate__inited) return;
    integrate__inited = 1;
    rk4__init();
}

double integrate__integrate(double x0, double y0, double h, int steps) {
    double x = x0;
    double y = y0;
    int i = 0;
    while ((i < steps)) {
        y = rk4__rk4_step(x, y, h);
        x = (x + h);
        i += 1;
    }
    return y;
}

void exact__init(void) {
    if (exact__inited) return;
    exact__inited = 1;
}

double exact__exp_neg(double x) {
    double term = 1.0;
    double total = 1.0;
    int k = 1;
    while ((k < 50)) {
        term = ((double)((term * x)) / (double)(k));
        total = (total + term);
        k += 1;
    }
    return ((double)(1.0) / (double)(total));
}

double exact__exact(double x) {
    return ((x - 1.0) + (2.0 * exact__exp_neg(x)));
}

void main__init(void) {
    if (main__inited) return;
    main__inited = 1;
    integrate__init();
    exact__init();
    main__main();
}

void main__main(void) {
    printf("%f\n", integrate__integrate(0.0, 1.0, 0.1, 10));
    printf("%f\n", integrate__integrate(0.0, 1.0, 0.05, 20));
    printf("%f\n", exact__exact(1.0));
    printf("%f\n", integrate__integrate(0.0, 1.0, 0.1, 20));
    printf("%f\n", exact__exact(2.0));
}

int main(void) {
    main__init();
    return 0;
}
