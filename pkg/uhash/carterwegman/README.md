# carterwegman

`carterwegman` provides 4 high-performance implementations of the classical **Carter-Wegman Universal Hashing** family (J. Lawrence Carter and Mark N. Wegman, 1979). It features standard modulo-based families over large primes and highly optimized bitwise families over Mersenne primes for power-of-two bucket domains.

## Mathematical Formulation

Carter-Wegman hashing relies on modular arithmetic over a large prime field $\mathbb{F}_p$:

### 1. Standard 1-Universal Hashing (`New1Uni`)
- **Universality bound**: Strictly universal ($c = 1.0$).
- **Generates**: Two random coefficients $a \in [1, p-1]$ and $b \in [0, p-1]$.
- **Hash function**:
  $$h(i) = ((a \cdot i + b) \bmod p) \bmod \text{bins}$$
  where $p = 9223372036854775783$ (the largest prime below $2^{63}$).

### 2. Standard 2-Universal Hashing (`New2Uni`)
- **Universality bound**: Almost universal ($c = 2.0$).
- **Generates**: One random coefficient $a \in [1, p-1]$.
- **Hash function**:
  $$h(i) = ((a \cdot i) \bmod p) \bmod \text{bins}$$

### 3. Power-of-Two 1-Universal Hashing (`New1UniP2`)
- **Universality bound**: Strictly universal ($c = 1.0$).
- **Requirement**: `bins` must be a power of two, and `bins < mersenne`.
- **Generates**: Odd coefficient $a \in [1, q-1]$ (with $a \pmod 2 = 1$) and $b \in [0, q-1]$.
- **Hash function**:
  $$h(i) = ((a \cdot i + b) \ \& \ q) \ \& \ (\text{bins} - 1)$$
  where $q = 2^{61}-1 = 2305843009213693951$ (Mersenne prime $M_{61}$). This completely avoids expensive CPU modulo operations.

### 4. Power-of-Two 2-Universal Hashing (`New2UniP2`)
- **Universality bound**: Almost universal ($c = 2.0$).
- **Requirement**: `bins` must be a power of two, and `bins < mersenne`.
- **Generates**: Odd coefficient $a \in [1, q-1]$.
- **Hash function**:
  $$h(i) = ((a \cdot i) \ \& \ q) \ \& \ (\text{bins} - 1)$$

---

## Complexity Analysis

| Variant | Time Complexity | Universality ($c$) | Modulo Operations | Space Overhead |
| :--- | :--- | :--- | :--- | :--- |
| **`New1Uni`** | $O(1)$ | $1.0$ | Yes (2 modulos) | $16$ bytes (data) |
| **`New2Uni`** | $O(1)$ | $2.0$ | Yes (2 modulos) | $8$ bytes (data) |
| **`New1UniP2`**| $O(1)$ | $1.0$ | No (bitwise AND) | $16$ bytes (data) |
| **`New2UniP2`**| $O(1)$ | $2.0$ | No (bitwise AND) | $8$ bytes (data) |

---

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

func main() {
	// Initialize a power-of-two 1-Universal hash function
	h := carterwegman.New1UniP2(xorshift.New(42))

	// Configure for 1024 bins (2^10)
	h.SetBins(1024)
	h.SetM(10) // 10 bits

	// Generate row parameter key data
	keyData := h.Gen()

	// Hash some values
	h1 := h.Hash(keyData, 42)
	h2 := h.Hash(keyData, 99)

	fmt.Printf("Hash(42) = %d, Hash(99) = %d\n", h1, h2)
}
```
