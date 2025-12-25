package queue

type Queue_interface interface {
	Enqueue(int) error
	Dequeue() (int, error)
	Peek() (int, error)
	IsEmpty() bool
	Size() int
}
