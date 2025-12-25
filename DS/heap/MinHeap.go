package heap

import "fmt"

type MinHeap struct {
	heap []int
}

// Constructor
func NewMinHeap() HeapInterface {
	return &MinHeap{
		heap: []int{},
	}
}

// Insert element
func (h *MinHeap) Insert(val int) {
	h.heap = append(h.heap, val)
	h.heapifyUp(len(h.heap) - 1)
}

// Extract top (minimum) element
func (h *MinHeap) Extract() int {
	if len(h.heap) == 0 {
		fmt.Println("Heap is empty")
		return -1
	}
	res := h.heap[0]
	last := len(h.heap) - 1
	h.heap[0] = h.heap[last]
	h.heap = h.heap[:last]
	h.heapifyDown(0)
	return res
}

// Peek top element
func (h *MinHeap) Peek() int {
	if len(h.heap) == 0 {
		return -1
	}
	return h.heap[0]
}

// Size of heap
func (h *MinHeap) Size() int {
	return len(h.heap)
}

// ------------------
// Helpers

func (h *MinHeap) Swap(i, j int) {
	h.heap[i], h.heap[j] = h.heap[j], h.heap[i]
}

func (h *MinHeap) heapifyUp(index int) {
	for index > 0 && h.heap[Parent(index)] > h.heap[index] {
		h.Swap(Parent(index), index)
		index = Parent(index)
	}
}

func (h *MinHeap) heapifyDown(index int) {
	last := len(h.heap)
	left, right := LeftChild(index), RightChild(index)
	for left < last {
		child := left
		if right < last && h.heap[right] < h.heap[left] {
			child = right
		}

		if h.heap[child] < h.heap[index] {
			h.Swap(child, index)
			index = child
			left, right = LeftChild(index), RightChild(index)
		} else {
			return
		}
	}
}

func (R *MinHeap) IsEmpty() bool {
	return len(R.heap) == 0
}
