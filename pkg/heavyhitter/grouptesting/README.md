# grouptesting — Non-Adaptive Group Testing Heavy Hitter Tracker

`grouptesting` implements the Cormode-Muthukrishnan **Non-Adaptive Group
Testing** algorithm, a **turnstile heavy hitter tracker** that never stores
an item's identifier directly. Instead it reconstructs each heavy hitter's
identity bit by bit from a `T x W` matrix of per-group and per-bit-position
aggregate counters, after an arbitrary sequence of positive and negative
updates.

> **Reference**: Graham Cormode and S. Muthukrishnan, "What's Hot and
> What's Not: Tracking Most Frequent Items Dynamically," ACM Transactions
> on Database Systems 30(1), 2005 (conference version: PODS 2003).
> [Paper](https://www.cs.ox.ac.uk/people/graham.cormode/pubs/papers/whatshot-tods.pdf).

---

## Algorithm Overview

A `GroupTesting` tracker maintains `T` independent rows, each partitioning
the item universe into `W` groups via its own hash function. Each
row/group cell ("bucket") holds two aggregates:

| Field | Meaning |
|-------|---------|
| `counts[j][g]` | Total weight of all items hashed into group `g` of row `j` |
| `bitCounts[j][g][l]` | Total weight of items in that same group whose bit `l` (of 64) is set |

### Update

For each `(item, count)` pair:

```
for each row j = 0..T-1:
    g := hash_j(item)
    counts[j][g]      += count
    for each set bit l of item:
        bitCounts[j][g][l] += count
```

### Query (Bit Reconstruction)

Decoding follows the paper's Figure 3 `GroupTest` procedure exactly:

1. Compute the global threshold `t = n / (k+1)`, where `n` is the total
   stream weight (`L1`) and `k = ceil(1/phi)` is the number of hot items
   sought.
2. For every group whose total count clears `t` in some row, attempt to
   reconstruct a candidate id bit by bit: for bit `l`, let `p` be the
   group's `bitCounts[l]` and `q = count - p` (the complementary split). The
   bit is determined only when *exactly one* of `p`, `q` clears `t` — if
   neither or both do, the split is ambiguous and the whole group is
   rejected rather than guessed.
3. A fully reconstructed candidate `x` is accepted only if it re-hashes
   into the group it was found in (`hash_j(x) == g`), and its group clears
   the threshold `t` in *every one* of the `T` independent rows — not a
   majority, the paper's own verification step.

### Theoretical Guarantees / Sizing

- `k = ceil(1/phi)` — the number of hot items sought.
- `W = max(ceil(2*c/epsilon), ceil(2*c*k))` — groups per row.
- `T = ceil(log2(k/delta))` — independent rows.
- `c` is the hash engine's own `Universal()` constant (`c = 1.0` for
  strictly 2-universal families, `c > 1.0` otherwise).

The paper's own Lemma 3.3/3.4 derive `W >= 2k`, `W >= 2/epsilon`, and
`T = ceil(log2(k/delta))` assuming an exactly 2-universal hash family
(collision probability `<= 1/W`). This implementation generalizes both `W`
bounds to an arbitrary `c`-almost-universal `uhash.Uhash` engine (collision
probability `<= c/W`) by scaling them to `W >= 2*k*c` and `W >= 2*c/epsilon`
— `T` is unaffected, since it depends only on restoring a `<= 1/(2k)`
per-row collision bound, which the scaled `W` already guarantees. See
`papers/REFERENCES.md` for the verification note against Figure 3's exact
procedure, including three divergences (majority-vote bit reconstruction,
majority-vote row verification, and a `k`-independent row count) that a
prior version of this implementation had and that are now fixed.

---

## Stream Model Compatibility

`GroupTesting` supports the **(strict) Turnstile Model**: both positive and
negative `count` values are accepted, as long as every item's true
frequency stays non-negative at all times (per AGENTS.md's Turnstile Model
convention for frequency/heavy-hitter sketches that hold no per-item state
to validate against). The structure itself never stores an item id — only
aggregate per-group and per-bit sums — so a deletion that drives an item's
true count below zero is a caller error the sketch cannot detect; it is not
flagged, just undefined. `grouptesting_test.go`'s
`TestGroupTestingTurnstileDeletions` exercises the supported case directly:
inserting an item and then fully deleting it with a matching negative
update removes it from `Query()`'s output entirely, while other items'
candidacy is correctly recomputed against the new (smaller) total weight.

---

## Complexity Analysis

| Operation | Time Complexity | Space Complexity |
| :--- | :--- | :--- |
| **Update** | O(`T` * 64) — one hash + 64-bit scan per row | O(`T` * `W`) |
| **Query** | O(`T` * `W` * 64) worst case — threshold scan plus bit reconstruction per candidate group | O(`T` * `W`) |
| **Reset** | O(`T` * `W`) | O(`T` * `W`) |

Each bucket costs one `int64` total plus 64 `int64` bit-position counters
(512 bytes), so total space is `T * W * (8 + 512)` bytes plus the hash
engine's own seed data — substantially larger per-bucket than an
id-storing structure like [`sparserecovery`](../sparserecovery)'s 24-byte
buckets, in exchange for never needing to store an item id at all.

---

## Interface

`GroupTesting` implements `heavyhitter.Integer`:

```go
type GroupTesting struct { /* unexported */ }

// Constructor
func New(h uhash.Uhash, phi float64, epsilon float64, delta float64) (*GroupTesting, error)

// Streaming methods
func (gt *GroupTesting) Update(item int64, count int64)
func (gt *GroupTesting) Query() []int64
func (gt *GroupTesting) Reset()
func (gt *GroupTesting) L1() uint64
func (gt *GroupTesting) Space() uint64
```

