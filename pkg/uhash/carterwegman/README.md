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
  $$h(i) = \big((a \cdot i + b) \bmod q\big) \wedge (\text{bins} - 1)$$
  where $q = 2^{61}-1 = 2305843009213693951$ (Mersenne prime $M_{61}$). This avoids an expensive CPU `DIV` for the final bucket reduction (a plain bitwise AND against `bins-1` suffices since `bins` is a power of two), but the $\bmod\ q$ step itself still needs a real modular reduction - see the fold-based `reduceMersenne61` note below.

### 4. Power-of-Two 2-Universal Hashing (`New2UniP2`)
- **Universality bound**: Almost universal ($c = 2.0$).
- **Requirement**: `bins` must be a power of two, and `bins < mersenne`.
- **Generates**: Odd coefficient $a \in [1, q-1]$.
- **Hash function**:
  $$h(i) = \big((a \cdot i) \bmod q\big) \wedge (\text{bins} - 1)$$

> [!IMPORTANT]
> **Correct Mersenne reduction, not a bare mask**: an earlier revision computed `(a*i+b) & uint64(mersenne)` - a plain 64-bit multiplication (silently truncating the true 128-bit product) masked against $q$'s low 61 one-bits, which is *not* a valid reduction modulo $q$ and let inputs differing only at bit position $\ge 61$ collide with probability 1 instead of the claimed bound. The fix (`reduceMersenne61` in `carter_wegman.go`) folds the full 128-bit product down via $2^{64} \equiv 8 \pmod q$ and then $2^{61} \equiv 1 \pmod q$ (two passes, plus a final conditional subtraction) to reach an exact value below $q$. See `papers/REFERENCES.md` and `TestReduceMersenne61MatchesBigIntModulo` in `carter_wegman_test.go` for the regression coverage.

---

## Complexity Analysis

| Variant | Time Complexity | Universality ($c$) | Modulo Operations | Space Overhead |
| :--- | :--- | :--- | :--- | :--- |
| **`New1Uni`** | $O(1)$ | $1.0$ | Yes (2 modulos) | $16$ bytes (data) |
| **`New2Uni`** | $O(1)$ | $2.0$ | Yes (2 modulos) | $8$ bytes (data) |
| **`New1UniP2`**| $O(1)$ | $1.0$ | No (bitwise AND) | $16$ bytes (data) |
| **`New2UniP2`**| $O(1)$ | $2.0$ | No (bitwise AND) | $8$ bytes (data) |

---

## Parameters

All four constructors (`New1Uni`, `New2Uni`, `New1UniP2`, `New2UniP2`) share the same single-parameter signature; what differs between them is only which constructor you call, not any extra argument:

- **rng** (`urand.Source`): the random number generator used to draw the secret coefficients $a$ (and, for the 1-universal variants, $b$) each time `Gen()` is called. It also backs `Seed()`/`Reset()`, so re-seeding the same `rng` reproduces the exact same $a, b$ values and therefore the exact same hash outputs - useful for deterministic tests. Swapping in a faster or slower `urand.Source` changes how quickly new coefficients can be generated but does not affect the universality bound, as long as the source is uniformly random.

Beyond the shared `rng` parameter, picking **which** constructor to call is itself the main practical decision for this family:
- `New1Uni`/`New2Uni` work for an arbitrary `bins` width (set later via `SetBins`) at the cost of a real modulo operation on every `Hash` call.
- `New1UniP2`/`New2UniP2` require `bins` to be a power of two but avoid the modulo entirely (a bitwise AND instead), trading that flexibility for speed.
- The `1Uni` variants generate two coefficients and guarantee strict ($c=1.0$) universality; the `2Uni` variants generate only one coefficient (cheaper `Gen()`) but relax the bound to almost-universal ($c=2.0$).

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
