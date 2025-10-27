package msqueue

import (
	"sync/atomic"
)

// node is a single-linked list node.
type node[T any] struct {
	value T
	next  atomic.Pointer[node[T]]
}

// LockFreeQueue implements the Michael–Scott lock-free queue.
// Safe under Go's GC (no explicit reclamation needed).
type LockFreeQueue[T any] struct {
	head atomic.Pointer[node[T]]
	tail atomic.Pointer[node[T]]
}

// NewLockFreeQueue creates an empty queue with a dummy node.
func NewLockFreeQueue[T any]() *LockFreeQueue[T] {
	q := &LockFreeQueue[T]{}
	dummy := &node[T]{}
	q.head.Store(dummy)
	q.tail.Store(dummy)
	return q
}

// Enqueue inserts v at the tail.
func (q *LockFreeQueue[T]) Enqueue(v T) {
	n := &node[T]{value: v}
	for {
		tail := q.tail.Load()
		next := tail.next.Load()
		if next == nil {
			// Tail is pointing to the last node; try to link n.
			if tail.next.CompareAndSwap(nil, n) {
				// Best-effort: swing tail to n.
				q.tail.CompareAndSwap(tail, n)
				return
			}
			// Lost the race; retry.
		} else {
			// Tail is lagging behind; help advance.
			q.tail.CompareAndSwap(tail, next)
		}
	}
}

// Dequeue removes and returns the head item. ok=false if empty.
func (q *LockFreeQueue[T]) Dequeue() (out T, ok bool) {
	var zero T
	for {
		head := q.head.Load()
		tail := q.tail.Load()
		next := head.next.Load()

		if next == nil {
			// Empty
			return zero, false
		}
		if head == tail {
			// Tail is falling behind; help it catch up.
			q.tail.CompareAndSwap(tail, next)
			continue
		}
		v := next.value
		if q.head.CompareAndSwap(head, next) {
			return v, true
		}
		// CAS failed; retry.
	}
}
