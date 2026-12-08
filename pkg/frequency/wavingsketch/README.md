# wavingsketch — WavingSketch

`wavingsketch` implements **WavingSketch** for frequency estimation in data streams. WavingSketch combines a Space-Saving-style per-bucket candidate list (the "Heavy Part") with a persistent, never-reset signed counter (the "Waving Counter"), providing unbiased L2-norm frequency estimates with strong probabilistic guarantees — and, unlike a plain Count-Sketch/Count-Min matrix, no row-wise median voting at query time.

> **Reference**: J. Li, Z. Li, Y. Xu, S. Jiang, T. Yang, B. Cui, Y. Dai, G. Zhang, "WavingSketch: An Unbiased and Generic Sketch for Finding Top-k Items in Data Streams," *ACM KDD 2020*, pp. 1574–1584.

---

## Algorithm Overview

This implements the paper's Algorithm 1 (Appendix A) directly: a single flat array of `l` buckets. Each bucket holds:
- A **Heavy Part**: up to `d` cells, each tracking a candidate `(Item, Freq)` pair (Space-Saving-style), plus a parallel `confirmed` flag per cell recording whether that cell's full history is known (inserted while the Heavy Part still had room) or only partial (it replaced an evicted cell and inherited the evictee's residual mass).
- A **Waving Counter**: one persistent signed `int64` per bucket, shared by every item that has ever hashed to that bucket and is not currently tracked in its Heavy Part. It is never reset — when a confirmed item is evicted from the Heavy Part, its full mass is folded back into the Waving Counter (signed by its own sign), which is exactly what gives the sketch an unbiased point-query guarantee even for items no longer tracked anywhere.

A single hash function pair is shared across the whole sketch (not one per row, since there is only one "row" — a flat array of buckets, not a `depth × width` matrix):
1. A **position hash** maps an item to a bucket index in `[0, l)`.
2. A **sign hash** maps an item to `{-1, +1}`.

On `Update(item, count)` (per Algorithm 1, lines 1–16):
- If `item` is already tracked in its bucket's Heavy Part, its cell's `Freq` is incremented by `count` directly.
- Else if the Heavy Part still has room, `item` takes a new cell with `Freq = count`, marked `confirmed`.
- Else (Heavy Part full): the arrival is first folded into the Waving Counter; if the resulting projected estimate for `item` would be at least the current minimum-frequency cell in the Heavy Part, that minimum cell is evicted (folding its own mass back into the Waving Counter first, if it was `confirmed`) and replaced by `item` (marked *not* confirmed, since its pre-eviction history is now only approximated via the Waving Counter).

On `Point(item)`: if `item` is tracked in its bucket's Heavy Part, its cell's `Freq` is returned directly; otherwise the estimate is the bucket's Waving Counter projected through `item`'s own sign.

`Update` supports a **turnstile** stream (count may be negative); `Reset` zeroes all cells, flags, usage counters, and Waving Counters.

### Theoretical Guarantees

For stream L2 norm $\|a\|_2$ and parameters `l`, `d`, WavingSketch guarantees:

$$\mathbb{E}[\hat{a}_i] = a_i \quad \text{(unbiased)}$$
$$P\!\left[\left|\hat{a}_i - a_i\right| > \varepsilon \|a\|_2\right] \le \delta$$

The paper's variance bound (Theorem D.1) has the same `1/l` collision-variance form as Count-Sketch's `1/width`, so `l` (the number of buckets) is sized the same way Count-Sketch sizes its width. `d` (the Heavy Part size per bucket) has **no closed-form ε/δ sizing formula in the paper** — it is a precision/throughput trade-off the paper fixes experimentally (Appendix C.1, `d = 16`), which this repo's own tests and benchmarks also use as a caller-provided capacity knob, not something `New` derives from `delta`:

$$l = \left\lceil \frac{3 \cdot c}{\varepsilon^2} \right\rceil, \quad d = 16 \ \text{(experimentally fixed by the paper, not delta-derived)}$$

where $c$ is the hash function's universality constant.

---

## Interface

`Sketch` implements the `frequency.Query` interface directly. The constructor is paper-native — `l` and `d` are physical dimensions (bucket count and Heavy-Part size), not error bounds, and there is no `SetMedianFunc`-style customization since the estimator does no row-wise voting.

```go
type Sketch struct { /* unexported */ }

func New(h uhash.Uhash, l int64, d int64) (*Sketch, error)

func (s *Sketch) Update(item int64, count int64)
func (s *Sketch) Point(item int64) int64
func (s *Sketch) RangeSum(l int64, r int64) int64
func (s *Sketch) Reset()
func (s *Sketch) Space() uint64
```

---

## Parameters

`New(h uhash.Uhash, l int64, d int64) (*Sketch, error)`:

- **h** (`uhash.Uhash`): the hash engine used to derive the single shared position-hash and sign-hash seed pair (one pair for the whole sketch, not one per bucket).
- **l** (`int64`): the number of buckets in the flat array. Sized the same way Count-Sketch sizes its width — a larger `l` reduces the `1/l` collision-variance term from the paper's bound, tightening the effective error `epsilon` at the cost of `O(l)` more memory (a Waving Counter and a used-count per bucket, plus `l*d` cells).
- **d** (`int64`): the capacity of each bucket's Heavy Part — how many distinct candidate items a bucket can track directly before it must start evicting the lowest-frequency one into the bucket's Waving Counter. There is no closed-form epsilon/delta sizing for `d` in the paper; it is a precision/throughput knob the paper fixes experimentally at `d = 16`. A larger `d` lets more heavy hitters per bucket keep their exact tracked frequency (better accuracy for skewed streams) at the cost of more memory per bucket and a linear `O(d)` scan on every `Update`/`Point` call.

---

## Usage

```go
import (
    "math"
    "github.com/mortzdk/go-synopsis/pkg/frequency/wavingsketch"
    "github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
    "github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// Target: ε=0.1 (L2 guarantee); d is a fixed capacity knob, not delta-derived.
eps := 0.1
h := carterwegman.New2UniP2(mwc.New(42))
c := h.Universal()
l := int64(math.Ceil(3.0*c) / (eps * eps))
d := int64(16)

s, err := wavingsketch.New(h, l, d)
if err != nil {
    panic(err)
}

s.Update(42, 1)
s.Update(42, 1)
freq := s.Point(42) // unbiased estimate ≈ 2
```

---

## Implementation Notes

- **Power-of-Two Optimization**: When `l` is a power of two, the position hash uses `& (l-1)` instead of `% l`. Detected automatically.
- **Allocation-Free Hot Paths**: `Update` and `Point` are fully allocation-free — no per-call median buffer or selection pass, unlike Count-Sketch/Count-Median.
- **Pre-allocated Hash Seeds**: One position-hash seed and one sign-hash seed are pre-generated during construction into a single flat byte slice (`hashData`), shared by every bucket — not one pair per row, since the sketch has no row dimension.
- **Sign Hash**: The sign seed drives the `Sign` function, which returns a deterministic bit interpreted as `{-1, +1}`, used both for noise accounting and for projecting the Waving Counter at query time.
- **Space**: $O(l \times d)$ cells (16 bytes each: two `int64` fields) + $O(l \times d)$ 1-byte `confirmed` flags in a parallel array + $O(l)$ `used` counters and Waving Counters (8 bytes each) + one shared position/sign hash seed pair.
