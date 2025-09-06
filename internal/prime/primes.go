package prime

import "iter"

const Limit int64 = 4_611_686_018_427_387_904 // 2^62

func Primes() iter.Seq[int64] {
	return func(yield func(int64) bool) {
		if !yield(2) {
			return
		}
		if !yield(3) {
			return
		}
		for n := int64(6); ; n += 6 {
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
