# sparserecovery — k-Sparse Recovery Heavy Hitter Tracker

`sparserecovery` implements a **turn-stile heavy hitter tracker** using a k-sparse recovery sketch (Invertible Bloom Lookup Table, IBLT) with **hypergraph peeling** decoding. It supports exact identification of all non-zero items after an arbitrary sequence of positive and negative updates.

> **Reference**: Michael T. Goodrich and Michael Mitzenmacher, "Invertible Bloom Lookup Tables," 2011 (revised 2015). [arXiv:1101.2245](https://arxiv.org/abs/1101.2245).

---

## Algorithm Overview

A `SparseRecovery` tracker maintains `d = 3` tables, each with `b = 2k` buckets. Each bucket stores three aggregates:

| Field | Meaning |
|-------|---------|
| `S0` | Sum of update counts: $\sum c$ |
| `S1` | Weighted item sum: $\sum i \cdot c$ |
| `S2` | Fingerprint sum: $\sum \mathtt{fp}(i) \cdot c$ |

### Update

For each `(item, count)` pair, a bucket index is computed in each of the `d` tables via independent hash functions. All three aggregates are updated atomically:

```
S0 += count
S1 += item * count
S2 += fingerprint(item) * count
```

### Query (Peeling)

Decoding uses hypergraph peeling:
1. Find all **pure** (1-sparse) buckets — buckets where `S1 / S0` is an integer, non-negative, and its fingerprint matches `S2 / S0`.
2. Recover the pure item and its count; **peel** it from all `d` tables it occupies.
3. Newly pure buckets are enqueued. Repeat until no more pure buckets remain.
4. Return the list of all recovered non-zero items.

### Theoretical Guarantees

For `k`-sparse streams (at most `k` non-zero items after all updates) and `d = 3` tables of `b = 2k` buckets each, recovery succeeds with high probability:

$$P[\text{full recovery}] \ge 1 - O(k^{-\Omega(1)})$$

Space complexity: $O(k)$ buckets total.

---

## Interface

`SparseRecovery` implements `heavyhitter.Integer`:

```go
type Bucket struct {
    S0 int64 // Sum of counts
    S1 int64 // Weighted item sum
    S2 int64 // Fingerprint sum
}

type SparseRecovery struct { /* unexported */ }

// Constructor
func New(h uhash.Uhash, finger uhash.Uhash, k int) (*SparseRecovery, error)

// Streaming methods
func (sr *SparseRecovery) Update(item int64, count int64)
func (sr *SparseRecovery) Query() []int64
func (sr *SparseRecovery) Reset()
func (sr *SparseRecovery) L1() uint64
func (sr *SparseRecovery) Space() uint64
```

---

## Parameters

`New(h uhash.Uhash, finger uhash.Uhash, k int) (*SparseRecovery, error)`

- **h** (`uhash.Uhash`): the universal hash engine used to map each item to a bucket index in each of the `d = 3` tables.
- **finger** (`uhash.Uhash`): a separate hash engine used only to compute each item's fingerprint, configured internally to a very low collision-probability range (a Mersenne-prime bin range). This is what lets the peeling decoder verify a candidate item is genuine before accepting it, rather than trusting an arithmetic coincidence in `S1`/`S0`.
- **k** (`int`, must be `> 0`): the target sparsity - the expected maximum number of distinct non-zero items at query time. It directly sizes each table to `b = 2k` buckets (minimum 4); a larger `k` supports denser streams and improves the probability of full recovery, at a proportional memory cost (`d * b` buckets, `O(k)` total).

> **`k` is not "top-K"**: unlike `SpaceSaving`/`MisraGries`/`sketchtopk`'s `k` (how many of the *heaviest* items to track out of an effectively unlimited universe), this `k` bounds the **total number of distinct non-zero items anywhere in the stream**, heavy or not - every item, however light, occupies a bucket and can break peeling for everyone if the stream has far more distinct items than `k`. Size `k` to your expected *total* item cardinality (e.g. `k = ceil(1/phi)` only works when the stream is itself genuinely that sparse in total - see `TestSparseRecoveryPhiTargetGuarantee`), not to how many heavy hitters you expect to find; a stream with many more than `k` distinct items (heavy or not) will see recovery degrade or fail outright, even for its true heavy items.

---

## Usage

```go
import (
    "github.com/mortzdk/go-synopsis/pkg/heavyhitter/sparserecovery"
    "github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
    "github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

h      := carterwegman.New2UniP2(mwc.New(42))
finger := carterwegman.New2UniP2(mwc.New(99))

// Track at most k=100 heavy hitters
sr, err := sparserecovery.New(h, finger, 100)
if err != nil {
    panic(err)
}

// Positive and negative updates (turnstile model)
sr.Update(42, 5)
sr.Update(42, -2)
sr.Update(7, 10)

// Recover all non-zero items
candidates := sr.Query()
// candidates contains [42, 7] (order not guaranteed)
```

---

## Implementation Notes

- **Turnstile Model**: Supports both positive and negative `count` values. Unlike HHH-based trackers, there are no structural assumptions about non-negativity.
- **Fingerprint Collision Avoidance**: The fingerprint hash is configured to map into a Mersenne prime range ($2^{61} - 1$), ensuring negligible collision probability during purity verification.
- **Two-Hash Architecture**: Separate `h` (bucket mapping) and `finger` (fingerprint) hash engines allow independent tuning. Both accept `uhash.Uhash` and support all Synopsis universal hash functions.
- **Peeling on Copy**: `Query` clones the internal tables before peeling, leaving the tracker's state intact for further updates.
- **Space**: $O(k)$ — specifically `d × b × 24` bytes for bucket storage plus hash seed overheads.
- **Correctness**: Recovery is guaranteed for exactly k-sparse signals. For dense streams, the tracker returns a best-effort partial recovery list.
