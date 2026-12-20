package main

import (
	"slices"
	"testing"
)

func TestDifference(t *testing.T) {
	tests := []struct {
		name   string
		input1 []string
		input2 []string
		want   []string
	}{
		{
			name:   "basic difference",
			input1: []string{"apple", "banana", "cherry"},
			input2: []string{"banana"},
			want:   []string{"apple", "cherry"},
		},
		{
			name:   "empty slices",
			input1: []string{},
			input2: []string{},
			want:   []string{},
		},
		{
			name:   "empty first slice",
			input1: []string{},
			input2: []string{"apple", "banana"},
			want:   []string{},
		},
		{
			name:   "empty second slice",
			input1: []string{"apple", "banana"},
			input2: []string{},
			want:   []string{"apple", "banana"},
		},
		{
			name:   "all elements excluded",
			input1: []string{"apple", "banana"},
			input2: []string{"apple", "banana"},
			want:   []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := difference(tt.input1, tt.input2)

			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, wanted %v", got, tt.want)
			}
		})
	}
}
