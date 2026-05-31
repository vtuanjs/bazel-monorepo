package chunk_test

import (
	"reflect"
	"testing"

	"github.com/vtuanjsorg/monorepo/libs/go/chunk"
)

func TestOf(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input []int
		n     int
		want  [][]int
	}{
		{
			name:  "even split",
			input: []int{1, 2, 3, 4},
			n:     2,
			want:  [][]int{{1, 2}, {3, 4}},
		},
		{
			name:  "uneven split with remainder",
			input: []int{1, 2, 3, 4, 5},
			n:     2,
			want:  [][]int{{1, 2}, {3, 4}, {5}},
		},
		{
			name:  "n larger than slice",
			input: []int{1, 2},
			n:     5,
			want:  [][]int{{1, 2}},
		},
		{
			name:  "n equals slice length",
			input: []int{1, 2, 3},
			n:     3,
			want:  [][]int{{1, 2, 3}},
		},
		{
			name:  "n equals 1",
			input: []int{1, 2, 3},
			n:     1,
			want:  [][]int{{1}, {2}, {3}},
		},
		{
			name:  "empty slice returns nil",
			input: []int{},
			n:     3,
			want:  nil,
		},
		{
			name:  "nil slice returns nil",
			input: nil,
			n:     3,
			want:  nil,
		},
		{
			name:  "n=0 returns nil",
			input: []int{1, 2, 3},
			n:     0,
			want:  nil,
		},
		{
			name:  "negative n returns nil",
			input: []int{1, 2, 3},
			n:     -1,
			want:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := chunk.Of(tt.input, tt.n)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Of(%v, %d) = %v, want %v", tt.input, tt.n, got, tt.want)
			}
		})
	}
}
