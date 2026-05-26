# countmin

`countmin` implements the **Count-Min Sketch** developed by Graham Cormode and S. Muthukrishnan (2005). It is a highly memory-efficient, probabilistic data structure that provides approximate frequency queries over a stream of elements, ensuring a strict upper-bound guarantee on frequency estimation.

## Mathematical Background

The Count-Min Sketch operates as a two-dimensional matrix of $d$ rows and $w$ columns, where each row is associated with an independent $c$-universal hash function.

### Algorithmic Mechanics

1. **Hash Functions**: For each row $j \in [0, d-1]$:
   - A bucket-selection hash function: $h_j(i) \to [0, w-1]$.
2. **Update ($i, c$)**: For each row $j$, the corresponding column counter is incremented by the value $c \ge 0$:
   $$M[j, h_j(i)] \leftarrow M[j, h_j(j)] + c$$
3. **Point Query ($i$)**: Because collisions can only increase counter values (when $c \ge 0$), the true frequency $a_i$ is guaranteed to be less than or equal to any counter $M[j, h_j(i)]$. The sketch extracts the minimum observed value across all rows to minimize collision bias:
   $$\hat{a}_i = \min_{j \in [0, d-1]} M[j, h_j(i)]$$

### Error and Confidence Guarantees

For a log-base parameter $b \ge 2.0$, approximation error $\epsilon$, and failure probability $\delta$, the matrix dimensions are:
- **Width ($w$)**: Bounded by the L1 norm of the stream:
  $$w = \lceil \frac{b \cdot c}{\epsilon} \rceil$$
  where $c$ is the universality constant of the chosen hash function.
- **Depth ($d$)**: Bounded by the confidence rate:
  $$d = \lceil \frac{\log_b(1/\delta)}{\log_2(b)} \rceil$$

This guarantees that:
$$a_i \le \hat{a}_i \quad \text{and} \quad P\left(\hat{a}_i > a_i + \epsilon \|A\|_1\right) \le \delta$$

---

## Core API & Structs

```go
type Sketch struct {
	width    int64
	depth    int64
	matrix   []uint64
	epsilon  float64
	delta    float64
	hash     uhash.Uhash
	base     float64
}

func New() sketch.Sketch
```

---

## Complexity Analysis

Let $d$ be the depth (number of rows) and $w$ be the width of the sketch:

| Operation | Time Complexity | Space Complexity |
| :--- | :--- | :--- |
| **Update** | $O(d)$ | $O(1)$ |
| **Point Query** | $O(d)$ | $O(1)$ |
| **RangeSum** | $O((r-l+1) \cdot d)$ | $O(1)$ |
| **Space** | $O(1)$ | $O(d \cdot w)$ |

---

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/sketch/countmin"
	"github.com/mortzdk/go-synopsis/pkg/uhash/multiplyshift"
)

func main() {
	// Create sketch instance
	s := countmin.New()

	// Initialize with universal hash function, base = 2.0, epsilon = 0.01, delta = 0.01
	hash := multiplyshift.New2Uni()
	err := s.Init(hash, 2.0, 0.01, 0.01)
	if err != nil {
		panic(err)
	}

	// Update stream counts (must be non-negative)
	s.Update(1001, 450)
	s.Update(1001, 50)
	s.Update(2002, 100)

	// Query frequencies
	fmt.Printf("Estimated count of 1001: %d\n", s.Point(1001)) // Outputs: 500
	fmt.Printf("Estimated count of 2002: %d\n", s.Point(2002)) // Outputs: 100
}
```
