package msqueue

import "sync"

// TwoLockQueue implements a Michael–Scott two-lock queue.
// Enqueues take tail lock, dequeues take head lock.
type TwoLockQueue[T any] struct {
	hmu  sync.Mutex
	tmu  sync.Mutex
	head *node[T]
	tail *node[T]
}

func NewTwoLockQueue[T any]() *TwoLockQueue[T] {
	d := &node[T]{}
	return &TwoLockQueue[T]{head: d, tail: d}
}

func (q *TwoLockQueue[T]) Enqueue(v T) {
	n := &node[T]{value: v}
	q.tmu.Lock()
	q.tail.next.Store(n)
	q.tail = n
	q.tmu.Unlock()
}

func (q *TwoLockQueue[T]) Dequeue() (out T, ok bool) {
	q.hmu.Lock()
	defer q.hmu.Unlock()
	var zero T
	first := q.head
	next := first.next.Load()
	if next == nil {
		return zero, false
	}
	q.head = next
	return next.value, true
}
