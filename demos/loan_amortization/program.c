#include <stdio.h>

static int rate__inited = 0;
static int payment__inited = 0;
static int schedule__inited = 0;
static int summary__inited = 0;
static int main__inited = 0;

void rate__init(void);
double rate__monthly_rate(double annual);
double rate__pow_pos(double base, int n);
void payment__init(void);
double payment__monthly_payment(double principal, double r, int n);
void schedule__init(void);
double schedule__balance_after(double principal, double r, int n, int k);
double schedule__total_interest(double principal, double r, int n);
void summary__init(void);
double summary__effective_annual(double r);
void main__init(void);
void main__main(void);

void rate__init(void) {
    if (rate__inited) return;
    rate__inited = 1;
}

double rate__monthly_rate(double annual) {
    return ((double)(annual) / (double)(12.0));
}

double rate__pow_pos(double base, int n) {
    double result = 1.0;
    int i = 0;
    while ((i < n)) {
        result = (result * base);
        i += 1;
    }
    return result;
}

void payment__init(void) {
    if (payment__inited) return;
    payment__inited = 1;
    rate__init();
}

double payment__monthly_payment(double principal, double r, int n) {
    double factor = rate__pow_pos((1.0 + r), n);
    return ((double)(((principal * r) * factor)) / (double)((factor - 1.0)));
}

void schedule__init(void) {
    if (schedule__inited) return;
    schedule__inited = 1;
    payment__init();
}

double schedule__balance_after(double principal, double r, int n, int k) {
    double pay = payment__monthly_payment(principal, r, n);
    double bal = principal;
    int i = 0;
    while ((i < k)) {
        double interest = (bal * r);
        bal = ((bal + interest) - pay);
        i += 1;
    }
    return bal;
}

double schedule__total_interest(double principal, double r, int n) {
    double pay = payment__monthly_payment(principal, r, n);
    return ((pay * (double)(n)) - principal);
}

void summary__init(void) {
    if (summary__inited) return;
    summary__inited = 1;
    rate__init();
}

double summary__effective_annual(double r) {
    return (rate__pow_pos((1.0 + r), 12) - 1.0);
}

void main__init(void) {
    if (main__inited) return;
    main__inited = 1;
    rate__init();
    payment__init();
    schedule__init();
    summary__init();
    main__main();
}

void main__main(void) {
    double principal = 200000.0;
    double annual = 0.06;
    int n = 360;
    double r = rate__monthly_rate(annual);
    printf("%f\n", payment__monthly_payment(principal, r, n));
    printf("%f\n", schedule__balance_after(principal, r, n, 180));
    printf("%f\n", schedule__balance_after(principal, r, n, 360));
    printf("%f\n", schedule__total_interest(principal, r, n));
    printf("%f\n", summary__effective_annual(r));
}

int main(void) {
    main__init();
    return 0;
}
