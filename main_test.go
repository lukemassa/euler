package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCombineOnePair(t *testing.T) {
	cases := []struct {
		firstNum       uint64
		firstNumDigits int
		secondNum      uint64
		expectedOutput uint64
	}{
		{
			firstNum:       10,
			firstNumDigits: 2,
			secondNum:      5,
			expectedOutput: 510,
		},
		{
			firstNum:       9,
			firstNumDigits: 1,
			secondNum:      5,
			expectedOutput: 59,
		},
		{
			firstNum:       9,
			firstNumDigits: 1,
			secondNum:      54,
			expectedOutput: 549,
		},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%d + %d = %d", tc.secondNum, tc.firstNum, tc.expectedOutput), func(t *testing.T) {
			actualCombined := combineOnePair(tc.firstNum, tc.firstNumDigits, tc.secondNum)
			assert.Equal(t, tc.expectedOutput, actualCombined)

		})
	}
}
