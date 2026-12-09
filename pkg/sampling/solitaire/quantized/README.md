# Quantized (Fixed-Point Vose Alias Method)

A floating-point-free variant of Vose's alias method: weights are quantized
to fixed-point `uint32` units at construction time instead of `float64`
probabilities, so `Draw()` - and, unlike [`vose`](../vose) and
[`walkers`](../walkers), also `New` - uses only integer arithmetic.

## Theoretical Foundation

- **Paper**: "A Linear Algorithm for Generating Random Numbers with a Given
  Distribution"
- **Authors**: Michael D. Vose
- **Year**: 1991
- **Venue**: IEEE Transactions on Software Engineering, Vol. 17, No. 9,
  pp. 972-975
- **Core Principle**: Identical small/large-stack construction to
  [`vose`](../vose), but every weight is rescaled, up front, into fixed-point
  units of `2^32 / n` of the total weight (so the target bucket size is
  exactly `2^32`) instead of a `float64` scaled probability. The small/large
  redistribution loop then operates entirely on `uint64` quantities, and a
  final rounding-correction step (added to the largest-weight item) restores
  the exact invariant that all quantized weights must sum to `n * 2^32`
  despite each individual weight being rounded independently.
- **Note**: No separate paper - same citation as `vose`, applied with
  fixed-point quantized weights instead of float64 (see
  `papers/REFERENCES.md`). `Draw()` derives both the bucket index (high 64
  bits of `r * n`, via `bits.Mul64`) and the cutoff comparison (low 32 bits
  of the same draw) from a single `rng.Uint64()` call, matching
  AGENTS.md's "Fixed-Point Sampling" guidance exactly: no `float64` appears
  anywhere on the hot path, nor during table construction past the initial
  `float64` rescale factor used only to compute the integer quantization
  (`math.Round`).

## Complexity

- **Time**: `New` is `O(n)`, same small/large-stack bound as `vose`.
  `Draw()` is `O(1)`: one `rng.Uint64()`, one `bits.Mul64`, one table
  lookup (`u[idx]`), one comparison against a `uint32` cutoff.
- **Space**: Two parallel `uint32` arrays (`u` cutoffs, `k` aliases) -
  `2N` 32-bit words, i.e. **half** the per-item footprint of `vose` or
  `walkers`' `uint64`-pair `entry` layout.

## When to Use

Measured via `go test ./pkg/sampling/solitaire/... -bench BenchmarkLargeDistributions`
(`-benchtime=1s`, one consistent run across distributions): `Quantized.Draw()`
ran 7.41-15.56 ns/op for `N=10,000` across uniform/skewed/zipf/sparse
weights using a constant 80,072 bytes (8 bytes/item) - faster *and* using
half the memory of [`vose`](../vose) (6.94-15.59 ns/op, 160,048 bytes) and
[`walkers`](../walkers) (9.28-18.67 ns/op, 160,048 bytes) over the same
inputs; the gap persists at `N=1,000,000` uniform (Quantized 15.92 ns/op /
8,000,072 bytes vs. Vose 46.80 ns/op / 16,000,048 bytes and Walkers 49.89
ns/op / 16,000,048 bytes). This makes `Quantized` the preferred default
among this package's alias-method implementations whenever `n` fits in
32-bit indices and the caller does not need `float64`-precision weight
ratios: smaller tables mean better cache behavior at scale, which is most
of the measured speed advantage. Prefer plain `vose` or `walkers` instead
only if weights need `float64`-level relative precision beyond `2^-32`, or
if per-item alias indices must exceed `2^32-1` (not supportable here,
since both `u` and `k` are `uint32`). `Quantized` embeds a compile-time
check against `solitaire.Sampler`, unlike its float64-based siblings which
only satisfy the interface structurally.

## Parameters

`New(weights []uint64, rng urand.Source) *Quantized`

- **weights** (`[]uint64`): the per-item, unnormalized weights of the discrete distribution to sample from. Item `i` is drawn with probability `weights[i] / sum(weights)`; weights are quantized into fixed-point `uint32` cutoff/alias tables (Vose's construction scaled to `N * 2^32`) rather than kept as `float64`. The slice must be non-empty and sum to a non-zero value, or `New` returns `nil`. Because indices and cutoffs are `uint32`, `n` must fit within `2^32-1`.
- **rng** (`urand.Source`): the pluggable random source used by `Draw()` to pick the table slot and the accept/alias cutoff test. Swap in a fast xorshift/MWC generator for raw throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, deterministic source to make draws reproducible in tests.
