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
| **`New1Uni`** | $O(1)$ (~4-15 ns) | $1.0$ | No (bitwise shift) | $16$ bytes (data) |
| **`New2Uni`** | $O(1)$ (~4-13 ns) | $2.0$ | No (bitwise shift) | $8$ bytes (data) |

---

## Parameters

Both constructors (`New1Uni`, `New2Uni`) share the same single-parameter signature:

- **rng** (`urand.Source`): the random number generator used to draw the odd multiplier $a$ (and, for `New1Uni`, the additive shift $b$) each time `Gen()` is called. Re-seeding the same `rng` via `Seed()`/`Reset()` reproduces the same $a$ (and $b$) and therefore the same hash outputs, which deterministic tests rely on. A faster or slower generator only changes how quickly new parameters can be drawn, not the family's universality bound, as long as it produces uniformly random output.

Which constructor to call is the other practical decision for this family: `New1Uni` generates both $a$ and $b$ for strict ($c=1.0$) universality, while `New2Uni` generates only $a$ (cheaper `Gen()`, 8 bytes instead of 16) at the cost of relaxing the bound to almost-universal ($c=2.0$). Both require `bins` to be a power of two, configured afterwards via `SetBins`/`SetM`.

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
