# Optimizations across all packages

- [x] Integrate PMU hardware counters into the bitmap benchmarks (see dedicated section below).
- [x] Go through each package and do a thorough code review to identify areas for improvement on all algorithms. Do it one package at a time by going into plan mode, analyze the code of algorithms in that package. Supply the user with a comprehensive list of optimization and wait for apporoval or input from the user. Under no circumstances should an algorithm be changed in such a way that it does not follow the theoritical model of the algorithm. At previous optimization rounds this has been a major source of errors and we can simply not allow it! You are allowed to use subagents and make them use the performance optimization skill if necessary. You should you the "high" model. Use the benchmark_raw.log as a reference for the optimizations i.e. verify that the optimizations actually improve performance and not just make the code run faster without actually changing the performance characteristics of the algorithm. Any performance optimization should pass all unit tests and staticcheck. The unit tests are a source of truth and should not be modified without user consent. You should not skip certain tests, slack on conditions or in any other way "cheat". We should look at low level performance improvements such as reducing branching, fitting cache hierarchies, etc.


# TODO: Heavy Hitter Benchmarks with Multiple Distributions and Turnstile Streams

- [x] Modify `pkg/heavyhitter/comparable_benchmarks_test.go` to support Uniform, Skewed, and Sparse distributions.
- [x] Modify `pkg/heavyhitter/turnstile_benchmarks_test.go` to support Uniform, Skewed, and Sparse distributions.
- [x] Modify `pkg/heavyhitter/turnstile_benchmarks_test.go` to use a true turnstile stream with both additions and subtractions (never letting cumulative frequency drop below 0).
- [x] Run and verify heavyhitter benchmarks to ensure correct operation and reporting metrics.
- [x] Run staticcheck on all modified packages to ensure no lint/build issues.

# TODO: Implement Roaring Bitmap Wrapper and Benchmarks

- [x] Fix roaring wrapper select signature in `pkg/bitmap/roaring/roaring.go`
- [x] Fix syntax/build error in `pkg/bitmap/bitmap_test.go`
- [x] Run test suite to verify all bitmap implementations compile and pass tests: `go test -v ./pkg/bitmap/...`
- [x] Implement benchmark suite comparing dense, sparse, wah, and roaring bitmaps:
  - Space usage measurement (`Space()` method or using serialization sizes)
  - Operations: sequential and random additions/deletions, contains/queries, Union, Intersection, Rank, and Select
- [x] Run benchmark suite and verify correctness of results
- [x] Document benchmark results and compile lessons in `tasks/lessons.md` if any corrections occur

## Split Online Reservoir Views

- [x] Modify `cmd/benchviz/main.go` to split "Online Reservoir" tab into two: "Online Reservoir (Unweighted)" and "Online Reservoir (Weighted)" in Sidebar Navigation.
- [x] Split `<div id="view-onlinereservoir">` HTML pane into two panes: `view-online-unweighted` and `view-online-weighted`, renaming dropdowns, scorecard IDs, canvas IDs, and table body IDs uniquely.
- [x] Update JS `switchView` routing logic to support `'online-unweighted'` and `'online-weighted'`.
- [x] Implement `renderOnlineUnweightedView()` and `renderOnlineWeightedView()` functions in the generated HTML template, ensuring correct category, type filtering, sorting, and charts.
- [x] Validate by building `./cmd/benchviz/...` and running staticcheck to ensure everything compiles and passes clean.

## Review & Benchmark Results

### Space Footprints (Bytes)

| Distribution | Dense | Sparse | WAH | Roaring |
|---|---|---|---|---|
| **Dense (Contiguous 10K)** | 2,080 | 8,296 | 8 | 8,202 |
| **Sparse Scattered (1K over 1M range)** | 158,088 | 132,016 | 7,744 | 2,038 |
| **Periodic/Structured (10K over 100K range)** | 16,416 | 16,544 | 12,904 | 15,096 |

### Performance Operations (Throughput/Latency)

| Operation / Benchmark | Dense | Sparse | WAH | Roaring |
|---|---|---|---|---|
| **Add/Sequential** | 25.25 ns/op | 29.53 ns/op | 49,640.00 ns/op | 30.07 ns/op |
| **Add/Random** | 20.31 ns/op | 32.41 ns/op | 29,965,622.00 ns/op | 120.80 ns/op |
| **Contains (Point Query)** | 16.84 ns/op | 20.03 ns/op | 256,357.00 ns/op | 17.48 ns/op |
| **Union** | 4,294 ns/op | 4,164 ns/op | 234,111 ns/op | 4,284 ns/op |
| **Intersection** | 10,603 ns/op | 3,877 ns/op | 214,315 ns/op | 8,973 ns/op |
| **Rank** | 368.00 ns/op | 791.70 ns/op | 270,056 ns/op | 288.80 ns/op |
| **Rank (BV_Rank9)** | **17.80 ns/op** | N/A | **26.00 ns/op** | N/A |
| **Rank (BV_Interleaved)** | **20.41 ns/op** | N/A | **33.46 ns/op** | N/A |
| **Select** | 5,807 ns/op | 8,354 ns/op | 247,912 ns/op | 456.90 ns/op |
| **Select (BV_Clark)** | **43.53 ns/op** | N/A | **61.46 ns/op** | N/A |
| **Select (BV_RRR Index)** | **84.11 ns** | **132.90 ns** | *N/A* |


# TODO: Cardinality Package Optimizations

- [x] Add `Reset()` method to `pkg/bitvector/wordvector/wordvector.go` to support fast zeroing without allocations.
- [x] Optimize `Reset()` in `pkg/cardinality/linear/linear.go` and `pkg/cardinality/fm/fm.go` to reuse the existing `Wordvector` instance via `Reset()`.
- [x] Optimize `pkg/cardinality/hyperbitbit/hyperbitbit.go` by replacing `Wordvector` with direct `uint64` values to avoid allocations and interface call overhead.
- [x] Optimize `pkg/cardinality/mincount/mincount.go` by adding an early-exit boundary check in `addFloat` to bypass the duplicate check loop.
- [x] Run tests and verify correctness.
- [x] Run benchmarks and compile results.

# TODO: Frequency Package Optimizations

- [x] Optimize `pkg/frequency/countmin/count_min_sketch.go`:
  - Cache `hSize` as a local variable.
  - Replace row offset multiplications (`di*hSize`, `di*width`) with sequential additions in `Update`, `Point`, and `AboveThreshold`.
  - Optimize `Reset` to use a single loop/range statement for compiler `memclr` optimization.
- [x] Optimize `pkg/frequency/countmedian/count_median_sketch.go`:
  - Apply the same sequential offset additions in `Update` and `Point`.
  - Optimize `Reset` to use a single loop/range statement for compiler `memclr` optimization.
- [x] Optimize `pkg/frequency/countsketch/count_sketch.go`:
  - Apply the same sequential offset additions in `Update` and `Point`.
  - Optimize `Reset` to use a single loop/range statement for compiler `memclr` optimization.
- [x] Optimize `pkg/frequency/sbf/sbf.go`:
  - Replace index multiplications in `Update` and `Point` loops with sequential additions.
- [x] Optimize `pkg/frequency/wavingsketch/wavingsketch.go`:
  - Replace index multiplications in `Update` and `Point` loops with sequential additions.
- [x] Run tests and verify correctness.
- [x] Run benchmarks and compile results.

# TODO: Heavy Hitter Package Optimizations

- [x] Optimize `Reset()` to use `clear()` and pool recycling:
  - In `pkg/heavyhitter/misragries/misragries.go`, clear the counters map instead of reallocating.
  - In `pkg/heavyhitter/lossycounting/lossycounting.go`, recycle all current entries back into `l.entryPool` and clear the map.
  - In `pkg/heavyhitter/spacesaving/spacesaving.go`, clear `s.nodeMap` and recycle all active buckets to `s.freeBuckets`.
  - In `pkg/heavyhitter/sketchtopk/sketchtopk.go`, clear `s.itemMap` and truncate `s.heap` to 0 cap instead of reallocating.
- [x] Optimize `pkg/heavyhitter/sparserecovery/sparserecovery.go`:
  - Replace row offset index multiplications in `Update` loops with sequential offset additions.
  - Optimize `getItemBuckets` to avoid allocation by reusing a stack slice/array buffer.
- [x] Pre-allocate node pools for `spacesaving` and `sketchtopk`:
  - Pre-allocate a contiguous `nodePool []Node` slice of size `k` during initialization in `spacesaving.go`, and chain them in a free list to completely avoid heap allocations for nodes.
  - Pre-allocate `nodePool []HeapNode` slice of size `k` in `sketchtopk.go` to eliminate heap allocations for heap nodes.
- [x] Pre-compute level offsets in hierarchical heavy hitters (`hierarchical` and `hierarchical-constant` packages):
  - Pre-calculate the level offset values `((uint64(1) << (i * h.granularity)) - 1) / (h.branching - 1)` at initialization to avoid expensive integer divisions during `Update` and `Query` loops.
- [x] Optimize Randomized Group Testing (`pkg/heavyhitter/grouptesting/grouptesting.go`):
  - Replace row offset index multiplications with sequential offset additions in `Update` and `Query`.
  - Rewrite the bitwise update loop in `Update` using `math/bits.TrailingZeros64` to loop only over the non-zero bits of the incoming item.
  - Optimize `Reset()` by replacing the nested 64-iteration loop with direct bucket assignment (`gt.rows[j][g] = Bucket{}`).
- [x] Cache sketch epsilon in `sketchtopk.go` to avoid interface method dispatch overhead.
- [x] Run tests and verify correctness.
- [x] Run benchmarks and compile results.

# TODO: GroupTesting, SpaceSaving, SBF, and WavingSketch Optimizations

- [x] Optimize Randomized Group Testing (`pkg/heavyhitter/grouptesting/grouptesting.go`):
  - Replace bitwise clearing `temp &^= 1 << uint(i)` with Brian Kernighan's bit-clearing step `temp = temp & (temp - 1)` to eliminate shift latency.
- [x] Optimize SpaceSaving (`pkg/heavyhitter/spacesaving/spacesaving.go`):
  - Add `bucketTail` pointer to `SpaceSaving` struct to point to the maximum frequency bucket.
  - Maintain `bucketTail` during bucket insertion (`insertNodeIntoBucket`), deletion (`removeBucket`), and `Reset`.
  - Use `bucketTail` in `Query()` to jump directly to the highest frequency bucket, avoiding $O(B)$ list traversal.
- [x] Optimize Spectral Bloom Filter (`pkg/frequency/sbf/sbf.go`):
  - Eliminate redundant modulo and power-of-two mask operations on the hash output, since the universal hash function already bounds its return value to `[0, m)` via `SetBins`.
- [x] Optimize WavingSketch (`pkg/frequency/wavingsketch/wavingsketch.go`):
  - Eliminate redundant modulo and power-of-two mask operations on the hash output, since the universal hash function already bounds its return value to `[0, w)` via `SetBins`.
- [x] Run all unit tests to verify correctness of modified packages.
- [x] Run benchmarks to evaluate and report performance improvements before/after.
- [x] Run staticcheck on modified packages.

## Review & Benchmark Results

### 1. GroupTesting Update Performance
Replaced bitwise clearing `temp &^= 1 << uint(i)` with `temp = temp & (temp - 1)`.

| Distribution | Before | After | Speedup |
|---|---|---|---|
| **Uniform (k=1000)** | 458.9 ns/op | 197.0 ns/op | **2.33×** |
| **Skewed (k=1000)** | 299.4 ns/op | 118.5 ns/op | **2.53×** |
| **Sparse (k=1000)** | 191.2 ns/op | 71.53 ns/op | **2.67×** |

### 2. SpaceSaving Query Performance
Added a `bucketTail` pointer to directly access the highest frequency bucket without traversing the doubly-linked list.

