package stack

import "fmt"

type ArrayStack struct {
	data []int
}

// Constructor
func NewArrayStack() Stack_interface {
	return &ArrayStack{
		data: []int{},
	}
}

func (s *ArrayStack) Push(val int) error {
	s.data = append(s.data, val)
	return nil
}

func (s *ArrayStack) Pop() (int, error) {
	if len(s.data) == 0 {
		return 0, fmt.Errorf("stack underflow")
	}
	res := s.data[len(s.data)-1]
	s.data = s.data[:len(s.data)-1]
	return res, nil
}

func (s *ArrayStack) Peek() (int, error) {
	if len(s.data) == 0 {
		return 0, fmt.Errorf("stack empty")
	}
	return s.data[len(s.data)-1], nil
}

func (s *ArrayStack) IsEmpty() bool {
	return len(s.data) == 0
}

func (s *ArrayStack) Size() int {
	return len(s.data)
}
