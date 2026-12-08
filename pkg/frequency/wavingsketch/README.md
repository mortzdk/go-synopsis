# wavingsketch — WavingSketch (Point Query Mode)

`wavingsketch` implements a **WavingSketch** for frequency estimation in data streams, operating in **Point Query Mode**. The WavingSketch combines a bucket-based candidate tracking mechanism with signed noise accounting, providing unbiased L2-norm frequency estimates with strong probabilistic guarantees.

> **Reference**: Z. Liu, Y. Chen, Y. Wan, T. Yang, et al., "WavingSketch: An Unbiased and Generic Sketch for Finding Top-k Items in Data Streams," *ACM KDD 2020*, pp. 1574–1584.

---

## Algorithm Overview

WavingSketch maintains a `d × w` matrix of **Buckets**, where each Bucket stores:
- `Item` — the current candidate item key
- `Count` — the candidate's estimated frequency
- `Noise` — a signed noise accumulator for all other items mapping to this bucket

Two independent hash families are used per row:
1. A **position hash** that maps an item to a column index in `[0, w)`.
2. A **sign hash** that maps an item to `{-1, +1}`.

On `Update(item, count)`, each row `r` finds the target bucket. If `bucket.Item == item`, the count is directly incremented. Otherwise, the signed noise `s(item) * count` is added to `bucket.Noise`. When `|Noise| > Count`, the bucket "waves" — the candidate is evicted and `item` takes ownership.

On `Point(item)`, each row returns an estimate (direct Count if candidate matches, otherwise `sign * Noise` clamped to 0), and the **median** across all `d` rows is returned.

### Theoretical Guarantees

For stream L1 norm `N` and parameters `w`, `d`, the WavingSketch guarantees:

$$\mathbb{E}[\hat{a}_i] = a_i \quad \text{(unbiased)}$$
$$P\!\left[\left|\hat{a}_i - a_i\right| > \varepsilon \|a\|_2\right] \le \delta$$

Optimal parameter mapping from (ε, δ) for the L2 guarantee:

$$w = \left\lceil \frac{3}{\varepsilon^2} \right\rceil, \quad d = \left\lceil 18 \ln \frac{1}{\delta} \right\rceil$$

---

## Interface

`Sketch` implements the `frequency.Query` interface directly. The constructor is paper-native — parameters `w` and `d` are the physical bucket dimensions, not error bounds.

```go
type Bucket struct {
    Item  int64
    Count int64
    Noise int64
}

type Sketch struct { /* unexported */ }

func New(h uhash.Uhash, w int64, d int64) (*Sketch, error)

func (s *Sketch) Update(item int64, count int64)
func (s *Sketch) Point(item int64) int64
func (s *Sketch) RangeSum(l int64, r int64) int64
func (s *Sketch) Reset()
func (s *Sketch) Space() uint64
func (s *Sketch) SetMedianFunc(f median.Func[int64])
```

---

## Usage

```go
import (
    "math"
    "github.com/mortzdk/go-synopsis/pkg/frequency/wavingsketch"
    "github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
    "github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// Target: ε=0.01, δ=0.01 (L2 guarantee)
eps, del := 0.01, 0.01
w := int64(math.Ceil(3.0 / (eps * eps)))           // ≈ 30000
d := int64(math.Ceil(18.0 * math.Log(1.0 / del))) // ≈ 83

h := carterwegman.New2UniP2(mwc.New(42))
s, err := wavingsketch.New(h, w, d)
if err != nil {
    panic(err)
}

s.Update(42, 1)
s.Update(42, 1)
freq := s.Point(42) // unbiased estimate ≈ 2
```

---

## Implementation Notes

- **Power-of-Two Optimization**: When `w` is a power of two, the position hash uses `& (w-1)` instead of `% w`. Detected automatically.
- **Median Selection Strategy**: For `d ≤ 600` rows, QuickSelect (`median.QS`) is used. For deeper sketches, Floyd-Rivest (`median.FloydRivest`) is preferred for its lower worst-case complexity. The median function can be overridden via `SetMedianFunc`.
- **Allocation-Free Hot Paths**: `Update` and `Point` are fully allocation-free. The median buffer (`medianBuf`) is pre-allocated per sketch instance.
- **Pre-allocated Hash Seeds**: Two independent seeds per row are pre-generated during construction into a single flat byte slice (`hashData`), avoiding per-call allocations in the hot path.
- **Sign Hash**: The second seed per row drives the `Sign` function, which returns a deterministic `{0, 1}` bit interpreted as `{-1, +1}` for the noise accounting.
- **Space**: $O(d \times w)$ Buckets (16 bytes each, plus a 1-byte `confirmed` flag in a parallel array) + 2 hash seeds per row.
