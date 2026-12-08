# countmedian

`countmedian` implements the true **Count-Median Sketch**. It is a probabilistic frequency estimation sketch that mirrors the exact data structure and positive-update mechanics of the **Count-Min Sketch**, but uses a robust **median reduction** during point queries instead of the minimum.

## Mathematical Background

Unlike the Count-Sketch (implemented in `pkg/frequency/countsketch`), which uses zero-mean sign-based hashing ($+1/-1$) to achieve an unbiased estimator with $L_2$ bounds, the Count-Median Sketch operates on standard positive counters (like Count-Min Sketch). Because of this, it natively achieves **$L_1$ frequency bounds** under a standard counter width of $O(1/\epsilon)$.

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
  where $c$ is the universality constant of the hash family, and $b$ is the logarithmic base ($b > 2$, required below).
- **Depth ($d$)**: Count-Min's own `d = ceil(log_b(1/delta))` only bounds the probability that *every* row fails (a valid bound for a MIN estimator), but `Point` here takes the MEDIAN of the $d$ rows, which is wrong only once a *majority* of rows fail — a materially weaker event for the same per-row failure rate. Depth is instead sized via a Hoeffding majority-vote bound on that per-row failure probability $p = 1/b$:
  $$d = \left\lceil \frac{\ln(1/\delta)}{2\left(0.5 - \frac{1}{b}\right)^2} \right\rceil$$
  This requires $b > 2$ (not just $b \ge 2$, as in Count-Min) so that $p < 0.5$ and the bound is finite; `Init`/`InitFixed` reject $b \le 2$ accordingly.

---

## When to use Count-Median?

Count-Min's minimum-extraction estimator is guaranteed to never underestimate, which is useful when a strict upper bound is required, but it also means every collision biases the estimate upward. Count-Median instead extracts the **median** across rows, which is a more robust (lower-variance, less biased) reduction against row-level outliers — whether those outliers come from hash collisions or from decrements applied to other items sharing a bucket.

Both sketches support the same **(strict) Turnstile Model**: `Update`'s count may be negative, as long as every item's true frequency stays non-negative at all times (a counter is always the sum of current non-negative true frequencies of the items hashed to it, so it can never underestimate any one of them). Count-Median's advantage over Count-Min is a tighter, median-based estimate in general — not that Count-Min is unsafe under decrements.

---

## Core API & Structs

```go
type Sketch struct {
	width      int64
	depth      int64
	matrix     []uint64
	medianPool sync.Pool // pools []uint64 scratch buffers for Point, safe for concurrent use
	epsilon    float64
	delta      float64
	hash       uhash.Uhash
	medianFunc median.Func[uint64]
}

func New() frequency.Sketch
func (cms *Sketch) SetMedianFunc(fun median.Func[uint64]) *Sketch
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

`Init(h uhash.Uhash, b float64, epsilon float64, delta float64) error` and `InitFixed(h uhash.Uhash, b float64, w int64, d int64) error`:

- **h** (`uhash.Uhash`): the hash engine used to derive the sketch's `d` row hash seeds. Its universality constant feeds into the width calculation.
- **b** (`float64`): the logarithm base, which sets the per-row failure probability `1/b`. Must be strictly greater than 2 (not just `>= 2` as in Count-Min) so that `1/b` stays below the 0.5 majority threshold the median estimator relies on. A larger `b` widens each row (more memory per row) but shrinks the number of rows needed for the same confidence.
- **epsilon** (`float64`): the target additive error relative to the stream's L1 norm. Smaller values require a wider matrix (more columns), trading memory for accuracy.
- **delta** (`float64`): the target failure probability. Smaller values require a deeper matrix (more rows, via the majority-vote depth formula), trading memory and update/query time for confidence.
- **w** (`int64`, `InitFixed` only): an explicit column count, used instead of deriving width from `epsilon`.
- **d** (`int64`, `InitFixed` only): an explicit row count, used instead of deriving depth from `delta`.
