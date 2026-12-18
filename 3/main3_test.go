package main

import (
	"maps"
	"testing"
)

func TestAdd(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		value    int
		initial  map[string]int
		expected map[string]int
	}{
		{
			name:     "add new element",
			key:      "age",
			value:    22,
			initial:  map[string]int{},
			expected: map[string]int{"age": 22},
		},
		{
			name:     "add multiple elements",
			key:      "salary",
			value:    200000,
			initial:  map[string]int{"age": 22},
			expected: map[string]int{"age": 22, "salary": 200000},
		},
		{
			name:     "overwrite existing key",
			key:      "age",
			value:    30,
			initial:  map[string]int{"age": 22},
			expected: map[string]int{"age": 30},
		},
		{
			name:     "add zero value",
			key:      "count",
			value:    0,
			initial:  map[string]int{},
			expected: map[string]int{"count": 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := StringIntMap{data: make(map[string]int)}

			for key, value := range tt.initial {
				m.Add(key, value)
			}

			m.Add(tt.key, tt.value)

			if !maps.Equal(m.data, tt.expected) {
				t.Errorf("got %v, wanted %v", m.data, tt.expected)
			}
		})
	}
}

func TestRemove(t *testing.T) {
	tests := []struct {
		name     string
		initial  map[string]int
		key      string
		expected map[string]int
	}{
		{
			name:     "remove existing key",
			initial:  map[string]int{"age": 22, "salary": 200000},
			key:      "age",
			expected: map[string]int{"salary": 200000},
		},
		{
			name:     "remove non-existing key",
			initial:  map[string]int{"age": 22},
			key:      "unknown",
			expected: map[string]int{"age": 22},
		},
		{
			name:     "remove last element",
			initial:  map[string]int{"age": 22},
			key:      "age",
			expected: map[string]int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := StringIntMap{data: make(map[string]int)}

			for key, value := range tt.initial {
				m.Add(key, value)
			}

			m.Remove(tt.key)

			if !maps.Equal(m.data, tt.expected) {
				t.Errorf("got %v, wanted %v", m.data, tt.expected)
			}
		})
	}
}

func TestCopy(t *testing.T) {
	m := StringIntMap{
		data: map[string]int{
			"age":    22,
			"salary": 200000,
		},
	}

	copied := m.Copy()

	if !maps.Equal(copied, m.data) {
		t.Errorf("got %v, wanted %v", copied, m.data)
	}

	// Проверяем независимость копии от оригинала.
	copied["age"] = 30
	copied["name"] = 100
	delete(copied, "salary")

	expected := map[string]int{
		"age":    22,
		"salary": 200000,
	}

	if !maps.Equal(m.data, expected) {
		t.Errorf("original map was modified: got %v, wanted %v", m.data, expected)
	}
}

func TestExists(t *testing.T) {
	tests := []struct {
		name     string
		data     map[string]int
		key      string
		expected bool
	}{
		{
			name:     "existing key",
			data:     map[string]int{"age": 22},
			key:      "age",
			expected: true,
		},
		{
			name:     "non-existing key",
			data:     map[string]int{"age": 22},
			key:      "name",
			expected: false,
		},
		{
			name:     "existing key with zero value",
			data:     map[string]int{"count": 0},
			key:      "count",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := StringIntMap{data: tt.data}

			got := m.Exists(tt.key)

			if got != tt.expected {
				t.Errorf("got %t, wanted %t", got, tt.expected)
			}
		})
	}
}

func TestGet(t *testing.T) {
	tests := []struct {
		name          string
		data          map[string]int
		key           string
		expectedValue int
		expectedExist bool
	}{
		{
			name:          "existing key",
			data:          map[string]int{"age": 22},
			key:           "age",
			expectedValue: 22,
			expectedExist: true,
		},
		{
			name:          "non-existing key",
			data:          map[string]int{"age": 22},
			key:           "name",
			expectedValue: 0,
			expectedExist: false,
		},
		{
			name:          "existing key with zero value",
			data:          map[string]int{"count": 0},
			key:           "count",
			expectedValue: 0,
			expectedExist: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := StringIntMap{data: tt.data}

			gotValue, gotExist := m.Get(tt.key)

			if gotValue != tt.expectedValue || gotExist != tt.expectedExist {
				t.Errorf(
					"got (%d, %t), wanted (%d, %t)",
					gotValue,
					gotExist,
					tt.expectedValue,
					tt.expectedExist,
				)
			}
		})
	}
}
