# poly1305

`poly1305` provides a universal hashing implementation for 64-bit inputs adapted from Daniel J. Bernstein's **Poly1305 message-authentication code (MAC)** design (Daniel J. Bernstein, 2005). Adapted from cryptographic construction, it offers extreme security-grade distribution uniformity and strict universality bounds.

## Mathematical Design & Clamping Heuristic

Poly1305 hashes an input message $M$ using a randomly generated 128-bit key $R$ modulo a large prime:
$$P = 2^{130}-5 = 13611294676837985038590022034940026725883$$

### 1. Key Clamping Heuristic
To prevent side-channel timing attacks and simplify modulo reduction, Bernstein introduced a process called **clamping** on the 16-byte key $R$. Clamping forces specific bits of $R$ to be zero, preventing accumulator overflow:
- Clear the top 4 bits of bytes 3, 7, 11, and 15: `R[3], R[7], R[11], R[15] &= 15`
- Clear the bottom 2 bits of bytes 4, 8, and 12: `R[4], R[8], R[12] &= 252`

This limits the effective key size to 106 bits but guarantees excellent mathematical independence and efficient bitwise-friendly multiplication.

### 2. Hashing and Reduction
Given input integer $i$ treated as message $M$:
$$\text{Product} = (M \cdot R) \bmod P$$
The high-precision division and modulo reduction is computed using the Go standard library `math/big` package. The resulting remainder is cast back to a 64-bit integer and mapped to the target bucket domain:
$$h(i) = \text{Product}_{64} \bmod \text{bins}$$

---

## Complexity Analysis

| Variant | Time Complexity | Universality ($c$) | Multi-Precision Arithmetic | Space Overhead |
| :--- | :--- | :--- | :--- | :--- |
| **`poly1305`** | $O(1)$ | $1.0$ | Yes (`math/big`) | $16$ bytes (data) |

---

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/uhash/poly1305"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

func main() {
	// Initialize Poly1305 universal hash
	h := poly1305.New(xorshift.New(42))

	h.SetBins(512)

	// Gen generates clamped key R
	keyData := h.Gen()

	// Hash 64-bit integer
	val := h.Hash(keyData, 4294967296)
	fmt.Printf("Hash value: %d\n", val)
}
```
