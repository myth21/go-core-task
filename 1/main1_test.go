package main

import (
	"fmt"
	"testing"
)

func TestAddSaltInMiddle(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "even length",
			input:    "abcd",
			expected: "ab" + salt + "cd",
		},
		{
			name:     "even length",
			input:    "abcd",
			expected: "ab" + salt + "cd",
		},
		{
			name:     "unicode",
			input:    "Вася",
			expected: "Ва" + salt + "ся",
		},
		{
			name:     "empty string",
			input:    "",
			expected: salt,
		},
		{
			name:     "numbers",
			input:    "1234",
			expected: "12" + salt + "34",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			got := addSaltInMiddle(tt.input)
			if got != tt.expected {
				t.Errorf("got %q, wanted %q", got, tt.expected)
			}
		})
	}
}

func TestHashSHA256(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "even length",
			input:    "abcd",
			expected: "eef2e40f2b77de8474f4dec20ca90bd2e84b9eb3ddb332bd53f57ce69bb784ae",
		},
		{
			name:     "odd length",
			input:    "abcde",
			expected: "1b612f3b227f152c2297f870c5ab43bc4a36bba3e2cb8a89d0993b9a88555967",
		},
		{
			name:     "unicode",
			input:    "кот",
			expected: "d7172313db8a3d90d2e69b859cac7bb3e00e62a6ed06d19e12be87421bfd4c6e",
		},
		{
			name:     "numbers",
			input:    "1234",
			expected: "dde7a74db573eee05ef970918b469f3959a048b666d3fcb0bba4f41072b98d59",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "66802df107aace17871a5b610ff9eb11706e13477bb24e93966ca80671c0fac6",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			saltedRow := addSaltInMiddle(tt.input)
			hash := hashSHA256(saltedRow)
			// Преобразуем хэш в строку
			stringGot := fmt.Sprintf("%x", hash)

			if stringGot != tt.expected {
				t.Errorf("got %q, wanted %q", stringGot, tt.expected)
			}
		})

	}
}
