package alogo_test

import (
	"testing"

	algorithms "github.com/akhilnasimk/dsa-toolkit/Algorithms"
)

func TestBinarySearch(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		target   int
		expected int
	}{
		{"empty slice", []int{}, 5, -1},
		{"single element found", []int{5}, 5, 0},
		{"single element not found", []int{5}, 3, -1},
		{"multiple elements found", []int{1, 3, 5, 7, 9}, 5, 2},
		{"multiple elements not found", []int{1, 3, 5, 7, 9}, 4, -1},
		{"first element", []int{1, 2, 3, 4, 5}, 1, 0},
		{"last element", []int{1, 2, 3, 4, 5}, 5, 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := algorithms.BinarySearch(tt.input, tt.target)
			if res != tt.expected {
				t.Fatalf("expected index %d, got %d", tt.expected, res)
			}
		})
	}
}
