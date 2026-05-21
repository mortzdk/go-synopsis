# Task list

This file contains a list of tasks to be done. The tasks have a [ ] in front of 
them. Whenever a task is completed, the [] is replaced with a [x]. The tasks 
are put into different sections. First the "To Do" sections is tasks that are 
ready to be tackled. The "Active Tasks" section is tasks that are currently in 
progess. The "Completed Tasks" section is tasks that have been completed. 
Finally the "Future Tasks" section is tasks that are not ready to be tackled 
yet but are planned for future work.

## To Do

* [ ] FM Sketch implementation
* [ ] Reservoir HHH implementations

## Active Tasks



## Completed tasks 

* [x] Thesis Metric Verification (Recall, False Positives, Actual Errors)
  - [x] Implemented `TestHierarchicalThesisMetrics` in `hierarchical_test.go` verifying 100% Recall and 0 Actual Errors
  - [x] Implemented `TestHierarchicalConstantThesisMetrics` in `hierarchical_constant_test.go` verifying 100% Recall and 0 Actual Errors
  - [x] Swept all sketch backends (Count-Min, Count-Median), hashes (CarterWegman, MultiplyShift, Tabulation), and granularities (1, 2, 3)
  - [x] Confirmed mathematical correctness bounds under synthetic skewed data distribution


* [x] Theorem 10: Count-Median Sketch L1-Guarantee Optimization in HHH
  - [x] Integrated L1 parameter scaling directly in production code (`hierarchical.go` and `hierarchical_constant.go`)
  - [x] Detected Count-Median sketch via type-assertion inside HHH Init and scaled `epsilon` parameter to `math.Sqrt(epsilon)`
  - [x] Corrected query threshold computation to `phi - epsilon` to bypass incorrect scaled `L1Threshold`
  - [x] Confirmed all 100% standard and constant-space heavy hitter unit tests compile and pass perfectly
  - [x] Verified zero memory allocations (`0 B/op`) and dramatically standardized throughput times in sweeps
  - [x] Regenerated visual performance dashboard showcasing uniform scale results for both Count-Min and Count-Median

* [x] File and Directory Reorganization


* [x] Decouple Base and Branching Factor (k) in Sketch & Heavy Hitter Reporting
  * [x] Update `cmd/benchviz/main.go` to present Sketch `base` as strictly `Base (b)`
  * [x] Update `cmd/benchviz/main.go` to show HHH `base` (sketch base) and `k` (branching factor) separately
  * [x] Relabel HHH dropdowns, filters, and headers to show $k = 2^{granularity}$ (e.g. `k = 2`, `k = 4`, `k = 8`) and universe size (`uni`)
* [x] Introduce Real-World Universe Size HHH Benchmarks and Unit Tests
  * [x] Symmetrically refactor `hierarchical_test.go` Sweep 1 (universes 2^20, 2^22, 2^24, 2^26) and Sweep 2 (universe 2^26)
  * [x] Symmetrically refactor `hierarchical_constant_min_test.go` Sweep 1 (universes 2^20, 2^22, 2^24, 2^26) and Sweep 2 (universe 2^26)
  * [x] Symmetrically update Extensive Parameter unit tests to sweep large universes ($2^{20}$ and $2^{24}$), forcing sketch levels in dyadic trees
  * [x] Verify compilation and execution of the complete benchmark and test suites
  * [x] Re-run all workspace benchmarks and generate updated `benchmark_report.html`
* [x] Symmetrically expand hierarchical heavy hitter benchmarks across standard and constant-min algorithms
  * [x] Refactor `hierarchical_test.go` and `hierarchical_constant_min_test.go` benchmark helpers to accept dynamic parameters
  * [x] Implement matching 24-benchmark sweeps spanning universal hashes (CW2Uni, MS2Uni, Tabulation), operations (Update/Query), bases (2/4), and tight error parameter grids
  * [x] Verify clean compilation and zero-allocation execution paths across both HHH packages
  * [x] Regenerate full performance report logs containing 179 benchmarks and build the interactive HTML visualizer
