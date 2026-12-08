# queue

`queue` provides a concrete, high-performance circular FIFO and LIFO queue implementation backed by a generic slice (`[]T`), eliminating `interface{}` boxing overhead. This implementation features power-of-two index wrapping for fast arithmetic and dynamic capacity adjustment.

## Design and Mechanics

### Power-of-Two Wrap-Around
Standard circular queues use the modulo operator (`(index + 1) % capacity`) to wrap indices around the underlying array. Modulo operations are computationally expensive on modern CPUs. To optimize the hot paths (`PushBack`, `PushFront`, `Pop`), this implementation restricts the queue capacity to a power of two. This enables index wrap-around to be computed using a bitwise AND operation:
$$\text{next\_index} = (\text{index} + 1) \wedge (\text{capacity} - 1)$$

### Amortized $O(1)$ Dynamic Resizing
The queue dynamically resizes its capacity based on the volume of stored elements to prevent memory bloat and overflow:
- **Expansion**: When the queue is full (`length == capacity` during a push), the underlying slice capacity is doubled ($2 \times \text{capacity}$).
- **Contraction**: To avoid memory fragmentation, when the queue's length drops below one-quarter of the capacity ($\text{length} < \text{capacity} / 4$), the slice capacity is halved ($\text{capacity} / 2$). Contraction never shrinks the capacity below 16, to avoid thrashing at small sizes.

Both operations run in $O(n)$ to copy the elements in correct circular order, yielding an amortized time complexity of $O(1)$ per push/pop operation.

---

## Core API & Structs

```go
type Queue[T any] struct {
	data     []T
	head     uint64
	tail     uint64
	length   uint64
	capacity uint64
}

func NewFIFO[T any](size uint64) collection.FIFO[T]
func NewLIFO[T any](size uint64) collection.LIFO[T]
```

---

## Complexity Analysis

| Operation | Time Complexity (Amortized) | Time Complexity (Worst Case) | Space Complexity |
| :--- | :--- | :--- | :--- |
| **NewFIFO / NewLIFO** | $O(1)$ | $O(1)$ | $O(\text{capacity})$ |
| **PushBack** | $O(1)$ | $O(n)$ (resizing) | $O(1)$ |
| **PushFront** | $O(1)$ | $O(n)$ (resizing) | $O(1)$ |
| **Pop** | $O(1)$ | $O(n)$ (resizing) | $O(1)$ |
| **Space** | $O(1)$ | $O(1)$ | $O(1)$ |

---

## Parameters

- **size** (`uint64`): the requested initial capacity. It is rounded up to the
  next power of two internally (`nextPowerOf2`) so that index wrap-around can use
  a fast bitwise AND instead of a modulo — e.g. passing `5` allocates a backing
  array of `8`. This only sets the starting capacity, not a hard limit: the queue
  still grows (doubling) when it fills up and shrinks (halving, down to a floor
  of 16) when usage drops below a quarter of capacity, so picking a reasonable
  initial size mainly avoids a few early reallocations rather than acting as a
  strict memory bound.

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/collection/queue"
)

func main() {
	// Create a new FIFO queue of strings. The initial size of 5 is rounded up to 8 (next power of 2).
	q := queue.NewFIFO[string](5)

	q.PushBack("first")
	q.PushBack("second")
	q.PushBack("third")

	fmt.Printf("Queue Length: %d\n", q.Len()) // Outputs: 3

	val1 := q.Pop()
	fmt.Printf("Popped: %v\n", val1) // Outputs: first

	val2 := q.Pop()
	fmt.Printf("Popped: %v\n", val2) // Outputs: second
}
```
