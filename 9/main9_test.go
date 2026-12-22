package main

import (
	"testing"
)

func TestPipeline(t *testing.T) {
	tests := []struct {
		name  string
		input []uint8
		want  []float64
	}{
		{
			name:  "multiple numbers",
			input: []uint8{1, 2, 3, 4},
			want:  []float64{1, 8, 27, 64},
		},
		{
			name:  "empty input",
			input: []uint8{},
			want:  []float64{},
		},
        {
			name:  "zero",
			input: []uint8{0},
			want:  []float64{0},
		},
		{
			name:  "repeated numbers",
			input: []uint8{5, 5, 5},
			want:  []float64{125, 125, 125},
		},
        {
            name:  "boundary values, maximum uint8",
            input: []uint8{0, 1, 254, 255},
            want:  []float64{0, 1, 16387064, 16581375},
        },
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
            firstChannel := make (chan uint8)
            pipelineChannel := pipeline(firstChannel)

            go func() {
                defer close(firstChannel)
                for _, number := range tt.input {
                    firstChannel <- number
                }
            }()

            i := 0
            for got := range pipelineChannel {
                if got != tt.want[i] {
                    t.Errorf("got %v, want %v", got, tt.want)
                }
                i++
            }
		})
	}
}