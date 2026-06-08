# pkg/cardinality

`cardinality` provides unified interfaces and high-performance approximate distinct count estimators (cardinality estimators). These algorithms are designed for sub-linear memory bounds, high-frequency stream processing, and zero-allocation hot paths.

## Interface Contracts

All distinct count estimators implement the `Estimator` interface defined in [cardinality.go](file:///home/mortz/Workspace/Synopsis/pkg/cardinality/cardinality.go):

```go
type Estimator interface {
	// Add inserts a 64-bit integer item.
	Add(item uint64)

	// AddBytes inserts a byte slice item.
	AddBytes(item []byte)

	// Estimate returns the current approximate distinct count.
	Estimate() uint64

	// Reset clears all internally accumulated state.
	Space() uint64 // Returns memory footprint in bytes
}
```

---

## Implementations

The package includes 7 specialized distinct count estimators:

1. **`HyperLogLog` (HLL)**: The industry standard estimator. Utilizes the harmonic mean of registers to estimate cardinality up to billions of items with a typical relative error of $1.04 / \sqrt{m}$.
2. **`LinearCounting`**: A fast, bitset-backed estimator best suited for small-to-moderate cardinalities. High accuracy but memory usage scales linearly with maximum cardinality.
3. **`HyperBitBit`**: A modern, extremely fast $O(1)$ update estimator that utilizes a constant space footprint (typically under 1KB) to estimate cardinalities up to $2^{64}$.
4. **`AdaptiveCounting`**: A hybrid estimator that dynamically transitions between `LinearCounting` (at low cardinalities) and `LogLog` (at high cardinalities) to minimize estimation error across all scales.
5. **`MinCount` (k-Minimum Values)**: Estimator that retains the $k$ smallest hash values seen in the stream. Highly intuitive but slower query times due to sorting/heap operations.
6. **`LogLog`**: Precursor to HyperLogLog, utilizing the geometric mean of registers. Efficient, but superseded by HLL's lower variance.
7. **`FM_Sketch` (Flajolet-Martin)**: The classic probabilistic estimator using trailing-zero bit vectors. Served as the foundation for modern sketching research.

---

## Performance Characteristics

Based on the [cardinality_benchmark_test.go](file:///home/mortz/Workspace/Synopsis/pkg/cardinality/cardinality_benchmark_test.go) suite, the trade-offs are structured as follows:

* **Update Latency**: `HyperBitBit` and `LinearCounting` exhibit the fastest `Add` times due to simple register shifts and bit vector writes.
* **Accuracy (ARE - Average Relative Error)**: `HyperLogLog` and `AdaptiveCounting` yield the lowest relative error boundaries under both uniform and skewed distributions when configured with medium-to-high precision ($p \ge 12$).
* **Memory Footprint**: `HyperBitBit` uses a constant ~1KB. `HyperLogLog` and `LogLog` scale exponentially with precision $p$ (e.g., $m = 2^p$ registers of 5–6 bits each).

---

## Quick Start Guidelines

1. **Default Choice**: Use **`HyperLogLog`** (`hyperloglog`) for standard high-cardinality pipelines. Configure with precision $p=12$ (4096 registers) to balance accuracy and memory.
2. **Ultra-Constrained Memory**: Use **`HyperBitBit`** (`hyperbitbit`) when memory limits are hard-capped at 1KB and rough approximation is acceptable.
3. **Small/Bounded Datasets**: Use **`LinearCounting`** (`linear`) or **`AdaptiveCounting`** (`adaptive`) for precise distinct counts at small scales.