Constructor validation requires `h.Universal() >= 1.0`, `phi` in `(0, 0.5]`,
`epsilon` in `(0, phi)` (strictly less than `phi`, matching the paper's own
precondition), and `delta` in `(0, 0.5]`.

---

## Parameters

`New(h uhash.Uhash, phi float64, epsilon float64, delta float64) (*GroupTesting, error)`

- **h** (`uhash.Uhash`): the universal hash engine used to assign items to groups in each row of the `T x W` matrix. Its `Universal()` constant (`c`) feeds directly into the sizing formulas for `W` and `T`; use the single best hash engine (`carterwegman.New2UniP2`) unless you have a specific reason not to.
- **phi** (`float64`, in `(0, 0.5]`): the heavy-hitter threshold fraction of the stream's total weight. Lower values catch rarer items as "hot" but increase `k = ceil(1/phi)`, which in turn inflates both `W` (groups per row) and the group matrix's memory footprint.
- **epsilon** (`float64`, in `(0, phi)`): how close to the threshold an item's frequency must be before it is guaranteed excluded; it must stay strictly below `phi`. Smaller values tighten the accuracy window but widen `W`, increasing memory and per-update/query cost.
- **delta** (`float64`, in `(0, 0.5]`): the acceptable probability that the tracker's bit-reconstruction fails to recover a true heavy hitter. Smaller values increase `T` (the number of independent rows), raising both reliability and memory/update cost.

---

## Usage

```go
import (
    "github.com/mortzdk/go-synopsis/pkg/heavyhitter/grouptesting"
    "github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
    "github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

h := carterwegman.New2UniP2(mwc.New(42))

// phi=0.1 (10% heavy-hitter threshold), epsilon=0.02, delta=0.01
gt, err := grouptesting.New(h, 0.1, 0.02, 0.01)
if err != nil {
    panic(err)
}

// Turnstile updates: positive arrivals and negative deletions
gt.Update(100, 50) // 50 occurrences of item 100
gt.Update(200, 30)
gt.Update(300, 5)
gt.Update(300, -5) // item 300 fully deleted, net frequency 0

// Recover heavy hitters whose frequency is >= phi * L1()
candidates := gt.Query()
```

---

## Implementation Notes

- **Bit-reconstruction, not id storage**: Unlike [`misragries`](../misragries)
  or [`sparserecovery`](../sparserecovery) (which store recovered item ids
  or algebraic sums directly keyed by id), `GroupTesting` never holds an
  item id anywhere in its state — only per-group totals and per-bit-position
  subgroup sums. An id is reconstructed algebraically at query time, one bit
  at a time, from which side of each bit's split clears the threshold. This
  is the structure's defining trade-off: larger constant-factor per-bucket
  space (64 extra counters per bucket) in exchange for a representation that
  is inherently turnstile-safe, since nothing id-keyed can be corrupted by a
  decrement.
- **Split storage for cache locality**: the `T x W` group matrix is kept as
  two parallel arrays, `counts` (touched by `Query`'s linear threshold scan)
  and `bitCounts` (touched by `Update`, and by `Query` only for groups that
  have already cleared the threshold) — the same aggregate data a single
  combined struct would hold, split purely for access-pattern locality.
- **All-rows verification**: a reconstructed candidate is reported only once
  it clears the threshold in *every* one of the `T` rows, not a majority —
  this (along with the paper's exact two-sided-split ambiguity test) was a
  correctness fix over a prior majority-vote implementation; see
  `papers/REFERENCES.md`'s "Randomized Group Testing" entry for the full
  verification note.

### Benchmarks

Measured via this repo's `BenchmarkComparableHH` sweep (real numbers from
`benchmark_report.html`), using `carterwegman.New2UniP2(mwc.New(seed))` as
the hash engine:

| Config | Distribution | Update (ns/op) | Query (ns/op) | Space (bytes) | Recall |
| :--- | :--- | ---: | ---: | ---: | :--- |
| `k=100, phi=0.01, eps=0.002, delta=0.05` | Uniform | 564.1 | 33,179 | 4,576,536 | 100% |
| `k=100, phi=0.01, eps=0.002, delta=0.05` | Skewed | 376.4 | 61,109 | 4,576,536 | 100% |
| `k=100, phi=0.01, eps=0.002, delta=0.05` | Sparse | 279.1 | 46,437 | 4,576,536 | 100% |
| `k=1000, phi=0.001, eps=0.0002, delta=0.05` | Uniform | 2,058 | 1,518,653 | 62,400,664 | 100% |
| `k=1000, phi=0.001, eps=0.0002, delta=0.05` | Skewed | 962.6 | 1,962,151 | 62,400,664 | 100% |
| `k=1000, phi=0.001, eps=0.0002, delta=0.05` | Sparse | 442.8 | 1,566,674 | 62,400,664 | 100% |

`Update` throughput scales inversely with how concentrated the stream is
(Sparse/Skewed arrival patterns benefit from better cache behavior on the
repeatedly-touched buckets than the Uniform distribution does), while
`Query` cost is dominated by the `T * W` threshold scan and grows with `W`
(tighter `epsilon`/`phi` at `k=1000` means a much larger group matrix, and
correspondingly higher space and query latency, than `k=100`). Recall was
100% across all measured configurations, with at most one observed false
positive (`k=100`, Skewed distribution) and zero actual errors (items
reported below the `(phi-epsilon)*N` threshold).
