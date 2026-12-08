# tabulation

`tabulation` provides an implementation of **Simple Tabulation Hashing** (Mihai Pătrașcu and Mikkel Thorup, 2011). It is a classic lookup-table-based hashing method that offers exceptionally strong independence guarantees ($3$-independence) and runs extremely fast by utilizing only simple array lookups and bitwise XOR operations, completely avoiding expensive multiplications or divisions.

## Mathematical Background & Cache Mechanics

Simple tabulation hashing works by decomposing the 64-bit key into smaller chunks and using those chunks as indices into pre-generated random lookup tables.

### 1. Byte-level Decomposition and XOR Lookups
A 64-bit input integer $x$ is split into 8 independent 8-bit bytes:
$$x = x_7 \parallel x_6 \parallel x_5 \parallel x_4 \parallel x_3 \parallel x_2 \parallel x_1 \parallel x_0$$

Synopsis generates 8 lookup tables, each containing 256 random 64-bit integers (generated from `Gen()` as a flat $16,384$ byte slice). Hashing is computed as the XOR combination of the byte lookups:
$$h(x) = \left( T_0[x_0] \oplus T_1[x_1] \oplus T_2[x_2] \oplus T_3[x_3] \oplus T_4[x_4] \oplus T_5[x_5] \oplus T_6[x_6] \oplus T_7[x_7] \right) \bmod \text{bins}$$

### 2. Cache Friendliness
The total size of the lookup table is:
$$\text{Size} = 8 \text{ tables} \times 256 \text{ entries} \times 8 \text{ bytes/entry} = 16,384 \text{ bytes (16 KB)}$$

Since modern CPU architectures allocate at least 32 KB or 64 KB of L1 Data Cache per core, the entire $16$ KB lookup table fits comfortably within L1 cache. This makes lookups run in a fraction of a nanosecond, bypassing slow main memory accesses.

### 3. $3$-Independence Guarantee
Tabulation hashing is mathematically proven to be **3-independent** (for any three distinct keys, their hash values are independent random variables). It behaves in many contexts (like cuckoo hashing, linear probing, and count-min/count-median sketches) similarly to a truly random hash function.

---

## Complexity Analysis

| Operation | Time Complexity | Universality ($c$) | Independence | Table Size (Memory) |
| :--- | :--- | :--- | :--- | :--- |
| **Hash Lookup** | $O(1)$ (~6-17 ns) | $1.0$ | 3-independent | 16 KB |

---

## Parameters

`New` takes a single parameter:

- **rng** (`urand.Source`): the random number generator used by `Gen()` to fill the 8 lookup tables (256 random `uint64` entries each, 16 KB total) that the hash XOR-combines per byte of the input key. Re-seeding the same `rng` via `Seed()`/`Reset()` regenerates the identical tables and therefore the identical hash outputs, which deterministic tests rely on. Because `Gen()` draws 2,048 `uint64` values up front (one per table entry), the per-generator cost of producing a fresh table set scales with the generator's own `Uint64()` latency; the 3-independence guarantee itself only requires the entries to be uniformly random, independent of which generator supplies them.

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/uhash/tabulation"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

func main() {
	// Initialize Tabulation hash
	h := tabulation.New(xorshift.New(42))

	h.SetBins(1024)

	// Gen generates the 16 KB lookup table data
	tableData := h.Gen()

	// Hash 64-bit integers
	h1 := h.Hash(tableData, 987654321)
	h2 := h.Hash(tableData, 123456789)

	fmt.Printf("Hash 1 = %d, Hash 2 = %d\n", h1, h2)
}
```
