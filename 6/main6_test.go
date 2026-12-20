package main

import (
	"testing"
)

func TestGenerateRandomNumbers(t *testing.T) {

	tests := []struct {
		name       string
		inputCount int
		wantCount  int
	}{
		{
			name:       "generate 15 numbers",
			inputCount: 15,
			wantCount:  15,
		},
		{
			name:       "generate zero numbers",
			inputCount: 0,
			wantCount:  0,
		},
		{
			name:       "generate negative count",
			inputCount: -5,
			wantCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ch := generateRandomNumbers(tt.inputCount)

			got := 0
			for range ch {
				got++
			}

			if got != tt.wantCount {
				t.Errorf("expected %d numbers, got %d", tt.wantCount, got)
			}
		})

	}
}
