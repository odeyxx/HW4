# DESIGN.md (Simplified)

## Goal
We implement **two concurrent queues**:
1. **Lock-Free Queue** (Michael & Scott, 1996)
2. **Two-Lock Queue** (one lock for head, one for tail)

Both queues are **FIFO** and use a **dummy node** at the front to simplify operations.

---

## Lock-Free Queue (Non-Blocking)

**Idea:** Use `atomic.CompareAndSwap` instead of locks.

- `head` → always points to the dummy or next real node
- `tail` → tries to point to the last node (may lag; threads help update)

### Enqueue
- Create new node
- Try to attach it to the current tail
- If tail pointer is behind, we help move it forward

### Dequeue
- Read the node after head
- If empty → return false
- Move head forward using CAS

**Strength:** Scales better when many threads run at once (no lock blocking).

---

## Two-Lock Queue (Blocking)
Uses:
- `head lock` for dequeue
- `tail lock` for enqueue

This allows:
- One enqueue and one dequeue can run at the same time.

**Strength:** Very simple and easy to understand.
**Weakness:** Locks can cause slowdown under heavy thread contention.

---

## When Each is Better
| Situation | Better Queue | Reason |
|----------|-------------|--------|
| Few threads / low contention | Two-Lock | Simpler, less overhead |
| Many threads / mixed operations | Lock-Free | Avoids lock delays, scales better |

---

## Files
- `msqueue_lockfree.go` — Lock-Free Queue
- `msqueue_twolock.go` — Two-Lock Queue
- `queue_test.go` — Tests
- `bench_test.go` — Benchmarks
- `README.md` — Run instructions