* [x] Expose benchmark variables to reporting to compare algorithms with equal parameters
* [x] Redesign benchmark report to distinguish algorithms with detailed views, tab navigation, package overviews, and live parameters filtering

* [x] Refactor Hierarchical Constant-Min HHH to use `sketch.Sketch` with `Init` for approximate levels
  * [x] Use `Init(hash, base, epsilon, deltaLevel)` where `deltaLevel = alpha/k` (subcritical branching)
  * [x] Remove hash state switching (`SetBins`/`SetM`) — same width across all sketches
  * [x] Clean up struct: remove `alpha`, `w`, `hash`, `wSketch`, `mSketch`, `mApprox` fields
  * [x] All 30 extensive parameter grid tests pass (CountMin + CountMedian)
  * [x] Zero allocations maintained (`0 B/op`, `0 allocs/op`)
  * [x] Regenerated benchmark dashboard

* [x] Port `hierarchical_constant_min.go` implementation from C and generalize to any $k \ge 2$
* [x] Implement `hierarchical_constant_min_test.go` test suite (including invalid granularity and large granularity tests)
* [x] Verify implementation via package and full workspace test runs (`go test ./...`)
* [x] Regenerate visual benchmark dashboard to include new algorithm and 6 new benchmarks (CW2Uni, MS2Uni, Tabulation)
* [x] Propose and obtain approval for Implementation Plan
* [x] Remove `SetIteration(int64)` from `pkg/uhash/uhash.go` interface
* [x] Remove `SetIteration` from `pkg/uhash/README.md`
* [x] Refactor `pkg/uhash/carterwegman/carter_wegman.go`
* [x] Refactor `pkg/uhash/clhash/clhash.go`
* [x] Clean up tests in `pkg/uhash/clhash/clhash_test.go`
* [x] Refactor `pkg/uhash/multiplyshift/multiply_shift.go`
* [x] Clean up tests in `pkg/uhash/multiplyshift/multiply_shift_test.go`
* [x] Refactor `pkg/uhash/pmplus/pmplus.go`
* [x] Clean up tests in `pkg/uhash/pmplus/pmplus_test.go`
* [x] Refactor `pkg/uhash/poly1305/poly1305.go`
* [x] Clean up tests in `pkg/uhash/poly1305/poly1305_test.go`
* [x] Refactor `pkg/uhash/tabulation/tabulation.go`
* [x] Clean up tests in `pkg/uhash/tabulation/tabulation_test.go`
* [x] Refactor `pkg/uhash/zobrist/zobrist.go`
* [x] Clean up tests in `pkg/uhash/zobrist/zobrist_test.go`
* [x] Refactor `pkg/sketch/countmin/count_min_sketch.go`
* [x] Refactor `pkg/sketch/countmedian/count_median_sketch.go`
* [x] Run `go test ./...` and verify all tests pass
* [x] Re-build benchmark visualizations and verify code correctness

* [x] Add README.md for `pkg/collection/queue`
* [x] Add README.md for `pkg/heavyhitter`
* [x] Add README.md for `pkg/heavyhitter/hierarchical`
* [x] Add README.md for `pkg/median`
* [x] Add README.md for `pkg/sketch`
* [x] Add README.md for `pkg/sketch/countmedian`
* [x] Add README.md for `pkg/sketch/countmin`
* [x] Add README.md for `pkg/uhash`
* [x] Add README.md for `pkg/uhash/carterwegman`
* [x] Add README.md for `pkg/uhash/clhash`
* [x] Add README.md for `pkg/uhash/multiplyshift`
* [x] Add README.md for `pkg/uhash/pmplus`
* [x] Add README.md for `pkg/uhash/poly1305`
* [x] Add README.md for `pkg/uhash/tabulation`
* [x] Add README.md for `pkg/uhash/zobrist`

* [x] Move median into its own package
* [x] Verify the median algorithms against each other. That is write a test with a large dataset of random integers and compare the median output of the algorithms.
* [x] Add the different uhashes to the TestCountMedianSketch* functions
* [x] Fix Count-Median OOM Benchmarks
  * [x] Update epsilon parameter to 0.03125 in count_median_sketch_test.go benchmarks