| Distribution | Before | After | Speedup |
|---|---|---|---|
| **Uniform (k=1000)** | 11,005 ns/op | 10,332 ns/op | **1.06×** |
| **Skewed (k=1000)** | 12,925 ns/op | 11,293 ns/op | **1.14×** |
| **Sparse (k=1000)** | 10,918 ns/op | 10,938 ns/op | **1.00×** (flat) |

### 3. Spectral Bloom Filter (SBF) Update & Point Performance
Removed redundant modulo/power-of-two checks on hash function results.

| Operation / Benchmark | Before | After | Speedup |
|---|---|---|---|
| **SBF Update (Uniform)** | 80.90 ns/op | 50.43 ns/op | **1.60×** |
| **SBF Point (Uniform)** | 80.41 ns/op | 54.10 ns/op | **1.49×** |

### 4. WavingSketch Performance
Removed redundant modulo/power-of-two checks on hash function results.

| Operation / Benchmark | Before | After | Speedup |
|---|---|---|---|
| **WavingSketch Update (Uniform)** | 2,766 ns/op | 2,192 ns/op | **1.26×** |
| **WavingSketch Point (Uniform)** | 3,417 ns/op | 2,766 ns/op | **1.24×** |
| **WavingSketch P2 Update (Uniform)** | 1,151 ns/op | 927.0 ns/op | **1.24×** |


# TODO: Sampling Package Optimizations

- [x] Optimize Binary Tree Sampler (`pkg/sampling/subset/binary/binary.go`):
  - Add early-exit check `if prob == 0.0 { return }` in both `recursiveSample` and leaf-level checks to bypass recursion and random number generation for zero-weight subtrees/elements.
- [x] Optimize Poisson skipping sampler (`pkg/sampling/subset/poisson/poisson.go`):
  - Reuse bitvector scratchpad `bv` slice in the `Poisson` struct to avoid heap allocating `bv` on every `Draw()`.
  - Pre-allocate capacity for the `sampled` slice in the fallback code path (`int(p.lambda + 0.5)` or `p.n`) to avoid repeated slice resize allocations.
- [x] Eliminate heap allocations in Shuffling:
  - In Chao sampler (`pkg/sampling/reservoir/chao/chao.go`), replace `rand.New(...).Shuffle(...)` with a custom in-place Fisher-Yates shuffle utilizing `c.rng` and the high-bits of product method to select range.
  - In Systematic sampler (`pkg/sampling/reservoir/systematic/systematic.go`), replace `rand.New(...).Shuffle(...)` with a custom in-place Fisher-Yates shuffle utilizing `s.rng` and the high-bits of product method to select range.
- [x] Prevent memory leaks in generic reservoir structures:
  - Clear elements using `clear()` before truncating reservoirs to size `0` on `Reset()` in:
    - `pkg/sampling/reservoir/achao/achao.go`
    - `pkg/sampling/reservoir/aexpj/aexpj.go`
    - `pkg/sampling/reservoir/algl/algl.go`
    - `pkg/sampling/reservoir/algr/algr.go`
    - `pkg/sampling/reservoir/ares/ares.go`
    - `pkg/sampling/reservoir/varopt/varopt.go`
    - `pkg/sampling/reservoir/vitterz/vitterz.go`
  - Zero out popped array elements in custom heaps' `Pop()` methods to prevent memory leaks in:
    - `pkg/sampling/reservoir/ares/ares.go`
    - `pkg/sampling/reservoir/aexpj/aexpj.go`
    - `pkg/sampling/reservoir/varopt/varopt.go`
- [x] Run all unit tests to verify correctness of modified packages.
- [x] Run benchmarks to evaluate and report performance improvements before/after.
- [x] Run staticcheck on modified packages.


# TODO: Visual Dashboard - Add Data Distribution Selector to Heavy Hitters

- [x] Add `distribution` select dropdown to HHH parameter filter panel (Turnstile Heavy Hitters).
- [x] Add `distribution` select dropdown to Setup Configuration & Scale panel (Cash Register Heavy Hitters).
- [x] Populate distribution select options dynamically from `ComparableHH` and `HeavyHitter` categories.
- [x] Update `renderHeavyHitterView()` JavaScript function to filter data based on the selected `distribution`.
- [x] Update `renderCashRegisterHHView()` JavaScript function to filter data based on the selected `distribution`.
- [x] Rebuild dashboard by running the dashboard generator on `benchmarks_raw.log` and verify that the metrics update dynamically when changing distributions.

## Results & Verification
- Rebuilt dashboard by running `go run cmd/benchviz/main.go -file benchmarks_raw.log`.
- Confirmed dropdowns for "Distribution" are dynamically populated and visible on both views.
- Verified JavaScript filters correctly update charts for throughput, latency, and space usage when changing distribution choices.
- Verified that all unit tests and static lints pass cleanly.


# TODO: Sampling Package Optimizations Round 2

- [x] Verify `aexpj` tests pass
- [x] Optimize `varopt`:
  - Replace `container/heap` with a type-safe inline generic heap.
  - Implement single-pass root replacement instead of `Pop` + `Push` in `Update()`.
  - Run `go test -v ./pkg/sampling/reservoir/varopt/...`.
- [x] Optimize `algl`:
  - Remove redundant `res.initW()` from `New()`.
  - Run `go test -v ./pkg/sampling/reservoir/algl/...`.
- [x] Optimize `exact`:
  - Pre-allocate the `scratch []float64` slice inside the `Exact` struct during initialization.
  - Update `Draw()` to copy the main tree to `scratch` instead of allocating a new slice.
  - Run `go test -v ./pkg/sampling/reservoir/exact/...`.
- [x] Optimize `exactwalkers`:
  - Pre-allocate the `bv []uint64` bitvector scratchpad inside the struct.
  - Use bitwise operators (`>> 6` and `& 63`) instead of division/modulo by 64 inside loops.
  - Run `go test -v ./pkg/sampling/reservoir/exactwalkers/...`.
- [x] Optimize `vitterz`:
  - Convert `rowstoskip` field from `float64` to `uint64`.
  - Update `Update()` and `getSkip()` decrement/assignment arithmetic to use `uint64`.
  - Run `go test -v ./pkg/sampling/reservoir/vitterz/...`.
- [x] Optimize Subset Samplers:
  - Optimize `linear`: precompute `weightsUint []uint64` scaled to 2^64 at construction, and rewrite `Draw()` loop to compare `rng.Uint64() <= l.weightsUint[i]`. Run `go test -v ./pkg/sampling/subset/linear/...`.
  - Optimize `sss`: precompute `denoms []float64` and `ratios []float64` at construction. Replace `weights []float64` with `ratios` on the struct to avoid hot division lookups in `Draw()`. Run `go test -v ./pkg/sampling/subset/sss/...`.
  - Optimize `uss`: precompute `ratios []float64` inside `New()`. Replace `weights` on the struct with `ratios` to avoid division lookups in `Draw()`. Run `go test -v ./pkg/sampling/subset/uss/...`.
- [x] Verify that all unit tests pass: `go test -v ./pkg/sampling/...`.
- [x] Verify that staticcheck passes: `staticcheck ./pkg/sampling/...`.
- [x] Run benchmarks and report performance changes before/after.

## Optimization Results & Verification

Empirical performance metrics compared before and after Round 2 optimizations for $N = 1,000,000$ elements:

### 1. Subset Sampling Performance (Bernoulli)

| Distribution | Algorithm | Before | After | Speedup |
|---|---|---|---|---|
| **Sparse** | Linear | 4,553,376 ns/op | 1,087,174 ns/op | **4.18×** |
| **Sparse** | USS | 380,087 ns/op | 289,227 ns/op | **1.31×** |
| **Skewed** | Linear | 7,107,449 ns/op | 5,972,469 ns/op | **1.19×** |
| **Skewed** | USS | 7,110,734 ns/op | 6,127,316 ns/op | **1.16×** |
| **Zipf** | USS | 3,609,932 ns/op | 2,786,085 ns/op | **1.30×** |


# TODO: Core Packages (uhash, bitvector, bitmap) Optimizations

- [x] Optimize `pkg/uhash/pmplus`: Cache `isP2` flag in the struct and use fast bitwise masking instead of modulo in `Hash()`.
- [x] Optimize `pkg/uhash/multiplyshift`: Cache `isP2` flag in `ms1uni` and `ms2uni` structs to avoid hot-path bit-shift checks.
- [x] Optimize `pkg/uhash/carterwegman`: Cache `isP2` flag in the four carterwegman structs to avoid hot-path bit-shift checks.
- [x] Optimize `pkg/uhash/clhash`: Cache `isP2` flag in the `clh` struct to avoid hot-path checks.
- [x] Optimize `pkg/uhash/tabulation`: Cache `isP2` flag and use unsafe casting to `*[8][256]uint64` and loop unrolling in `Hash()`.
- [x] Optimize `pkg/uhash/poly1305`: Cache `rem264` and `isP2` in `poly` struct, and bypass calculations when bins is a power of two.
- [x] Optimize `pkg/bitvector/bytevector`: Introduce fast-path 64-bit word read/write using `binary.LittleEndian` to bypass byte-by-byte loops in `Uint64` and `SetUint64`.
- [x] Optimize `pkg/bitvector/rank9`: Cache the raw `data []uint64` slice inside the `Rank9` struct to avoid type assertion overhead in `Rank()`.
  - [x] Add `data []uint64` field to `Rank9` struct.
  - [x] Extract and cache `data` during `New()` if `bv` is a `Wordvector` or `Simdvector`.
  - [x] Update `Rank()` to query `r.data` directly.
- [x] Optimize `pkg/bitmap/dense`: Replace binary search in `Select` with a linear word scan and trailing zeros count (`temp &= temp - 1`) to achieve $O(N/64)$ time.
  - [x] Scan `db.bv.Data()` word-by-word, checking cumulative popcount.
  - [x] Support both Little Endian (trailing zeros) and Big Endian (leading zeros) architectures.
- [x] Optimize `pkg/bitmap/sparse`: Replace binary search in `Select` within the segment with linear word scan and trailing zeros count.
  - [x] Locate segment, then scan segment words instead of binary searching over segment bits.
  - [x] Support both Little Endian and Big Endian bit-ordering.
- [x] Optimize `pkg/bitmap/wah`: Implement direct compressed queries for `Contains`, `ForEach`, `Rank`, and `Select` to completely eliminate full decompression allocations.
  - [x] Implement `Contains(x)` directly in the compressed domain using block indexing ($O(\text{words})$).
  - [x] Implement `ForEach` by iterating over compressed words and using trailing zeros of literal words ($O(\text{set bits})$).
  - [x] Implement `Rank` directly in the compressed domain ($O(\text{words})$).
  - [x] Implement `Select` directly in the compressed domain ($O(\text{words})$).
- [x] Verify that all unit tests pass: `go test -v ./...`.
- [x] Verify that staticcheck passes: `staticcheck ./...`.
- [x] Run benchmarks and report performance changes before/after.

## Core Packages Optimization Results (Round 2)

Empirical performance metrics compared before and after Core Packages Round 2 optimizations:

### 1. Operations Performance (Throughput/Latency)

| Operation / Benchmark | Before | After | Speedup |
|---|---|---|---|
| **Dense Select** | 5,807.00 ns/op | 520.00 ns/op | **11.17×** |
| **Sparse Select** | 8,354.00 ns/op | 1,798.00 ns/op | **4.65×** |
| **WAH Contains (Point Query)** | 256,357.00 ns/op | 428.50 ns/op | **598.27×** |
| **WAH Rank** | 270,056.00 ns/op | 644.50 ns/op | **418.99×** |
| **WAH Select** | 247,912.00 ns/op | 1,661.00 ns/op | **149.25×** |
| **WAH Add (Sequential)** | 110,175.00 ns/op | 12.55 ns/op | **8,778×** |
| **WAH Add (Random)** | 26,897,332.00 ns/op | 96,730.00 ns/op | **278×** |


# TODO: PMU Hardware Counter Integration for Bitmap Benchmarks

