package git

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOffsets(t *testing.T) {
	commitA := &commit{}
	commitB := &commit{}
	cases := []struct {
		description     string
		commit1         *commit
		commit2         *commit
		expectedOffset1 int
		expectedOffset2 int
	}{
		{
			description:     "no parents",
			commit1:         commitA,
			commit2:         commitB,
			expectedOffset1: -1,
			expectedOffset2: -1,
		},
		{
			description: "independent parents",
			commit1: &commit{
				parent: commitA,
			},
			commit2: &commit{
				parent: commitB,
			},
			expectedOffset1: -1,
			expectedOffset2: -1,
		},
		{
			description:     "same commit",
			commit1:         commitA,
			commit2:         commitA,
			expectedOffset1: 0,
			expectedOffset2: 0,
		},
		{
			description: "same parent",
			commit1: &commit{
				parent: commitA,
			},
			commit2: &commit{
				parent: commitA,
			},
			expectedOffset1: 1,
			expectedOffset2: 1,
		},
		{
			description: "one is parent of other",
			commit1: &commit{
				parent: commitA,
			},
			commit2:         commitA,
			expectedOffset1: 1,
			expectedOffset2: 0,
		},
		{
			description: "reverse is parent of other",
			commit1:     commitA,
			commit2: &commit{
				parent: commitA,
			},
			expectedOffset1: 0,
			expectedOffset2: 1,
		},
	}
	for _, tt := range cases {
		t.Run(tt.description, func(t *testing.T) {
			actualOffset1, actualOffset2 := offsets(tt.commit1, tt.commit2)
			assert.Equal(t, tt.expectedOffset1, actualOffset1)
			assert.Equal(t, tt.expectedOffset2, actualOffset2)
		})
	}
}
