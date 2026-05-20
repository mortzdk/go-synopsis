# uhash

`uhash` provides interfaces and utilities for **$c$-Universal Hashing** algorithms. Universal hashing is a fundamental primitive in streaming sketches (like Count-Min and Count-Median sketches) and randomized algorithms, providing strict theoretical bounds on hash collision probabilities.

## Theoretical Background

Let $\mathcal{H}$ be a finite family of hash functions mapping a universe $\mathcal{U}$ to a bucket domain $[0, m-1]$. 

The family $\mathcal{H}$ is **$c$-Universal** (where $c \ge 1.0$) if, for any two distinct elements $x, y \in \mathcal{U}$ ($x \neq y$), the probability of a collision under a randomly chosen hash function $h \in \mathcal{H}$ is bounded by:
$$P\left(h(x) = h(y)\right) \le \frac{c}{m}$$

- **Strictly 2-Universal Family**: When $c = 1.0$. The collision probability is exactly bounded by $1/m$, which matches the collision probability under a truly random function.
- **Almost-Universal Family**: When $c > 1.0$. These families trade slightly relaxed bounds for substantial performance boosts.
- **$k$-Independence**: A family is $k$-independent if the hash values of any $k$ distinct keys are independent, uniformly distributed random variables. Tabulation hashing, for example, provides 3-independence.

---

## The Uhash Interface

All universal hash functions in Synopsis implement the `Uhash` interface:

```go
type Uhash interface {
	// Gen generates random parameter data (keys or lookup tables) for an iteration.
	Gen() []byte

	// Seed seeds the internal pseudo-random number generator for key generation.
	Seed(seed int64)

	// Hash maps an input element i from the universe [2^63] to [0, bins-1] using parameter data.
	Hash(data []byte, i int64) int64

	// Sign maps an input element i from the universe [2^63] to {-1, 1} for signed sketches.
	Sign(data []byte, i int64) int8

	// Reset reverts the RNG seed to its original value.
	Reset()

	// Universal returns the constant c indicating the universality bound of the family.
	Universal() float64

	// SetBins sets the target number of bins (width).
	SetBins(bins int64)

	// SetM sets the number of bits needed to represent the bin size (for power-of-two optimizations).
	SetM(m uint8)
}
```

---

## Available Hash Engines

Synopsis features a comprehensive collection of 7 distinct universal hashing engines:

1. **[Carter-Wegman](carterwegman/README.md)**: Classical modular hashing over primes, supporting general and power-of-two sized bins.
2. **[CLHASH](clhash/README.md)**: Hardware-accelerated hashing utilizing CPU Carry-less Multiplication (`CLMUL`) instructions.
3. **[Multiply-Shift](multiplyshift/README.md)**: Dietzfelbinger's fast, multiplication-based hashing for power-of-two bin sizes.
4. **[PMPlus](pmplus/README.md)**: Lemire's Polynomial Multiplication Plus hashing utilizing Mersenne Prime $2^{61}-1$.
5. **[Poly1305](poly1305/README.md)**: Bernstein's cryptographically inspired universal hash adapted for 64-bit inputs.
6. **[Tabulation Hashing](tabulation/README.md)**: 3-independent lookup-table hashing with optimal CPU L1 cache performance.
7. **[Zobrist Hashing](zobrist/README.md)**: Cache-friendly lookup-table hashing utilizing 16-bit key chunks.
