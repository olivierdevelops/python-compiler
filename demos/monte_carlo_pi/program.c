#include <stdio.h>

static int lcg__inited = 0;
static int scale__inited = 0;
static int sampler__inited = 0;
static int estimate__inited = 0;
static int main__inited = 0;

void lcg__init(void);
int lcg__next_state(int s);
void scale__init(void);
double scale__unit(int s);
void sampler__init(void);
int sampler__inside_count(int n, int seed);
void estimate__init(void);
double estimate__pi_estimate(int inside, int total);
void main__init(void);
void main__main(void);

void lcg__init(void) {
    if (lcg__inited) return;
    lcg__inited = 1;
}

int lcg__next_state(int s) {
    return (((75 * s) + 74) % 65537);
}

void scale__init(void) {
    if (scale__inited) return;
    scale__inited = 1;
}

double scale__unit(int s) {
    return ((double)(s) / (double)(65537.0));
}

void sampler__init(void) {
    if (sampler__inited) return;
    sampler__inited = 1;
    lcg__init();
    scale__init();
}

int sampler__inside_count(int n, int seed) {
    int s = seed;
    int count = 0;
    int i = 0;
    while ((i < n)) {
        s = lcg__next_state(s);
        double x = scale__unit(s);
        s = lcg__next_state(s);
        double y = scale__unit(s);
        if ((((x * x) + (y * y)) <= 1.0)) {
            count += 1;
        }
        i += 1;
    }
    return count;
}

void estimate__init(void) {
    if (estimate__inited) return;
    estimate__inited = 1;
}

double estimate__pi_estimate(int inside, int total) {
    return ((double)((4.0 * (double)(inside))) / (double)(total));
}

void main__init(void) {
    if (main__inited) return;
    main__inited = 1;
    sampler__init();
    estimate__init();
    main__main();
}

void main__main(void) {
    int n = 20000;
    int seed = 12345;
    int hits = sampler__inside_count(n, seed);
    printf("%d %d\n", hits, n);
    printf("%f\n", estimate__pi_estimate(hits, n));
}

int main(void) {
    main__init();
    return 0;
}
