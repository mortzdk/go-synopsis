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

An extension of `Query` for algorithms that support error-bound-based initialization and expose sketch dimensions. Implemented by Count-Min, Count-Sketch, and Count-Median:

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

Positive-only (Cash Register) variant using median extraction instead of minimum. Provides stronger unbiased L1 guarantees than Count-Min.

```go
s := countmedian.New()
_ = s.Init(hash, 2.0, eps, del)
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

### [WavingSketch](wavingsketch/) — `wavingsketch.New(h, w, d)`

Paper-native constructor: `w` buckets per row, `d` rows. Each bucket holds a candidate item + count + signed noise accumulator. Uses **median estimation** across rows. Optimal parameter mapping from (ε, δ):

$$w = \left\lceil \frac{3}{\varepsilon^2} \right\rceil, \quad d = \left\lceil 18 \ln \frac{1}{\delta} \right\rceil$$

```go
w := int64(math.Ceil(3.0 / (eps * eps)))
d := int64(math.Ceil(18.0 * math.Log(1.0/del)))
s, _ := wavingsketch.New(hash, w, d)
```

Implements `Query` directly. Supports `SetMedianFunc` for custom selection algorithms.

---

## Performance Optimization: Power-of-Two Widths

For Count-Min, Count-Min-CU, Count-Sketch, and Count-Median, using `InitFixed` with a power-of-two width enables bit-shift hashing optimizations that provide a **~1.5–2× speedup** in Update and Point hot paths:

```go
width := int64(1 << 10) // 1024
depth := int64(32)
_ = s.InitFixed(hash, base, width, depth)
```

SBF and WavingSketch automatically detect power-of-two counter/bucket counts and use the fast `& (m-1)` path internally.

---

## Benchmarks & Precision Metrics

All algorithms are benchmarked in [`sketch_benchmark_test.go`](sketch_benchmark_test.go) using:
- **Single best hash engine**: Carter-Wegman 2-Universal with MWC entropy (`carterwegman.New2UniP2(mwc.New(42))`)
- **Distributions**: Uniform, Skewed (Zipf α=1.1), Sparse (95% concentrated)
- **Parameter configs**: HighError (ε=0.1, δ=0.05), MedError (ε=0.01, δ=0.01), LowError (ε=0.005, δ=0.001)

Point query benchmarks load 100,000 updates before timing and report:
- **AAE** (Average Absolute Error): mean `|estimate - trueFreq|`
- **ARE** (Average Relative Error): mean `|estimate - trueFreq| / trueFreq`

Both metrics are visualized in the `benchviz` dashboard under **Frequency Estimation → Point Query Precision**.
