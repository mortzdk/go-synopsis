# twistedtabulation

`twistedtabulation` provides an implementation of **Twisted Tabulation Hashing** (Mihai Pătrașcu and Mikkel Thorup, SODA 2013), a small, low-cost twist on [Simple Tabulation Hashing](../tabulation/README.md) that trades almost nothing in speed for materially stronger concentration guarantees.

## Mathematical Background

A 64-bit key $x$ is viewed, exactly as in simple tabulation, as 8 bytes: a "head" character $x_0$ and a "tail" $(x_1, \ldots, x_7)$.

### 1. Tail hash and combined twister
For $i = 1 \ldots 7$, two independent random tables are consulted per tail byte: an ordinary 64-bit hash table $H_i$ (identical in layout to simple tabulation's tables) and a one-byte "twister" table $T_i : \Sigma \to \Sigma$:
$$h_{>0} = H_1[x_1] \oplus \cdots \oplus H_7[x_7], \qquad t = T_1[x_1] \oplus \cdots \oplus T_7[x_7]$$

### 2. Twisted head lookup
Unlike simple tabulation, the head's table $H_0$ is **not** indexed by the raw head byte $x_0$, but by the *twisted* head $x_0 \oplus t$:
$$h(x) = h_{>0} \oplus H_0\big[x_0 \oplus t\big] \pmod{\text{bins}}$$

Splitting each table $H_i^\star$ (which the paper defines as mapping to a *pair* of (twister, hash)) into two independent tables $T_i$/$H_i$ is mathematically equivalent — a uniformly random function into a product space is the same distribution as two independent uniformly random functions into each factor — and keeps the Go implementation free of manual bit-packing.

### 3. Why twist at all?
Twisting is a permutation of the key space (a single-round Feistel permutation, using simple tabulation as the round function), so twisted tabulation inherits every property of simple tabulation that holds regardless of concrete key values — including its exact $3$-independence and its exact $1/m$ pairwise collision bound. What it *adds* is a far more general Chernoff-style concentration bound (Theorem 5 of the paper): an error of $u^{-\gamma}$ (over the whole key universe $u$) instead of simple tabulation's $m^{-\gamma}$ (over just the bin count $m$) — which matters when $m$ is small, e.g. $m=2$ for an unbiased coin toss, where simple tabulation's own bound is too weak to be useful.

### 4. Cost
Twisted tabulation uses exactly the same 8 character lookups as simple tabulation, plus 7 extra single-byte twister-table lookups and 2 extra XORs. The paper's own experiments found it under 30% slower than simple tabulation.

---

## Complexity Analysis

| Operation | Time Complexity | Universality ($c$) | Independence | Table Size (Memory) |
| :--- | :--- | :--- | :--- | :--- |
| **Hash Lookup** | $O(1)$ | $1.0$ | 3-independent (plus Chernoff-style concentration even for small $m$) | 16 KB + 1.75 KB |

---

## Parameters

`New` takes a single parameter:

- **rng** (`urand.Source`): the random number generator used by `Gen()` to fill both the 8 main hash tables (identical in layout to plain [`tabulation`](../tabulation/README.md), 16 KB) and the 7 single-byte twister tables (1.75 KB) that together parameterize the hash. Re-seeding the same `rng` via `Seed()`/`Reset()` regenerates identical tables and therefore identical hash outputs, which deterministic tests rely on. The generator only needs to produce uniformly random bytes/words for the 3-independence and Chernoff-style concentration guarantees to hold; its speed only affects how quickly a fresh table set can be generated.

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/uhash/twistedtabulation"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

func main() {
	// Initialize Twisted Tabulation hash
	h := twistedtabulation.New(xorshift.New(42))

	h.SetBins(1024)

	// Gen generates the main + twister table data
	tableData := h.Gen()

	// Hash 64-bit integers
	h1 := h.Hash(tableData, 987654321)
	h2 := h.Hash(tableData, 123456789)

	fmt.Printf("Hash 1 = %d, Hash 2 = %d\n", h1, h2)
}
```
