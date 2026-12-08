# zobrist

`zobrist` provides an implementation of **Zobrist Hashing** (Albert L. Zobrist, "A New Hashing Method With Application for Game Playing", University of Wisconsin-Madison TR #88, 1970). Originally developed for board game state representation (like chess or Go) to track board configurations incrementally, it is adapted here as a universal hash function for 64-bit integers, using one random value per **bit** of the key (the classic Zobrist construction) rather than per byte or word chunk.

## Mathematical Background

### 1. Per-Bit XOR Construction
A 64-bit input integer $x$ is viewed as 64 individual bits. Synopsis generates one random 64-bit table entry per bit position (`Gen()` returns a flat $64 \times 8 = 512$ byte slice: 64 random `uint64` values, $T_0 \ldots T_{63}$). The hash XORs together exactly those table entries whose corresponding bit of $x$ is set:
$$h(x) = \bigoplus_{j \,:\, \text{bit}_j(x) = 1} T_j \pmod{\text{bins}}$$

`Hash` computes this branchlessly: for each bit $j$, a mask that is all-ones when bit $j$ of $x$ is set (and all-zeros otherwise, via unsigned negation `-((x>>j)&1)`) is ANDed with $T_j$ before XOR-accumulating, avoiding the ~50% data-dependent branch misprediction a naive `if` per bit would pay.

### 2. Exactly 2-Universal, Not 3-Independent
This construction is a **linear map over $\mathbb{GF}(2)$** (a random Toeplitz-style matrix): for any two distinct keys $x \neq y$, $h(x) \oplus h(y)$ is the XOR of at least one independent, uniformly random table entry (one per differing bit), so it is itself exactly uniform - giving $\Pr[h(x) = h(y)] = 1/2^m$ exactly for power-of-two widths, i.e. **exact pairwise/XOR-universality** ($c = 1.0$).

It is **not** 3-independent, unlike general simple tabulation hashing over larger alphabets (see [Tabulation Hashing](../tabulation/README.md)): because the construction is linear, for any $x, y$ with $z = x \oplus y$, $\text{Hash}(z) = \text{Hash}(x) \oplus \text{Hash}(y)$ always holds, which a genuinely 3-independent family must not satisfy.

### 3. Design Trade-off
Where Simple Tabulation Hashing reads 8 bytes from a 16 KB table (8 lookups, 7 XORs), this per-bit construction reads 64 entries from a much smaller 512-byte table (64 masked reads, 64 XOR-accumulates). The table is tiny enough to stay resident in L1 cache across repeated calls, trading more (but branchless, pipeline-friendly) arithmetic per hash for a much smaller memory footprint and no cache-spill risk.

---

## Complexity Analysis

| Operation | Time Complexity | Universality ($c$) | Independence | Table Size (Memory) |
| :--- | :--- | :--- | :--- | :--- |
| **Hash Lookup** | $O(1)$ | $1.0$ | 2-universal (not 3-independent, see above) | 512 bytes |

---

## Parameters

`New` takes a single parameter:

- **rng** (`urand.Source`): the random number generator used by `Gen()` to fill the 64-entry table of random `uint64` values (one per bit position of a 64-bit key, 512 bytes total) that the hash XOR-combines for each set bit of the input. Re-seeding the same `rng` via `Seed()`/`Reset()` regenerates the identical table and therefore identical hash outputs, which deterministic tests rely on. The exact 2-universality bound only requires the table entries to be uniformly random; the generator's own speed just determines how quickly `Gen()` can produce a fresh table.

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/uhash/zobrist"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

func main() {
	// Initialize Zobrist universal hash
	h := zobrist.New(xorshift.New(42))

	h.SetBins(2048)

	// Gen generates the 512-byte per-bit lookup table data
	tableData := h.Gen()

	// Hash 64-bit integers
	h1 := h.Hash(tableData, 987654321)
	h2 := h.Hash(tableData, 123456789)

	fmt.Printf("Hash 1 = %d, Hash 2 = %d\n", h1, h2)
}
```
