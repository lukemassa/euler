package prime

import "iter"

const Limit uint64 = 4_611_686_018_427_387_904 // 2^62

func Primes() iter.Seq[uint64] {
	return func(yield func(uint64) bool) {
		if !yield(2) {
			return
		}
		if !yield(3) {
			return
		}
		for n := uint64(6); ; n += 6 {
			if n > Limit {
				panic("TOO BIG!")
			}
			if IsPrime(n-1) && !yield(n-1) {
				return
			}
			if IsPrime(n+1) && !yield(n+1) {
				return
			}
		}
	}
}
