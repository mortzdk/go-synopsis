# list

`list` provides a doubly-linked list implementation of the `collection.FIFO` and `collection.LIFO` interfaces, backed by the standard library's `container/list`.

## Factory Functions

```go
func NewFIFO[T any](_ uint64) collection.FIFO[T]
func NewLIFO[T any](_ uint64) collection.LIFO[T]
```

## Features

- **Dynamic Growth**: Doubly linked nodes allow the collection to grow or shrink dynamically with $O(1)$ insertions and removals.
- **Pluggable Architecture**: Fully supports both FIFO (via `PushBack` + `Pop`, which always removes the front element) and LIFO (via `PushFront` + the same `Pop`) usage patterns, making it highly versatile for breadth-first and depth-first streaming sketch traversal.
- **Accurate Space Estimation**: Implements the `Space()` contract using `unsafe.Sizeof` to estimate heap footprints during execution.
