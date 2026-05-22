# clhash

`clhash` provides a high-performance **Carry-less Multiplication (CLMUL)** universal hashing implementation optimized for 64-bit inputs. It leverages hardware-accelerated instruction pipelines (`PCLMULQDQ` on AMD64/x86_64) to achieve execution speeds matching standard non-universal hashes (e.g. MurmurHash) while preserving strict universal collision bounds.

## Mathematical and Hardware Design

This implementation is based on the research paper:
> **"Speeding up universal hashing using carry-less multiplication"**  
> *Daniel Lemire and Owen Kaser (2012)*

### 1. Carry-less Multiplication over GF(2)
Standard integer multiplication involves carry propagation. Carry-less multiplication (often denoted as $\cdot$) treats integers as polynomials over the Galois Field $\mathbb{G}\mathbb{F}(2)$, where coefficients are bits ($0$ or $1$) and addition corresponds to bitwise XOR ($\oplus$):
$$A(x) \cdot B(x) = \sum (a_i \cdot b_j) x^{i+j}$$

Synopsis uses the x86 hardware assembly instruction `PCLMULQDQ` for carry-less multiplication when compiled on `amd64` platforms, and automatically falls back to an optimized pure-Go software emulation (`clmul_generic.go`) on non-supported platforms (under the `!nosasm` build tags).

### 2. NH-based Polynomial Construction
For a 64-bit message input $M$ and a 128-bit key generated from `Gen()` split into two 64-bit keys $K_1$ and $K_2$:
$$\text{Product}(M) = (M \oplus K_1) \cdot K_2$$

> [!IMPORTANT]
> **Preventing Power-of-Two Singularity**: If the second key coefficient $K_2$ is even, reduction modulo power-of-two bin widths collapses the input space into a singular GF(2) linear subspace, yielding massive collision clusters. Synopsis guarantees $K_2$ is generated odd (`K2 | 1`), ensuring the lower-triangular Toeplitz matrix is invertible and yielding a strict bijection over the power-of-two domain.

### 3. Fast Polynomial Modulo Reduction
The 128-bit carry-less product is reduced modulo the primitive polynomial $g(x) = x^{64} + x^7$ using a fast bit-shift reduction:
$$\text{Reduction}(L, H) = L \oplus (H \ll 7) \oplus (H \gg 57)$$
where $L$ and $H$ are the low and high 64-bit words of the carry-less product.

The final hash is mapped to the bucket domain:
$$h(i) = \text{Reduction}(L, H) \bmod \text{bins}$$

---

## Complexity Analysis

| Platform / Variant | Time Complexity | Universality ($c$) | Assembly Acceleration | Space Overhead |
| :--- | :--- | :--- | :--- | :--- |
| **`amd64` (CLMUL)** | $O(1)$ (~1-2 ns) | $1.0$ | Yes (`PCLMULQDQ`) | $16$ bytes (data) |
| **Generic (Software)** | $O(1)$ | $1.0$ | No (fallback loops) | $16$ bytes (data) |

---

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/uhash/clhash"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

func main() {
	// Initialize a new CLHASH instance
	h := clhash.New(xorshift.New(42))

	h.SetBins(2048)

	// Gen generates two 64-bit random keys (16 bytes total)
	keyData := h.Gen()

	// Hash the inputs
	h1 := h.Hash(keyData, 987654321)
	h2 := h.Hash(keyData, 123456789)

	fmt.Printf("Hash 1 = %d, Hash 2 = %d\n", h1, h2)
}
```
