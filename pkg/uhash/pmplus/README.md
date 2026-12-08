# pmplus

`pmplus` provides an implementation of the **PM+-Multilinear (Pseudo+Mersenne-Multilinear) Universal Hashing** family from Daniel Lemire, Dmytro Ivanchykhin, and Sergey Ignatchenko, "Regular and almost universal hashing: an efficient implementation" (2017). It is optimized for 64-bit inputs and utilizes the Mersenne prime $M_{61} = 2^{61}-1$ (the paper's own $\kappa=0$ pseudo-Mersenne case) to perform lightning-fast modular reduction using bitwise operations instead of division.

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
$$\text{Reduction}(H, L) = (8H + (L \gg 61)) + (L \wedge (2^{61}-1))$$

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
| **`pmplus`** | $O(1)$ (~7-15 ns) | $1.0$ | No (bitwise reduction) | $16$ bytes (data) |

> [!NOTE]
> The paper proves PM+-Multilinear is $\frac{1}{p-1-\kappa}$-almost universal for a pseudo-Mersenne prime $p = 2^q - \kappa$. At the exact Mersenne prime used here ($\kappa = 0$, $p = 2^{61}-1$), this bound is indistinguishable from the ideal $1/p$ at floating-point precision, so `Universal()` reports $c = 1.0$ as an engineering approximation rather than the paper's own exact almost-universal statement.

---

## Parameters

`New` takes a single parameter:

- **rng** (`urand.Source`): the random number generator used by `Gen()` to draw the two coefficients $a, b \in [0, M_{61}-1]$ that parameterize the affine hash $h(x) = a\cdot x + b$. Re-seeding the same `rng` via `Seed()`/`Reset()` reproduces the same $a, b$ and therefore the same hash outputs, which is useful for deterministic tests. Swapping the generator implementation only changes how fast new coefficients are produced, not the (near-exact) universality bound, as long as it draws uniformly random values.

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
