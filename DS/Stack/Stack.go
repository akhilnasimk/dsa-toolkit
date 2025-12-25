package stack

type Stack_interface interface {
	Push(int) error
	Pop() (int, error)
	Peek() (int, error)
	IsEmpty() bool
	Size() int
}
