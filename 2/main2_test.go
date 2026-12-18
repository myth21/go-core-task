package main

import (
	"slices"
	"testing"
)

func TestSliceExample(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "even numbers",
			input:    []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
			expected: []int{2, 4, 6, 8, 10},
		},
		{
			name:     "no even numbers",
			input:    []int{1, 3, 5, 7},
			expected: []int{},
		},
		{
			name:     "even numbers",
			input:    []int{2, 6, 4},
			expected: []int{2, 6, 4},
		},
		{
			name:     "single even number",
			input:    []int{2},
			expected: []int{2},
		},
		{
			name:     "single odd number",
			input:    []int{3},
			expected: []int{},
		},
		{
			name:     "negative numbers",
			input:    []int{-4, -3, -2, -1},
			expected: []int{-4, -2},
		},
		{
			name:     "empty slice",
			input:    []int{},
			expected: []int{},
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {
			got := sliceExample(tt.input)

			if !slices.Equal(got, tt.expected) {
				t.Errorf("got %v, wanted %v", got, tt.expected)
			}
		})
	}
}

func TestAddElements(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		number   int
		expected []int
	}{
		{
			name:     "normal case",
			input:    []int{1, 2, 3},
			number:   4,
			expected: []int{1, 2, 3, 4},
		},
		{
			name:     "empty slice",
			input:    []int{},
			number:   5,
			expected: []int{5},
		},
		{
			name:     "single element",
			input:    []int{1},
			number:   2,
			expected: []int{1, 2},
		},
		{
			name:     "negative number",
			input:    []int{1, 2},
			number:   -5,
			expected: []int{1, 2, -5},
		},
		{
			name:     "zero",
			input:    []int{1, 2},
			number:   0,
			expected: []int{1, 2, 0},
		},
		{
			name:     "negative slice",
			input:    []int{-1, -2},
			number:   -3,
			expected: []int{-1, -2, -3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := addElements(tt.input, tt.number)

			if !slices.Equal(got, tt.expected) {
				t.Errorf("got %v, wanted %v", got, tt.expected)
			}
		})
	}
}

func TestCopySlice(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "normal slice",
			input:    []int{1, 2, 3},
			expected: []int{1, 2, 3},
		},
		{
			name:     "empty slice",
			input:    []int{},
			expected: []int{},
		},
		{
			name:     "single element",
			input:    []int{5},
			expected: []int{5},
		},
		{
			name:     "negative numbers",
			input:    []int{-1, -2, -3},
			expected: []int{-1, -2, -3},
		},
		{
			name:     "zeros",
			input:    []int{0, 0, 0},
			expected: []int{0, 0, 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := copySlice(tt.input)

			if !slices.Equal(got, tt.expected) {
				t.Errorf("got %v, wanted %v", got, tt.expected)
			}
		})
	}
}

func TestRemoveElement(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		index    int
		expected []int
	}{
		{
			name:     "remove middle element",
			input:    []int{1, 2, 3, 4, 5},
			index:    2,
			expected: []int{1, 2, 4, 5},
		},
		{
			name:     "remove first element",
			input:    []int{1, 2, 3},
			index:    0,
			expected: []int{2, 3},
		},
		{
			name:     "remove last element",
			input:    []int{1, 2, 3},
			index:    2,
			expected: []int{1, 2},
		},
		{
			name:     "remove single element",
			input:    []int{5},
			index:    0,
			expected: []int{},
		},
		{
			name:     "empty slice",
			input:    []int{},
			index:    0,
			expected: []int{},
		},
		{
			name:     "negative index",
			input:    []int{1, 2, 3},
			index:    -1,
			expected: []int{1, 2, 3},
		},
		{
			name:     "index out of range",
			input:    []int{1, 2, 3},
			index:    3,
			expected: []int{1, 2, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := removeElement(tt.input, tt.index)

			if !slices.Equal(got, tt.expected) {
				t.Errorf("got %v, wanted %v", got, tt.expected)
			}
		})
	}
}
