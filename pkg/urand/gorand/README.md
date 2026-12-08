# GoRand

A thin `urand.Source` adapter over the Go standard library's `math/rand.Rand`.
`New(seed)` constructs a private `*rand.Rand` (via `rand.NewSource`) so each
`GoRand` instance owns an independent generator state rather than drawing
from the package-level global source — consistent with this project's
"no shared mutable RNG state" rule and with avoiding the deprecated global
`rand.Seed` function (AGENTS.md's Modern PRNG guideline).

## Theoretical Foundation

- **Origin**: This package does not implement a dedicated paper of its
  own — it wraps the Go standard library's `math/rand` generator, so there
  is no corresponding entry in `papers/REFERENCES.md` (which tracks papers
  *this repository's own algorithms* are grounded in). It is documented
  here for completeness, matching the other three engines' sibling
  structure.
- **Underlying Algorithm**: Go's `math/rand` (v1) `Source` is an additive
  lagged Fibonacci generator (ALFG), credited in the standard library's own
  source comments to D. P. Mitchell and J. A. Reeds. It maintains a table of
  607 `int64` words (`rngLen = 607`) and advances by summing the current
  word with the word 273 positions back (`rngTap = 273`), modulo `2^63`.
  Lagged Fibonacci generators of this family are covered generally in Knuth,
  *The Art of Computer Programming*, Vol. 2, §3.2.2, and are known for very
  long periods (far longer than Xorshift's `2^64-1` or MWC's safe-prime
  period) at the cost of a much larger state table.
- **Note**: `GoRand.Float64` is implemented locally in this package (using
  the top 53 bits of `Uint64`, matching the convention the other three
  engines in `pkg/urand` use) rather than calling `rand.Rand.Float64`
  directly, so all four engines share an identical `Uint64`-to-`[0,1)`
  conversion and are directly comparable.

## Complexity

- **Time**: O(1) per draw, but with a larger constant than the other three
  engines in this package — `rand.Rand.Uint64()` walks the 607-word lagged
  Fibonacci table rather than touching one or two words of plain register
  state. Measured on this repo's own benchmark suite (`BenchmarkGenerators`):
  **~6.9 ns/op** for `Uint64`, **~7.4 ns/op** for `Float64` — roughly
  2-2.5x the latency of [`mwc`](../mwc) or [`xorshift`](../xorshift).
- **Space**: O(1) wrapper (`*rand.Rand`), but the underlying generator's own
  state table is 607 `int64` words (~4.7 KiB) — far larger than MWC's 16
  bytes or Xorshift's 8 bytes.

## When to Use

Use `GoRand` when you want behavior backed by the same generator family as
ordinary Go code using `math/rand` directly — for example, reproducing
sequences that must match stdlib-seeded output elsewhere, or when
interoperating with other code already built against `*rand.Rand`'s broader
API surface. Its much longer period and more extensively studied statistical
properties (inherited from decades of stdlib scrutiny) make it a reasonable
default when raw throughput is not the bottleneck. For any allocation-free,
high-frequency hot path — `Update`, `Point`, `Hash`, `Sign`, Alias-method
sampling — prefer [`mwc`](../mwc) or [`xorshift`](../xorshift) instead: both
are 2-2.5x faster with a far smaller, simpler state, which is why they (not
`GoRand`) are the engines used throughout this project's own benchmarks and
examples. Use [`rdrand`](../rdrand) instead of `GoRand` if you need
non-deterministic hardware entropy rather than a reproducible seeded
sequence.

## Parameters

- **seed** (`uint64`): seeds the private `*rand.Rand` this instance wraps (via
  `rand.NewSource(int64(seed))`). The same seed always reproduces the same sequence
  of `Uint64`/`Float64` draws, so use a fixed value for deterministic tests/replays
  and a value derived from real entropy (e.g. the current time, or
  [`rdrand`](../rdrand)) when you want a different sequence on every run. Calling
  `Seed` again later re-initializes the same instance with a new seed.
