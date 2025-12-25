package stack

import "fmt"

type node struct {
	val  int
	next *node
}

type LinkedStack struct {
	top  *node
	size int
}

// Constructor
func NewLinkedStack() Stack_interface {
	return &LinkedStack{}
}

// Push
func (s *LinkedStack) Push(val int) error {
	n := &node{
		val:  val,
		next: s.top,
	}
	s.top = n
	s.size++
	return nil
}

// Pop
func (s *LinkedStack) Pop() (int, error) {
	if s.top == nil {
		return 0, fmt.Errorf("stack underflow")
	}
	res := s.top.val
	s.top = s.top.next
	s.size--
	return res, nil
}

// Peek
func (s *LinkedStack) Peek() (int, error) {
	if s.top == nil {
		return 0, fmt.Errorf("stack empty")
	}
	return s.top.val, nil
}

func (s *LinkedStack) IsEmpty() bool {
	return s.size == 0
}

func (s *LinkedStack) Size() int {
	return s.size
}
