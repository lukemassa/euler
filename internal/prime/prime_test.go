package prime

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// All written by chatgpt :)

func TestIsPrime(t *testing.T) {
	cases := []struct {
		input           uint64
		expectedIsPrime bool
	}{
		{
			input:           2,
			expectedIsPrime: true,
		},
		{
			input:           3,
			expectedIsPrime: true,
		},
		{
			input:           4,
			expectedIsPrime: false,
		},
		{
			input:           5,
			expectedIsPrime: true,
		},
		{
			input:           7,
			expectedIsPrime: true,
		},
		{
			input:           17,
			expectedIsPrime: true,
		},
		{
			input:           18,
			expectedIsPrime: false,
		},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%d", tc.input), func(t *testing.T) {
			actualIsPrime := IsPrime(tc.input)
			assert.Equal(t, tc.expectedIsPrime, actualIsPrime)

		})
	}
}
