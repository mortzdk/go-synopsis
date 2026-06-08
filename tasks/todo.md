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
| **Select (BV_RRR)** | **84.11 ns/op** | N/A | **132.90 ns/op** | N/A |



