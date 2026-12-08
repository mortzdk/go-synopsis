# Xorshift

A single-word (64-bit) Xorshift pseudo-random generator: three shift-xor
steps (`x^=x<<13; x^=x>>7; x^=x<<17`) advance the entire state per draw,
with no multiply and no carry propagation. It is the smallest-state, lowest
per-call-latency generator in `pkg/urand`, and its shift triple is also
reused directly inside [`mwc`](../mwc) to derive that engine's two state
words from a single seed.

## Theoretical Foundation

- **Paper**: Xorshift RNGs
- **Authors**: George Marsaglia
- **Year**: 2003
- **Venue**: Journal of Statistical Software, Vol. 8, Iss. 14
- **Core Principle**: A single machine word of state is updated by XOR-ing
  it with left/right-shifted copies of itself. For a well-chosen shift
  triple `(a, b, c)`, the update `x ^= x<<a; x ^= x>>b; x ^= x<<c` is a
  linear transformation over GF(2) with a maximal period of `2^64 - 1`
  (every non-zero state is visited exactly once before the sequence
  repeats).
- **Note**: The shift triple `(13, 7, 17)` used here matches the paper's own
  recommended 64-bit example code exactly
  (`x^=(x<<13); x^=(x>>7); return (x^=(x<<17));`) and appears in the paper's
  table of validated full-period 64-bit triples. A seed of `0` is a fixed
  point of the recurrence (it maps to itself forever), so `Seed(0)` is
  substituted with a fixed non-zero constant.

## Complexity

- **Time**: O(1) per `Uint64`/`Float64` draw — three XOR + shift operations,
  no multiply or carry chain. Measured on this repo's own benchmark suite
  (`BenchmarkGenerators`): **~3.4 ns/op** for `Uint64`, **~3.5 ns/op** for
  `Float64`.
- **Space**: O(1) — 8 bytes of state (a single `uint64`).

## When to Use

Xorshift is the package's bitwise-purist engine: no multiply means it is
essentially tied with [`mwc`](../mwc) on raw `Uint64` latency and has the
smallest possible state footprint (one word vs. MWC's two), which matters
when many independent `Source` instances must be kept live simultaneously
(e.g. one per goroutine, or one per bucket in a large Alias-method table per
AGENTS.md's fixed-point-sampling guidance). Prefer [`mwc`](../mwc) instead
when `Float64` draws dominate, since MWC's multiply-based update is
marginally faster there. As with any linear-feedback generator, plain
Xorshift is known to fail some stricter statistical test suites (e.g.
BigCrush) and is not cryptographically secure — for those needs use
[`rdrand`](../rdrand) (true hardware entropy) instead; for raw
high-frequency sampling and hashing, Xorshift and MWC are both well ahead
of [`gorand`](../gorand) (roughly 2-2.5x faster) with no additional
dependency on the Go runtime's generator internals.

## Parameters

- **seed** (`uint64`): the entire internal state word. The same seed always
  reproduces the same output sequence, so use a fixed seed for deterministic
  tests/replays and a fresh one (e.g. from `rdrand` or the current time) when you
  want a different sequence on every run. A seed of `0` is automatically replaced
  with a fixed non-zero constant, since `0` is a fixed point of the shift-xor
  recurrence — it would map to itself forever instead of producing a random-looking
  sequence.
