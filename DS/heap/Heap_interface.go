package heap



type HeapInterface interface {
    Insert(val int)
    Extract() int
    Peek() int
    Size() int
    IsEmpty() bool
}