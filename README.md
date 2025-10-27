# go-msqueue

Michael–Scott concurrent queue in Go:

- `LockFreeQueue[T]` — lock-free (CAS) Michael–Scott queue
- `TwoLockQueue[T]` — head-lock/tail-lock queue (Michael–Scott two-lock)



## Run tests
```
go test ./...
```

## Run benchmarks
```
# Default CPU count
go test -bench=. -run=^$ ./bench

# With N threads per worker (parallelism)
go test -bench=. -run=^$ -benchmem -cpu=1,2,4,8 ./bench

# Force specific GOMAXPROCS (e.g., simulate fewer CPUs)
GOMAXPROCS=4 go test -bench=. -run=^$ ./bench
```

## Demo program
```
go run ./cmd/demo
```
