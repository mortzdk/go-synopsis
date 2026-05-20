# collection

`collection` provides base interfaces, factories, and utility contracts for custom FIFO (First-In-First-Out) queues and LIFO (Last-In-First-Out) stacks within the Synopsis library.

## Interface Contracts

### FIFO (Queue)
Defined in [fifo.go](file:///home/mortz/Workspace/Synopsis/pkg/collection/fifo.go), it outlines standard queue methods:

```go
type FIFO interface {
	PushBack(item interface{})
	Pop() interface{}
	Len() uint64
	Cap() uint64
	Space() uint64
}

type FIFOFactory func(uint64) FIFO
```

### LIFO (Stack)
Defined in [lifo.go](file:///home/mortz/Workspace/Synopsis/pkg/collection/lifo.go), it outlines standard stack methods:

```go
type LIFO interface {
	PushFront(item interface{})
	Pop() interface{}
	Len() uint64
	Cap() uint64
	Space() uint64
}

type LIFOFactory func() LIFO
```

## Purpose

These abstract interfaces allow algorithms like Hierarchical Heavy Hitters (HHH) to perform breadth-first tree traversals and dynamic bucket consolidation with pluggable queue and stack implementations, optimizing performance and memory safety.
