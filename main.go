package main

import (
	"fmt"
	"math/big"
)

func isMatchingDigits(a int, b int) bool {
	aBig := big.NewInt(int64(a))
	pow := big.NewInt(1)
	for range b {
		pow.Mul(pow, aBig)
	}
	numDigits := len(fmt.Sprintf("%s", pow))
	fmt.Printf("%d^%d is %d (digits %d)\n", a, b, pow, numDigits)
	return b == numDigits
}

func main() {
	for i := 1; i < 100; i++ {
		for j := range 100 {
			fmt.Println(isMatchingDigits(i, j))
		}
	}
	///
}