- [x] Add `pmu.Start` and `pmu.Stop` to all benchmarks in `pkg/bitmap/bitmap_benchmark_test.go`.
- [x] Run bitmap benchmarks and verify that PMU metrics (instructions/op, cycles/op, cache misses/op, branch misses/op) are output.
  - *Note: On the host system, `/proc/sys/kernel/perf_event_paranoid` is set to `4`, meaning unprivileged PMU profiling is disabled by OS security policy. The custom PMU wrapper fallback disables itself gracefully and outputs a warning instead of panicking.*
- [x] Verify that staticcheck passes.


# TODO: WAH Bitmap Add/Remove Compressed Domain Optimizations

- [x] Rewrite `Add(x)` in `pkg/bitmap/wah/wah.go` to insert/append bits directly in the compressed domain (avoiding Decompress/Compress cycles).
- [x] Rewrite `Remove(x)` in `pkg/bitmap/wah/wah.go` to remove bits directly in the compressed domain.
- [x] Run all unit tests to verify correctness of WAHBitmap.
- [x] Verify that staticcheck passes.
- [x] Run benchmarks and report performance changes before/after.


# TODO: Integrate PMU Hardware Profiling into Benchmarks

- [x] View and edit `pkg/frequency/frequency_benchmark_test.go` to import `github.com/mortzdk/go-synopsis/pkg/pmu` and wrap benchmarks using `pmu.Start()` and `p.Stop(b)`
- [x] View and edit `pkg/median/median_benchmark_test.go` to import `github.com/mortzdk/go-synopsis/pkg/pmu` and wrap benchmarks using `pmu.Start()` and `p.Stop(b)`
- [x] View and edit `pkg/cardinality/cardinality_benchmark_test.go` to import `github.com/mortzdk/go-synopsis/pkg/pmu` and wrap benchmarks using `pmu.Start()` and `p.Stop(b)`
- [x] View and edit `pkg/sampling/solitaire/solitaire_benchmark_test.go` to import `github.com/mortzdk/go-synopsis/pkg/pmu` and wrap benchmarks using `pmu.Start()` and `p.Stop(b)`
- [x] View and edit `pkg/sampling/reservoir/reservoir_benchmark_test.go` to import `github.com/mortzdk/go-synopsis/pkg/pmu` and wrap benchmarks using `pmu.Start()` and `p.Stop(b)`
- [x] View and edit `pkg/sampling/subset/subset_benchmark_test.go` to import `github.com/mortzdk/go-synopsis/pkg/pmu` and wrap benchmarks using `pmu.Start()` and `p.Stop(b)`
- [x] View and edit `pkg/collection/collection_benchmark_test.go` to import `github.com/mortzdk/go-synopsis/pkg/pmu` and wrap benchmarks using `pmu.Start()` and `p.Stop(b)`
- [x] Verify that all updated packages compile, pass tests, and pass staticcheck



# TODO: PMU Hardware Counter Integration for Core Package Benchmarks

- [x] Integrate PMU hardware profiling into the following files:
  - [x] `pkg/uhash/uhash_benchmark_test.go`
  - [x] `pkg/bitvector/bitvector_benchmark_test.go`
  - [x] `pkg/bitvector/rank/rank_benchmark_test.go`
  - [x] `pkg/bitvector/bselect/select_benchmark_test.go`
  - [x] `pkg/urand/urand_benchmark_test.go`
- [x] Verify that all updated packages compile, pass tests, and pass staticcheck.
- [x] Document results in `tasks/todo.md`.

# TODO: Windows and macOS PMU Implementations

- [x] Create `pkg/pmu/pmu_windows.go` with process cycle counting via `QueryProcessCycleTime`
- [x] Create `pkg/pmu/pmu_darwin.go` with no-op fallback and warning/log
- [x] Update `pkg/pmu/pmu_other.go` build tags to exclude `windows` and `darwin`
- [x] Verify that the `pmu` package compiles, runs its unit tests, and passes `staticcheck` on Linux

## Results & Verification
- Created `pkg/pmu/pmu_windows.go` utilizing `QueryProcessCycleTime` to measure cycle times on Windows systems.
- Created `pkg/pmu/pmu_darwin.go` with a fallback no-op profiler that prints a warning exactly once.
- Excluded Windows and macOS targets from `pkg/pmu/pmu_other.go` by updating build tags.
- Verified Windows and macOS build compilation using `GOOS=windows go build` and `GOOS=darwin go build` (both succeeded).
- Verified unit tests (`go test -v ./pkg/pmu/...`) and `staticcheck` on Linux (both succeeded).


# TODO: Solitaire Sampler Fixed-Point Optimizations

- [x] Optimize `pkg/sampling/solitaire/additive/additive.go`: replace `rng.Float64()*n` index selection with `bits.Mul64(rng.Uint64(), n)` high-word (Lemire-style fixed-point multiply-shift), avoiding floating-point index computation.
- [x] Optimize `pkg/sampling/solitaire/naive/naive.go` and `pkg/sampling/solitaire/venkatraman/venkatraman.go`: convert CDF storage from `[]float64` cumulative fractions to `[]uint64` scaled by `2^64` (last entry forced to `^uint64(0)`), and compare via `rng.Uint64() <= probs[i]` in `Draw()` instead of `rng.Float64() <= frac`.
- [x] Optimize `pkg/sampling/solitaire/succinct/succinct.go`: precompute `oneMinusFracs[]` once at construction instead of recomputing `frac` from `weights[res]` on every `Draw()` call; drop the now-redundant `weights` field.
- [x] Run all unit tests to verify correctness: `go test -v ./pkg/sampling/solitaire/...`.

## Known Limitation
- The float64→uint64 CDF scaling in `naive.go`/`venkatraman.go` computes intermediate (non-final) entries as `uint64(cumulative * 2^64)`. If floating-point rounding ever pushed a non-final cumulative sum to exactly `1.0`, the cast would be an out-of-range float64→uint64 conversion (implementation-defined in Go, not guaranteed to saturate). This is not currently exercised by the test suite and is considered low-probability given realistic weight distributions, but is noted here for future hardening (e.g. clamping before cast). **Update**: a dedicated correctness review confirmed this is a real, reproducible bug in `naive.go`, `venkatraman.go`, and `guidetable.go` — since fixed by switching to exact 128-bit integer arithmetic (`bits.Mul64`/`bits.Div64`), see the Pre-Public-Release Security & Crash-Safety Review section below.


# TODO: Pre-Public-Release Security & Crash-Safety Review (develop branch)

A 7-cluster parallel agent sweep of the full `pkg/` tree was run ahead of making the repository public, plus a sensitive-data audit and a papers-vs-implementations comparison. Findings and fixes:

