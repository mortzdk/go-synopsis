# HeavyKeeper

`heavykeeper` implements **HeavyKeeper**, a probabilistic Top-`K` heavy hitter tracker based on **count-with-exponential-decay** eviction. Proposed by Junzhi Gong, Tong Yang, Haowei Zhang, Hao Li, Steve Uhlig, Shigang Chen, Lorna Uden & Xiaoming Li in *"HeavyKeeper: An Accurate Algorithm for Finding Top-k Elephant Flows"* (USENIX ATC 2018), it is production-adopted in RedisBloom's `TOPK` module. HeavyKeeper tracks candidate items in a Top-`K` min-heap backed by a `d x w` matrix of `(fingerprint, count)` buckets, biasing its probabilistic eviction rule against small ("mouse") flows and in favor of large ("elephant") ones.

## Mathematical & Algorithmic Background

Each of the `d` matrix rows is indexed independently (via one row of a shared hash engine, mirroring `pkg/frequency/countmin`'s per-row hashing), and each cell is a `(fingerprint, count)` bucket rather than a bare counter.

### Operations & the Decay Rule
For an incoming item $x$ (hashed once to a 64-bit key via inline FNV-1a, with a separate fingerprint hash), in every one of the `d` rows the bucket $x$ maps to is updated according to one of three cases:
- **Empty Bucket** (`count == 0`): The bucket is claimed outright: `fingerprint = fp(x)`, `count = 1`.
- **Fingerprint Match**: The bucket already belongs to $x$ (same fingerprint); its counter is incremented: `count++`.
- **Fingerprint Mismatch (Decay)**: The bucket belongs to a different flow currently winning that cell. Rather than overwriting it, the existing counter is decremented with probability:
  $$P_{\text{decay}} = b^{-\text{count}}$$
  where $b > 1$ is the caller-provided decay base (the paper's own experiments use $b = 1.08$). If the decrement drives `count` to `0`, the bucket is reclaimed by $x$ (`fingerprint = fp(x)`, `count = 1`).

This decay rule means a bucket held by a high-count ("elephant") flow is exponentially unlikely to be evicted by a colliding low-count ("mouse") flow, while two colliding mouse flows readily displace each other - the paper's core accuracy argument.

The item's estimate after an update is the **maximum** `count` across the `d` rows whose bucket fingerprint still matches it (a bucket whose fingerprint doesn't match belongs to a different flow and is excluded), per the paper's own reporting convention ("if a flow is held at multiple buckets, HeavyKeeper reports the maximum counter field"). This estimate then drives the same Top-`K` min-heap maintenance (`touch`/`siftUp`/`siftDown`) used by `pkg/heavyhitter/sketchtopk`:
- **Hit**: If the item is already tracked in the heap, its estimate is updated and the heap property is restored.
- **Free Capacity**: If the heap has fewer than $k$ items, the item is inserted and sifted up.
- **Eviction**: If the heap is full and the new estimate exceeds the current minimum (root), the root is evicted and replaced.

A batched `Update(item, count)` with `count > 1` is processed as `count` individual unit arrivals, each independently subject to its own decay coin-flip per row - this is inherent to the paper's per-arrival probabilistic process (the decay probability depends on the bucket's count *at that moment*), so it costs $O(d \cdot \text{count})$ rather than $O(d)$ for a batched call.

### Guarantees & Error Bounds
The paper gives no closed-form $\epsilon/\delta$ sizing formula for `width` and `depth` (the same situation this repo documents for WavingSketch's experimentally-fixed Heavy Part size) - they are caller-provided capacity parameters, sized empirically for the expected stream skew and available memory.

---

## Complexity Analysis

| Operation | Time Complexity (per unit of `count`) | Space Complexity |
| :--- | :--- | :--- |
| **Update** | $O(d + \log k)$ | $O(d \cdot w + k)$ |
| **Query** | $O(k)$ | $O(d \cdot w + k)$ |
| **Reset** | $O(d \cdot w + k)$ | $O(d \cdot w + k)$ |

---

## Stream Model Compatibility

HeavyKeeper is designed strictly for the **Cash Register Model** (positive updates only: $c > 0$). Its probabilistic exponential-decay eviction has no inverse operation - a decayed bucket's lost count cannot be un-decayed - so, like Space Saving, Misra-Gries, Lossy Counting, and Sketch Heap, it does not support the Turnstile Model (deletions).

---

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/heavykeeper"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func main() {
	// Configure the bucket-mapping hash, a separate fingerprint hash, and the
	// randomness source used for the decay coin-flip
	hash := carterwegman.New2UniP2(mwc.New(42))
	finger := carterwegman.New2UniP2(mwc.New(43))
	src := mwc.New(44)

	// Create a HeavyKeeper tracker: k = 5 candidates, a 3 x 1024 bucket
	// matrix, and decay base b = 1.08 (the paper's own experimental value)
	hk, err := heavykeeper.New(hash, finger, src, 5, 1024, 3, 1.08)
	if err != nil {
		panic(err)
	}

	// Update stream items
	hk.Update("apple", 1500)
	hk.Update("banana", 2000)
	hk.Update("orange", 300)

	// Query top monitored candidates
	candidates := hk.Query()
	fmt.Println("Monitored Heavy Hitters:")
	for _, item := range candidates {
		fmt.Println("-", item)
	}
}
```
