# countmedian

`countmedian` implements the true **Count-Median Sketch**. It is a probabilistic frequency estimation sketch that mirrors the exact data structure and positive-update mechanics of the **Count-Min Sketch**, but uses a robust **median reduction** during point queries instead of the minimum.

## Mathematical Background

Unlike the Count-Sketch (implemented in `pkg/sketch/countsketch`), which uses zero-mean sign-based hashing ($+1/-1$) to achieve an unbiased estimator with $L_2$ bounds, the Count-Median Sketch operates on standard positive counters (like Count-Min Sketch). Because of this, it natively achieves **$L_1$ frequency bounds** under a standard counter width of $O(1/\epsilon)$.

### Algorithmic Mechanics

1. **Update ($i, c$)**: For each row $j \in [0, d-1]$:
   $$M[j, h_j(i)] \leftarrow M[j, h_j(i)] + c$$
2. **Point Query ($i$)**: An estimation is gathered from each row $j$:
   $$E_j = M[j, h_j(i)]$$
   The final estimate $\hat{a}_i$ is the median of these row estimates:
   $$\hat{a}_i = \text{Median}(E_0, E_1, \dots, E_{d-1})$$

The median is computed in-place using a customizable selection function (`Func`), which defaults to the high-performance expected $O(d)$ **Floyd-Rivest algorithm** (or **QuickSelect** for smaller depths).

### Dimensions & Bounds

For parameters $\epsilon$ (error bound) and $\delta$ (failure probability):
- **Width ($w$)**: Bounded by the $L_1$ norm of the stream (identical to Count-Min):
  $$w = \lceil \frac{b \cdot c}{\epsilon} \rceil$$
  where $c$ is the universality constant of the hash family, and $b$ is the logarithmic base.
- **Depth ($d$)**: Bounded by the logarithmic failure rate:
  $$d = \lceil \frac{\log_b(1/\delta)}{\log_2(b)} \rceil$$

---

## When to use Count-Median?

While Count-Min is excellent for streams with positive increments, it behaves poorly under negative updates or deletions (the **Turnstile Model**) because a single low-valued counter underestimation due to a deletion will pull down the entire minimum query.

**Count-Median** is highly robust under deletions because the median is a **robust estimator** that is extremely resilient against single outliers. Even if a few row counters are corrupted or underestimated due to deletions, the median estimator remains stable around the true count.

---

## Core API & Structs

```go
type Sketch struct {
	width      int64
	depth      int64
	matrix     []uint64
	median     []uint64
	epsilon    float64
	delta      float64
	hash       uhash.Uhash
	medianFunc median.Func[uint64]
}

func New() sketch.Sketch
func (cms *Sketch) SetMedianFunc(fun median.Func[uint64]) *Sketch
```

---

## Complexity Analysis

Let $d$ be the depth (number of rows) and $w$ be the width of the sketch:

| Operation | Time Complexity (Average) | Time Complexity (Worst) | Space Complexity |
| :--- | :--- | :--- | :--- |
| **Update** | $O(d)$ | $O(d)$ | $O(1)$ |
| **Point Query** | $O(d)$ (Floyd-Rivest selection) | $O(d^2)$ (Floyd-Rivest worst case) | $O(d)$ (temp median buffer) |
| **Space** | $O(1)$ | $O(1)$ | $O(d \cdot w)$ |
