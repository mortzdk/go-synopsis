# countmincu

`countmincu` implements **Count-Min Sketch with Conservative Update (CMS-CU)**. It has the exact same two-dimensional matrix layout, error guarantee, and `Point`/`RangeSum`/`Space` behavior as plain Count-Min (see [`pkg/frequency/countmin`](../countmin/)) — only the `Update` rule differs, trading away turnstile (decrement) support for strictly less overestimation error on insert-only streams.

> **Origin**: C. Estan and G. Varghese, "New Directions in Traffic Measurement and Accounting: Focusing on the Elephants, Ignoring the Mice," *ACM SIGCOMM 2002* (journal version: *ACM Transactions on Computer Systems* 21(3), 2003, pp. 270–313) — introduces "conservative update" for multistage filters, the same update rule later adapted to Count-Min.
>
> **Formal analysis**: Y. Ben Mazziane, S. Alouf, G. Neglia, "A Formal Analysis of the Count-Min Sketch with Conservative Updates," [arXiv:2203.14549](https://arxiv.org/pdf/2203.14549), 2022.

## Mathematical Background

Like plain Count-Min, the sketch is a two-dimensional matrix of $d$ rows and $w$ columns, where each row is associated with an independent $c$-universal hash function $h_j(i) \to [0, w-1]$.

### Algorithmic Mechanics

1. **Update ($i, c$) — Conservative Update, $c > 0$ only**:
   - First, find the current minimum estimate across all $d$ rows:
     $$m = \min_{j \in [0, d-1]} M[j, h_j(i)]$$
   - Then raise only the counters still below the new minimum up to it, leaving any counter already at or above that value untouched:
     $$M[j, h_j(i)] \leftarrow \max\!\big(M[j, h_j(i)],\ m + c\big) \quad \text{for each row } j$$
   - This is the entire difference from plain Count-Min's unconditional `M[j, h_j(i)] += c` on every row. Because it only ever raises fewer or equal counters compared to the unconditional increment, every resulting counter — and therefore every `Point` estimate — is `<=` the corresponding plain Count-Min counter, for identical hash seeds and inputs, while still never underestimating the true frequency.
2. **Point Query ($i$)**: identical to plain Count-Min — the minimum observed value across all rows:
   $$\hat{a}_i = \min_{j \in [0, d-1]} M[j, h_j(i)]$$

### Stream Model: Cash-Register only

Conservative Update's "raise only the counters below the new minimum" rule has **no sound inverse for a decrement** — unlike plain Count-Min (and Count-Sketch/Count-Median/SBF), CMS-CU does **not** support the Turnstile Model. `Update` silently no-ops whenever `count <= 0`, matching this repo's flat Cash-Register trackers (`SpaceSaving`, `MisraGries`, `LossyCounting`). Use `pkg/frequency/countmin` instead if deletions are required.

### Error and Confidence Guarantees

Sizing is **identical to plain Count-Min** — Conservative Update changes only the update rule, not the dimensions needed for the same $(\epsilon, \delta)$ guarantee. For a log-base parameter $b \ge 2.0$, approximation error $\epsilon$, and failure probability $\delta$:

- **Width ($w$)**:
  $$w = \lceil \frac{b \cdot c}{\epsilon} \rceil$$
  where $c$ is the universality constant of the chosen hash function.
- **Depth ($d$)**:
  $$d = \lceil \frac{\log_b(1/\delta)}{\log_2(b)} \rceil$$

This guarantees that:
$$a_i \le \hat{a}_i \quad \text{and} \quad P\left(\hat{a}_i > a_i + \epsilon \|A\|_1\right) \le \delta$$

`Init` validates its inputs exactly like Count-Min: the log base $b \ge 2$, $0 < \epsilon \le 0.5$, $0 < \delta \le 0.5$, and the hash function's universality constant $c \ge 1$.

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

// AboveThreshold reports whether every row's counter for i is >= th —
// a cheap conservative membership-style check reusing the sketch's
// existing hash seeds, without computing a full Point estimate.
func (cms *Sketch) AboveThreshold(i int64, th uint64) bool
```

---

## Complexity Analysis

Let $d$ be the depth (number of rows) and $w$ be the width of the sketch:

| Operation | Time Complexity | Space Complexity |
| :--- | :--- | :--- |
| **Update** | $O(d)$ (two passes: find minimum, then raise) | $O(1)$ |
| **Point Query** | $O(d)$ | $O(1)$ |
| **RangeSum** | $O((r-l+1) \cdot d)$ | $O(1)$ |
| **Space** | $O(1)$ | $O(d \cdot w)$ |

`Update` costs the same asymptotic $O(d)$ as plain Count-Min, just with two passes over the row set instead of one (first to find the minimum, then to raise counters), at no extra space.

---

## Parameters

`Init(h uhash.Uhash, b float64, epsilon float64, delta float64) error` and `InitFixed(h uhash.Uhash, b float64, w int64, d int64) error`:

- **h** (`uhash.Uhash`): the hash engine used to derive the sketch's `d` row hash seeds. Its universality constant feeds into the width calculation.
- **b** (`float64`): the logarithm base used for sizing, identical to plain Count-Min. Must be `>= 2`. A larger `b` widens each row (more memory per row) but shrinks the number of rows needed for the same confidence.
- **epsilon** (`float64`): the target additive error relative to the stream's L1 norm. Smaller values require a wider matrix (more columns), trading memory for accuracy.
- **delta** (`float64`): the target failure probability. Smaller values require a deeper matrix (more rows), trading memory and update/query time for confidence.
- **w** (`int64`, `InitFixed` only): an explicit column count, used instead of deriving width from `epsilon` — typically a power of two to enable the fast bit-mask indexing path.
- **d** (`int64`, `InitFixed` only): an explicit row count, used instead of deriving depth from `delta`.

None of these parameters change the Conservative Update rule itself — only its physical dimensions, exactly as for plain Count-Min.

---

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/frequency/countmincu"
	"github.com/mortzdk/go-synopsis/pkg/uhash/multiplyshift"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func main() {
	// Create sketch instance
	s := countmincu.New()

	// Initialize with universal hash function, base = 2.0, epsilon = 0.01, delta = 0.01
	hash := multiplyshift.New2Uni(mwc.New(42))
	err := s.Init(hash, 2.0, 0.01, 0.01)
	if err != nil {
		panic(err)
	}

	// Update stream counts (must be strictly positive — Cash-Register model only;
	// count <= 0 is a silent no-op)
	s.Update(1001, 450)
	s.Update(1001, 50)
	s.Update(2002, 100)

	// Query frequencies
	fmt.Printf("Estimated count of 1001: %d\n", s.Point(1001)) // Outputs: 500
	fmt.Printf("Estimated count of 2002: %d\n", s.Point(2002)) // Outputs: 100
}
```
