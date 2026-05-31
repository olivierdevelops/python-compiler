#include <stdio.h>

static int expf__inited = 0;
static int erf__inited = 0;
static int pdf__inited = 0;
static int cdf__inited = 0;
static int main__inited = 0;

void expf__init(void);
double expf__exp_pos(double z);
double expf__exp_approx(double z);
void erf__init(void);
double erf__erf(double x);
void pdf__init(void);
double pdf__normal_pdf(double x);
void cdf__init(void);
double cdf__normal_cdf(double x);
void main__init(void);
void main__main(void);

void expf__init(void) {
    if (expf__inited) return;
    expf__inited = 1;
}

double expf__exp_pos(double z) {
    double term = 1.0;
    double total = 1.0;
    int k = 1;
    while ((k < 60)) {
        term = ((double)((term * z)) / (double)(k));
        total = (total + term);
        k += 1;
    }
    return total;
}

double expf__exp_approx(double z) {
    if ((z < 0.0)) {
        return ((double)(1.0) / (double)(expf__exp_pos((-z))));
    }
    return expf__exp_pos(z);
}

void erf__init(void) {
    if (erf__inited) return;
    erf__inited = 1;
    expf__init();
}

double erf__erf(double x) {
    double sign = 1.0;
    double z = x;
    if ((z < 0.0)) {
        sign = (-1.0);
        z = (-z);
    }
    double p = 0.3275911;
    double t = ((double)(1.0) / (double)((1.0 + (p * z))));
    double a1 = 0.254829592;
    double a2 = (-0.284496736);
    double a3 = 1.421413741;
    double a4 = (-1.453152027);
    double a5 = 1.061405429;
    double poly = (((((((((a5 * t) + a4) * t) + a3) * t) + a2) * t) + a1) * t);
    double y = (1.0 - (poly * expf__exp_approx(((-z) * z))));
    return (sign * y);
}

void pdf__init(void) {
    if (pdf__inited) return;
    pdf__inited = 1;
    expf__init();
}

double pdf__normal_pdf(double x) {
    double c = 0.3989422804014327;
    return (c * expf__exp_approx((((-0.5) * x) * x)));
}

void cdf__init(void) {
    if (cdf__inited) return;
    cdf__inited = 1;
    erf__init();
}

double cdf__normal_cdf(double x) {
    return (0.5 * (1.0 + erf__erf(((double)(x) / (double)(1.4142135623730951)))));
}

void main__init(void) {
    if (main__inited) return;
    main__inited = 1;
    erf__init();
    pdf__init();
    cdf__init();
    main__main();
}

void main__main(void) {
    printf("%f %f %f\n", erf__erf(0.0), erf__erf(1.0), erf__erf(2.0));
    printf("%f %f\n", pdf__normal_pdf(0.0), pdf__normal_pdf(1.0));
    printf("%f %f %f\n", cdf__normal_cdf(0.0), cdf__normal_cdf(1.0), cdf__normal_cdf(1.96));
    printf("%f\n", cdf__normal_cdf((-1.0)));
}

int main(void) {
    main__init();
    return 0;
}
