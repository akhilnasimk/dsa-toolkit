package algo_test

import (
	"reflect"
	"testing"

	algorithms "github.com/akhilnasimk/dsa-toolkit/Algorithms"
)

func TestSelectionSort(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{"empty slice", []int{}, []int{}},
		{"single element", []int{5}, []int{5}},
		{"already sorted", []int{1, 2, 3, 4, 5}, []int{1, 2, 3, 4, 5}},
		{"reverse sorted", []int{5, 4, 3, 2, 1}, []int{1, 2, 3, 4, 5}},
		{"random order", []int{3, 1, 4, 2, 5}, []int{1, 2, 3, 4, 5}},
		{"with duplicates", []int{4, 2, 2, 5, 1}, []int{1, 2, 2, 4, 5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := algorithms.SelectionSort(tt.input)
			if !reflect.DeepEqual(res, tt.expected) {
				t.Fatalf("expected %v, got %v", tt.expected, res)
			}
		})
	}
}

func TestSelectionSortDesc(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{"empty slice", []int{}, []int{}},
		{"single element", []int{5}, []int{5}},
		{"already descending", []int{5, 4, 3, 2, 1}, []int{5, 4, 3, 2, 1}},
		{"ascending order", []int{1, 2, 3, 4, 5}, []int{5, 4, 3, 2, 1}},
		{"random order", []int{3, 1, 4, 2, 5}, []int{5, 4, 3, 2, 1}},
		{"with duplicates", []int{4, 2, 2, 5, 1}, []int{5, 4, 4, 2, 1}}, // Note duplicates handled
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := algorithms.SelectionSortDesc(tt.input)
			if !reflect.DeepEqual(res, tt.expected) {
				t.Fatalf("expected %v, got %v", tt.expected, res)
			}
		})
	}
}
