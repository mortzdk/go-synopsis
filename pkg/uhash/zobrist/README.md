# zobrist

`zobrist` provides an implementation of **Zobrist Hashing** (Albert L. Zobrist, 1970). Originally developed for board game state representation (like chess or Go) to track board configurations incrementally, it is adapted here as a highly efficient universal hash function for 64-bit integers. It uses 16-bit key chunks to minimize CPU instruction count during lookups.

## Mathematical Background & Design Trade-offs

Zobrist Hashing shares structural similarities with Tabulation Hashing but shifts the granularity of chunk decomposition from 8-bit bytes to 16-bit words.

### 1. 16-bit Chunk Decomposition & XOR Lookups
A 64-bit input integer $x$ is decomposed into 4 independent 16-bit chunks:
$$x = x_3 \parallel x_2 \parallel x_1 \parallel x_0$$

Synopsis generates 4 lookup tables, each containing 65,536 random 64-bit integers (generated from `Gen()` as a flat $2,097,152$ byte (2 MB) slice). Hashing is computed as the XOR combination of the chunk lookups:
$$h(x) = \left( T_0[x_0] \oplus T_1[x_1] \oplus T_2[x_2] \oplus T_3[x_3] \right) \bmod \text{bins}$$

### 2. Speed vs. Cache Footprint Trade-off
Zobrist hashing involves a trade-off between processor instructions and CPU cache footprint:
- **Instruction Efficiency**: Simple tabulation hashing requires 8 array lookups and 7 XOR operations. Zobrist hashing reduces this work by half, requiring only 4 lookups and 3 XOR operations.
- **Cache Spill**: Simple tabulation uses a 16 KB table, fitting comfortably within the 32 KB or 64 KB L1 Data cache. Zobrist hashing requires a **2 MB** lookup table, which exceeds L1 capacity and spills into the L2 or L3 cache. 

If Zobrist hashing is called continuously in a tight loop where the table stays resident in L2/L3 cache, the reduced instruction count makes it exceptionally fast. However, if interspersed with other memory-intensive operations, cache evictions can make L2/L3 latency a bottleneck.

---

## Complexity Analysis

| Operation | Time Complexity | Universality ($c$) | Lookups Required | Table Size (Memory) |
| :--- | :--- | :--- | :--- | :--- |
| **Hash Lookup** | $O(1)$ | $1.0$ | 4 lookups | 2,097,152 bytes (2 MB) |

---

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

	// Gen generates the 2 MB lookup table data
	tableData := h.Gen()

	// Hash 64-bit integers
	h1 := h.Hash(tableData, 987654321)
	h2 := h.Hash(tableData, 123456789)

	fmt.Printf("Hash 1 = %d, Hash 2 = %d\n", h1, h2)
}
```
