# frequency

`frequency` provides interfaces and implementations for frequency estimation algorithms in streaming settings. A frequency estimation data structure processes a continuous stream of `(item, count)` updates in a single pass using sub-linear memory, returning an approximate frequency for any queried item.

## Interfaces

### `Query`

The minimal execution interface implemented by **all** frequency estimation algorithms in this package:

```go
type Query interface {
    Update(item int64, count int64)
    Point(item int64) int64
    RangeSum(low int64, high int64) int64
    Reset()
    Space() uint64
}
```

### `Sketch`

An extension of `Query` for algorithms that support error-bound-based initialization and expose sketch dimensions. Implemented by Count-Min, Count-Min with Conservative Update, Count-Sketch, and Count-Median:

```go
type Sketch interface {
    Query
    Init(h uhash.Uhash, base float64, epsilon float64, delta float64) error
    InitFixed(h uhash.Uhash, base float64, width int64, depth int64) error
    Depth() int64
    Width() int64
    Epsilon() float64
    Delta() float64
    Base() float64
}
```

`Init` derives width and depth from ε, δ, and the hash function's universality constant. `InitFixed` allows explicit sizing (useful for power-of-two optimizations).

### `SketchFactory` / `Factory`

```go
type SketchFactory func() Sketch
type Factory = SketchFactory  // alias for backward compatibility
```

Used by hierarchical heavy hitter trackers to instantiate sketches at each tree level.

---

## Parameters

Count-Min, Count-Min with Conservative Update, Count-Sketch, and Count-Median all share the same `Sketch.Init`/`Sketch.InitFixed` constructor shape (`Init(h, base, epsilon, delta)` / `InitFixed(h, base, width, depth)`), so the parameters are explained once here rather than repeated per package:

- **h** (`uhash.Uhash`): the hash engine used to derive the sketch's row hash seeds. Its `Universal()` constant feeds directly into the width calculation, and a higher-quality (lower collision probability) hash function lets the same width achieve a tighter effective error in practice.
- **base** (`float64`, called `b` in Count-Min/CU/Median and `k` in Count-Sketch): the logarithm base / inverse per-row failure probability. Raising it shrinks the required depth (fewer rows, since each row is individually more reliable) but widens each row (more columns, more memory) — it trades row count for row width. Count-Min/CU accept `base >= 2`; Count-Median and Count-Sketch require `base > 2` because their median-based estimators need the per-row failure probability `1/base` to stay strictly below the 0.5 majority threshold.
- **epsilon** (`float64`): the target approximation error relative to the stream's total weight. Smaller epsilon demands a wider sketch (more columns), giving tighter point-query estimates at the cost of more memory.
- **delta** (`float64`): the target failure probability — the chance the error bound is violated. Smaller delta demands a deeper sketch (more rows), giving higher confidence at the cost of more memory and slower `Update`/`Point` (one hash + one memory access per row).
- **width** (`int64`, `InitFixed` only): an explicit column count, used instead of deriving width from epsilon — typically chosen as a power of two to unlock the fast bit-mask indexing path.
- **depth** (`int64`, `InitFixed` only): an explicit row count, used instead of deriving depth from delta.

SBF and WavingSketch are paper-native constructors (`New(h, m, k)` and `New(h, l, d)` respectively) that take explicit physical dimensions rather than epsilon/delta — see their own READMEs for what each parameter controls.

---

## Theoretical Background

All algorithms estimate the frequency of an item `i` in a stream of L1 norm `N`. The standard guarantee for sketch-based algorithms is:

$$\hat{a}_i \le a_i + \varepsilon N \quad \text{with probability} \ge 1 - \delta$$

Parameters:
- **ε (epsilon)** — additive error relative to stream size
- **δ (delta)** — failure probability
- **N** — total stream weight (L1 norm)

---

## Implementations

### [Count-Min Sketch](countmin/) — `countmin.New()`

Provides **L1-norm** frequency guarantees. Systematically overestimates (no underestimation) via min-extraction across rows.

- Space: $O\!\left(\tfrac{1}{\varepsilon} \log \tfrac{1}{\delta}\right)$ counters
- Update/Query: $O\!\left(\log \tfrac{1}{\delta}\right)$

```go
s := countmin.New()
_ = s.Init(hash, math.E, 0.01, 0.01)
s.Update(42, 1)
freq := s.Point(42)
```

### [Count-Min Sketch with Conservative Update](countmincu/) — `countmincu.New()`

Same dimensions and L1-norm guarantee as plain Count-Min; only the update rule differs. Instead of incrementing every row unconditionally, it first finds the current minimum estimate, then raises only the counters still below it (plus the incoming count) up to that value. This strictly reduces (never increases) overestimation error on the same stream, at no extra space or time cost. **Cash Register model only** — `Update` silently no-ops on `count <= 0`, since Conservative Update has no sound inverse for a decrement.

- Space: $O\!\left(\tfrac{1}{\varepsilon} \log \tfrac{1}{\delta}\right)$ counters (identical to Count-Min)
- Update/Query: $O\!\left(\log \tfrac{1}{\delta}\right)$

```go
s := countmincu.New()
_ = s.Init(hash, math.E, 0.01, 0.01)
s.Update(42, 1)
freq := s.Point(42)
```

