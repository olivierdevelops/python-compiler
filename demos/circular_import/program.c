#include <stdio.h>

static int odds__inited = 0;
static int evens__inited = 0;
static int main__inited = 0;

void odds__init(void);
int odds__is_odd(int n);
void evens__init(void);
int evens__is_even(int n);
void main__init(void);
void main__main(void);

void odds__init(void) {
    if (odds__inited) return;
    odds__inited = 1;
    evens__init();
}

int odds__is_odd(int n) {
    if ((n == 0)) {
        return 0;
    }
    return evens__is_even((n - 1));
}

void evens__init(void) {
    if (evens__inited) return;
    evens__inited = 1;
    odds__init();
}

int evens__is_even(int n) {
    if ((n == 0)) {
        return 1;
    }
    return odds__is_odd((n - 1));
}

void main__init(void) {
    if (main__inited) return;
    main__inited = 1;
    evens__init();
    odds__init();
    main__main();
}

void main__main(void) {
    printf("%d %d %d %d\n", evens__is_even(0), evens__is_even(1), evens__is_even(10), evens__is_even(7));
    printf("%d %d %d %d\n", odds__is_odd(0), odds__is_odd(1), odds__is_odd(10), odds__is_odd(7));
}

int main(void) {
    main__init();
    return 0;
}
