# benchviz

`benchviz` is a benchmark log parser and interactive visual dashboard generator for the Synopsis library. It parses raw Go benchmark output and compiles a comprehensive, premium-aesthetic HTML report for side-by-side algorithm comparison.

## Features

- **Log-Based Parsing**: Reads raw `go test -bench` output from a log file (no live test execution). Supports all Synopsis benchmark categories.
- **Microsecond Resolution**: Extracts `ns/op`, `ops/sec`, `B/op`, `allocs/op`, and custom reported metrics (AAE, ARE, Space, Recall, FP Rate, Actual Errors).
- **Interactive HTML Dashboard** (`benchmark_report.html`): A fully self-contained, single-file report with:
  - Premium dark-mode design with Chart.js visualizations
  - MathJax-rendered LaTeX for theoretical bounds
  - Tabbed navigation across 8 functional views
  - Live parameter filtering (ε, δ, base, distribution, algorithm type)
  - Responsive layout (mobile, tablet, desktop)

## Dashboard Views

| View | Package | Description |
|------|---------|-------------|
| **Global Overview** | all | Fastest algorithm scorecard per package, latency and allocation bar charts |
| **Hash Engines** | `uhash` | Throughput and latency comparison across all universal hash families |
| **Frequency Estimation** | `frequencyestimation` | Count-Min, Count-Sketch, Count-Median, SBF, and WavingSketch — throughput, latency, space, AAE, and ARE |
| **Turn-stile Heavy Hitters** | `heavyhitter` | Standard HHH, Constant HHH, Group Testing, Sparse Recovery — Update/Query throughput, latency, space, recall, FP rate, actual errors |
| **Cash Register Heavy Hitters** | `heavyhitter` | Space Saving, Misra-Gries, Lossy Counting, SketchHeap — comparable benchmarks |
| **Median Search** | `median` | Selection algorithm comparison (QuickSelect, Floyd-Rivest, Wirth) |
| **Collections** | `collection` | Queue and list throughput |
| **Bit Manipulation** | `bitvector` | Rank, Select, bitvector throughput, latency, space |
| **Discrete Sampling** | `sampling` | Solitaire sampling algorithms (Alias, GuideTable, etc.) across distributions |

## Precision Metrics

The Frequency Estimation view includes two dedicated precision charts derived from `_Point` benchmarks loaded with 100,000 items:

- **AAE (Average Absolute Error)**: mean `|estimate - trueFreq|` across all unique items
- **ARE (Average Relative Error)**: mean `|estimate - trueFreq| / trueFreq` across all unique items

These are reported via `testing.B.ReportMetric` in benchmark output and parsed as `AAE`/`ARE` tokens.

## Empirical Correctness Metrics

Heavy hitter benchmarks report three empirical metrics via `testing.B.ReportMetric`:

- **Recall**: fraction of true heavy hitters (frequency ≥ φN) returned by Query
- **FP (False Positive Rate)**: fraction of returned items that are not true heavy hitters
- **ActualErr**: number of returned items whose true frequency is strictly below the theoretical `(φ − ε)N` threshold

These columns appear in the Turn-stile Heavy Hitters and Cash Register Heavy Hitters detail tables.

## Usage

### Parse a log file and generate the report

```bash
./bin/benchviz -file benchmarks_raw.log -out benchmark_report.html
```

Or via the Makefile:

```bash
make report
```

### Run benchmarks and generate the report in one step

```bash
go test -bench=. -benchmem ./pkg/... > benchmarks_raw.log
./bin/benchviz -file benchmarks_raw.log
```

## Supported Benchmark Prefixes

| Prefix | View |
|--------|------|
| `BenchmarkSketch/` | Frequency Estimation |
| `BenchmarkTurnstileHH/` | Turn-stile Heavy Hitters |
| `BenchmarkComparableHH_*/` | Cash Register Heavy Hitters |
| `BenchmarkHash*/` | Hash Engines |
| `BenchmarkMedian*/` | Median Search |
| `BenchmarkRank*/`, `BenchmarkSelect*/` | Bit Manipulation |
| `BenchmarkSolitaire*/`, `BenchmarkLargeDistributions*/` | Discrete Sampling |
| `BenchmarkQueue*/`, `BenchmarkList*/` | Collections |

## Build

```bash
go build -o bin/benchviz ./cmd/benchviz/
```
