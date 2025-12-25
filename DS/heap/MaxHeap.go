package heap

import "log"

type MaxHeap struct {
	heap []int
}

// NewMaxHeap creates a new empty MaxHeap and returns its pointer
func NewMaxHeap() HeapInterface {
	return &MaxHeap{
		heap: []int{}, // start with empty slice
	}
}

// Insert  - to put the element to the heap and restrore the heap properties
func (R *MaxHeap) Insert(val int) {
	R.heap = append(R.heap, val) //add to last of the array
	lastIndex := len(R.heap) - 1 //get the last index
	R.heapifyUp(lastIndex)       //heapify up by compiring child value with the parent value swap if needed else stay there
}

// deletion or poping the Larges element
// the way is
// take out the 0 indexed element as the out
// then taken the last element to the first index and Hipify down so heap restore the structure
func (R *MaxHeap) Extract() int { //getting value out
	if len(R.heap) == 0 { //if length is 0 No value can be extracted
		log.Println("the heap is empy ")
		return -1
	}
	Max := R.heap[0]                  //max value will always be on the top take it out as the result
	R.heap[0] = R.heap[len(R.heap)-1] //now for temperarly shake the Head and set the last value as the first value
	R.heap = R.heap[:len(R.heap)-1]   //remove the last value
	R.HeapifyDown(0)                  //the heapify down by comparing the parent value with its child value
	return Max                        //return the first value
}

// helpers
// HeapifyUp restore the Structure from bottom to top (insertion)
func (R *MaxHeap) heapifyUp(ind int) {
	for R.heap[Parent(ind)] < R.heap[ind] { //compare with parent (loop work till the swap is possible )
		R.Swap(Parent(ind), ind) //swap it
		ind = Parent(ind)        //get next index (as parents index) after the swap
	}
}

//HeapifyDown  go from Top to bottom
func (R *MaxHeap) HeapifyDown(ind int) {
	lastindex := len(R.heap) - 1 //get the last index possible
	left := LeftChild(ind)       //get the left and right of the first node
	right := RightChild(ind)
	childtocompare := 0 //for chaking which child has the biggest value

	for left <= lastindex { //run till the left node becomes the last node - meaning one node left with only one child
		if left == lastindex { //if the left reached end (only 1 child parent)
			childtocompare = left //give left as a possible swap
		} else if R.heap[left] > R.heap[right] { //if left bigger tahan right
			childtocompare = left //make possible swap of child as th e left
		} else {
			childtocompare = right //othe wise possible swap will be right
		}

		if R.heap[ind] < R.heap[childtocompare] { //check with the current parent node
			R.Swap(ind, childtocompare)                   //if yes swap them
			ind = childtocompare                          //get the next index - (child index)
			left, right = LeftChild(ind), RightChild(ind) //find left and right of that child
		} else { //if not swappable you have reached the correct possision and return
			return
		}
	}
}

// this is the core  logic of the heap
// Left Child index= parent_index *2 +1
func LeftChild(p_ind int) int {
	return p_ind*2 + 1
}

// Right Child index = parent_index *2 +2
func RightChild(p_ind int) int {
	return p_ind*2 + 2
}

// Parent  - from reversing it paren= child_ind - 1 /2
func Parent(c_ind int) int {
	return (c_ind - 1) / 2
}

// swap healper
func (R *MaxHeap) Swap(p_ind, c_ind int) {
	R.heap[p_ind], R.heap[c_ind] = R.heap[c_ind], R.heap[p_ind]
}

// Peek returns the top element without removing it
func (R *MaxHeap) Peek() int {
	if len(R.heap) == 0 {
		return -1 // or panic/log
	}
	return R.heap[0]
}

// Size returns the number of elements in the heap
func (R *MaxHeap) Size() int {
	return len(R.heap)
}

// IsEmpty checks if the heap is empty
func (R *MaxHeap) IsEmpty() bool {
	return len(R.heap) == 0
}
