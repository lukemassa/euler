package main

import (
	"fmt"

	"github.com/lukemassa/euler/internal/factorial"
)

func main() {
	fmt.Println(factorial.NumTrailingZeros_NaiveGo(45))
	fmt.Println(factorial.NumTrailingZeros_SmartAssembly(45))
}
