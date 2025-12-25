package algo_test

import (
	"reflect"
	"testing"

	algorithms "github.com/akhilnasimk/dsa-toolkit/Algorithms"
)

func TestBubbleSort(t *testing.T) {
	arr := []int{64, 34, 25, 12, 22, 11, 90}
	expected := []int{11, 12, 22, 25, 34, 64, 90}

	sorted := algorithms.BubbleSort(arr)
	if !reflect.DeepEqual(sorted, expected) {
		t.Fatalf("BubbleSort failed, got %v, expected %v", sorted, expected)
	}

	descExpected := []int{90, 64, 34, 25, 22, 12, 11}
	descSorted := algorithms.BubbleSortDesc(arr)
	if !reflect.DeepEqual(descSorted, descExpected) {
		t.Fatalf("BubbleSortDesc failed, got %v, expected %v", descSorted, descExpected)
	}

	// Test empty slice
	empty := []int{}
	if !reflect.DeepEqual(algorithms.BubbleSort(empty), []int{}) {
		t.Fatalf("BubbleSort failed on empty slice")
	}
	if !reflect.DeepEqual(algorithms.BubbleSortDesc(empty), []int{}) {
		t.Fatalf("BubbleSortDesc failed on empty slice")
	}

	// Test single element
	single := []int{42}
	if !reflect.DeepEqual(algorithms.BubbleSort(single), []int{42}) {
		t.Fatalf("BubbleSort failed on single element")
	}
	if !reflect.DeepEqual(algorithms.BubbleSortDesc(single), []int{42}) {
		t.Fatalf("BubbleSortDesc failed on single element")
	}
}
