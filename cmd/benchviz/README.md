# benchviz

`benchviz` is a benchmark log parser and interactive visual dashboard generator for the Synopsis library. It parses raw Go benchmark output and compiles a comprehensive, premium-aesthetic HTML report for side-by-side algorithm comparison.

## Features

- **Log-Based Parsing**: Reads raw `go test -bench` output from a log file (no live test execution). Supports all Synopsis benchmark categories.
- **Microsecond Resolution**: Extracts `ns/op`, `ops/sec`, `B/op`, `allocs/op`, and custom reported metrics (AAE, ARE, Space, Recall, FP Rate, Actual Errors).
- **Interactive HTML Dashboard** (`benchmark_report.html`): A fully self-contained, single-file report with:
  - Premium dark-mode design with Chart.js visualizations
  - MathJax-rendered LaTeX for theoretical bounds
  - Tabbed navigation across 16 functional views
  - Live parameter filtering (ε, δ, base, distribution, algorithm type)
  - Responsive layout (mobile, tablet, desktop)

## Dashboard Views

| View | Package | Description |
|------|---------|-------------|
| **Global Overview** | all | Fastest algorithm scorecard per package, latency and allocation bar charts |
| **Hash Engines** | `uhash` | Throughput and latency comparison across all universal hash families, including Tabulation and Twisted Tabulation |
| **Frequency Estimation** | `frequency` | Count-Min, Count-Min (Conservative Update), Count-Sketch, Count-Median, SBF, and WavingSketch — throughput, latency, space, AAE, and ARE |
| **Turn-stile Heavy Hitters** | `heavyhitter` | Standard HHH, Constant HHH, Group Testing, Sparse Recovery — Update/Query throughput, latency, space, recall, FP rate, actual errors |
| **Cash Register Heavy Hitters** | `heavyhitter` | Space Saving, Misra-Gries, Lossy Counting, HeavyKeeper, SketchHeap variants — comparable benchmarks |
| **Median Search** | `median` | Selection algorithm comparison (QuickSelect, Floyd-Rivest, Wirth, Median-of-Medians/BFPRT) |
| **Collections** | `collection` | Queue and list throughput |
| **Bit Manipulation** | `bitvector` | Rank, Select, bitvector throughput, latency, space |
| **Bitmaps** | `bitmap` | Dense, Sparse, WAH, EWAH, and Roaring bitmaps — Add, Contains, Union, Intersection, Rank, Select, ForEach |
| **Discrete Sampling** | `sampling` | Solitaire sampling algorithms (Alias, GuideTable, etc.) across distributions |
| **Subset Sampling** | `sampling/subset` | Independent/Bernoulli-trial subset sampling (Linear, Binary, SSS, USS, Poisson) |
| **Reservoir Sampling** | `sampling/reservoir` | Fixed-size offline sampling (Exact, RSTree, Efraimidis, Chao, Systematic) |
| **Online Reservoir (Unweighted/Weighted)** | `sampling/reservoir` | Streaming reservoir sampling (Algorithm R/L/Z, A-Res, A-Chao, VarOpt) |
| **Cardinality Estimation** | `cardinality` | HyperLogLog, HyperLogLog++, LinearCounting, HyperBitBit, FM Sketch, LogLog, AdaptiveCounting, MinCount |
| **Randomness** | `urand` | PRNG/hardware generator throughput (Uint64, Float64) |
| **Raw Log** | all | Unfiltered, sortable table of every parsed benchmark record |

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

### Run just one package, instead of the full sweep

`-pkg` scopes a live run to one or more package paths (comma-separated),
skipping the full `./pkg` discovery:

```bash
./bin/benchviz -pkg ./pkg/frequency/countmin
# or via make:
make bench-pkg PKG=./pkg/frequency/countmin
```

### Compare two runs (e.g. before/after a change)

There is no live tracking of "before" state - you capture it yourself as a
log file, make your change, capture "after" as a second log file, then diff
them:

```bash
# before your change
./bin/benchviz -pkg ./pkg/frequency/countmin -count 10 -out /dev/null
mv benchmarks_raw.log before.log

# make your change, then:
./bin/benchviz -pkg ./pkg/frequency/countmin -count 10 -out /dev/null
mv benchmarks_raw.log after.log

./bin/benchviz -old before.log -new after.log
# or via make:
make bench-compare OLD=before.log NEW=after.log
```

`-count` (passed through to `go test -count`) repeats each benchmark that
many times; use at least 5 if you want the comparison's significance check to
mean anything - with `-count=1` (the default) there is no variance to compare
against, and every row is reported as "single sample, no significance check"
rather than a false claim of confidence.

The comparison is a simple z-score-style check (the gap between the two
means against their combined standard error, flagged significant at `|z| >=
2`, roughly a 95% two-sided threshold under a normal approximation) - it is
deliberately dependency-free rather than a full Mann-Whitney/t-test like
`golang.org/x/perf/benchstat` uses, but is enough to separate real
regressions from machine noise when run with a reasonable `-count`.
`-threshold` (default 5.0) sets the minimum `|%% change|` before a row counts
towards the "N exceed threshold" summary line.

## Supported Benchmark Prefixes

| Prefix | View |
|--------|------|
| `BenchmarkSketch/`, `BenchmarkFrequencyEstimation/` | Frequency Estimation |
| `BenchmarkTurnstileHH/` | Turn-stile Heavy Hitters |
| `BenchmarkComparableHH_*/` | Cash Register Heavy Hitters |
| `BenchmarkHash*/`, `BenchmarkGen*/`, `BenchmarkSign*/` | Hash Engines |
| `BenchmarkMedian*/`, `BenchmarkWirth*/`, `BenchmarkQS*/`, `BenchmarkSort*/`, `BenchmarkFloydRivest*/` | Median Search |
| `BenchmarkRank*/`, `BenchmarkSelect*/` | Bit Manipulation |
| `BenchmarkAdd/`, `BenchmarkContains/`, `BenchmarkUnion/`, `BenchmarkIntersection/`, `BenchmarkForEach/` | Bitmaps |
| `BenchmarkSolitaire*/`, `BenchmarkLargeDistributions*/`, `BenchmarkSamplers*/` | Discrete Sampling |
| `BenchmarkSubsetSampling/` | Subset Sampling |
| `BenchmarkReservoirSampling/`, `BenchmarkOnlineReservoirSampling/` | Reservoir / Online Reservoir Sampling |
| `BenchmarkCardinalityEstimation/` | Cardinality Estimation |
| `BenchmarkQueue*/`, `BenchmarkList*/` | Collections |

## Build

```bash
go build -o bin/benchviz ./cmd/benchviz/
```
