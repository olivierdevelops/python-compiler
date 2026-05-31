#include <stdio.h>

static int step__inited = 0;
static int length__inited = 0;
static int peak__inited = 0;
static int records__inited = 0;
static int main__inited = 0;

void step__init(void);
int step__collatz_step(int n);
void length__init(void);
int length__collatz_length(int n);
void peak__init(void);
int peak__collatz_peak(int n);
void records__init(void);
int records__longest_under(int limit);
int records__max_length_under(int limit);
void main__init(void);
void main__main(void);

void step__init(void) {
    if (step__inited) return;
    step__inited = 1;
}

int step__collatz_step(int n) {
    if (((n % 2) == 0)) {
        return (n / 2);
    }
    return ((3 * n) + 1);
}

void length__init(void) {
    if (length__inited) return;
    length__inited = 1;
    step__init();
}

int length__collatz_length(int n) {
    int count = 0;
    int m = n;
    while ((m != 1)) {
        m = step__collatz_step(m);
        count += 1;
    }
    return count;
}

void peak__init(void) {
    if (peak__inited) return;
    peak__inited = 1;
    step__init();
}

int peak__collatz_peak(int n) {
    int high = n;
    int m = n;
    while ((m != 1)) {
        m = step__collatz_step(m);
        if ((m > high)) {
            high = m;
        }
    }
    return high;
}

void records__init(void) {
    if (records__inited) return;
    records__inited = 1;
    length__init();
}

int records__longest_under(int limit) {
    int best_start = 1;
    int best_len = 0;
    int k = 1;
    while ((k <= limit)) {
        int l = length__collatz_length(k);
        if ((l > best_len)) {
            best_len = l;
            best_start = k;
        }
        k += 1;
    }
    return best_start;
}

int records__max_length_under(int limit) {
    int best_len = 0;
    int k = 1;
    while ((k <= limit)) {
        int l = length__collatz_length(k);
        if ((l > best_len)) {
            best_len = l;
        }
        k += 1;
    }
    return best_len;
}

void main__init(void) {
    if (main__inited) return;
    main__inited = 1;
    length__init();
    peak__init();
    records__init();
    main__main();
}

void main__main(void) {
    printf("%d %d\n", length__collatz_length(27), peak__collatz_peak(27));
    printf("%d %d\n", length__collatz_length(97), peak__collatz_peak(97));
    printf("%d %d\n", records__longest_under(100), records__max_length_under(100));
    printf("%d %d\n", records__longest_under(1000), records__max_length_under(1000));
}

int main(void) {
    main__init();
    return 0;
}
