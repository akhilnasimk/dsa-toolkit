package queue

import "fmt"

type node struct {
	val  int
	next *node
}

type linkedQueue struct {
	front *node
	rear  *node
	size  int
}

// Constructor
func NewLinkedQueue() Queue_interface {
	return &linkedQueue{}
}

func (q *linkedQueue) Enqueue(val int) error {
	n := &node{val: val}
	if q.rear == nil {
		q.front = n
		q.rear = n
	} else {
		q.rear.next = n
		q.rear = n
	}
	q.size++
	return nil
}

func (q *linkedQueue) Dequeue() (int, error) {
	if q.IsEmpty() {
		return 0, fmt.Errorf("queue is empty")
	}
	res := q.front.val
	q.front = q.front.next
	if q.front == nil {
		q.rear = nil
	}
	q.size--
	return res, nil
}

func (q *linkedQueue) Peek() (int, error) {
	if q.IsEmpty() {
		return 0, fmt.Errorf("queue is empty")
	}
	return q.front.val, nil
}

func (q *linkedQueue) IsEmpty() bool {
	return q.size == 0
}

func (q *linkedQueue) Size() int {
	return q.size
}
