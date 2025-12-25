package queue

import "fmt"

type arrayQueue struct {
	data []int
}

// Constructor
func NewArrayQueue() Queue_interface {
	return &arrayQueue{
		data: make([]int, 0),
	}
}

func (q *arrayQueue) Enqueue(val int) error {
	q.data = append(q.data, val)
	return nil
}

func (q *arrayQueue) Dequeue() (int, error) {
	if q.IsEmpty() {
		return 0, fmt.Errorf("queue is empty")
	}
	res := q.data[0]
	q.data = q.data[1:]
	return res, nil
}

func (q *arrayQueue) Peek() (int, error) {
	if q.IsEmpty() {
		return 0, fmt.Errorf("queue is empty")
	}
	return q.data[0], nil
}

func (q *arrayQueue) IsEmpty() bool {
	return len(q.data) == 0
}

func (q *arrayQueue) Size() int {
	return len(q.data)
}
