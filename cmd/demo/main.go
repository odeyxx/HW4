package main

import (
	"fmt"
	"go-msqueue/msqueue"
)

func main() {
	lf := msqueue.NewLockFreeQueue[int]()
	tl := msqueue.NewTwoLockQueue[int]()

	for i := 1; i <= 5; i++ {
		lf.Enqueue(i)
		tl.Enqueue(i)
	}
	for i := 0; i < 5; i++ {
		v1, _ := lf.Dequeue()
		v2, _ := tl.Dequeue()
		fmt.Println("lockfree:", v1, "twolock:", v2)
	}
}
