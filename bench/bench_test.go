package bench

import (
	"math/rand"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"go-msqueue/msqueue"
)

// Helper workload items
type smallItem struct {
	a, b, c int64
}

// Simple mixed producer/consumer using testing.B's RunParallel.
func runParallel(b *testing.B, body func(pb *testing.PB, id int)) {
	var id int64
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		myid := int(atomic.AddInt64(&id, 1)) - 1
		body(pb, myid)
	})
}

// Enqueue-only (producer throughput)
func Benchmark_EnqueueOnly_LockFree(b *testing.B) {
	q := msqueue.NewLockFreeQueue[smallItem]()
	runParallel(b, func(pb *testing.PB, id int) {
		r := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)))
		for pb.Next() {
			q.Enqueue(smallItem{r.Int63(), r.Int63(), r.Int63()})
		}
	})
}

func Benchmark_EnqueueOnly_TwoLock(b *testing.B) {
	q := msqueue.NewTwoLockQueue[smallItem]()
	runParallel(b, func(pb *testing.PB, id int) {
		r := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)))
		for pb.Next() {
			q.Enqueue(smallItem{r.Int63(), r.Int63(), r.Int63()})
		}
	})
}

// Dequeue-only (consumer throughput) — prefill queue with N items per worker.
func Benchmark_DequeueOnly_LockFree(b *testing.B) {
	q := msqueue.NewLockFreeQueue[smallItem]()
	prefill := b.N * runtime.GOMAXPROCS(0)
	for i := 0; i < prefill; i++ {
		q.Enqueue(smallItem{int64(i), int64(i), int64(i)})
	}
	b.ResetTimer()
	runParallel(b, func(pb *testing.PB, _ int) {
		var x smallItem
		for pb.Next() {
			_, ok := q.Dequeue()
			if !ok {
				// avoid dead loop if queue empties
				q.Enqueue(x)
			}
		}
	})
}

func Benchmark_DequeueOnly_TwoLock(b *testing.B) {
	q := msqueue.NewTwoLockQueue[smallItem]()
	prefill := b.N * runtime.GOMAXPROCS(0)
	for i := 0; i < prefill; i++ {
		q.Enqueue(smallItem{int64(i), int64(i), int64(i)})
	}
	b.ResetTimer()
	runParallel(b, func(pb *testing.PB, _ int) {
		var x smallItem
		for pb.Next() {
			_, ok := q.Dequeue()
			if !ok {
				q.Enqueue(x)
			}
		}
	})
}

// Mixed 50/50
func Benchmark_Mixed50_LockFree(b *testing.B) {
	q := msqueue.NewLockFreeQueue[string]()
	runParallel(b, func(pb *testing.PB, id int) {
		r := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)))
		for pb.Next() {
			if r.Intn(2) == 0 {
				q.Enqueue(uuid.NewString())
			} else {
				q.Dequeue()
			}
		}
	})
}

func Benchmark_Mixed50_TwoLock(b *testing.B) {
	q := msqueue.NewTwoLockQueue[string]()
	runParallel(b, func(pb *testing.PB, id int) {
		r := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)))
		for pb.Next() {
			if r.Intn(2) == 0 {
				q.Enqueue(uuid.NewString())
			} else {
				q.Dequeue()
			}
		}
	})
}

// Producer-burst / few consumers
func Benchmark_ProdBurstFewCons_LockFree(b *testing.B) {
	q := msqueue.NewLockFreeQueue[int]()
	prodRatio := 4 // 4x producers to consumers
	runParallel(b, func(pb *testing.PB, id int) {
		for pb.Next() {
			if id%prodRatio == 0 {
				q.Dequeue()
			} else {
				q.Enqueue(id)
			}
		}
	})
}

func Benchmark_ProdBurstFewCons_TwoLock(b *testing.B) {
	q := msqueue.NewTwoLockQueue[int]()
	prodRatio := 4
	runParallel(b, func(pb *testing.PB, id int) {
		for pb.Next() {
			if id%prodRatio == 0 {
				q.Dequeue()
			} else {
				q.Enqueue(id)
			}
		}
	})
}