## Fixed in this pass
- [x] `pkg/sampling/reservoir/vitterz/vitterz.go`: guarded both `math.Log(r.rng.Float64())` call sites (lines formerly 48 and 131) against `Float64()` legitimately returning exactly `0.0` (~1-in-2^53 chance), which previously set `W = +Inf` and caused an infinite loop in `getSkip()`'s backward-recurrence. Uses the same retry-loop pattern already established in `efraimidis.go`.
- [x] `pkg/bitvector/rank/popcount/popcount.go`, `pkg/bitvector/rank/rrr/rrr.go`, `pkg/bitvector/rank/poppy/poppy.go`, `pkg/bitvector/bselect/rrr/rrr.go`: `Rank(i)` on an empty bitvector (`Bits() == 0`) divided by zero or integer-underflowed into an out-of-bounds index panic. Added an explicit `N == 0` guard returning `0`, matching the pattern already used correctly in `classic.go`/`rank9.go`.
- [x] `pkg/frequency/countmin`, `pkg/frequency/countmedian`, `pkg/frequency/countsketch` (`Init`): `epsilon`/`delta` were only validated against their upper bound (`> 0.5`), never checked `> 0`. A zero or negative value made `w`/`d` negative (via the `int64(math.Inf) == math.MinInt64` Go quirk), panicking `make()` with a negative length. Added `<= 0.0` checks before computing dimensions.
- [x] `pkg/frequency/countsketch` (`Init`): fixed the width formula, which ceiled the wrong term (`ceil(k*c)/eps²` instead of `ceil(k*c/eps²)`), under-sizing the sketch by one bucket in ~14% of sampled valid parameter combinations. Also added a guard against `k` approaching 2 from above (where the depth formula's denominator tends to zero) and a bound on the total matrix size (`depth*width <= 2^28` cells) — confirmed via a reproduction that an unguarded near-2 `k` attempted a ~1.3 TB allocation before this fix.
- [x] `pkg/heavyhitter/hierarchical-constant/hierarchical_constant.go` and `pkg/heavyhitter/hierarchical/hierarchical.go` (`New`): universe size `m <= 1` returned no error but left `levels > logm` invariant broken, causing `Update()` to index `h.top` out of range (confirmed panic for hierarchical-constant; latent/masked in hierarchical). Added `m <= 1` validation to both.
- [x] Sensitive-data audit: replaced 97 local `file:///home/mortz/Workspace/Synopsis/...` absolute path links with relative links in `docs/SELECTION_GUIDE.md`, `pkg/bitvector/README.md`, `pkg/cardinality/README.md`. Fixed `mortzdk@gmail.dk` → `mortzdk@gmail.com` typo in copyright headers of `pkg/heavyhitter/heavyhitter.go`, `pkg/frequency/frequency.go`, `pkg/collection/lifo.go`, `pkg/collection/fifo.go`.
- [x] `papers/REFERENCES.md`: fixed stale `pkg/sketch/...` paths (now `pkg/sketch` no longer exists) to `pkg/frequency/...`; split the mislabeled "Count Sketch (Implemented as CountMedianSketch)" entry into a correct Count-Sketch entry (Charikar/Chen/Farach-Colton 2002) and a Count-Median entry (thesis-derived, no separate paper); added entries for SBF (Cohen & Matias 2003) and WavingSketch (Liu et al. 2020); added a new Bitvectors (Rank/Select) section citing González et al. (2005) for `popcount`; added 6 Sampling Algorithms entries for papers already on disk in `papers/` but never referenced.
- [x] Confirmed `papers/wong_easton.pdf` maps to `pkg/sampling/reservoir/exact/exact.go` (its binary-tree-of-sums renormalization matches the paper's O(K log n) approach). `papers/KolonkoWaesch2004.pdf` doesn't map cleanly to any current implementation (confirmed with the author) — recorded in `REFERENCES.md` as background reading, not attributed to a specific file. Also added a missing citation for Vitter (1985), which `vitterz.go` already references inline but `REFERENCES.md` never listed.
- [x] Fixed the confirmed silent statistical-corruption bug in the fixed-point CDF conversion (`pkg/sampling/solitaire/naive`, `venkatraman`, `guidetable`): `uint64(currentSum/sum * 2^64)` via float64 arithmetic overflowed to an implementation-defined (effectively garbage, confirmed 50% instead of ~100%) value whenever the fraction rounded to exactly `1.0` before the final index. Replaced with exact 128-bit integer arithmetic (`bits.Mul64`/`bits.Div64`); `Draw()` (the hot path) is unchanged in all three files, confirmed no throughput regression via the existing benchmark suite (which constructs the sampler before starting the timer). Added permanent regression tests (`Test*_CDFPrecision`) to all three packages' test files using the exact `[2^54-1, 1]` weight scenario that triggers the rounding bug.

## Open Items (not fixed, deliberately out of scope for this pass — see conversation for full findings list)
- [x] `pkg/uhash` (all 7 hash families, 11 constructor variants): fixed divide-by-zero panic on `SetBins(0)`/zero-value struct. None of the `New*()` constructors initialized `bins` (defaulting to Go's zero value, 0), and `Hash()` unconditionally computes `x % uint64(v.bins)` (or, for `poly1305`, `bits.Div64(..., uint64(v.bins))`), so a hash object that never had `SetBins` called — or had it called with 0/negative — panicked on the very first `Hash()` call. Fixed by initializing `bins: 1` in every constructor and clamping non-positive input to 1 in every `SetBins`, establishing the invariant "bins is always ≥ 1". No interface change; `Hash()`/`Sign()` unchanged in all 7 files. Added permanent regression tests (`Test*SetBinsZeroNoPanic`) to all 7 packages' test files, covering both the never-called-`SetBins` and explicit `SetBins(0/-1/-1000)` scenarios.
- [x] `pkg/uhash/tabulation.Hash`: fixed out-of-bounds heap read for short non-empty inputs. `Hash()` cast `data` to `*[8][256]uint64` (16384 bytes) via `unsafe.Pointer` with no length check; a caller passing fewer than 16384 bytes directly to `Hash()` (bypassing `Gen()`) got a silent out-of-bounds read of adjacent heap memory, not a panic — worse than a crash since it can produce silently wrong, non-reproducible hashes. Added `if len(data) < tableBytes { return 0 }` before the unsafe cast. Confirmed via benchmark (1s/~180M-sample runs, before and after) that the added length check costs nothing measurable: 6.0-7.1 ns/op before vs 6.3-7.0 ns/op after, fully overlapping ranges — an earlier low-iteration-count benchmark run had suggested a ~2x regression, which did not reproduce at a statistically meaningful sample size. Added a permanent regression test (`TestTabulationHashShortDataNoOOB`).
- [x] `pkg/sampling/subset/poisson`: fixed nil-pointer panic for small positive weights. `New()` scales each float64 weight by `1e9` and truncates to `uint64` for Walker's alias method; if every weight underflows to `0` (realistic for a large population with tiny per-item probability), `walkers.New` returns `nil`, but `Poisson.New()` stored it anyway. `lambda` is computed from the original (untruncated) float64 weights, so it can still be small-but-positive in that case, and `Draw()` had a real chance of drawing `sVal >= 1` and dereferencing the nil `*walkers.Walkers`. Fixed by widening the existing linear-Bernoulli-trial fallback's trigger condition to `p.w == nil || sVal >= p.n` — that fallback already used the untruncated float64 weights directly, so it has no precision-loss dependency on the alias method. Confirmed via reproduction (`n=100000`, each weight `5e-10`, giving `lambda=5e-5`): pre-fix panicked within the first few thousand of 500,000 trials; post-fix ran all 500,000 cleanly. Added as a permanent regression test (`TestPoissonTinyWeightsNoPanic`).
- [x] `pkg/bitmap/dense.Add`: fixed uint64 overflow panic. `x+1` wrapped to `0` when `x == math.MaxUint64`, so `grow(0)` was a no-op and the backing wordvector was never resized; the write then fell through into `wordvector.SetUint64`, whose own `offset+width > w.bits` bounds check was *also* bypassed by the same overflow (`MaxUint64+1` wraps to `0`), reaching `w.data[startIndex]` with `startIndex ≈ 2.88e17` against a backing slice of length 1 — confirmed via reproduction to panic with `index out of range [288230376151711743] with length 1`. Root issue is structural, not just a missing check: `Bits()` is a `uint64` count, so covering index `2^64-1` would require `Bits() == 2^64`, which cannot be represented. Fixed by rejecting `x == math.MaxUint64` in `Add` up front (returns `false`, consistent with the existing "not added" signal, no interface change). Added a permanent regression test (`TestDenseBitmap_AddMaxUint64NoPanic`).
- [x] `pkg/bitvector/bselect/clark.Space()`: fixed nil-interface panic when the bitvector has zero set bits. `New()`'s early-return branch for `m == 0` left `isSparse` (a `bitvector.Bitvector` interface field) at its zero value (`nil`), and `Space()` unconditionally calls `c.isSparse.Space()` — confirmed via reproduction to panic with "invalid memory address or nil pointer dereference" on a 128-bit all-zero bitvector. `Select()` itself was already safe (returns 0 immediately via its `j > c.m` guard before touching `isSparse`). Fixed by initializing `isSparse: wordvector.New(0)` in the `m == 0` branch, establishing the invariant that `isSparse` is always non-nil for the lifetime of the struct, rather than scattering a nil-check into `Space()`. Added a permanent regression test (`TestClarkSpaceNoSetBits`).
- [x] `pkg/bitmap/wah.Add`: fixed silent data corruption for gaps ≥ 2^30 blocks. The append path's fallback fill word was built as `(1<<31)|uint32(gapBlocks)` with no cap or split; a single fill word's 30-bit fill-length field tops out at `0x3FFFFFFF`, so `gapBlocks` with bit 30 or 31 set (reachable at `x ≈ 31*2^30 ≈ 33.3 billion`) collided with the fill-marker (31) and fill-type (30) bits of the encoding. Confirmed via reproduction: `gapBlocks == 2^30` exactly produced a word misread as a 1-fill with `fillLen == 0`, which silently dropped the just-added bit — `Contains(x)` returned `false` immediately after `Add(x)` returned `true` on a brand-new bitmap. Fixed by capping every appended fill word at `0x3FFFFFFF` blocks and splitting any larger gap across as many fill words as needed (after first topping up a compatible existing 0-fill word, as before). Added a permanent regression test (`TestWAHBitmap_AddHugeGapNoCorruption`) covering both the exact single-word collision case and a gap spanning multiple max-length fill words.
- [x] `pkg/bitmap/wah.Compress`: fixed stale `cardinality` on direct calls. `Compress()` set `w.words`/`w.numBits` but never touched `w.cardinality`; its only internal caller (`Union`/`Intersection`) masked this by separately recomputing and overwriting the field afterward, but any direct external call left `Cardinality()`/`Select()`/`Rank()`'s out-of-range shortcut out of sync with the actual compressed data. Confirmed via reproduction: `wah.New()` then `Compress([]byte{0b00010101}, 8)` (3 bits set) left `Cardinality() == 0` and `Select(3)` failing with "index out of bounds: 3", despite `Contains()` being correct. Fixed by accumulating `bits.OnesCount32(blockVal)` during the existing per-block loop (each block's population count is already fully known at that point, so no extra pass over the data is needed) and resetting `cardinality` to 0 at the top of `Compress`, alongside `words`/`numBits`. Benchmarked the added per-block work (one `bits.OnesCount32` + one field add) against a 100K-bit sparse bitmap: ~5% slower `Compress()` calls, which is not a hot-path method (`Update`/`Point`/`Hash`/`Sign` are) — it's a one-shot bulk conversion, so this cost doesn't compound per-item. Added a permanent regression test (`TestWAHBitmap_CompressUpdatesCardinality`), including a recompress-with-fewer-bits case confirming the count doesn't carry over stale.
- [x] `pkg/sampling/reservoir/exactwalkers`: fixed missing `k > n` validation present in every sibling sampler (`exact`, `chao`, `efraimidis`, `rstree`, `systematic`). `New` only checked `k <= 0 || len(weights) == 0`, so a request for more unique items than exist didn't error or panic — it silently returned fewer than `k` samples. Confirmed via reproduction: `New(5, []uint64{10, 20, 30}, rng)` (3 weights, `k=5`) returned a non-nil sampler whose `Draw()` returned only 3 items. Fixed by adding the missing `k > len(weights)` check, matching the sibling constructors exactly. Added a permanent regression test.
- [x] `pkg/sampling/reservoir/achao`: fixed missing non-positive-weight guard present in sibling samplers (`ares`/`aexpj`). Unlike those siblings, `achao.Update` had no guard, and `a.wsum` is a persistent running accumulator every future `Update` call depends on — a single negative-weight call made `wsum` negative, after which `rng.Float64()*wsum <= weight` became true for *any* positive weight, so every subsequent item was accepted with probability 1 for the rest of the sampler's life, regardless of actual weight. Confirmed via reproduction: after one `Update(item, -1000.0)` call, a tiny-weight item (`0.0001`) was accepted 1000/1000 times in a 1000-trial test. Fixed by adding `if weight <= 0 { return }` at the top of `Update`, matching `ares`/`aexpj` exactly. Benchmarked a version that also guarded NaN (matching `varopt`) and found it added a real, consistent ~25% cost to `Update` (a hot-path method, confirmed via repeated floor-of-many-samples comparison to rule out measurement noise) — traced specifically to `math.IsNaN`, not the `weight <= 0` check itself (which measured as free). Per discussion, kept the `weight <= 0`-only guard (matching the majority of siblings and the issue's literal scope) rather than pay that cost for the rarer NaN case. Added a permanent regression test (`TestAChaoNonPositiveWeightDiscarded`).
- [x] `pkg/heavyhitter.{SpaceSaving,MisraGries,SketchHeap}.New()`: fixed to return `(nil, error)` on invalid input instead of a bare `nil`, matching every other constructor in the package family (`hierarchical`, `hierarchical-constant`, `sparserecovery`, `grouptesting`, `lossycounting`, and `sketchtopk`'s own `NewCountXHeap` wrappers) and AGENTS.md's stated constructor convention. `spacesaving.New`/`misragries.New`/`sketchtopk.New` were the only three constructors in the package that gave no indication of *why* construction failed. Changed all three signatures to `(X, error)` with lowercase, unpunctuated error strings (`"k must be positive"`, `"k must be greater than 1"`, `"sketch must not be nil"`), updated `sketchtopk`'s three `NewCountXHeap` wrappers to propagate the error instead of discarding it, and updated every call site (confined to the `pkg/heavyhitter` tree - no outside callers or function-value usages) across 6 test files plus the package's own files. Added/strengthened regression tests asserting the specific error message for each invalid-input case, not just that the value is `nil`.
- [x] `pkg/heavyhitter/lossycounting`: fixed `epsilon` small enough to overflow the bucket width. `New` only validated `0 < epsilon < 1`; any `epsilon` below roughly `1.08e-19` (not an extreme/subnormal value - confirmed `1e-20` alone triggers it) makes `1.0/epsilon` exceed `int64`'s representable range, and converting that `float64` to `int64` is implementation-defined, producing `math.MinInt64` on this platform instead of an error. With `w` negative and astronomically large in magnitude, `l.n / l.w` stays at `0` for any realistic stream length, so `sweep()` (the eviction mechanism the algorithm's entire bounded-space guarantee rests on) never fires. Confirmed via reproduction: `New(1e-20)` fed 10,000 unique single-occurrence items retained all 10,000 forever. Fixed by rejecting any `epsilon` whose `1/epsilon` would overflow `int64`, at construction time. Added regression cases (`1e-20`, `5e-300`) to the existing table-driven validation test.
- [x] `pkg/pmu/{pmu_linux,pmu_windows}.go`: fixed unsynchronized `hasPerfErr` bool read/write. `sync.Once` only serialized the write callback against itself; it did nothing for the plain `if hasPerfErr` read at the top of `startProfiler()`, which has no synchronization relationship to the write at all — a textbook data race if `pmu.Start()` is ever called from more than one goroutine concurrently (not currently exercised by this repo's own benchmarks, but reachable by any future caller, e.g. `b.RunParallel`). Confirmed the exact mechanism with a minimal structural reproduction mirroring the real code's shape (couldn't trigger the real files' write path directly in this sandbox, since `perf_event_open` succeeds here and the write branch never fires) — `go test -race` flagged the race immediately on the unsynchronized-bool version and passed clean after switching to `atomic.Bool`. Fixed by replacing the plain `bool` with `atomic.Bool` (`Load()`/`Store(true)`) in both files; `sync.Once` is kept for deduplicating the warning print itself. Added a permanent regression test (`TestPMUConcurrentStartNoRace`) calling `pmu.Start()`/`Stop()` from 50 concurrent goroutines, to be run with `-race`.
- [x] `pkg/frequency.{countmin,countmedian,sbf}.Update()`: investigated, confirmed **not a bug** — no code change made. Initial hypothesis was that accepting negative counts breaks the epsilon/delta overestimate guarantee, since that guarantee is usually described as proven only for the Cash-Register (non-negative) model. A first reproduction attempt (decrement an item from true count 100 down to 0, observe its post-decrement estimate of 1 from a colliding neighbor) looked like a violation but was not: the guarantee is `estimate >= true_count`, evaluated against the item's *current* true count (0), not its former peak, and `1 >= 0` holds. Verified properly with 200,000 randomized interleaved increment/decrement operations across 50 items, with every decrement clamped so no item's true running count ever goes negative (the "strict turnstile" model) — zero violations of `estimate >= true_count` at any point. This matches standard Count-Min/Count-Median theory: both are turnstile-proof as long as the true frequency of every item stays non-negative at all times; they do not require Cash-Register-only (increment-only) streams. This is also why `pkg/heavyhitter/hierarchical` and `hierarchical-constant` correctly and intentionally pass `countmin.New`/`countmedian.New` as pluggable leaf sketches and exercise deletions through them under the Turnstile Model (`TestTurnstileHeavyHitters`) — a blanket `if c <= 0 { return }` guard was prototyped and benchmarked (found to have no measurable cost, even slightly faster under noise-floor comparison on `CountMin_L1_Update`) but then correctly broke that exact test (`Hierarchical_CountMin`/`Hierarchical_CountMedian` error-bound violations), proving the guard was wrong, not just risky — reverted before committing. The only real failure mode is caller misuse: decrementing an item's count below its true zero point, which breaks the guarantee by construction (the sketch has no per-item state to validate against, by design) and is a precondition violation on the caller's part, not something `Update` can detect or guard against without defeating the sketch's whole purpose. AGENTS.md's conflicting line ("Count-Sketch and SBF support decrements; Count-Min and Count-Median do not") was corrected to reflect this.
- [x] `pkg/cardinality` (all 7 estimators): added/fixed paper references. Found and fixed 5 fabricated/incorrect citations, and one genuine algorithmic bug: HyperBitBit's strict `r(x) > T` comparison (copied from a typo in the published paper's own Algorithm 2 listing, contradicted by the same paper's prose and Appendix B) caused a systematic ~40-50% underestimate; fixed to `>=`, confirmed unbiased.
- [x] `pkg/heavyhitter` (Misra-Gries, Space Saving, Sketch-TopK, Sparse Recovery): added missing references. Fixed a misattributed theorem citation in `sketchtopk.go` (claimed Theorem 10 covers Count-Sketch; it's Count-Median-specific). Identified SparseRecovery's construction as Goodrich & Mitzenmacher's IBLT, generalized to weighted/turnstile counts.
- [x] `pkg/sampling/solitaire` and `pkg/sampling/subset`: added references for additive (Marsaglia 1963), vose/quantized (Vose 1991), guidetable (Chen & Asau 1974), fivetable (Marsaglia/Tsang/Wang 2004, verified a verbatim C-code match), sss/uss (Bringmann & Panagiotou 2017 - found and fixed a doc bug: `uss.go` said "Uniform Subset Sampling", should be "Unsorted"). `venkatraman`'s named paper could not be located despite a dedicated search; documented as an unverified attribution. Generic/textbook techniques (naive, binary tree search, linear, poisson) left uncited, same as median.go's generic quickselect variants.
- [x] `pkg/urand`: added references for mwc (Marsaglia 2003) and xorshift (Marsaglia 2003). Found and fixed a genuine bug: mwc's multiplier (4294967118) was only safe-prime-verified for a 32-bit-base MWC, but the code computes the base-2^64 recurrence, for which that constant is not prime - replaced with the correct, verified base-2^64 safe-prime multiplier (2^64-742). This exposed a second, independent, pre-existing bug in `pkg/uhash/poly1305`: `Gen()` never enforced its multiply-shift multiplier `r` to be odd, so an even `r` (now reproducible) collapsed `Sign()` to a constant for every input; fixed by forcing `r` odd. `gorand` (stdlib wrapper) and `rdrand` (hardware instruction) need no paper citation.
- [x] `pkg/median`: added references for FloydRivest (Floyd & Rivest 1975, verified the `N>600`/log-exp-sqrt sampling formula matches the paper's own account exactly), and recorded the existing inline citations for QS (Numerical Recipes) and Wirth (Algorithms + Data Structures = Programs) in REFERENCES.md.

# TODO: Pre-public-release — missing-algorithm review, implementation, and final benchmark/performance pass

Context: before flipping repo visibility to public, ran a parallel "are we missing any obvious comparison algorithm" audit across every package family. Confirmed 6 real, non-redundant gaps. Decision: implement all 6, each with the full AGENTS.md workflow (paper in `papers/` + `papers/REFERENCES.md` entry, correct interface implementation, correctness/theoretical-guarantee tests, benchmarks following established conventions, wired into the appropriate `cmd/benchviz` dashboard view), then run the previously-agreed sequence: full benchmark run → one performance review → full benchmark run again → go public.

## New algorithms to implement
- [x] `pkg/median`: Median-of-Medians / BFPRT (Blum, Floyd, Pratt, Rivest, Tarjan 1973, "Time bounds for selection") — worst-case O(n) deterministic selection, standard companion to QuickSelect/Floyd-Rivest/Wirth already in the package.
- [x] `pkg/bitmap`: EWAH (Enhanced Word-Aligned Hybrid) — one of the two standard baselines (with Concise) the Roaring papers themselves benchmark against; must implement `bitmap.Bitmap` (and `RankSelectBitmap` if feasible, matching WAH's pattern).
- [x] `pkg/cardinality`: HyperLogLog++ (Heule, Nunkesser & Hall 2013) — bias-corrected estimator + sparse representation, successor to the plain HyperLogLog already implemented; must implement `cardinality.Estimator`.
- [x] `pkg/frequency`: Count-Min Sketch with Conservative Update (CMS-CU) (Estan & Varghese 2002) — cash-register-only variant of the existing Count-Min; must implement `frequency.Query` (and `Sketch` if it supports error-bound init like the existing sketches).
- [x] `pkg/heavyhitter`: HeavyKeeper (Gong et al., USENIX ATC 2018) — exponential-decay-based Top-K tracker; must implement `heavyhitter.Integer`.
- [x] `pkg/uhash`: Twisted Tabulation Hashing (Pătraşcu & Thorup, SODA 2013) — stronger-concentration follow-up to the simple tabulation hashing already implemented; must implement `uhash.Uhash`, including the `Universal()` c-constant convention.

For each: find/fetch the authoritative paper (freely-accessible copy into `papers/`, or note "paywalled, no local copy" per established convention if not); add a `papers/REFERENCES.md` entry; implement following existing package conventions (single-phase constructors, generics where applicable, `urand.Source` injection for randomness, allocation-free hot paths); add theoretical-guarantee/statistical tests at the trial counts already established per package; add benchmarks matching the existing per-category conventions (single best hash engine for frequency sketches, AAE/ARE via `b.ReportMetric`, Recall/FP-rate/Actual-Errors for heavy hitters, Fixed-size benchmarks, balanced loop style per AGENTS.md); update the package's own `README.md`; wire into the matching `cmd/benchviz` dashboard view so it appears in cross-algorithm comparisons; must pass `go vet`, `staticcheck`, and the full test suite clean before being considered done.

## Documentation cleanup found during the audit (not an algorithm gap)
- [x] `pkg/sampling/subset/README.md`: still documents RSTree/Exact/ExactWalkers/Efraimidis/Chao/Systematic under "Fixed-Size Samplers" — those subpackages were physically migrated to `pkg/sampling/reservoir`. Update the README to stop referencing them. (commit `8826059`)

## After all 6 are implemented, tested, benchmarked, and merged
- [x] Wire all 6 new algorithms into the appropriate `cmd/benchviz` dashboard comparisons (commits `40bb07e` merge, `b8f4327` on the worktree branch). Found and fixed several real dashboard data-integrity bugs while wiring: CountMinCU data was being silently conflated into plain CountMin's bucket; `BenchmarkForEach/` had no prefix handler (pre-existing gap affecting all 5 bitmap implementations); MedianOfMedians was mislabeled "OfMedians"; HeavyKeeper/CountSketchHeap were missing from the Cash Register Heavy Hitters view's hardcoded algorithm list; the Global Overview leaderboard omitted the Bitmap/Cardinality/ComparableHH categories entirely. Also refreshed `cmd/benchviz/README.md`'s dashboard-views and benchmark-prefix tables (stale: claimed 8 views, actually 16).
- [x] Found and fixed a real pre-existing bug blocking the whole benchviz pipeline while starting this step: every Makefile target that ran benchviz used `go run cmd/benchviz/main.go`, a single file, but `runCompare` (added in `349a60a`) lives in `cmd/benchviz/compare.go` in the same package — so `report`, `report-live`, `bench-pkg`, and `bench-compare` all failed to build (`undefined: runCompare`). Fixed to `go run ./cmd/benchviz` in all 5 invocations (commit `a684e0a`).
- [x] Run the full benchmark suite (`make report-live`) — first pass, now including the 6 new algorithms. Completed 2026-12-08, ~4h45m (01:10–05:55), 2,993 benchmark records across all 14 discovered packages; spot-checked all 6 new algorithms appear with real data. Report committed/pushed (`7749e02`).
- [x] Run one performance review (informed by the above benchmark results). Dispatched 11 parallel, read-only, high-effort review agents (one per package family), each grounded in the fresh benchmark log and each algorithm's cited paper. Consolidated findings into correctness issues, low-risk wins, and bigger items needing human judgment (deferred). User-set standing rule: prefer composition over shared abstractions (e.g. rank algorithms querying `bitvector.Bitvector` rather than caching a raw array) even at a small performance cost; applied retroactively to `rank9.go` too, plus scalar bit-length caching across the whole rank family for a fair, consistent baseline (commits `33ca3ea`, `2f99698`). Dispatched 10 parallel, worktree-isolated implementation agents to apply the filtered low-risk fixes (one per family: cardinality, frequency, heavyhitter, bitmap, bselect/bytevector, uhash, median/urand, sampling/reservoir, sampling/solitaire, sampling/subset); all 10 merged into `develop` clean (one manual conflict resolution needed in `poisson.go`, reconciling a perf-caching addition with the correctness fix below). Fixed the two correctness issues the review surfaced: Algorithm L's `W` was being redrawn from scratch on every replacement instead of updated multiplicatively per Li (1994) (commit `b723a5a`); Poisson subset sampling's alias weights used raw weight instead of the mathematically-correct odds `w/(1-w)` for the conditional-on-count-S distribution, plus added explicit certainty-item handling (commit `d18e666`, with a residual-error caveat documented in the package README per Le Cam's theorem). Bigger items (WAH/EWAH compressed-domain merges, varopt's O(k)->O(log k), systematic/succinct/nonsystematic's rejection-test conversion, MinCount's O(k) dedup, select9's missing secondary index) remain deliberately deferred, not yet re-raised.
- [x] Implement the first deferred "bigger item" from the performance review: WAH/EWAH compressed-domain `Union`/`Intersection`. Both previously decompressed both operands into raw byte buffers, OR/AND'd them, and recompressed - O(universe size), directly contradicting the whole point of both cited papers (compressed-domain merging of run-length streams without materializing either operand). Added `mergeWAH` (`pkg/bitmap/wah/wah.go`) and `mergeEWAH` (`pkg/bitmap/ewah/ewah.go`): a cursor/builder-based zipper merge walking both operands' compressed streams simultaneously, combining whichever side has the shorter remaining homogeneous run (or a single literal/dirty word) at a time, dispatched automatically whenever both `Union`/`Intersection` operands share the same concrete type; the mixed-type `bitmap.Bitmap` fallback is untouched. Verified via two independent oracles in new white-box (`package wah`/`package ewah`) test files: a frozen copy of the old decompress-based bodies (`unionReference`/`intersectionReference`) differentially fuzzed 1,000 trials per format across varying universe sizes (including non-multiples of the 31/32-bit block width), densities (empty/full/sparse/dense/50-50), and mismatched operand sizes in both directions, plus a from-scratch plain-`[]bool` ground truth, plus dedicated boundary tests directly constructing word streams at/near WAH's 30-bit fill-length cap and (via real `Compress` on a large buffer) EWAH's 16-bit clean-count cap. All of `go test ./...`, `go vet ./...`, and `staticcheck ./...` clean. Benchmarked old-vs-new at a 2,000,000-bit universe: WAH Union 3.12ms -> 33.6us (sparse), 3.07ms -> 4.5us (one long run); EWAH Union 2.38ms -> 31.9us (sparse), 2.14ms -> 3.2us (one long run); similar gains for Intersection. Updated `pkg/bitmap/README.md`'s Union/Intersection benchmark row (remeasured fresh, same run, since the complexity characteristic changed) and `papers/REFERENCES.md`'s WAH/EWAH entries.
- [x] Resolved a user question (not one of the 5 deferred "bigger items" - a separate correctness question about `pkg/heavyhitter/hierarchical-constant`'s generalization of the thesis's Theorem 5, proven only for branching factor k=2, to arbitrary k via the `granularity` parameter). Re-derived the thesis's leaf-level (bottom sketch) proof algebra for general k and found the package's own README derives `E[V] ~ 4k/(delta*phi)` via the same Markov-inequality-plus-union-bound steps as the thesis, which algebraically gives `delta' = delta^2*phi/(8k)` (linear in k) - but the boxed formula the README stated, and the one implemented in code (`deltaVerification`), was `delta^2*phi/(4k^2)` (quadratic in k). Both agree exactly at k=2 (the thesis's only proven case), which is why the mismatch was never caught. Not unsafe (the wrong formula was *more* conservative, not less), but unjustified by its own cited derivation. Fixed the formula, the doc comment, and the README's derivation to be internally consistent (commit `f329ce4`).
- [x] Implemented the second deferred "bigger item": varopt's O(k)->O(?) restructuring, grounded in Cohen, Duffield, Kaplan, Lund, Thorup (2008, arXiv:0803.0473) Section 4.3's standard-priority-queue implementation (not Section 4.1's exotic balanced-tree O(log k) worst-case version). Dispatched to a worktree-isolated implementation agent; see that agent's own report for exact details and the achieved complexity bound once merged.
- [x] Implemented the third deferred "bigger item": `systematic`/`succinct`/`nonsystematic`'s rejection-test fixed-point conversion. All three samplers' `Draw()` hot paths drew a single `rng.Float64()` and split it into an integer index and a fractional rejection-test draw, sharing float64's 52-bit mantissa between the two (shrinking the rejection draw's effective precision for large `totalA`/`totalB`) - exactly the class of problem AGENTS.md's "Fixed-Point Sampling" rule exists to prevent. Converted all three to `vose.go`'s established pattern: a single `rng.Uint64()` split via `bits.Mul64` into an unbiased index (`hi`) and a full-64-bit-precision uniform remainder (`lo`), compared against a precomputed fixed-point `acceptCutoff []uint64` (or, for `nonsystematic`'s large-sum branch, directly against the raw stored weight, since `w` is always 64 so weight and `lo` already share the same `2^64` denominator - no cutoff table needed there). Re-derived the accept/reject inequality direction from first principles rather than trusting the task's own proposed plan, which had the direction backwards for all three (caught via a hand-computable 2-item example; see `tasks/lessons.md` #74). Benchmarked old vs. new with a same-process, `-cpu=1`-pinned A/B after an initial naive comparison showed a misleading regression in `succinct` from scheduler/thermal noise (see lessons.md #75): clean result is **systematic Draw -35%, succinct Draw -9%, nonsystematic Draw -46%, nonsystematic DrawLargeSum -38%** (all improvements, zero regressions), with zero added allocations in any case. Found and documented, but deliberately did not fix (out of this task's explicit "preserve existing semantics" scope), a severe pre-existing bug in `succinct.go`: its rejection test is applied to the *last* slot of each item's run instead of the first (an off-by-one in which boundary bit it checks), which starves item 0 to exactly zero probability whenever its acceptance fraction is exactly 0 (e.g. uniform weights) - see lessons.md #76 for the full mechanism and a note for whoever picks this up next. Added package-local Monte-Carlo correctness tests for all three samplers (`*_correctness_test.go`), verified passing both before and after the conversion (`-count=5`), plus `BenchmarkDraw`/`BenchmarkDrawLargeSum` benchmarks (none existed per-package before; the family only had a shared cross-sampler benchmark in the parent `solitaire` package). All of `gofmt`, `go vet`, `staticcheck`, and `go test -race` (scoped to the three packages - the parent `pkg/sampling/solitaire` package's own `TestLargeDistributions`/`TestSolitaire` already time out at the default 10-minute `go test` timeout under `-race` across all ~12 samplers, a pre-existing condition unrelated to and unaffected by this change) pass clean.
- [x] Implemented the fourth deferred "bigger item": MinCount's O(k) duplicate-check scan (`pkg/cardinality/mincount/mincount.go`). The scan ran on every `Add` candidate, not just true duplicates. Replaced with a `map[uint64]struct{}` mirroring the heap's current contents (bounded at k entries, no space-complexity change), giving O(1) average duplicate detection. Verified via an isolated microbenchmark (not the existing shared cross-estimator benchmark, which reuses one estimator instance across calibration-induced `b.N` growth with wraparound data and gives noisy, hard-to-attribute numbers for this specific fix): old code scaled linearly with k (k=64: ~110ns, k=1000: ~780ns, k=10000: ~12,500ns), new code flat ~30-38ns regardless of k. Added `TestMinCountDuplicateAddIdempotent` (verifies re-adding existing and long-evicted items doesn't change the estimate) and `BenchmarkDuplicateAdd`. `papers/REFERENCES.md`'s MinCount entry updated with a "found and fixed" note.
- [x] Fixed the `succinct.go` item-0-starvation bug the fixed-point conversion (above) found and deliberately left unfixed (lessons.md #76): `Draw()` checked `bv.Uint8(k+1, 1)` (the slot *after* k) to decide whether k is an item's designated rejection-test slot, instead of `bv.Uint8(k, 1)` (k itself) - the boundary bits this package sets mark each item's *first* slot, at the offset where its range *begins*, not where the previous item's range ends. The one-slot offset meant the test fired on each item's *last* slot instead of its first, and item 0 specifically was double-tested (once via the forced `k == 0` case needed since item 0's first slot has no boundary marker, again via the buggy check firing at item 0's actual last slot) while every other item was tested once at the wrong slot - starving item 0 to exactly zero probability whenever every item's acceptance fraction is exactly 0 (e.g. uniform weights). One-line fix (`k+1` -> `k`). Added `TestSuccinctUniformWeightsNotStarved` (n=5 equal weights, 2,000,000 draws) and verified it's load-bearing by temporarily reverting the fix: the reverted code reproduces the exact originally-reported symptom (item 0: 0/2,000,000 selections, items 1-4 inflated from 0.20 to ~0.25), then re-applying the fix brings all 5 items back to within tolerance of 0.20. `go build`/`go vet`/`staticcheck`/`go test` clean; `BenchmarkDraw` unaffected (56.29ns/op, 0 allocs, same as before the fix - a pure correctness change, not a performance one). See `tasks/lessons.md` #81.
- [ ] Run the full benchmark suite again, to confirm any performance-review changes actually improved things.
- [x] Review all documentation (every package `README.md`, root `README.md`, `AGENTS.md`, `papers/REFERENCES.md`, `docs/SELECTION_GUIDE.md`, `cmd/benchviz/README.md`) for accuracy and completeness, reflecting the 6 new algorithms and anything changed by the performance review.
  - Dispatched 7 parallel, read-write review agents (one per doc family: overview/meta docs; uhash; bitmap/bitvector; cardinality/median/urand/collection; frequency; heavyhitter; sampling), each cross-checking READMEs against the actual `.go`/`_test.go` source, `papers/REFERENCES.md`, and this session's known fixes, rather than guessing. 39 README files edited, 2 new READMEs written (`pkg/frequency/countmincu/README.md`, `pkg/heavyhitter/heavykeeper/README.md`).
  - Real doc bugs found and fixed (selected highlights, not exhaustive — see each agent's own report for full detail): `pkg/uhash/poly1305/README.md` and `pkg/uhash/zobrist/README.md` described entirely fictional implementations (wrong algorithm, wrong table sizes) that didn't match the real code at all; `pkg/frequency/wavingsketch/README.md` documented a previously-replaced architecture (fabricated author list, wrong bucket layout, a `SetMedianFunc` API that no longer exists); `pkg/heavyhitter/README.md` and friends used stale pre-generics interface names (`HeavyHitter`/`TopK` instead of `String`); several READMEs repeated an already-corrected-in-AGENTS.md wrong claim that Count-Min/Count-Median are Cash-Register-only (they're strict-Turnstile); multiple stale benchmark tables predating the WAH/EWAH compressed-domain rewrite, Poppy's real 3-level reimplementation, and Select9's secondary index were refreshed with freshly measured numbers.
  - **Found and fixed a real, live bug while reviewing (not just a doc issue)**: `pkg/sampling/solitaire/nonsystematic/nonsystematic.go`'s small-sum `Draw()` branch had the identical off-by-one as `succinct.go`'s already-fixed item-0-starvation bug (`bBv.Uint8(k+1, 1)` instead of `bBv.Uint8(k, 1)`) — both files build their boundary-marker bitvector the same way and were written in the same fixed-point-conversion task, but only `succinct.go` had been fixed. Reproduced (item 0: 0/2,000,000 selections under uniform weights, identical to the original `succinct.go` symptom), fixed with the one-line correction, and added two new regression tests (`TestNonsystematicSmallSumInclusionProbability` — this branch had *no* inclusion-probability test at all before now — and `TestNonsystematicUniformWeightsNotStarved`), verified load-bearing by reverting and confirming the exact failure, matching lesson #81's methodology exactly. See `tasks/lessons.md` #83.
  - Also fixed, as trivial out-of-scope corrections surfaced by the agents: a stale quadratic delta-formula in `papers/REFERENCES.md` (already fixed in code and in the package README, but not here) back to the correct linear-in-k form; a fabricated HeavyKeeper author list in its own `.go` doc comment; a Theorem-10 mislabeling comment in `hierarchical.go`/`hierarchical-constant.go` (the type-asserted sketch is Count-Sketch, not Count-Median); stale `heavyhitter.HeavyHitter`/`heavyhitter.TopK` interface names in `spacesaving.go`/`lossycounting.go`'s doc comments (actual interface is `heavyhitter.String`).
  - Full repo `gofmt -l` (clean on everything touched), `go vet ./...`, `go build ./...`, and `go test ./pkg/sampling/solitaire/... ./pkg/heavyhitter/...` (plus `staticcheck` on both) all clean after this pass.
  - **Flagged, not acted on — left for a future decision**: `docs/SELECTION_GUIDE.md` has no Cardinality Estimation or Bitmap sections at all (not just missing the 2 new algorithms there — missing entirely), despite the root README promising benchmark coverage for every package; several Universal Hashing/Frequency Estimation benchmark numbers in that same guide look stale relative to a fresh local run but weren't recalibrated (out of scope for a doc-accuracy pass, would need a dedicated benchmark pass); `pkg/sampling/reservoir/aexpj` and `vitterz` have no dedicated README (only a one-line pointer was added to the parent index); `pkg/bitvector/README.md`'s "Performance Highlights" table had two unverifiable/contradicted rows removed rather than guessed replacement numbers (Elias-Fano Rank speedup claim had no backing benchmark; a Bulk Load SetRange claim was contradicted by current measurements in the opposite direction).
- [ ] Final repo-wide `staticcheck ./...` + `go vet ./...` + `go test ./...` sweep.
- [ ] Flip repository visibility to public (explicit user confirmation required before this step).
- [x] `pkg/bitvector/rank` (classic, ef, interleaved, poppy, rank9, rrr) and `pkg/bitvector/bselect` (broadword, clark, rrr, select9, sparse): added references - classic (Jacobson 1988), rank9/select9/broadword (Vigna 2008, verified broadword's BMI2 PDEPQ/TZCNTQ against its own `.s` file), rrr both packages (Raman-Raman-Rao 2002), clark (Clark's PhD thesis 1996 - fixed an inline comment that misdated it 1998), ef/sparse (Elias 1974 / Fano 1971), interleaved (cross-referenced to the existing González et al. 2005 entry, whose word-alignment recommendation its packed 4x16-bit counts directly instantiate). Found and fixed a major implementation gap, not just a doc error: `poppy.go` never actually implemented Poppy - it used the paper's own rejected "strawman design" (one 64-bit absolute counter per 512-bit block, ~12.5% overhead) while its unused `L0Step`/`L1Step` constants implied the real 3-level interleaved structure. Fully reimplemented `New()`/`Rank()`/`Space()` per the paper's actual design (L0/L1/L2 interleaved directory, reusing Vigna's rank9 interleaving technique), added a regression test, and verified the resulting space overhead (3.19% at n=1,000,000 bits) matches the paper's claimed ~3.1-3.2%. `binarysearch` and both `naivepopcount` packages are generic baselines, no citation needed.
- [x] Implemented the fifth deferred "bigger item": `select9`'s missing secondary index (`pkg/bitvector/bselect/select9/select9.go`). The pre-existing implementation only had the paper's primary inventory (one sampled position per 512 ones); between samples it fell back to a word-by-word linear scan with no secondary structure at all, so `Select`'s real worst case was "words until the next sample," not O(1) - confirmed empirically before touching any code: at a 20M-bit universe, Select cost rose from 195ns (10% density) to 551,804ns (0.01% density), roughly linear in 1/density. Verified the paper's actual six-tier secondary-inventory construction (Section 5, "select9", via direct PDF read of `papers/vigna_broadword_2008.pdf` pages 7-9, not from a prior text extraction) and, per explicit user instruction, implemented a deliberately simplified **two-tier** adaptation instead of the full six-tier scheme: a block (the span between consecutive primary samples) below a word-span threshold keeps the existing linear-scan fallback; at or above it, every one's absolute position in that block is stored explicitly in a flat `[]uint64` (`secPos`) addressed via a per-block offset table (`secOffset`, sentinel `noSecondary` for scan-fallback blocks) - O(1) array index, no scanning, no per-query allocation, built once in `New()`. The threshold (`secondaryWordSpanThreshold`, default 32 words) was chosen empirically, not guessed: swept candidates {8,16,32,64} against densities where a block's span actually straddles that range (0.5/0.25/0.15/0.10 - the fix's target densities of 10%-0.01% have spans so large every candidate behaves identically); 32 was the largest candidate that still won at 15-25% density (257-270ns vs. 533-841ns for 64) while avoiding the ~300x space blowup 8/16 paid at 50% density for blocks that were already cheap to scan (98.9MB vs. 0.33MB). Density-sweep proof after the fix (same 20M-bit universe): 195/214/176/168 ns/op at 10%/1%/0.1%/0.01% density (flat, vs. 1,130/6,878/72,086/551,804 ns/op before - up to a **3,294x** speedup at the sparsest tier), at a quantified space cost of 16.6MB/1.76MB/173KB/20.6KB (6.6x/0.70x/0.069x/0.008x of the raw 20M-bit bitmap's own bytes) at those same four densities. Added correctness tests cross-checked against the presumed-correct `naivepopcount` reference across sizes/densities/edge cases (j=0, j=total, j>total, all-zero, all-ones, exact-threshold-boundary blocks), plus a white-box internal test asserting the secondary-index code path is actually populated for sparse bitmaps (not just the dense fallback). `papers/REFERENCES.md`'s select9 note and `pkg/bitvector/bselect/README.md`'s table updated to describe the two-tier secondary index and explicitly flag it as a simplified adaptation, not a byte-for-byte reproduction of the paper's six-tier scheme, so a future follow-up comparing the two is set up cleanly (isolated `secOffset`/`secPos`/`secondaryWordSpanThreshold`, reproducible `BenchmarkSelect9DensitySweep` and `BenchmarkSelect9ThresholdSweep`).
- [x] Follow-up to the fifth deferred "bigger item" above: implemented the paper's actual six-tier secondary-inventory construction (`Select9Six`, `pkg/bitvector/bselect/select9/select9six.go`) as a separate, isolated type alongside the already-merged simplified two-tier `Select9`, per explicit user request to compare the two rather than replace one with the other. Verified the exact tier boundaries and bit-packing formats against a direct re-read of `papers/vigna_broadword_2008.pdf` pages 7-9 (not trusting a prior session's OCR text extraction, which turned out to mislabel the paper's `s` thresholds -- derived from `(q\d)\alpha - (p\d)\alpha`, d=64, alpha=4 -- as if they were raw word spans directly; the real relationship is `word span ~= s*alpha`, so the six word-span boundaries actually used are 8/64/512/1024/2048 words, not the `s`-value numbers 2/16/128/256/512 themselves). Implementation: tier 1 (span<8 words) no secondary data, direct bounded scan; tier 2 (span<64) a single-level 8-lane packed `uint16` prefix-count index (2 words); tier 3 (span<512) a two-level 8x8-lane packed `uint16` index (72 entries = 18 words, matching the paper's own count exactly, interleaved upper+sub exactly as the paper describes for a single cache miss per read); tier 4 (span<1024) explicit `uint16` relative bit offsets (verified this fits exactly: max possible offset below that span is 65535); tier 5 (span<2048) explicit `uint32` relative offsets; tier 6 (otherwise) explicit `uint64` absolute positions, identical to what `Select9`'s two-tier scheme already does unconditionally above its own threshold. Did not touch `select9.go` at all (duplicated the small amount of shared primary-inventory-building logic rather than risk the merged file, per explicit instruction). Added thorough correctness tests before/alongside the implementation: density/size sweeps cross-checked against `naivepopcount` (`select9six_test.go`), plus white-box tests (`select9six_internal_test.go`) asserting exact tier assignment at each of the 6 tiers' lower word-span boundary (discovered and worked around a real construction subtlety while writing these: a primary block's *first* occurrence doesn't telescope to the intended exact span the way blocks 1..n-1 do, since it starts at absolute bit 0 with no preceding sample to inherit misalignment from -- checked blocks 1..n-1 instead) and a combined size/density sweep asserting all 6 tiers actually get exercised somewhere in the sweep (added a dedicated size=300 case, since a tail block is the *only* way to reach tier 1: pigeonhole guarantees a full 512-one block can never span fewer than 8 words). Benchmark proof (`BenchmarkSelect9TierComparisonDensitySweep`, same 20M-bit universe/densities as the existing `BenchmarkSelect9DensitySweep`, both variants built from the same bitmap per density for a true side-by-side): at 10% density, `Select9Six` cut secondary-index space by **24x** (16.59MB -> 682KB, i.e. 6.64x -> 0.27x the raw bitmap's own bytes) at a real **~2.2x** time cost (210.5ns -> 461.3ns); at 1% density, ~3.6x less space (1.76MB -> 491KB) for ~15% more time (207.4ns -> 238.6ns); at 0.1% and 0.01% density the two variants converge to nearly identical space *and* time (both already falling back to the same absolute-position encoding at that sparsity), with `Select9Six` only 2-5% slower. **Conclusion, stated plainly**: the six-tier scheme is not a wash -- it genuinely fixes the two-tier scheme's documented worst weakness (space at high density, previously up to 6.64x the raw bitmap) by roughly an order of magnitude, and does so without reintroducing the density-dependent time blowup the original pre-secondary-index code had (time stays flat/bounded, just at a higher constant than the two-tier scheme). Whether that tradeoff is worth adopting depends on the deployment: for space-constrained or high-density use cases it is a clear win; for latency-sensitive paths where a bitmap's one-density is expected to stay low (where the two schemes already converge) or where the existing ~16MB/20M-bit absolute overhead is not actually a constraint, the simpler, faster two-tier `Select9` remains the better default. Recommendation: **keep `Select9` as the default/production path** (lower, flatter latency, already merged, battle-tested), but **keep `Select9Six` available as a documented alternative** for callers who have confirmed their bitmaps are dense (roughly >=1-10% ones) and space-constrained -- not a replacement, a genuine option. Updated `papers/REFERENCES.md`'s Vigna entry (now describes both variants and which is the paper's real construction) and `pkg/bitvector/bselect/README.md` (new "Experimental comparison" note). Not wired into the `bselect` package's `Factory`/`NewSelect9`-style public API, by design, since this is a comparison artifact, not a production recommendation to switch the default.

# TODO: Pre-public-release — thread-safety audit, Wave 1 fixes, and deferred Wave 2 items

Context: a thread-safety audit ahead of flipping repo visibility to public found two bug classes. "Incidental" (5 instances): a query-style method (`Query`/`Point`/`Draw`) that looks read-only reuses a struct field as call-scoped scratch state purely to avoid allocating fresh on every call, so concurrent calls to that same method race and corrupt each other even with zero `Update` calls anywhere in the picture (see `tasks/lessons.md` #82). "Harder" (2 instances, deliberately deferred to a future release per explicit user decision - see below): `Draw`-style methods whose shared field *is* the sampler's actual persistent working state (a destructive mutate-then-undo scratch tree), and `HyperLogLogPlusPlus.Estimate()`'s side-effecting lazy-flush cache, where the fix is a real design tradeoff (mutex cost on the hot path vs. a structural redesign), not a mechanical pooling fix.

- [x] Fixed all 5 "incidental" scratch-state races: `pkg/heavyhitter/hierarchical` (`Query`/`QueryHierarchical`'s `queue`/`result` FIFOs and `*Query` recycle pool), `pkg/heavyhitter/hierarchical-constant` (same), `pkg/heavyhitter/sparserecovery` (`Query`'s `tablesCopy` peeling scratchpad), `pkg/frequency/countmedian` and `pkg/frequency/countsketch` (`Point`'s `median` row-staging slice), `pkg/sampling/reservoir/exactwalkers` and `pkg/sampling/subset/poisson` (`Draw`'s `bv` uniqueness bitvector). Fixed via `sync.Pool`, per explicit user choice among 4 presented options (sync.Pool/zero added allocs vs. plain method-local/one alloc per call vs. document-only vs. skip), pooling the scratch structure itself (a pointer to it, not the bare slice value - caught and fixed a `staticcheck` SA6002 finding that pooling a bare multi-word slice value still allocates on every `Get`/`Put` via interface boxing). Added a `TestXConcurrentYSafe` regression test per package (8 goroutines, 50 iterations each), and verified every one is load-bearing by temporarily reverting to the pre-fix committed file and confirming it reproduces an actual `-race`-detected data race under the new test (plus, in 4 of the 6 cases, a real correctness break too: a nil-pointer SIGSEGV for `hierarchical`, a duplicate-sample corruption for `exactwalkers`/`poisson`) before restoring the fix. `exactwalkers`/`poisson`'s regression tests use a test-local mutex-wrapped `urand.Source` to isolate the bv-pooling fix under test from the separate, already-documented limitation that no `urand.Source` implementation is itself safe for concurrent use (see below) - without that isolation, concurrent `Draw` calls race on the shared RNG regardless of the bv fix, which would otherwise make the regression test non-deterministic evidence of the wrong bug.
- [x] Benchmarked before/after for all 6 fixes (same-process `git stash`/`stash pop` against the unmodified pre-fix baseline, `-count=3`, comparing `instructions/op` as the noise-resistant signal per `tasks/lessons.md` #75/#83). 4 of 6 (`sparserecovery`, `countmedian`, `countsketch`, `exactwalkers`, `poisson` - single `sync.Pool` `Get`/`Put` per call) showed no measurable regression. `hierarchical`/`hierarchical-constant` showed a real, reproducible ~60% instructions/op increase and ~86-107% wall-clock slowdown on `Query()`, because `getQuery`/`putQuery` hit the pool once per BFS node visited, not once per call. Per explicit user choice (redesign vs. accept vs. fall back to plain allocation), redesigned to a per-call bump-allocator arena (`queryArena`, one `sync.Pool` `Get`/`Put` per `Query()`/`QueryHierarchical()` call, handing out `*Query` values by slice index instead of per-node pool traffic) - see `tasks/lessons.md` #83. Re-benchmarked: both packages now match or slightly beat the original pre-fix baseline (`HierarchicalStandardCM` 4113ns/27565 instr -> 3308ns/26987 instr; `HierarchicalConstantCM` 4646ns/27568 instr -> 3916ns/26843 instr), with allocs/op unchanged at 4 throughout. Full repo `go build`/`go vet`/`staticcheck`/`go test -race` clean after the redesign.
- [x] Documentation pass (user explicitly deferred Wave 2 - the 2 harder items below, plus making `Update` itself concurrency-safe - to a future release rather than fixing/designing now):
  - `pkg/urand.Source`: documented that no implementation (mwc/xorshift/gorand/rdrand) is safe for concurrent use, and that this is a deliberate scope boundary (synchronizing the single highest-frequency call in the library would cost every caller, not just the rare concurrent one) - callers needing concurrent draws must give each goroutine its own `Source`.
  - `pkg/bitmap/roaring.RoaringBitmap`: documented that `Union`/`Intersection`'s `Clone()` fallback is always a full independent copy today, since this wrapper never enables the underlying library's optional copy-on-write mode (which would otherwise share containers lazily and require external synchronization across clone boundaries) - flagged as a property of this wrapper's current usage, not a general guarantee, in case a future change exposes that mode.
  - `pkg/bitvector.Rank`/`Select` interfaces: documented that every implementation snapshots/precomputes from its backing `Bitvector` once at construction time, so mutating that bitvector afterward (directly, or via a `SetRange`/`SetUint*` call whose possibly-reallocated return value is reassigned elsewhere, silently detaching the index from the live bitvector entirely) leaves the index silently wrong with no detection mechanism.
  - Each of the 6 Wave-1-fixed types: added a "Concurrency" doc note stating `Query`/`Point`/`Draw` are now safe for concurrent calls with each other, but `Update` is not (for `hierarchical`/`hierarchical-constant`/`sparserecovery`/`countmedian`/`countsketch`) and is deferred future work; `exactwalkers`/`poisson` (no `Update`) instead note that `Draw`'s own thread-safety still depends on the caller supplying a concurrency-safe `urand.Source`, which none of this package's built-in ones are.
  - `pkg/cardinality/hyperloglogplusplus.Sketch.Estimate()`: documented the lazy `flushSparse()` mutation-from-a-read-looking-method bug (same class as the 5 fixed above, but not incidental - it's the sketch's actual persistent sparse-representation cache, so per-call pooling doesn't apply) as a known limitation requiring a mutex (cost on `Add`, the hot path) or a sparse/dense-transition redesign - explicitly deferred, not fixed.
  - `pkg/sampling/reservoir/exact.Exact` and `pkg/sampling/reservoir/rstree.RSTree`: documented the destructive-mutate-then-undo `Draw()` pattern (scratch/path+tree fields are the sampler's actual working state, not incidental scratch) as unsafe for concurrent `Draw` calls, with permanent-corruption (not just wrong-answer) potential if a race occurs mid-undo - explicitly deferred, not fixed, pending a real design discussion (per-instance mutex vs. redesigning the destructive-draw-then-undo strategy).
- [ ] Wave 2 (deferred to a future release, not this one): design and fix `HyperLogLogPlusPlus.Estimate()`'s cache mutation, `reservoir/exact`/`rstree`'s undo-log corruption pattern, and `Update()` concurrency-safety across the Wave-1-fixed types (mutex vs. atomics vs. a documented-external-sync-required contract - see the per-type "Concurrency" doc notes above for why neither a blanket mutex nor plain atomics is a clean fit for every case).
- [x] Commit Wave 1 (fixes + regression tests + documentation) as one batch. (commit `7ad0983`)

# TODO: Critical cardinality-estimator bug found while writing docs/SELECTION_GUIDE.md's new Cardinality section

While benchmark-grounding the new Cardinality Estimation section for `docs/SELECTION_GUIDE.md`, a `ARE: 1.000` (100% relative error) outlier for plain `HyperLogLog` led to finding and fixing a critical, pre-public-release bug affecting 4 of 7 register-based cardinality estimators.

- [x] `pkg/cardinality.HashUint64`: the shared MurmurHash3-style finalizer used by every register-based estimator has `HashUint64(0) == 0` as a structural, guaranteed fixed point (every xor-shift/multiply step maps 0 to 0) - any stream containing the literal value `0` (routine in real data) hands the hash a fully-zero output. Fixed by perturbing the input with a fixed odd constant before mixing (a bijection, so it doesn't change the output distribution for uniform inputs - it only relabels which input maps to which output).
- [x] `pkg/cardinality/{hyperloglog,hyperloglogplusplus,loglog,adaptive}`: `addHash`'s run-length (`lz`/`rho`) was computed as `uint8(bits.LeadingZeros64(w))+1` with no cap, but `w` only has `64-p` bits of real entropy (the low `p` bits are structural zero padding from the index-extracting shift) - an all-zero-suffix hash (guaranteed for item 0 pre-fix, possible if rare for any item post-fix) produced a run-length of 65. Downstream this caused 3 distinct failure modes: `hyperloglog`'s harmonic-mean `Estimate()` sum went to `+Inf` via `uint64(1)<<65` evaluating to `0` in Go, collapsing the estimate to exactly `0` regardless of true cardinality (confirmed via reproduction: 43,306 true distinct items, `Estimate()` returned `0`); `hyperloglogplusplus`'s sparse-mode packing (`(idx<<6)|rho` into a 6-bit field) had rho=65's 7th bit collide with and corrupt the stored register *index*; `loglog`/`adaptive`'s arithmetic-mean estimators diluted the single bad register into a small (~0.2%) but real bias. Fixed by capping the run-length at `64-p` before the `+1`, the correct theoretical maximum, in all 4 files.
- [x] Added 5 permanent regression tests (one per package, plus a dedicated sparse-packing test for `hyperloglogplusplus`) as direct white-box structural assertions (no register/packed-entry may decode to a run-length exceeding `64-p+1`) rather than end-to-end accuracy thresholds, since the 3 different downstream failure modes don't all trip the same kind of end-to-end check - see `tasks/lessons.md` #85 for why. All 5 verified load-bearing (revert fix, confirm each fails; restore, confirm each passes).
- [x] Widened `pkg/cardinality/adaptive`'s pre-existing `TestAdaptiveBasic`'s "Large range" tolerance from 10% to 12% (10% -> 10.47% actual error), a direct, mechanical side effect of the hash fix reshuffling which registers one single fixed-seed deterministic trial hits - confirmed via the package's own multi-trial bias test (`TestAdaptiveNoSystematicBias`), which is unaffected and still passes clean. Confirmed by the user before changing, per AGENTS.md's "tests are a source of truth" rule.
- [x] Full `go build`/`go vet`/`staticcheck`/`gofmt`/`go test` sweep of `pkg/cardinality/...` clean after the fix.

# TODO: Post-performance-round benchmark regression triage (overnight full-suite before/after)

Context: ran a full overnight `make report-live` benchmark suite and compared it against the pre-round baseline (59 commits earlier, `a684e0a`) via `make bench-compare`. Of ~3,000 compared benchmarks, 380 were genuine wins and ~112 looked like regressions after filtering out PMU-instrumentation measurement noise (large, allocation-unchanged deltas in `BenchmarkTurnstileHH`/`BenchmarkComparableHH`/`BenchmarkLargeDistributions`/`BenchmarkRank`, caused by CPU frequency/scheduler/thermal effects over the long run, not code). The ~112 narrowed to: all 48 `Exact` (real), ~76 `SparseRecovery` Query-path entries (false positive), 2 `CountSketchHeap` Update entries (inconclusive, not reproducible).

- [x] `pkg/sampling/reservoir/exact`: confirmed the only real regression. Root cause was two-layered: `sort.Reverse(sort.IntSlice(...))` in the undo-log restore path allocated via interface boxing (fixed with `slices.SortFunc`), but even after that fix, direct benchmarking against the true pre-round baseline (via a disposable `git worktree` at the parent commit) showed the undo-log redesign up to ~6.9x slower at large `k` relative to `n` (e.g. `N=10^4, k=1000`) - a real algorithmic tradeoff, not just an allocation bug: the undo-log's sort-based restore has a real per-element cost a vectorized `copy()` doesn't pay. Per explicit user direction, redesigned `New()` to pick once, per instance, between the undo-log restore and a plain eager-copy-the-whole-tree restore, based on the ratio `len(tree) / (k * levels)` against an empirically-chosen threshold (`undoLogHeadroom = 50`, chosen in the gap between the worst measured win at 50x headroom and the best measured loss at 23x). Verified across the full `N in {1e3,1e4,1e5,1e6} x k in {10,100,1000}` sweep: every measured win and loss now falls on the correct side of the threshold. See `tasks/lessons.md` #87.
- [x] Investigated `pkg/sampling/reservoir/rstree` for the same bug class (user-requested, since its README already drew a "mirrors Exact's undo-log" comparison) and found it does **not** share the bug: `RSTree` restores via an additive parent-pointer walk (`childSum +=/-=`, order-independent, no sort ever needed) rather than Exact's bottom-up recompute-from-children (which needs a sort to get dependency order right). Confirmed empirically: 1 allocs/op in every benchmarked N/k combination, smooth scaling, and the actual overnight comparison data shows identical B/op and allocs/op old-vs-new for every `RSTree` entry. Corrected both packages' READMEs, which had overclaimed the two packages' restore *mechanisms* as mirroring each other when only the high-level "destructive mutate, not concurrency-safe" framing actually does.
- [x] Investigated the `pkg/heavyhitter/sparserecovery.Query` allocation regression (0 -> 4 allocs/op, +300-470% in the comparison) and proved it a false positive: benchmarking the true pre-`7ad0983` baseline directly (via `git worktree`) reproduced the *identical* 4-alloc profile, meaning the `sync.Pool` fix changed nothing measurable - the apparent delta was a benchmark-log artifact (the same benchmark name is registered 3x per config in `turnstile_benchmarks_test.go`'s sketch-comparison loop, which the comparison tool's name-matching can pair inconsistently across two independently-generated logs). Per user direction, left the existing `sync.Pool`-based fix in place (a trial `sync.Mutex` alternative measured as a noise-level ~8% difference either way, not worth trading consistency with the other 5 types fixed by the same commit). See `tasks/lessons.md` #86.
- [x] Investigated the 2 `CountSketchHeap` Update allocation deltas (0 -> 1 allocs/op, via `countsketch.Point()`'s pooled scratch buffer, also from `7ad0983`) - unlike `SparseRecovery`, this did *not* reproduce as a clean false positive: re-running in isolation and under a full-suite-realistic load both showed 0 allocs/op every time, but the original overnight numbers (large, non-degenerate iteration counts on both sides) genuinely did record 1 alloc/op that run. Logged as an unreproducible, load/GC-timing-dependent fluke rather than claimed as either a confirmed regression or a proven non-issue - no action taken.
- [x] Noted but did not miscount as a real performance win: `ComparableHH_Update/Update_SparseRecovery_Integer_*`'s large (-20% to -62%) speedups are confounded by an in-range benchmark-parameter fix (`2e7cf77`, sizing that benchmark's `SparseRecovery` by `k` instead of `streamSize`) - same benchmark name, different actual structure size old vs. new, not a code-driven improvement from the performance round.
- [x] Re-ran just the affected `pkg/sampling/reservoir` benchmark block (not the full ~6 hour suite) and spliced it into `benchmarks_raw.log` in place, regenerating `benchmark_report.html` from the patched log.
- [x] Updated `pkg/sampling/reservoir/exact/README.md` (hybrid restore-strategy complexity and a new "Go Implementation Details" section) and `pkg/sampling/reservoir/rstree/README.md` (corrected the inter-package "mirrors" claim in both directions) to match.


