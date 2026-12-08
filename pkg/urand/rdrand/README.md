# Hardware (RDRAND)

A `urand.Source` backed by the Intel `RDRAND` CPU instruction, giving access
to true non-deterministic hardware randomness rather than a deterministic
pseudo-random sequence. On `amd64` builds (without the `nosasm` build tag)
it issues `RDRAND` directly in a small `.s` stub and falls back to
[`mwc`](../mwc) whenever the instruction is unavailable or reports failure;
on every other platform (or with `nosasm`), the package builds the
MWC-only fallback path unconditionally, matching AGENTS.md's requirement
that hardware-specific assembly always ship with a generic Go fallback.

## Theoretical Foundation

- **Source**: Intel's `RDRAND` instruction and its associated Digital
  Random Number Generator (DRNG), as documented in Intel's own *Digital
  Random Number Generator (DRNG) Software Implementation Guide*. This is
  vendor hardware documentation rather than an academic paper, so (unlike
  `mwc` and `xorshift`) it has no corresponding entry in
  `papers/REFERENCES.md`, which this repository reserves for papers behind
  its own from-scratch algorithm implementations.
- **Core Principle**: `RDRAND` draws from an on-die entropy source
  (thermal/circuit noise), which Intel's documentation describes as
  conditioned and whitened through an AES-CBC-MAC-based pipeline before
  being exposed to software, targeting compliance with NIST SP 800-90A/B/C.
  Each call either returns a fresh random word with the carry flag set, or
  clears the carry flag to signal transient unavailability (e.g. the
  internal entropy pool is being refilled faster than it can supply
  requests) — software is expected to retry or fall back, which this
  package does by substituting MWC rather than retrying.
- **Note**: CPU feature support (`cpu.X86.HasRDRAND`, from
  `golang.org/x/sys/cpu`) is detected once at package load and cached in a
  package-level variable; every `Uint64` call still checks both this flag
  and the instruction's own per-call carry-flag outcome before trusting the
  hardware result. The fallback call (`fallbackUint64`) is marked
  `//go:noinline` so the compiler's inlining cost accounting for the hot
  `Uint64` method does not get inflated by the (uninlined, cold-path) cost
  of MWC's own body — a deliberate micro-optimization, not a correctness
  requirement.

## Complexity

- **Time**: O(1) per draw, but dominated by the `RDRAND` instruction's own
  latency rather than any arithmetic in this package. Measured on this
  repo's own benchmark suite (`BenchmarkGenerators`): **~2300 ns/op** for
  both `Uint64` and `Float64` — roughly 700-800x the latency of
  [`mwc`](../mwc) or [`xorshift`](../xorshift), and ~300x that of
  [`gorand`](../gorand).
- **Space**: O(1) — one embedded `*mwc.MWC` fallback generator (16 bytes of
  state) plus no additional buffers; CPU feature detection is a single
  shared package-level boolean, not per-instance state.

## When to Use

Reach for `Hardware` only when you specifically need non-deterministic
entropy that does not originate from a seedable, reproducible algorithm —
for example, seeding another generator at process startup, generating
session/nonce material, or any other case where "two runs with the same
seed produce the same sequence" is undesirable rather than a feature. Do
not use it in any `Update`/`Point`/`Hash`/`Sign` hot path or high-frequency
sampling loop: at ~2300 ns/call it is roughly three orders of magnitude
slower than [`mwc`](../mwc) or [`xorshift`](../xorshift) and would dominate
total runtime. Because it silently falls back to MWC whenever `RDRAND` is
unavailable (non-`amd64` build, `nosasm` build tag, a CPU lacking the
feature, or a runtime carry-flag failure), do not rely on `Hardware` as a
sole entropy source in a security-sensitive context without first checking
`cpu.X86.HasRDRAND` — and note that `Seed` only ever affects the MWC
fallback, not genuine `RDRAND` draws, so sequences are not reproducible
whenever real hardware randomness is actually being used. For deterministic,
reproducible sequences (tests, replayable simulations), use
[`mwc`](../mwc), [`xorshift`](../xorshift), or [`gorand`](../gorand)
instead.

## Parameters

- **seed** (`uint64`): passed straight through to the embedded `mwc.MWC`
  fallback's own seeding. It has no effect whatsoever on genuine `RDRAND`
  hardware draws — those come from the CPU's on-die entropy source, not from any
  seedable algorithm — and only determines the fallback sequence produced on
  platforms/builds without RDRAND support, or on the rare per-call hardware
  failure. Calling `Seed` again later only reseeds that fallback, for the same
  reason.
