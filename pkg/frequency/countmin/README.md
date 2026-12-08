# countmin

`countmin` implements the **Count-Min Sketch** developed by Graham Cormode and S. Muthukrishnan (2005). It is a highly memory-efficient, probabilistic data structure that provides approximate frequency queries over a stream of elements, ensuring a strict upper-bound guarantee on frequency estimation.

## Mathematical Background

The Count-Min Sketch operates as a two-dimensional matrix of $d$ rows and $w$ columns, where each row is associated with an independent $c$-universal hash function.

### Algorithmic Mechanics

1. **Hash Functions**: For each row $j \in [0, d-1]$:
   - A bucket-selection hash function: $h_j(i) \to [0, w-1]$.
2. **Update ($i, c$)**: For each row $j$, the corresponding column counter is adjusted by the value $c$:
   $$M[j, h_j(i)] \leftarrow M[j, h_j(i)] + c$$
   Count-Min supports the **(strict) Turnstile Model**: $c$ may be negative (a decrement), as long as every item's true frequency stays non-negative at all times. Under that precondition every cell remains the sum of the current (non-negative) true frequencies of all items hashed to it, so it can never drop below any individual $a_i$ — decrementing an item below its true zero point is a caller error the sketch cannot detect, since it holds no per-item state to validate against.
3. **Point Query ($i$)**: Because every counter is a sum of non-negative true frequencies, the true frequency $a_i$ is guaranteed to be less than or equal to any counter $M[j, h_j(i)]$. The sketch extracts the minimum observed value across all rows to minimize collision bias:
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

`Init` validates its inputs: the log base $b \ge 2$, $0 < \epsilon \le 0.5$, $0 < \delta \le 0.5$, and the hash function's universality constant $c \ge 1$; out-of-range values return an error rather than silently producing an under-sized sketch.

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

func New() frequency.Sketch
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

## Parameters

`Init(h uhash.Uhash, b float64, epsilon float64, delta float64) error` and `InitFixed(h uhash.Uhash, b float64, w int64, d int64) error`:

- **h** (`uhash.Uhash`): the hash engine used to derive the sketch's `d` row hash seeds. Its universality constant feeds directly into the width calculation, so a lower-collision hash function yields tighter real-world accuracy at the same width.
- **b** (`float64`): the logarithm base, which trades row width against row count. Must be `>= 2.0`. A larger `b` widens each row (more columns, more memory per row) but shrinks the number of rows needed to hit the same failure probability.
- **epsilon** (`float64`): the target additive error relative to the stream's L1 norm. Smaller values require a wider matrix (more columns), trading memory for tighter overestimation bounds.
- **delta** (`float64`): the target failure probability — the chance the error bound is violated. Smaller values require a deeper matrix (more rows), trading memory and slower `Update`/`Point` (one hash + one memory write/read per row) for higher confidence.
- **w** (`int64`, `InitFixed` only): an explicit column count, used instead of deriving width from `epsilon` — typically a power of two to enable the fast bit-mask indexing path described below.
- **d** (`int64`, `InitFixed` only): an explicit row count, used instead of deriving depth from `delta`.

---

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/frequency/countmin"
	"github.com/mortzdk/go-synopsis/pkg/uhash/multiplyshift"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func main() {
	// Create sketch instance
	s := countmin.New()

	// Initialize with universal hash function, base = 2.0, epsilon = 0.01, delta = 0.01
	hash := multiplyshift.New2Uni(mwc.New(42))
	err := s.Init(hash, 2.0, 0.01, 0.01)
	if err != nil {
		panic(err)
	}

	// Update stream counts (negative counts/decrements are allowed too, as
	// long as every item's true frequency stays non-negative at all times)
	s.Update(1001, 450)
	s.Update(1001, 50)
	s.Update(2002, 100)

	// Query frequencies
	fmt.Printf("Estimated count of 1001: %d\n", s.Point(1001)) // Outputs: 500
	fmt.Printf("Estimated count of 2002: %d\n", s.Point(2002)) // Outputs: 100
}
```
