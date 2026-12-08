# MWC (Multiply-with-Carry)

A 64-bit Multiply-with-Carry pseudo-random generator: a two-word state
(`x`, `c`) advanced by a single 64x64-bit multiply plus a carry-propagated
add per draw. It is the default general-purpose engine recommended across
Synopsis (`carterwegman.New2UniP2(mwc.New(seed))` is the project's "single
best hash engine" convention for benchmarks) and is also the fallback
generator used internally by [`rdrand`](../rdrand) whenever the RDRAND
instruction is unavailable or fails.

## Theoretical Foundation

- **Paper**: Random Number Generators
- **Authors**: George Marsaglia
- **Year**: 2003
- **Venue**: Journal of Modern Applied Statistical Methods, Vol. 2, Iss. 1, Article 2
- **Core Principle**: Marsaglia's lag-1 MWC recurrence
  `x_n = (a*x_(n-1) + c_(n-1)) mod b`, generalized in this implementation to
  base `b = 2^64`. Maximal period requires `a` to be chosen so that `a*b-1`
  is a "safe prime" (Couture & L'Ecuyer, *Distribution properties of
  multiply-with-carry random number generators*, Mathematics of Computation
  66(218), 1997); this implementation uses `a = 2^64 - 742`, the documented
  maximal such multiplier for `b = 2^64` (both `a*b-1` and `(a*b-2)/2` are
  verified prime).
- **Note**: An earlier version of this code used a multiplier
  (`4294967118`) that is only safe-prime-verified for base `b = 2^32`, a
  mismatch with the actual base-`2^64` state and `bits.Mul64`-based update —
  corrected to `2^64 - 742` (see `papers/REFERENCES.md` for the verification
  detail). The two state words are themselves derived from a single `uint64`
  seed via one round of Xorshift's shift triple, rather than requiring the
  caller to supply two independent seed words; a seed of `0` is substituted
  with a fixed non-zero constant, since an all-zero state is a fixed point
  of the recurrence.

## Complexity

- **Time**: O(1) per `Uint64`/`Uint32`/`Float64` draw — one 64x64→128-bit
  multiply (`bits.Mul64`) and one carry-propagated 128-bit add
  (`bits.Add64` x2). Measured on this repo's own benchmark suite
  (`BenchmarkGenerators`): **~2.9 ns/op** for `Uint64`, **~3.0 ns/op** for
  `Float64`.
- **Space**: O(1) — 16 bytes of state (`x`, `c`, both `uint64`).

## When to Use

Among the four engines in `pkg/urand`, MWC is the fastest `Float64` source
(the multiply-based update amortizes well against the extra shift-and-scale
needed to produce a float) and is essentially tied with
[`xorshift`](../xorshift) for `Uint64` throughput — pick whichever one the
rest of your code already uses, since the gap is a fraction of a
nanosecond. Prefer MWC over [`gorand`](../gorand) for any hot loop (`Update`,
`Point`, `Hash`, `Sign`, Alias-method sampling): it is roughly 2-2.5x faster
than the stdlib-wrapping `GoRand`, with a far smaller (16-byte) state that
stays resident in registers/L1. Prefer MWC over [`rdrand`](../rdrand)
unless you specifically need non-deterministic hardware entropy — RDRAND's
per-call latency (~2300 ns) is roughly 700-800x higher, dominating any
sampling-hot-path budget. MWC is not cryptographically secure and, like
every `Source` in this package, is not safe for concurrent use — give each
goroutine its own instance.

## Parameters

- **seed** (`uint64`): the single word used to derive both internal state words
  (`x`, the running value, and `c`, the carry) via one round of Xorshift's shift
  triple. As with the other engines in this package, the same seed always
  reproduces the same output sequence, so use a fixed seed for deterministic
  tests/replays and a fresh one (e.g. from `rdrand` or the current time) when you
  want a different sequence on every run. A seed of `0` is automatically replaced
  with a fixed non-zero constant, since an all-zero state is a fixed point of the
  recurrence and would otherwise keep producing zero forever.
