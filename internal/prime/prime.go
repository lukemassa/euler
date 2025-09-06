package prime

// All written by chatgpt :)

import (
	"math/bits"
)

// isPrime returns true if n is prime (deterministic for all 64-bit ints).
func IsPrime(n int64) bool {
	if n < 2 {
		return false
	}
	u := uint64(n)

	// Small primes trial division
	smallPrimes := []uint64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31}
	for _, p := range smallPrimes {
		if u == p {
			return true
		}
		if u%p == 0 {
			return false
		}
	}

	return millerRabin64(u)
}

// -------- Miller–Rabin for 64-bit --------

// Deterministic bases for n < 2^64
var mrBases = []uint64{2, 3, 5, 7, 11, 13, 17}

func millerRabin64(n uint64) bool {
	// write n-1 = d*2^s
	d := n - 1
	s := 0
	for d&1 == 0 {
		d >>= 1
		s++
	}

	for _, a := range mrBases {
		if a >= n {
			continue
		}
		if !millerRabinCheck(n, a, d, s) {
			return false
		}
	}
	return true
}

func millerRabinCheck(n, a, d uint64, s int) bool {
	x := powmod(a, d, n)
	if x == 1 || x == n-1 {
		return true
	}
	for r := 1; r < s; r++ {
		x = mulmod(x, x, n)
		if x == n-1 {
			return true
		}
	}
	return false
}

// modular exponentiation
func powmod(base, exp, mod uint64) uint64 {
	res := uint64(1)
	for exp > 0 {
		if exp&1 == 1 {
			res = mulmod(res, base, mod)
		}
		base = mulmod(base, base, mod)
		exp >>= 1
	}
	return res
}

// modular multiplication using 128-bit emulation
func mulmod(a, b, m uint64) uint64 {
	hi, lo := bits.Mul64(a, b)
	_, r := bits.Div64(hi, lo, m)
	return r
}
