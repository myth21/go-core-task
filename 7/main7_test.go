package main

import (
	"slices"
	"testing"
)

func TestMergeChannels(t *testing.T) {

	tests := []struct {
		name   string
		input1 []int
		input2 []int
		input3 []int
		want   []int
	}{
		{
			name:   "multiple channels",
			input1: []int{1, 11},
			input2: []int{2, 22},
			input3: []int{3, 33},
			want:   []int{1, 11, 2, 22, 3, 33},
		},
		{
			name:   "all channels empty",
			input1: []int{},
			input2: []int{},
			input3: []int{},
			want:   []int{},
		},
		{
			name:   "first channel only",
			input1: []int{1, 11},
			input2: []int{},
			input3: []int{},
			want:   []int{1, 11},
		},
		{
			name:   "second channel only",
			input1: []int{},
			input2: []int{10, 20},
			input3: []int{},
			want:   []int{10, 20},
		},
		{
			name:   "third channel only",
			input1: []int{},
			input2: []int{},
			input3: []int{30, 40},
			want:   []int{30, 40},
		},
		{
			name:   "duplicate values",
			input1: []int{1, 1},
			input2: []int{1, 2},
			input3: []int{2, 2},
			want:   []int{1, 1, 1, 2, 2, 2},
		},
		{
			name:   "zero values and negative value",
			input1: []int{0, 0},
			input2: []int{1},
			input3: []int{-1},
			want:   []int{-1, 0, 0, 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			ch1 := make(chan int, len(tt.input1))
			for _, ch := range tt.input1 {
				ch1 <- ch
			}
			close(ch1)

			ch2 := make(chan int, len(tt.input2))
			for _, ch := range tt.input2 {
				ch2 <- ch
			}
			close(ch2)

			ch3 := make(chan int, len(tt.input3))
			for _, ch := range tt.input3 {
				ch3 <- ch
			}
			close(ch3)

			got := []int{}
			channels := []<-chan int{ch1, ch2, ch3}
			mergedChannel := mergeChannels(channels)
			for number := range mergedChannel {
				got = append(got, number)
			}

			slices.Sort(got)
			slices.Sort(tt.want)

			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, wanted %v", got, tt.want)
			}
		})

	}
}