* [x] Fix bytevector shift and range bugs
  * [x] Left-align inputs in `setUint`
  * [x] Fix 16-bit shift logic in `setRange`
  * [x] Fix middle bytes copy index in `setRange`
  * [x] Fix last byte index copy in `setRange`
  * [x] Run `go test ./pkg/bitvector/bytevector/...` to verify all tests pass
* [x] Build Benchmark Visualization Tool
  * [x] Create `cmd/benchviz/main.go` benchmark runner and parser
  * [x] Write interactive `benchmark_report.html` template with premium aesthetics
  * [x] Generate HTML report and verify performance graphs
* [x] Add benchmarks for sketches using the newly introduced universal hashes.

## Future tasks

### Bitmap
* [ ] Add roaring bitmap

### Sketches
* [ ] Add FM Sketch implementation

### Frequency and range queries
* [ ] Add Wavelet tree implementation

### Sampling
* [ ] Add different Reservoir Sampling algorithms
* [ ] Add different Weigthed Sampling algorithms

### Heavy Hitters
* [ ] Add k-tree heavy hitters algorithm
* [ ] Add constant heavy hitters algorithm

### Filters
* [ ] Add Bloom Filter implementation
* [ ] Add Cuckoo Filter implementation
* [ ] Add Quotient Filter implementation

### Cardinality
* [ ] Add HyperLogLog implementation

## Review (May 21, 2026)

We successfully implemented the **L1-guarantee optimization from Theorem 10** of the thesis directly in the production source code of both standard and constant-space hierarchical heavy hitters. We also standardized the entire benchmark suite and rebuilt the performance visualization dashboard (`benchmark_report.html`).

### Key Outcomes
1. **Theorem 10 Production Integration**: Symmetrically integrated L1 scaling in `hierarchical.go` and `hierarchical_constant.go`. If the HHH factory returns a `*countmedian.Sketch`, the `Init` function scales $\epsilon$ to $\sqrt{\epsilon}$. This aligns the internal width of the Count-Median sketch perfectly with the Count-Min sketch.
2. **Correct Thresholding**: Bypassed the incorrect scaled `s.L1Threshold(phi)` bound and manually evaluated queries using `phi - epsilon`, preserving the original academic error guarantees.
3. **Correctness Verification**: Verified that all standard and constant-space heavy hitter unit tests compile and pass perfectly across different hashes, granularities, and large universes.
4. **Performance Boost**: Verified that Count-Median HHH update operations now run at speeds highly comparable to Count-Min, resolving the severe slowdown issue.
5. **Zero dynamic memory allocation** (`0 B/op` and `0 allocs/op`) is strictly maintained across all `Update` loops in both HHH implementations.
6. **Premium Analytics Dashboard**: Executed the complete suite of **491 benchmark records** and rebuilt the visualizer dashboard (`benchmark_report.html`) to showcase comparative analytics, standardizing scaling curves and metrics.


## Review (May 20, 2026)

We successfully implemented the Hierarchical Constant-Min Heavy Hitters algorithm under `pkg/heavyhitter/hierarchical-constant-min`, generalizing its analytical bounds to support any branching factor $k \ge 2$ ($granularity \ge 1$).

### Key Outcomes
1. **Generalized Bounds**:
   - Counter Width: $w = \lceil 2k / \epsilon \rceil$ based on subcritical branching processes ($\mu \le 0.5$).
   - Verification Sketch Failure: $\delta' = \frac{\delta^2 \cdot \phi}{4 k^2}$ based on the union bound over expected candidate leaves.
2. **Zero-Allocation Pipeline**: Tested and confirmed zero dynamic memory allocation (`0 B/op`) in `Update` and `Query` loops.
3. **Comprehensive Tests**: Verified correct candidate tracking, edge case handling (error on `granularity = 0`), and functionality across larger granularities ($granularity = 2$ yielding branching factor $k = 4$).
4. **Performance Dashboard**: Generated the interactive dashboard `benchmark_report.html` incorporating 137 benchmarks across the workspace, highlighting the efficiency of the new HHH algorithms under different universal hashing backends.

