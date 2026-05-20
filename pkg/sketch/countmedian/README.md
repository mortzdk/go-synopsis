# countmedian

`countmedian` implements the **Count-Median Sketch** (often referred to in academic literature as the **Count-Sketch** by Charikar, Chen, and Farach-Colton). It is a probabilistic, unbiased frequency estimation sketch designed to track item occurrences in highly active data streams.

## Mathematical Background

Unlike the Count-Min Sketch, which only allows positive updates and systematically overestimates frequencies due to hash collisions, the Count-Median Sketch leverages **sign-based hashing** to achieve an unbiased estimator ($E[\hat{a}_i] = a_i$) that supports both additions and subtractions (increments and decrements).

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

The median is computed in-place using a customizable selection function (`MedianFunc`), which defaults to the high-performance expected $O(d)$ **Floyd-Rivest algorithm**.

### Error and Confidence Bounds

For parameters $\epsilon$ (error bound) and $\delta$ (failure probability):
- **Width ($w$)**: Bounded by the L2 norm of the stream (variance):
  $$w = \lceil \frac{k \cdot c}{\epsilon^2} \rceil$$
  where $c$ is the universality constant of the hash family, and $1/k$ (with $k > 2$) is the probability of a bucket deviating from its expected variance.
- **Depth ($d$)**: Bounded by the logarithmic failure rate:
  $$d = \lceil \frac{\ln(1/\delta)}{\frac{1}{6} - \frac{1}{3k}} \rceil$$

---

## Core API & Structs

```go
type Sketch struct {
	width      int64
	depth      int64
	matrix     []int64
	median     []int64
	epsilon    float64
	delta      float64
	hash       uhash.Uhash
	medianFunc median.MedianFunc
}

func New() sketch.Sketch
func (cms *Sketch) SetMedianFunc(fun median.MedianFunc) *Sketch
```

---

## Complexity Analysis

Let $d$ be the depth (number of rows) and $w$ be the width of the sketch:

| Operation | Time Complexity (Average) | Time Complexity (Worst) | Space Complexity |
| :--- | :--- | :--- | :--- |
| **Update** | $O(d)$ | $O(d)$ | $O(1)$ |
| **Point Query** | $O(d)$ (Floyd-Rivest selection) | $O(d^2)$ (Floyd-Rivest worst case) | $O(d)$ (temp median buffer) |
| **Space** | $O(1)$ | $O(1)$ | $O(d \cdot w)$ |

---

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/median"
	"github.com/mortzdk/go-synopsis/pkg/sketch/countmedian"
	"github.com/mortzdk/go-synopsis/pkg/uhash/multiplyshift"
)

func main() {
	// Create sketch instance
	s := countmedian.New()

	// Initialize with universal hash function, k parameter, epsilon, and delta
	// k = 3, epsilon = 0.05, delta = 0.01
	hash := multiplyshift.New2Uni()
	err := s.Init(hash, 3.0, 0.05, 0.01)
	if err != nil {
		panic(err)
	}

	// Optional: Override selection algorithm to Wirth or Quickselect if desired
	s.(*countmedian.Sketch).SetMedianFunc(median.MedianWirth)

	// Stream updates (supports positive and negative counts)
	s.Update(42, 500)
	s.Update(42, -100)
	s.Update(99, 1500)

	// Estimate frequencies
	fmt.Printf("Estimated count of 42: %d\n", s.Point(42)) // Outputs: ~400
	fmt.Printf("Estimated count of 99: %d\n", s.Point(99)) // Outputs: ~1500
}
```