### [Count-Sketch](countsketch/) — `countsketch.New()`

Sign-based variant providing **unbiased L2-norm** guarantees. Supports negative updates (turnstile model at the sketch level). Uses median estimation to eliminate systematic bias.

- Space: $O\!\left(\tfrac{1}{\varepsilon^2} \log \tfrac{1}{\delta}\right)$ counters (L2 mode)
- Scaled to L1 via Theorem 10: use `base = 3.0` and $\varepsilon_{\text{eff}} = \sqrt{\varepsilon}$

```go
s := countsketch.New()
_ = s.Init(hash, 3.0, eps, del)
```

### [Count-Median Sketch](countmedian/) — `countmedian.New()`

Same **(strict) Turnstile Model** support as Count-Min — `Update`'s count may be negative as long as every item's true frequency stays non-negative at all times. Uses median extraction across rows instead of minimum, giving a less-biased L1 estimate than Count-Min's one-sided min. Requires a log base `b > 2` (not just `b >= 2` as in Count-Min), so that the per-row failure probability `1/b` stays below the 0.5 majority-vote threshold the median estimator needs.

```go
s := countmedian.New()
_ = s.Init(hash, 3.0, eps, del)
```

### [Spectral Bloom Filter](sbf/) — `sbf.New(h, m, k)`

Paper-native constructor: `m` is the total number of counters, `k` is the number of hash functions. Uses **min-ensemble** query. Optimal parameter mapping from (ε, δ):

$$m = \left\lceil -\frac{\ln \delta}{\varepsilon} \right\rceil, \quad k = \left\lceil -\ln \delta \right\rceil$$

```go
m := int64(math.Ceil(-math.Log(del) / eps))
k := int64(math.Ceil(-math.Log(del)))
f, _ := sbf.New(hash, m, k)
f.Update(42, 1)
freq := f.Point(42)
```

Implements `Query` directly; no `Sketch` initialization API.

### [WavingSketch](wavingsketch/) — `wavingsketch.New(h, l, d)`

Paper-native constructor (Algorithm 1): a single array of `l` buckets, each holding a `d`-cell "Heavy Part" (tracked candidate items, Space-Saving-style) plus one **persistent** Waving Counter that is never reset and folds a confirmed item's full mass back in when it is evicted. No median or per-row voting is involved — `Point` returns the tracked value directly if the item is in its bucket's Heavy Part, otherwise the bucket's Waving Counter projected through the item's sign.

The paper's variance bound (Theorem D.1) has the same `1/l` collision-variance form as Count-Sketch's `1/width`, so `l` is sized the same way; `d` (the Heavy Part size per bucket) has no closed-form ε/δ sizing in the paper — it is fixed experimentally (Appendix C.1, `d = 16`) as a precision/throughput trade-off:

$$l = \left\lceil \frac{3 \cdot c}{\varepsilon^2} \right\rceil, \quad d = 16 \ \text{(caller-provided capacity knob, not derived from } \delta\text{)}$$

```go
c := hash.Universal()
l := int64(math.Ceil(3.0*c) / (eps * eps))
d := int64(16)
s, _ := wavingsketch.New(hash, l, d)
```

Implements `Query` directly.

---

## Performance Optimization: Power-of-Two Widths

For Count-Min, Count-Min-CU, and Count-Median, using `InitFixed` with a power-of-two width enables bit-shift hashing optimizations in Update and Point hot paths (benchmarked in [`frequency_benchmark_test.go`](frequency_benchmark_test.go)), but the gain is config-dependent rather than a flat guarantee: most configurations see roughly **1.1–1.3×**, occasionally reaching **~1.6–1.8×**. Count-Median in particular can go the other way in some configurations — its larger per-row median-finding cost sometimes outweighs the modulo savings entirely, making its power-of-two variant measurably *slower* (observed as low as **~0.82×**). Count-Sketch also supports `InitFixed` with a power-of-two width, but sees a much smaller and less consistent gain in practice (**~1.0–1.3× on average**): its per-row sign-hash computation and median-based `Point` extraction dominate the hot path, so shaving the width-reduction modulo contributes proportionally less:

```go
width := int64(1 << 10) // 1024
depth := int64(32)
_ = s.InitFixed(hash, base, width, depth)
```

SBF and WavingSketch automatically detect power-of-two counter/bucket counts and use the fast `& (m-1)` path internally.

---

## Benchmarks & Precision Metrics

All algorithms are benchmarked in [`frequency_benchmark_test.go`](frequency_benchmark_test.go) using:
- **Single best hash engine**: Carter-Wegman 2-Universal with MWC entropy (`carterwegman.New2UniP2(mwc.New(42))`)
- **Distributions**: Uniform, Skewed (Zipf α=1.1), Sparse (95% concentrated)
- **Parameter configs**: HighError (ε=0.1, δ=0.05), MedError (ε=0.01, δ=0.01), LowError (ε=0.005, δ=0.001)

Point query benchmarks load 100,000 updates before timing and report:
- **AAE** (Average Absolute Error): mean `|estimate - trueFreq|`
- **ARE** (Average Relative Error): mean `|estimate - trueFreq| / trueFreq`

Both metrics are visualized in the `benchviz` dashboard under **Frequency Estimation → Point Query Precision**.
