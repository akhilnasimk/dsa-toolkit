package Test

import (
	"testing"

	stack "github.com/akhilnasimk/dsa-toolkit/DS/Stack"
)

func testStackBehavior(t *testing.T, s stack.Stack_interface) {
	// Initially empty
	if !s.IsEmpty() {
		t.Fatalf("expected stack to be empty")
	}

	// Push
	s.Push(10)
	s.Push(20)
	s.Push(30)

	if s.Size() != 3 {
		t.Fatalf("expected size 3, got %d", s.Size())
	}

	// Peek
	val, err := s.Peek()
	if err != nil || val != 30 {
		t.Fatalf("expected peek 30, got %d (err=%v)", val, err)
	}

	// Pop
	val, err = s.Pop()
	if err != nil || val != 30 {
		t.Fatalf("expected pop 30, got %d (err=%v)", val, err)
	}

	val, _ = s.Pop()
	if val != 20 {
		t.Fatalf("expected pop 20, got %d", val)
	}

	val, _ = s.Pop()
	if val != 10 {
		t.Fatalf("expected pop 10, got %d", val)
	}

	// Empty again
	if !s.IsEmpty() {
		t.Fatalf("expected stack to be empty after pops")
	}

	// Underflow
	_, err = s.Pop()
	if err == nil {
		t.Fatalf("expected underflow error")
	}
}

func TestArrayStack(t *testing.T) {
	s := stack.NewArrayStack()
	testStackBehavior(t, s)
}

func TestLinkedStack(t *testing.T) {
	s := stack.NewLinkedStack()
	testStackBehavior(t, s)
}
