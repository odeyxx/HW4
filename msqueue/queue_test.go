package msqueue

import (
	"sync"
	"testing"
)

func TestLockFreeQueue_Basic(t *testing.T) {
	q := NewLockFreeQueue[int]()
	if _, ok := q.Dequeue(); ok {
		t.Fatalf("expected empty")
	}
	q.Enqueue(1)
	q.Enqueue(2)
	a, _ := q.Dequeue()
	b, _ := q.Dequeue()
	if a != 1 || b != 2 {
		t.Fatalf("got %d %d", a, b)
	}
	if _, ok := q.Dequeue(); ok {
		t.Fatalf("expected empty")
	}
}

func TestTwoLockQueue_Basic(t *testing.T) {
	q := NewTwoLockQueue[int]()
	if _, ok := q.Dequeue(); ok {
		t.Fatalf("expected empty")
	}
	q.Enqueue(1)
	q.Enqueue(2)
	a, _ := q.Dequeue()
	b, _ := q.Dequeue()
	if a != 1 || b != 2 {
		t.Fatalf("got %d %d", a, b)
	}
	if _, ok := q.Dequeue(); ok {
		t.Fatalf("expected empty")
	}
}

func TestLockFreeQueue_Concurrent(t *testing.T) {
	q := NewLockFreeQueue[int]()
	var wg sync.WaitGroup
	prod := 4
	per := 1000
	for p := 0; p < prod; p++ {
		wg.Add(1)
		go func(base int) {
			defer wg.Done()
			for i := 0; i < per; i++ {
				q.Enqueue(base*per + i)
			}
		}(p)
	}
	wg.Wait()

	seen := make(map[int]bool)
	var mu sync.Mutex
	var wg2 sync.WaitGroup
	cons := 4
	for c := 0; c < cons; c++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			for {
				v, ok := q.Dequeue()
				if !ok {
					return
				}
				mu.Lock()
				seen[v] = true
				mu.Unlock()
			}
		}()
	}
	wg2.Wait()

	if len(seen) != prod*per {
		t.Fatalf("want %d got %d", prod*per, len(seen))
	}
}

func TestTwoLockQueue_Concurrent(t *testing.T) {
	q := NewTwoLockQueue[int]()
	var wg sync.WaitGroup
	prod := 4
	per := 1000
	for p := 0; p < prod; p++ {
		wg.Add(1)
		go func(base int) {
			defer wg.Done()
			for i := 0; i < per; i++ {
				q.Enqueue(base*per + i)
			}
		}(p)
	}
	wg.Wait()

	seen := make(map[int]bool)
	var mu sync.Mutex
	var wg2 sync.WaitGroup
	cons := 4
	for c := 0; c < cons; c++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			for {
				v, ok := q.Dequeue()
				if !ok {
					return
				}
				mu.Lock()
				seen[v] = true
				mu.Unlock()
			}
		}()
	}
	wg2.Wait()

	if len(seen) != prod*per {
		t.Fatalf("want %d got %d", prod*per, len(seen))
	}
}
