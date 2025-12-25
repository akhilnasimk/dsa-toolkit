package Test

import (
	"testing"

	"github.com/akhilnasimk/dsa-toolkit/DS/queue"
)

// Shared behavior test for any Queue
func testQueueBehavior(t *testing.T, q queue.Queue_interface) {
	// Initially empty
	if !q.IsEmpty() {
		t.Fatalf("expected queue to be empty")
	}

	// Enqueue
	if err := q.Enqueue(10); err != nil {
		t.Fatalf("unexpected error on enqueue: %v", err)
	}
	if err := q.Enqueue(20); err != nil {
		t.Fatalf("unexpected error on enqueue: %v", err)
	}
	if err := q.Enqueue(30); err != nil {
		t.Fatalf("unexpected error on enqueue: %v", err)
	}

	if q.Size() != 3 {
		t.Fatalf("expected size 3, got %d", q.Size())
	}

	// Peek
	val, err := q.Peek()
	if err != nil || val != 10 {
		t.Fatalf("expected peek 10, got %d (err=%v)", val, err)
	}

	// Dequeue
	val, err = q.Dequeue()
	if err != nil || val != 10 {
		t.Fatalf("expected dequeue 10, got %d (err=%v)", val, err)
	}

	val, _ = q.Dequeue()
	if val != 20 {
		t.Fatalf("expected dequeue 20, got %d", val)
	}

	val, _ = q.Dequeue()
	if val != 30 {
		t.Fatalf("expected dequeue 30, got %d", val)
	}

	// Queue should be empty now
	if !q.IsEmpty() {
		t.Fatalf("expected queue to be empty after dequeues")
	}

	// Underflow check
	_, err = q.Dequeue()
	if err == nil {
		t.Fatalf("expected error on dequeue from empty queue")
	}

	_, err = q.Peek()
	if err == nil {
		t.Fatalf("expected error on peek from empty queue")
	}
}

// Test Array Queue
func TestArrayQueue(t *testing.T) {
	q := queue.NewArrayQueue()
	testQueueBehavior(t, q)
}

// Test Linked Queue
func TestLinkedQueue(t *testing.T) {
	q := queue.NewLinkedQueue()
	testQueueBehavior(t, q)
}
