# sbf — Spectral Bloom Filter

`sbf` implements a **Spectral Bloom Filter (SBF)** for frequency estimation in data streams. The SBF extends the classical Bloom Filter by replacing each bit with a full integer counter, enabling point-frequency queries with strong probabilistic guarantees.

> **Reference**: S. Cohen and Y. Matias, "Spectral Bloom Filters," *ACM SIGMOD 2003*, pp. 241–252.

---

## Algorithm Overview

A Spectral Bloom Filter maintains a flat array of `m` counters and applies `k` independent hash functions. For each incoming `(item, count)` pair, all `k` hash positions are incremented. A point query returns the **minimum** counter value across all `k` positions (min-ensemble estimation), which upper-bounds the true frequency.

### Theoretical Guarantees

Given a stream of L1 norm `N` and parameters `m` (counters) and `k` (hash functions), the SBF guarantees:

$$P\!\left[\hat{a}_i > a_i + \varepsilon N\right] \le \delta$$

with optimal parameter mapping:

$$m = \left\lceil \frac{-\ln \delta}{\varepsilon} \right\rceil, \quad k = \left\lceil -\ln \delta \right\rceil$$

This matches the classical Bloom Filter false-positive analysis adapted for frequency counters.

---

## Interface

`Filter` implements the `frequency.Query` interface directly. There is no `Init`/`InitFixed` API — the filter is fully configured at construction time via paper-native parameters.

```go
type Filter struct { /* unexported */ }

func New(h uhash.Uhash, m int64, k int64) (*Filter, error)

func (f *Filter) Update(item int64, count int64)
func (f *Filter) Point(item int64) int64
func (f *Filter) RangeSum(l int64, r int64) int64
func (f *Filter) Reset()
func (f *Filter) Space() uint64
```

---

## Parameters

`New(h uhash.Uhash, m int64, k int64) (*Filter, error)`:

- **h** (`uhash.Uhash`): the hash engine used to derive the `k` independent hash seeds used to pick counter positions.
- **m** (`int64`): the total number of counters in the flat array (the filter's "width"). A larger `m` reduces the collision rate between unrelated items, tightening the effective error bound `epsilon`, at the direct cost of `O(m)` memory (8 bytes per counter).
- **k** (`int64`): the number of independent hash functions applied per update/query. A larger `k` lowers the failure probability `delta` (the chance the min-ensemble estimate overestimates by more than `epsilon*N`), but linearly increases the cost of every `Update` and `Point` call, since each hashes and touches `k` counters.

Both are typically derived from a target `(epsilon, delta)` pair via `m = ceil(-ln(delta)/epsilon)` and `k = ceil(-ln(delta))`, as shown below, though the constructor itself takes the physical dimensions directly rather than an `Init(epsilon, delta)`-style API.

---

## Usage

```go
import (
    "math"
    "github.com/mortzdk/go-synopsis/pkg/frequency/sbf"
    "github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
    "github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// Target: ε=0.01, δ=0.01
eps, del := 0.01, 0.01
m := int64(math.Ceil(-math.Log(del) / eps))  // ≈ 461
k := int64(math.Ceil(-math.Log(del)))         // ≈ 5

h := carterwegman.New2UniP2(mwc.New(42))
f, err := sbf.New(h, m, k)
if err != nil {
    panic(err)
}

f.Update(42, 1)
f.Update(42, 1)
freq := f.Point(42) // ≥ 2, at most 2 + ε*N with prob ≥ 1 - δ
```

---

## Implementation Notes

- **Power-of-Two Optimization**: When `m` is a power of two, index computation uses a fast `& (m-1)` bit-mask instead of `% m`. This is detected automatically at Update/Point time.
- **Pre-allocated Hash Seeds**: Hash data for all `k` functions is pre-generated during construction and stored in a single flat byte slice, making `Update` and `Point` allocation-free.
- **Negative Updates**: Since counters are signed `int64`, the filter supports decrements (turnstile model), though the theoretical guarantees assume non-negative stream weights.
- **Space**: $O(m)$ counters × 8 bytes + hash state overhead.
