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
* [ ] Implement Wavelet Trees for large-alphabet Rank/Select queries

## Active Tasks



## Completed tasks 

* [x] Refactor `urand` and `solitaire` packages for modularity and standardized API
  - [x] Moved `MWC`, `Xorshift`, `Hardware (RDRAND)`, and `GoRand` into dedicated subpackages in `pkg/urand`
  - [x] Refactored nine sampling algorithms into specialized subpackages in `pkg/sampling/solitaire`
  - [x] Standardized all constructors to `New(...)` naming convention
  - [x] Injected `urand.Source` interface into all `uhash` and `solitaire` components to decouple randomness
  - [x] Updated all call sites in `heavyhitter`, `sketch`, and tests to support source injection

* [x] Empirical Validation of Randomness and Sampling
  - [x] Implemented Chi-square goodness-of-fit tests for all RNGs with $10^7$ iterations
  - [x] Verified bitwise uniformity for Custom RNGs (Xorshift, MWC)
  - [x] Expanded `solitaire` tests to include large datasets (10,000 weights) and diverse distributions (Uniform, Skewed, Zipf, Sparse)
  - [x] Verified statistical accuracy of all samplers with 1M iterations per test case

* [x] Thesis Metric Verification (Recall, False Positives, Actual Errors)
...
* [x] Theorem 10: Count-Median Sketch L1-Guarantee Optimization in HHH
...
* [x] File and Directory Reorganization
...
* [x] Decouple Base and Branching Factor (k) in Sketch & Heavy Hitter Reporting
...
* [x] Introduce Real-World Universe Size HHH Benchmarks and Unit Tests
...
* [x] Symmetrically expand hierarchical heavy hitter benchmarks across standard and constant-min algorithms
...
* [x] Expose benchmark variables to reporting to compare algorithms with equal parameters
...
* [x] Redesign benchmark report to distinguish algorithms with detailed views, tab navigation, package overviews, and live parameters filtering
...
* [x] Refactor Hierarchical Constant-Min HHH to use `sketch.Sketch` with `Init` for approximate levels
...
* [x] Port `hierarchical_constant_min.go` implementation from C and generalize to any $k \ge 2$
...
* [x] Implement `hierarchical_constant_min_test.go` test suite (including invalid granularity and large granularity tests)
...
* [x] Verify implementation via package and full workspace test runs (`go test ./...`)
...
* [x] Regenerate visual benchmark dashboard to include new algorithm and 6 new benchmarks (CW2Uni, MS2Uni, Tabulation)
...
* [x] Propose and obtain approval for Implementation Plan
...
* [x] Remove `SetIteration(int64)` from `pkg/uhash/uhash.go` interface
...
* [x] Remove `SetIteration` from `pkg/uhash/README.md`
...
* [x] Refactor `pkg/uhash/carterwegman/carter_wegman.go`
...
* [x] Refactor `pkg/uhash/clhash/clhash.go`
...
* [x] Clean up tests in `pkg/uhash/clhash/clhash_test.go`
...
* [x] Refactor `pkg/uhash/multiplyshift/multiply_shift.go`
...
* [x] Clean up tests in `pkg/uhash/multiplyshift/multiply_shift_test.go`
...
* [x] Refactor `pkg/uhash/pmplus/pmplus.go`
...
* [x] Clean up tests in `pkg/uhash/pmplus/pmplus_test.go`
...
* [x] Refactor `pkg/uhash/poly1305/poly1305.go`
...
* [x] Clean up tests in `pkg/uhash/poly1305/poly1305_test.go`
...
* [x] Refactor `pkg/uhash/tabulation/tabulation.go`
...
* [x] Clean up tests in `pkg/uhash/tabulation/tabulation_test.go`
...
* [x] Refactor `pkg/uhash/zobrist/zobrist.go`
...
* [x] Clean up tests in `pkg/uhash/zobrist/zobrist_test.go`
...
* [x] Refactor `pkg/sketch/countmin/count_min_sketch.go`
...
* [x] Refactor `pkg/sketch/countmedian/count_median_sketch.go`
...
* [x] Run `go test ./...` and verify all tests pass
...
* [x] Re-build benchmark visualizations and verify code correctness
...
* [x] Add README.md for `pkg/collection/queue`
...
* [x] Add README.md for `pkg/heavyhitter`
...
* [x] Add README.md for `pkg/heavyhitter/hierarchical`
...
* [x] Add README.md for `pkg/median`
...
* [x] Add README.md for `pkg/sketch`
...
* [x] Add README.md for `pkg/sketch/countmedian`
...
* [x] Add README.md for `pkg/sketch/countmin`
...
* [x] Add README.md for `pkg/uhash`
...
* [x] Add README.md for `pkg/uhash/carterwegman`
...
* [x] Add README.md for `pkg/uhash/clhash`
...
* [x] Add README.md for `pkg/uhash/multiplyshift`
...
* [x] Add README.md for `pkg/uhash/pmplus`
...
* [x] Add README.md for `pkg/uhash/poly1305`
...
* [x] Add README.md for `pkg/uhash/tabulation`
...
* [x] Add README.md for `pkg/uhash/zobrist`
...
* [x] Move median into its own package
...
* [x] Verify the median algorithms against each other. That is write a test with a large dataset of random integers and compare the median output of the algorithms.
...
* [x] Add the different uhashes to the TestCountMedianSketch* functions
...
* [x] Fix Count-Median OOM Benchmarks
...
* [x] Fix bytevector shift and range bugs
...
* [x] Build Benchmark Visualization Tool
...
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

## Review (May 22, 2026)

We successfully refactored the randomness and sampling layer of the Synopsis library, transitioning to a fully decoupled, interface-based architecture with production-grade statistical verification.

### Key Outcomes
1. **Source Decoupling**: Refactored all `uhash` and `solitaire` components to take `urand.Source` in their constructors. This allows switching between standard library, high-performance bitwise (Xorshift, MWC), and hardware (RDRAND) entropy sources without modifying implementation code.
2. **Modular RNG Architecture**: Moved all random number generators and sampling algorithms into specialized subpackages with a standardized `New()` constructor pattern.
3. **Statistical Integrity**: Verified all custom RNGs using Chi-square goodness-of-fit ($10^7$ iterations) and bitwise uniformity tests. All generators meet industrial randomness standards for universal hashing.
4. **Large-Scale Sampling Verification**: Verified the correctness of all nine discrete sampling algorithms against 1M-iteration test runs with 10,000 weights across diverse distribution shapes (Uniform, Zipf, Skewed, Sparse).
5. **API Standardization**: Cleaned up the public API by removing redundant implementation names from constructors (e.g., `xorshift.New` instead of `xorshift.NewXorshift`), aligning with Go's idiomatic package-based naming.
6. **Performance maintained**: Confirmed that `FiveTable` and `Walkers` remain the fastest exact samplers, while `Xorshift` provides a ~2x speedup over `math/rand` for bitwise operations.

## Review (May 21, 2026)
...
