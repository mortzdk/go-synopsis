# hierarchical

`hierarchical` implements the **Hierarchical Heavy Hitters (HHH)** algorithm. Organised as a dynamic trie (prefix-tree) over the universe of input values, it finds frequently occurring prefixes (or hierarchies) in streaming data, making it ideal for applications like network traffic monitoring (IP address subnets), database query logging, and categorical hierarchy mining.

## Mathematical & Algorithmic Background

In many streaming contexts (e.g., IPv4 addresses), elements are structured hierarchies. An exact leaf-level heavy hitter query might miss frequent patterns if a high volume of traffic is spread across multiple close endpoints. HHH aggregates elements at multiple levels of abstraction.

### Tree Architecture
For a universe of size $M$ and a user-specified branching factor $k = 2^g$ (where $g$ is the `granularity` in bits per level), the hierarchy is represented as a tree of height:
$$h = \log_k(M)$$

The algorithm splits prefix frequencies across two storage mechanisms based on a space-efficiency crossover analysis:
1. **Exact Storage (`top []int64`)**: For early/top-level layers in the trie where the total number of prefixes $k^\ell$ is small, Synopsis maintains exact counts in a linear array.
2. **Approximate Storage (`tree []frequency.Sketch`)**: For deeper levels where the size $k^\ell$ explodes, Synopsis dynamically swaps linear storage for high-performance streaming sketches (Count-Min, Count-Median, or Count-Sketch) to bound memory.

The crossover point $\ell^*$ is dynamically determined in `New`:
$$\ell^* = \max \left\{ \ell \ \middle|\  k^\ell \le \text{Sketch.Space()} \right\}$$

### Traversal and Query Logic
HHH queries are executed using **Breadth-First Search (BFS)** starting from the root of the tree:
- Candidates are loaded into a FIFO queue.
- At each level $\ell$, children are expanded and verified.
- If the estimated frequency of a prefix $p$ is $\ge (\phi - \epsilon) \|A\|_1$, it is pursued. If we are at the leaf level ($\ell = h-1$), the item is outputted as a heavy hitter.

