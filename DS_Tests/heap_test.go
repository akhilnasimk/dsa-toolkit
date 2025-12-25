package Test

import (
	"reflect"
	"testing"

	heap "github.com/akhilnasimk/dsa-toolkit/DS/Heap"
)

// generic heap test for any HeapInterface
func testHeapBehavior(t *testing.T, h heap.HeapInterface, expectedOrder []int) {
	// Insert elements
	elements := []int{10, 5, 20, 3, 8}
	for _, e := range elements {
		h.Insert(e)
	}

	// Check size
	if h.Size() != len(elements) {
		t.Fatalf("expected size %d, got %d", len(elements), h.Size())
	}

	// Extract elements and check order
	var extracted []int
	for h.Size() > 0 {
		extracted = append(extracted, h.Extract())
	}

	if !reflect.DeepEqual(extracted, expectedOrder) {
		t.Fatalf("extracted order mismatch, got %v, expected %v", extracted, expectedOrder)
	}
}

// -----------------------
// Tests
func TestMinHeap(t *testing.T) {
	minHeap := heap.NewMinHeap()
	expectedOrder := []int{3, 5, 8, 10, 20} // ascending order
	testHeapBehavior(t, minHeap, expectedOrder)
}

func TestMaxHeap(t *testing.T) {
	maxHeap := heap.NewMaxHeap()
	expectedOrder := []int{20, 10, 8, 5, 3} // descending order
	testHeapBehavior(t, maxHeap, expectedOrder)
}
