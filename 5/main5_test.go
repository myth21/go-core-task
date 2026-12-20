package main

import (
	"slices"
	"testing"
)

func TestIntersection(t *testing.T) {
	tests := []struct {
		name       string
		input1     []int
		input2     []int
		wantExists bool
		want       []int
	}{
		{
			name:       "basic intersection",
			input1:     []int{65, 3, 58, 678, 64},
			input2:     []int{64, 2, 3, 43},
			wantExists: true,
			want:       []int{64, 3},
		},
		{
			name:       "both slices empty",
			input1:     []int{},
			input2:     []int{},
			wantExists: false,
			want:       []int{},
		},
		{
			name:       "no common elements",
			input1:     []int{1, 2, 3},
			input2:     []int{4, 5, 6},
			wantExists: false,
			want:       []int{},
		},
		{
			name:       "first slice empty",
			input1:     []int{},
			input2:     []int{1, 2, 3},
			wantExists: false,
			want:       []int{},
		},
		{
			name:       "second slice empty",
			input1:     []int{1, 2, 3},
			input2:     []int{},
			wantExists: false,
			want:       []int{},
		},
		{
			name:       "full intersection",
			input1:     []int{1, 2, 3},
			input2:     []int{1, 2, 3},
			wantExists: true,
			want:       []int{1, 2, 3},
		},
		{
			name:       "duplicate elements in first slice",
			input1:     []int{1, 1, 2, 2, 3},
			input2:     []int{1, 2, 3},
			wantExists: true,
			want:       []int{1, 2, 3},
		},
		{
			name:       "duplicate elements in second slice",
			input1:     []int{1, 2, 3},
			input2:     []int{1, 1, 2, 2, 3, 3},
			wantExists: true,
			want:       []int{1, 2, 3},
		},
		{
			name:       "negative numbers",
			input1:     []int{-5, -2, 0, 3},
			input2:     []int{-2, 0, 5},
			wantExists: true,
			want:       []int{-2, 0},
		},
		{
			name:       "zero intersection",
			input1:     []int{0, 1, 2},
			input2:     []int{0, 3, 4},
			wantExists: true,
			want:       []int{0},
		},
		{
			name:       "single common element",
			input1:     []int{10, 20, 30},
			input2:     []int{30},
			wantExists: true,
			want:       []int{30},
		},
		{
			name:       "different order",
			input1:     []int{1, 2, 3, 4},
			input2:     []int{4, 3, 2, 1},
			wantExists: true,
			want:       []int{4, 3, 2, 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exists, got := intersection(tt.input1, tt.input2)

			if exists != tt.wantExists {
				t.Errorf("exists = %v, want %v", exists, tt.wantExists)
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
