# pmplus

`pmplus` provides an implementation of **Polynomial Multiplication Plus (PM+) Universal Hashing** designed by Daniel Lemire et al. It is optimized for 64-bit inputs and utilizes the Mersenne prime $M_{61} = 2^{61}-1$ to perform lightning-fast modular reduction using bitwise operations instead of division.

## Mathematical Design & Fast Reduction

PM+ implements the linear congruential hashing family:
$$h(x) = ((a \cdot x + b) \bmod (2^{61}-1)) \bmod \text{bins}$$
where $a \in [1, M_{61}-1]$ and $b \in [0, M_{61}-1]$ are generated randomly from `Gen()`.

### 128-Bit Multiplication & Mersenne Reduction
Since $a$ and $x$ are 64-bit values, their product $y = a \cdot x$ can be up to 128 bits. Synopsis decomposes this multiplication into 32-bit high and low words to extract the high and low 64-bit words of the product:
$$y = (H \ll 64) + L$$

In a field modulo a Mersenne Prime $2^q-1$ (with $q=61$):
$$2^{64} = 2^3 \cdot 2^{61} \equiv 8 \pmod{2^{61}-1}$$

Therefore, we can perform the 128-bit reduction efficiently without division using shifts and bitwise AND:
$$\text{Reduction}(H, L) = (8H + (L \gg 61)) + (L \ \& \ (2^{61}-1))$$

In Go code, this is calculated as:
```go
h := (prodHi << 3) | (prodLo >> 61)
l := prodLo & ((1 << 61) - 1)
val := h + l
if val >= (1 << 61) - 1 {
    val -= (1 << 61) - 1
}
```

---

## Complexity Analysis

| Variant | Time Complexity | Universality ($c$) | Modulo Operations | Space Overhead |
| :--- | :--- | :--- | :--- | :--- |
| **`pmplus`** | $O(1)$ (~2 ns) | $1.0$ | No (bitwise reduction) | $16$ bytes (data) |

---

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/uhash/pmplus"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

func main() {
	// Initialize PM+ hash
	h := pmplus.New(xorshift.New(42))

	h.SetBins(1000)

	// Gen generates random multiplier parameters a and b
	keyData := h.Gen()

	// Hash 64-bit integers
	h1 := h.Hash(keyData, 999999)
	fmt.Printf("Hash value: %d\n", h1)
}
```