### Sketch Backends
The algorithm accepts any `frequency.SketchFactory` and supports three backends:
- **Count-Min Sketch** (`countmin.New`): Provides $L_1$-norm error guarantees natively. Never underestimates frequencies, so recall is always 100%.
- **Count-Median Sketch** (`countmedian.New`): A reduced-bias variant of Count-Min that takes the median (rather than the minimum) of the row estimates. By Theorem 10 (Hovmand & Nygaard, 2016), sizing its width the same way as Count-Min, $\lceil b \cdot c/\epsilon \rceil$ (i.e. $O(1/\epsilon)$, rather than a native $L_2$-type $O(1/\epsilon^2)$), still yields a valid $L_1$ guarantee - no extra scaling is applied for this backend.
- **Count-Sketch** (`countsketch.New`): Natively provides $L_2$-norm guarantees, requiring $O(1/\epsilon^2)$ width. During `Init`, if a Count-Sketch backend is detected, $\epsilon$ is automatically scaled to $\sqrt{\epsilon}$ (by analogy to Theorem 10's technique, not Theorem 10 itself, which the thesis only states for Count-Median) so that all three backends operate under equivalent space and comparable $L_1$ error bounds.

---

## Complexity Analysis

Let $h$ be the height of the tree ($\log_k M$), $d$ be the depth of each sketch in the tree, and $n_{HH}$ be the number of heavy hitters returned by the query:

| Operation | Time Complexity (Average) | Time Complexity (Worst) | Space Complexity |
| :--- | :--- | :--- | :--- |
| **Update** | $O(h \cdot d)$ | $O(h \cdot d)$ | $O(1)$ |
| **Query (BFS)**| $O(k \cdot n_{HH} \cdot d)$ | $O(k \cdot M \cdot d)$ | $O(k \cdot n_{HH})$ |

---

## Parameters

`New(sketchFactory frequency.SketchFactory, hash uhash.Uhash, fifoFactoryInt64 collection.FIFOFactory[int64], fifoFactoryQuery collection.FIFOFactory[*Query], phi float64, epsilon float64, delta float64, base float64, m int64, granularity uint8) (*Hierarchical, error)`

- **sketchFactory** (`frequency.SketchFactory`): a factory function (e.g. `countmin.New`, `countmedian.New`, `countsketch.New`) that produces one approximate sketch per deep tree level. Swapping the backend changes the accuracy/robustness trade-offs described in the Sketch Backends section above without changing anything else about the tracker.
- **hash** (`uhash.Uhash`): the universal hash engine shared by every per-level sketch in the tree.
- **fifoFactoryInt64** / **fifoFactoryQuery** (`collection.FIFOFactory[...]`): factories that produce the FIFO queues used internally as BFS scratch buffers during `Query()`/`QueryHierarchical()`. These are pooled and reused across calls; pick an implementation suited to your expected traversal sizes (e.g. `queue.NewFIFO`).
- **phi** (`float64`): the heavy-hitter threshold - the minimum fraction of the total stream weight ($L_1$ norm) a prefix must reach to be reported.
- **epsilon** (`float64`, must be `< phi`): the approximation error tolerance. The tracker guarantees it will not report any prefix whose true frequency is below `(phi - epsilon) * L1`; smaller values tighten this guarantee but require wider sketches (more memory, slower updates).
- **delta** (`float64`, in `[0, 0.5]`): the overall failure-probability budget, split by a union bound across every tree level and query path. Smaller values make the per-level sketches more reliable at the cost of more memory (deeper sketches).
- **base** (`float64`): the logarithm base used when each level's sketch sizes its row count (depth) from `delta`. It controls the width/depth trade-off of the underlying sketches (a larger base means fewer, "fatter" rows for the same delta) rather than anything specific to the HHH tree itself; it is returned unchanged by `Base()`.
- **m** (`int64`, must be `> 1`): the size of the item universe (e.g. `2^32` for IPv4 addresses). Together with `granularity`, this determines the tree height `Logm() = ceil(log_branching(m))`.
- **granularity** (`uint8`, in `[1, 3]`): the number of bits consumed per tree level, which sets the branching factor `k = 2^granularity`. A larger granularity means fewer, wider tree levels (more children expanded per BFS step, coarser prefixes per level), while a smaller granularity means more, narrower levels (finer-grained prefixes, deeper BFS).

---

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/collection/queue"
	"github.com/mortzdk/go-synopsis/pkg/frequency/countmin"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func main() {
	// Configure hashing and sketches
	hash := carterwegman.New2UniP2(mwc.New(42))
	sketchFactory := countmin.New
	fifoFactoryInt64 := queue.NewFIFO[int64]
	fifoFactoryQuery := queue.NewFIFO[*hierarchical.Query]

	// Initialize HHH
	// Parameters: phi = 0.1, epsilon = 0.02, delta = 0.01, base = 2.0, universe = 4294967296, granularity = 8 bits
	hhh, err := hierarchical.New(sketchFactory, hash, fifoFactoryInt64, fifoFactoryQuery, 0.1, 0.02, 0.01, 2.0, 4294967296, 8)
	if err != nil {
		panic(err)
	}

	// Update stream values (e.g. IPs parsed as int64)
	hhh.Update(3232235521, 100) // 192.168.1.1
	hhh.Update(3232235522, 150) // 192.168.1.2
	hhh.Update(109051904, 5)    // unrelated IP

	// Get HHH results
	results := hhh.Query()
	for _, hh := range results {
		fmt.Printf("Detected Heavy Hitter Prefix/Value: %d\n", hh)
	}
}
```

---

## Subnet / Prefix Queries

Beyond `Query()` (which only reports fully-specified leaf items) and `QueryHierarchical()` (which auto-discovers every heavy prefix at every level via top-down discounting, see `hierarchical.PrefixResult`), the tracker also supports **point queries**: checking a *specific* prefix you already know, without requiring it to clear the global $(\phi - \epsilon) \|A\|_1$ threshold on its own.

- `Logm() uint8` returns the tree height $h$ (the same $h$ as above).
- `PointQuery(key int64, level uint8) (int64, error)` returns the estimated count for a specific hierarchical key at a specific level. `level` must be in `[0, Logm()]`; `key` must be in `[0, BranchingFactor()^level)`.
- `heavyhitter.PrefixKey(item, level, logm, granularity) int64` derives the key for a raw item's ancestor prefix at a given level - use it to turn a leaf-level item (e.g. a parsed IPv4 address) into the key to pass to `PointQuery`.
- `heavyhitter.IPv4ToInt(net.IP) (int64, error)` / `heavyhitter.IntToIPv4(int64) (net.IP, error)` convert between `net.IP` and the `int64` item representation the tracker expects. They have **no IPv6 equivalent** - IPv6 addresses are 128 bits wide and do not fit in an `int64`.

Because Standard HHH stores a dedicated approximate sketch for *every* level below the exact-storage boundary (see Tree Architecture above), `PointQuery`'s error bound is uniform across all approximate levels: whatever $\epsilon$/$\delta$ guarantee the tracker was built with applies equally whether you query an internal level or the leaf level.

```go
// Was subnet 192.168.1.0/24 a heavy hitter?
ip := net.ParseIP("192.168.1.1")
item, _ := heavyhitter.IPv4ToInt(ip)
key := heavyhitter.PrefixKey(item, 24, hhh.Logm(), hhh.Granularity())
count, err := hhh.PointQuery(key, 24)
```
