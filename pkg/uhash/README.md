# uhash

`uhash` provides interfaces and utilities for **$c$-Universal Hashing** algorithms. Universal hashing is a fundamental primitive in streaming sketches (like Count-Min and Count-Median sketches) and randomized algorithms, providing strict theoretical bounds on hash collision probabilities.

## Theoretical Background

Let $\mathcal{H}$ be a family of hash functions mapping a universe $\mathcal{U}$ to a bucket domain $[0, m-1]$. 

The family $\mathcal{H}$ is **$c$-Universal** (where $c \ge 1.0$) if, for any two distinct elements $x, y \in \mathcal{U}$ ($x \neq y$), the probability of a collision under a randomly chosen hash function $h \in \mathcal{H}$ is bounded by:
$$P\left(h(x) = h(y)\right) \le \frac{c}{m}$$

- **Strictly 2-Universal Family**: When $c = 1.0$.
- **Almost-Universal Family**: When $c > 1.0$.
- **$k$-Independence**: A family is $k$-independent if the hash values of any $k$ distinct keys are independent random variables.

---

## The Uhash Interface

All universal hash functions implement the `Uhash` interface. They take a `urand.Source` to decouple randomness generation from the hashing logic.

```go
type Uhash interface {
	// Gen generates random parameter data (keys or lookup tables) for an iteration.
	Gen() []byte

	// Seed seeds the internal pseudo-random number generator for key generation.
	Seed(seed uint64)

	// SetSource sets the internal random number generator source.
	SetSource(urand.Source)

	// Hash maps an input element i from the universe [2^63] to [0, bins-1] using parameter data.
	Hash(data []byte, i int64) int64

	// Sign maps an input element i from the universe [2^63] to {-1, 1} for signed sketches.
	Sign(data []byte, i int64) int8

	// Reset reverts the RNG seed to its original value.
	Reset()

	// Universal returns the constant c indicating the universality bound of the family.
	Universal() float64

	// Sets the target number of bins (width). bins is clamped to a minimum
	// of 1 to prevent a divide-by-zero panic for a caller-supplied 0 or
	// negative value.
	SetBins(bins int64)

	// Sets the number of bits needed to represent the bin size.
	SetM(m uint8)

	// Space returns the memory footprint, in bytes, of the hash function's
	// own struct (excluding any Gen()-returned parameter data).
	Space() uint64
}
```

---

## Available Hash Engines

Synopsis features 8 distinct universal hashing engines. All constructors follow the `New(urand.Source)` pattern.

1. **[Carter-Wegman](carterwegman/README.md)**: Classical modular hashing over primes.
2. **[CLHASH](clhash/README.md)**: Hardware-accelerated hashing utilizing CPU Carry-less Multiplication (`CLMUL`).
3. **[Multiply-Shift](multiplyshift/README.md)**: Dietzfelbinger's fast hashing for power-of-two bin sizes.
4. **[PMPlus](pmplus/README.md)**: Lemire's Polynomial Multiplication Plus hashing.
5. **[Poly1305](poly1305/README.md)**: Universal hash adapted from Bernstein's MAC.
6. **[Tabulation Hashing](tabulation/README.md)**: 3-independent lookup-table hashing.
7. **[Twisted Tabulation Hashing](twistedtabulation/README.md)**: Tabulation hashing with a low-cost twist for stronger Chernoff-style concentration.
8. **[Zobrist Hashing](zobrist/README.md)**: Cache-friendly lookup-table hashing.

## Parameters

Every hash engine in this package is constructed with a single parameter, following the shared `New(urand.Source)` pattern (some families additionally expose variant constructors such as `New1Uni`/`New2Uni`/`New1UniP2`/`New2UniP2`, which pick a different universality/width trade-off but keep the same signature):

- **rng** (`urand.Source`): the random number generator the hash function draws its secret parameters from — the multiplier/shift coefficients or lookup-table entries produced by `Gen()`, depending on the family. It is injected rather than created internally (per this repo's "Randomness Decoupling" convention) so callers can pick the generator that fits their needs: a low-latency bitwise generator like `xorshift` for everyday hashing, `mwc` for the fastest raw throughput, hardware `rdrand` when true (non-reproducible) randomness matters more than speed, or a fixed/seeded source when a test needs the exact same hash parameters on every run. The choice of generator does not change the family's proven universality bound as long as the source produces uniformly distributed output; it only affects generation speed and whether results are reproducible across runs.

## Benchmarking & Comparison

The `uhash` package includes a unified benchmarking suite that allows for direct comparison across all universal hash implementations. This suite measures performance for three primary operations:
- **`Gen`**: Time to generate new random parameters (seed/data) for the hash function.
- **`Hash`**: Throughput of the mapping from universe $[2^{63}]$ to $[0, bins)$.
- **`Sign`**: Throughput of the mapping from universe $[2^{63}]$ to $\{-1, 1\}$.

To run the comparative benchmarks:
```bash
go test -bench . ./pkg/uhash/...
```

The unified suite ensures that all implementations are tested under identical conditions (the same matrix of bin counts - including both power-of-two and non-power-of-two widths, from 100 up to 1,048,576 - and identical input sequences for each) to provide definitive performance metrics for selecting the optimal hash function for your specific streaming data structure.

