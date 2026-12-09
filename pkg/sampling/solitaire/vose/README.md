# Vose (Vose's Alias Method)

Exact `O(1)` discrete sampling using a numerically robust, strictly linear
construction of the alias table: two explicit stacks (rather than Walker's
implicit high/low index partition) guarantee every item is processed in a
single pass, giving predictable `O(n)` preprocessing even for adversarial
weight distributions.

## Theoretical Foundation

- **Paper**: "A Linear Algorithm for Generating Random Numbers with a Given
  Distribution"
- **Authors**: Michael D. Vose
- **Year**: 1991
- **Venue**: IEEE Transactions on Software Engineering, Vol. 17, No. 9,
  pp. 972-975
- **Core Principle**: Scale each probability by `n`. Push every item onto a
  `small` stack (scaled probability `< 1`) or a `large` stack (`>= 1`). Pop
  one item off each stack, let the small item fill its own bucket and
  donate the remainder (`1 - small_prob`) from the large item's budget,
  setting the large item as the small item's alias; the large item's
  reduced scaled probability is then pushed back onto whichever stack it
  now belongs to. This explicit two-stack pop/push loop (rather than
  scanning a combined high/low array in place) is what gives Vose's
  construction a strict, data-independent `O(n)` linear-time bound.
- **Note**: No freely-accessible copy of this IEEE-paywalled paper was
  found; the implementation follows the standard textbook rendition of the
  small/large-stack algorithm (see `papers/REFERENCES.md`). Like
  [`walkers`](../walkers), this package stores the table as an
  array-of-structs `entry{Cutoff, Alias}` with the cutoff as a fixed-point
  `uint64`, and `Draw()` derives both the bucket index and coin-flip value
  from one `rng.Uint64()` via `bits.Mul64` - the two packages' `Draw()`
  implementations are identical; they differ only in how `New` builds the
  table.

## Complexity

- **Time**: `New` is strictly `O(n)` - each item is pushed and popped a
  bounded number of times regardless of the weight distribution. `Draw()`
  is `O(1)`: one `rng.Uint64()`, one `bits.Mul64`, one table lookup, one
  comparison.
- **Space**: `2N` 64-bit words (one `entry{Cutoff, Alias}` pair per item).

## When to Use

Measured via `go test ./pkg/sampling/solitaire/... -bench BenchmarkLargeDistributions`
(`-benchtime=1s`, one consistent run across distributions): `Vose.Draw()`
ran 6.94-15.59 ns/op for `N=10,000` across uniform/skewed/zipf/sparse
weights with a constant 160,048 bytes of table space (16 bytes/item at
every `N` tested, up to 16,000,048 bytes / 16 bytes/item at
`N=1,000,000`) - matching [`walkers`](../walkers) (9.28-18.67 ns/op, same
footprint) within measurement noise, since both share the identical
cutoff/alias draw path. Choose `Vose` over `Walkers` when construction-time
robustness matters more than a marginal constant-factor difference in
build speed: Vose's explicit two-stack algorithm has no data-dependent
worst case, whereas Walker's original high/low partition (as refined by
Kronmal & Peterson, which `walkers` implements) can, in principle, be more
sensitive to the specific ordering/values of a distribution's small and
large elements during construction. If raw `Draw()` throughput or table
size differs for your workload, benchmark both directly - at the sizes
measured here they are effectively interchangeable at draw time. For a
floating-point-free construction path instead of a floating-point-free
runtime-only path, see [`quantized`](../quantized), which applies this
same small/large construction over fixed-point integer weights throughout
and measured faster than both `Vose` and `Walkers` at every size tested.

## Parameters

`New(weights []uint64, rng urand.Source) *Vose`

- **weights** (`[]uint64`): the per-item, unnormalized weights of the discrete distribution to sample from. Item `i` is drawn with probability `weights[i] / sum(weights)`; weights are scaled to `n` and partitioned into "small"/"large" worklists to build the cutoff/alias table. The slice must be non-empty and sum to a non-zero value, or `New` returns `nil`.
- **rng** (`urand.Source`): the pluggable random source used by `Draw()` to pick the table slot and the cutoff comparison. Swap in a fast xorshift/MWC generator for raw throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, deterministic source to make draws reproducible in tests.
