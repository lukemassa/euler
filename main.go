package main

import (
	"fmt"
	"iter"

	"github.com/lukemassa/euler/internal/prime"
)

func FivePrimes() iter.Seq[[5]int64] {

	var primes []int64
	primeChan := make(chan int64)
	done := make(chan struct{})
	go func() {
		for p := range prime.Primes() {
			select {
			case <-done:
				close(primeChan)
				return
			case primeChan <- p:
			}
		}
	}()
	return func(yield func([5]int64) bool) {
		var tup [5]int64
		for sum := 0; ; sum++ {
			// iterate all 5-tuples that sum to `sum`
			for a := 0; a <= sum; a++ {
				for b := 0; b <= sum-a; b++ {
					for c := 0; c <= sum-a-b; c++ {
						for d := 0; d <= sum-a-b-c; d++ {
							e := sum - a - b - c - d
							maxIndex := max(a, b, c, d, e)
							for maxIndex >= len(primes) {
								nextPrime := <-primeChan
								primes = append(primes, nextPrime)
							}
							//fmt.Printf("%+v\n", primes)
							tup = [5]int64{primes[a], primes[b], primes[c], primes[d], primes[e]}
							if !yield(tup) {
								close(done)
								return
							}
						}
					}
				}
			}
		}
	}
}

func main() {
	for i := range FivePrimes() {
		fmt.Printf("%v\n", i)
	}
}
