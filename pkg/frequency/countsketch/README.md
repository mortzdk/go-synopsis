# countsketch

`countsketch` implements the **Count-Sketch** (often referred to in academic literature as the **Count-Sketch** by Charikar, Chen, and Farach-Colton). It is a probabilistic, unbiased frequency estimation sketch designed to track item occurrences in highly active data streams.

## Mathematical Background

Unlike the Count-Min Sketch, which only allows positive updates and systematically overestimates frequencies due to hash collisions, the Count-Sketch leverages **sign-based hashing** to achieve an unbiased estimator ($E[\hat{a}_i] = a_i$) that supports both additions and subtractions (increments and decrements).

### Algorithmic Mechanics

1. **Hash Functions**: For each row $j \in [0, d-1]$:
   - A bucket-selection hash function: $h_j(i) \to [0, w-1]$.
   - An independent sign-hashing function: $s_j(i) \to \{-1, +1\}$.
2. **Update ($i, c$)**: For each row $j$:
   $$M[j, h_j(i)] \leftarrow M[j, h_j(i)] + c \cdot s_j(i)$$
3. **Point Query ($i$)**: An estimation is computed for each row $j$:
   $$E_j = M[j, h_j(i)] \cdot s_j(i)$$
   The final estimate $\hat{a}_i$ is the median of these row estimates:
   $$\hat{a}_i = \text{Median}(E_0, E_1, \dots, E_{d-1})$$

The median is computed in-place using a customizable selection function (`Func`), which defaults to the high-performance expected $O(d)$ **Floyd-Rivest algorithm**.

### Error and Confidence Bounds

For parameters $\epsilon$ (error bound) and $\delta$ (failure probability):
- **Width ($w$)**: Bounded by the L2 norm of the stream (variance):
  $$w = \lceil \frac{k \cdot c}{\epsilon^2} \rceil$$
  where $c$ is the universality constant of the hash family, and $1/k$ (with $k > 2$) is the probability of a bucket deviating from its expected variance.
- **Depth ($d$)**: Each row fails (deviates from the per-bucket variance bound) with probability $q = 1/k$ ($k > 2$, so $q < 0.5$). The median across rows is wrong only once a *majority* of rows fail, so depth is sized via a Hoeffding majority-vote bound:
  $$d = \left\lceil \frac{\ln(1/\delta)}{2\left(0.5 - \frac{1}{k}\right)^2} \right\rceil$$
  (A prior formula, $\frac{1}{6}-\frac{1}{3k}$, is the exact Chernoff bound only at the specific case $k=3$, where it coincides with the general Hoeffding form above; generalized naively to all $k$ it under-provisioned depth for $k$ between 2 and 3.)

---

## Core API & Structs

```go
type Sketch struct {
	width      int64
	depth      int64
	matrix     []int64
	medianPool sync.Pool // pools []int64 scratch buffers for Point, safe for concurrent use
	epsilon    float64
	delta      float64
	hash       uhash.Uhash
	medianFunc median.Func[int64]
}

func New() frequency.Sketch
func (cms *Sketch) SetMedianFunc(fun median.Func[int64]) *Sketch
```

---

## Concurrency

`Point`/`RangeSum` may be called concurrently with themselves and each other on a shared `*Sketch` — per-call scratch state is pooled via `sync.Pool`, not stored in a struct field. `Update` is **not** safe for concurrent use, with itself or with a concurrent `Point`: it writes directly into the shared counter matrix with no synchronization.

---

## Complexity Analysis

Let $d$ be the depth (number of rows) and $w$ be the width of the sketch:

| Operation | Time Complexity (Average) | Time Complexity (Worst) | Space Complexity |
| :--- | :--- | :--- | :--- |
| **Update** | $O(d)$ | $O(d)$ | $O(1)$ |
| **Point Query** | $O(d)$ (Floyd-Rivest selection) | $O(d^2)$ (Floyd-Rivest worst case) | $O(d)$ (temp median buffer) |
| **Space** | $O(1)$ | $O(1)$ | $O(d \cdot w)$ |

---

## Parameters

`Init(h uhash.Uhash, k float64, epsilon float64, delta float64) error` and `InitFixed(h uhash.Uhash, k float64, w int64, d int64) error`:

- **h** (`uhash.Uhash`): the hash engine used to derive each row's bucket-selection hash and its independent sign-hash. Its universality constant feeds into the width calculation.
- **k** (`float64`): controls the per-row probability `1/k` that a bucket's estimate deviates beyond its expected variance. Must be strictly greater than 2, so `1/k` stays below the 0.5 majority threshold the median estimator relies on. A larger `k` widens each row (more memory per row, since width scales with `k/epsilon^2`) but shrinks the number of rows needed for the same confidence.
- **epsilon** (`float64`): the target error bound relative to the stream's L2 norm (variance). Smaller values require a quadratically wider matrix (`width ~ 1/epsilon^2`), trading memory for accuracy.
- **delta** (`float64`): the target failure probability. Smaller values require a deeper matrix (more rows, via the majority-vote depth formula), trading memory and update/query time for confidence.
- **w** (`int64`, `InitFixed` only): an explicit column count, used instead of deriving width from `epsilon`.
- **d** (`int64`, `InitFixed` only): an explicit row count, used instead of deriving depth from `delta`.

---

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/frequency/countsketch"
	"github.com/mortzdk/go-synopsis/pkg/median"
	"github.com/mortzdk/go-synopsis/pkg/uhash/multiplyshift"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func main() {
	// Create sketch instance
	s := countsketch.New()

	// Initialize with universal hash function, k parameter, epsilon, and delta
	// k = 3, epsilon = 0.05, delta = 0.01
	hash := multiplyshift.New2Uni(mwc.New(42))
	err := s.Init(hash, 3.0, 0.05, 0.01)
	if err != nil {
		panic(err)
	}

	// Optional: Override selection algorithm to Wirth or Quickselect if desired
	s.(*countsketch.Sketch).SetMedianFunc(median.Wirth)

	// Stream updates (supports positive and negative counts)
	s.Update(42, 500)
	s.Update(42, -100)
	s.Update(99, 1500)

	// Estimate frequencies
	fmt.Printf("Estimated count of 42: %d\n", s.Point(42)) // Outputs: ~400
	fmt.Printf("Estimated count of 99: %d\n", s.Point(99)) // Outputs: ~1500
}
```
