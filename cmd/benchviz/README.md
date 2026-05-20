# benchviz

`benchviz` is a high-performance benchmarking runner and visual dashboard generator for the Synopsis library. It runs the Synopsis benchmark suites, parses the raw benchmark output, and compiles a comprehensive, premium-aesthetic HTML dashboard report.

## Features

- **Automated Execution**: Automatically runs `go test -bench` with precise memory allocation profiling across the entire Synopsis library.
- **Microsecond Resolution Parsing**: Parses standard Go benchmark output, extracting exact operations per second (`ops/sec`), speed in nanoseconds per operation (`ns/op`), memory consumption in bytes (`B/op`), and allocations (`allocs/op`).
- **Harmonious Visual Dashboard**: Generates a self-contained, fully responsive HTML dashboard (`benchmark_report.html`) containing:
  - Harmonious TailwindCSS styling and smooth CSS transitions.
  - Interactive Chart.js charts comparing throughput, latency, and memory footprints between different universal hashing engines and sketches.
  - Fully filterable and searchable tabular benchmark data.
  - Device-agnostic design (perfectly responsive on mobile, tablet, and desktop).

## Usage

To execute the benchmarking suite and regenerate the visual report, run the following from the root directory:

```bash
go run cmd/benchviz/main.go
```

The resulting interactive report will be saved at:
```
./benchmark_report.html
```

You can open this file directly in any modern web browser to view the benchmark comparison charts.
