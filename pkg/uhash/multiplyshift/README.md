# multiplyshift

`multiplyshift` provides implementations of **Dietzfelbinger's Multiply-Shift Hashing** family (Martin Dietzfelbinger et al., 1997). The multiply-shift scheme is one of the most widely used universal hash families in practice due to its extreme simplicity, avoidance of modulo arithmetic, and excellent CPU cache/register mapping.

## Mathematical Formulation

The multiply-shift scheme operates under the constraint that the target number of buckets is a power of two:
$$\text{bins} = 2^m$$
where $m$ is the bit width of the bins domain, configured via `SetM(m)`.

### 1. Strictly 1-Universal Hashing (`New1Uni`)
- **Universality bound**: Strictly universal ($c = 1.0$).
- **Generates**:
  - A random odd multiplier $a \in [1, 2^{64}-1]$ (with $a \pmod 2 = 1$).
  - A random shift parameter $b \in [0, 2^{64-m}-1]$.
- **Hash function**:
  $$h(i) = (a \cdot i + b) \gg (64 - m)$$
  where multiplication is standard 64-bit integer overflow-discarding multiplication, and $\gg$ is bitwise right shift.

### 2. Almost 2-Universal Hashing (`New2Uni`)
- **Universality bound**: Almost universal ($c = 2.0$).
- **Generates**: A random odd multiplier $a \in [1, 2^{64}-1]$.
- **Hash function**:
  $$h(i) = (a \cdot i) \gg (64 - m)$$

---

## Complexity Analysis

| Variant | Time Complexity | Universality ($c$) | Modulo Operations | Space Overhead |
| :--- | :--- | :--- | :--- | :--- |
| **`New1Uni`** | $O(1)$ (<1 ns) | $1.0$ | No (bitwise shift) | $16$ bytes (data) |
| **`New2Uni`** | $O(1)$ (<1 ns) | $2.0$ | No (bitwise shift) | $8$ bytes (data) |

---

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/uhash/multiplyshift"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

func main() {
	// Create almost 2-Universal multiply-shift hash
	h := multiplyshift.New2Uni(xorshift.New(42))

	// Configure for 256 bins (2^8)
	h.SetBins(256)
	h.SetM(8) // 8 bits

	// Gen generates random parameter odd multiplier
	keyData := h.Gen()

	// Hash 64-bit integers
	val := h.Hash(keyData, 123456789)
	fmt.Printf("Hash value: %d\n", val)
}
```
