package main

import (
	"fmt"

	"github.com/lukemassa/euler/internal/prime"
)

const listSize = 5

var powersOfTen = []int{
	1,
	10,
	100,
	1000,
	10000,
	100000,
	1000000,
	10000000,
}

func checkAll(nums [listSize]uint64) bool {
	digits := [listSize]int{}
	for i := range listSize {
		digits[i] = numDigits(nums[i])
	}
	for i := range listSize {
		for j := i + 1; j < listSize; j++ {
			if !checkOnePair(nums[i], digits[i], nums[j], digits[j]) {
				return false
			}
		}
	}
	return true
}

func numDigits(num uint64) int {
	if num < 10 {
		return 1
	}
	if num < 100 {
		return 2
	}
	if num < 1_000 {
		return 3
	}
	if num < 10_000 {
		return 4
	}
	if num < 100_000 {
		return 5
	}
	if num < 1_000_000 {
		return 6
	}
	if num < 10_000_000 {
		return 7
	}
	panic("TOO BIG")
}

func checkOnePair(num1 uint64, digits1 int, num2 uint64, digits2 int) bool {
	//fmt.Println(num1, digits1, num2, combineOnePair(num1, digits1, num2), prime.IsPrime(combineOnePair(num1, digits1, num2)))
	//fmt.Println(num2, digits2, num1, combineOnePair(num2, digits2, num1), prime.IsPrime(combineOnePair(num2, digits2, num1)))

	if !prime.IsPrime(combineOnePair(num1, digits1, num2)) {
		return false
	}
	return prime.IsPrime(combineOnePair(num2, digits2, num1))
}

func combineOnePair(num1 uint64, digits1 int, num2 uint64) uint64 {
	return num2*uint64(powersOfTen[digits1]) + num1
}

func main() {
	known := uint64(423841)
	var primesSoFar []uint64
	for e := range prime.Primes() {
		primesSoFar = append(primesSoFar, e)
		digitsE := numDigits(e)
		if e > known {
			break
		}
		for _, d := range primesSoFar {
			digitsD := numDigits(d)
			if d > e {
				break
			}

			if !checkOnePair(e, digitsE, d, digitsD) {
				continue
			}
			for _, c := range primesSoFar {
				digitsC := numDigits(c)
				if c > d {
					break
				}

				if !checkOnePair(e, digitsE, c, digitsC) {
					continue
				}
				if !checkOnePair(d, digitsD, c, digitsC) {
					continue
				}

				for _, b := range primesSoFar {
					if b > c {
						break
					}

					digitsB := numDigits(b)
					if !checkOnePair(e, digitsE, b, digitsB) {
						continue
					}
					if !checkOnePair(d, digitsD, b, digitsB) {
						continue
					}
					if !checkOnePair(b, digitsB, c, digitsC) {
						continue
					}
					for _, a := range primesSoFar {
						if a > b {
							break
						}
						sum := a + b + c + d + e
						if sum > known {
							break
						}
						fmt.Println(a, b, c, d, e)
						if checkAll([listSize]uint64{e, d, c, b, a}) {
							fmt.Println(sum)
							return
						}
					}
				}
			}
		}
		/*
			for _, c := range primesSoFar {
				digitsC := numDigits(c)
				if !checkOnePair(a, 1, c, digitsC) {
					continue
				}
				if !checkOnePair(b, 1, c, digitsC) {
					continue
				}
				if !checkOnePair(c, digitsC, e, digitsE) {
					continue
				}
				for _, d := range primesSoFar {
					if c > d {
						continue
					}
					digitsD := numDigits(d)
					if !checkOnePair(a, 1, d, digitsD) {
						continue
					}
					if !checkOnePair(b, 1, d, digitsD) {
						continue
					}
					fmt.Println(a, b, c, d, e)
					if checkAll([listSize]uint64{e, d, c, b, a}) {
						fmt.Println(a + b + c + d + e)
						return
					}
				}
			}
		*/
	}
}
