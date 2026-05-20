# Task list

This file contains a list of tasks to be done. The tasks have a [ ] in front of 
them. Whenever a task is completed, the [] is replaced with a [x]. The tasks 
are put into different sections. First the "To Do" sections is tasks that are 
ready to be tackled. The "Active Tasks" section is tasks that are currently in 
progess. The "Completed Tasks" section is tasks that have been completed. 
Finally the "Future Tasks" section is tasks that are not ready to be tackled 
yet but are planned for future work.

## To Do


## Active Tasks


## Completed tasks 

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

### Sketches
* [ ] Add FM Sketch implementation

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

## Review (May 20, 2026)

We successfully implemented the Hierarchical Constant-Min Heavy Hitters algorithm under `pkg/heavyhitter/hierarchical-constant-min`, generalizing its analytical bounds to support any branching factor $k \ge 2$ ($granularity \ge 1$).

### Key Outcomes
1. **Generalized Bounds**:
   - Counter Width: $w = \lceil 2k / \epsilon \rceil$ based on subcritical branching processes ($\mu \le 0.5$).
   - Verification Sketch Failure: $\delta' = \frac{\delta^2 \cdot \phi}{4 k^2}$ based on the union bound over expected candidate leaves.
2. **Zero-Allocation Pipeline**: Tested and confirmed zero dynamic memory allocation (`0 B/op`) in `Update` and `Query` loops.
3. **Comprehensive Tests**: Verified correct candidate tracking, edge case handling (error on `granularity = 0`), and functionality across larger granularities ($granularity = 2$ yielding branching factor $k = 4$).
4. **Performance Dashboard**: Generated the interactive dashboard `benchmark_report.html` incorporating 137 benchmarks across the workspace, highlighting the efficiency of the new HHH algorithms under different universal hashing backends.

