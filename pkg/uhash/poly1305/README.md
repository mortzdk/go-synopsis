# poly1305

`poly1305` provides a universal hash function for 64-bit inputs, named after and loosely inspired by Daniel J. Bernstein's **Poly1305 message-authentication code (MAC)** design (Daniel J. Bernstein, "The Poly1305-AES message-authentication code", 2005). The implementation does **not** reproduce Poly1305's actual field arithmetic (there is no modulus $2^{130}-5$, no 128-bit key clamping, and no `math/big`); instead it is a Dietzfelbinger-style affine multiply-shift universal hash evaluated with plain 64-bit arithmetic, which is both simpler and faster while still carrying a strict universality bound.

## Mathematical Design

### 1. Random Parameters
`Gen()` produces two 64-bit values, a multiplier $r$ and an additive shift $s$:
$$r = (\text{random } 64\text{-bit value}) \ | \ 1, \qquad s = \text{random } 64\text{-bit value}$$
Forcing $r$ **odd** is required for the universality guarantee to hold: an even $r$ can never produce an odd product, which collapses the hash's low output bit (and thus `Sign()`) to a constant regardless of the input. This was a real bug fixed in this package - see "Bug history" below.

### 2. Hashing and Reduction
Given an input integer $i$, the construction evaluates the degree-1 polynomial $h(i) = r \cdot i + s$ over the full 128-bit product (no modular reduction is applied yet):
$$(\text{hi}, \text{lo}) = r \cdot i + s \quad \text{(128-bit, via } \texttt{bits.Mul64}/\texttt{bits.Add64}\text{)}$$

- **Power-of-two bins**: `lo` already equals $(r \cdot i + s) \bmod 2^{64}$ exactly (the carry into `hi` only affects magnitude beyond $2^{64}$, not this remainder). The hash takes the **top** $m$ bits of `lo`:
  $$h(i) = \text{lo} \gg (64 - m)$$
  The top bits are used deliberately, not the low bits: with an odd multiplier, the low bits of a multiply-shift product mix poorly (e.g. for any $i$ a multiple of $2^{62}$, the low 61 bits of $r\cdot i+s \bmod 2^{64}$ equal the low 61 bits of $s$ for every $r$), which previously caused guaranteed collisions for such pairs - also fixed, see below.
- **Arbitrary bins**: the full, un-truncated 128-bit value $(\text{hi}, \text{lo})$ is reduced modulo `bins` directly with a hardware 128-by-64-bit division (`bits.Div64`), after first folding `hi`'s contribution in via $2^{64} \bmod \text{bins}$ so the dividend fits the division's precondition. This is intentionally a real `DIVQ`, not the `uhash.MagicDiv` multiply-shift reduction used by the other `uhash` families, since deriving a correct magic constant for a 128-bit-by-64-bit division is a materially different (and more error-prone) derivation than the single-64-bit-dividend case those families share.

### 3. Bug history
Two real bugs were found and fixed in this package (not just documentation issues):
- `Gen()` did not force $r$ odd, so an even $r$ silently collapsed `Sign()` to a constant output for every input.
- The power-of-two-bins branch of `Hash` originally extracted the **low** $m$ bits of $r\cdot i+s$ instead of the top bits, which - combined with an odd $r$'s weak low-bit mixing - caused deterministic collisions for certain input pairs (e.g. $i=0$ and $i=2^{62}$).

Both are covered by regression tests (`TestPoly1305EvenRNoSignBias`, `TestPoly1305UniversalityCollisionRate`) in `poly1305_test.go`.

---

## Complexity Analysis

| Variant | Time Complexity | Universality ($c$) | Multi-Precision Arithmetic | Space Overhead |
| :--- | :--- | :--- | :--- | :--- |
| **`poly1305`** | $O(1)$ | $1.0$ | No (native 64-bit `math/bits`, no `math/big`) | $16$ bytes (data) |

---

## Parameters

`New` takes a single parameter:

- **rng** (`urand.Source`): the random number generator used by `Gen()` to draw the odd multiplier $r$ and additive shift $s$ that parameterize the hash $h(i) = r\cdot i + s$. Forcing $r$ odd happens inside `Gen()` regardless of which source is supplied, so any `urand.Source` producing uniformly random 64-bit values is sufficient for the universality guarantee to hold. Re-seeding the same `rng` via `Seed()`/`Reset()` reproduces the same $r, s$ and therefore the same hash outputs, which deterministic tests rely on; the generator choice otherwise only affects how fast new parameters are drawn.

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

	// Gen generates the odd multiplier r and additive shift s
	keyData := h.Gen()

	// Hash 64-bit integer
	val := h.Hash(keyData, 4294967296)
	fmt.Printf("Hash value: %d\n", val)
}
```
