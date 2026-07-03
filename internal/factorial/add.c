#include <stdint.h>

__attribute__((noinline))
uint64_t num_trailing_zeros2(uint64_t x) {
    uint64_t count = 0;
    while (x > 0) {
        x /= 5;
        count += x;
    }
    return count;
}
