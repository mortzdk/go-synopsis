# collection

`collection` provides base interfaces, factories, and utility contracts for high-performance, generic FIFO (First-In-First-Out) queues and LIFO (Last-In-First-Out) stacks within the Synopsis library.

## Interface Contracts

### FIFO (Queue)
Defined in [fifo.go](fifo.go), it outlines standard queue methods using Go generics to eliminate boxing overhead:

```go
type FIFO[T any] interface {
	PushBack(item T)
	Pop() T
	Len() uint64
	Cap() uint64
	Space() uint64
}

type FIFOFactory[T any] func(uint64) FIFO[T]
```

### LIFO (Stack)
Defined in [lifo.go](lifo.go), it outlines standard stack methods:

```go
type LIFO[T any] interface {
	PushFront(item T)
	Pop() T
	Len() uint64
	Cap() uint64
	Space() uint64
}

type LIFOFactory[T any] func() LIFO[T]
```

## Performance Benefits

By utilizing Go generics instead of `interface{}`, the collection primitives achieve significantly higher throughput:

| Implementation | PushBack (ns/op) | **Improvement** |
| :--- | :--- | :--- |
| Original (`interface{}`) | ~120.3 | Baseline |
| **Generic (`T any`)** | **~17.4** | **~7x faster** |

## Purpose

These abstract interfaces allow algorithms like Hierarchical Heavy Hitters (HHH) to perform breadth-first tree traversals and dynamic bucket consolidation with pluggable queue and stack implementations, optimizing performance and memory safety.
