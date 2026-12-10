# Synopsis Project Guidelines

This document defines the architecture, conventions, and workflows for the Synopsis project. All contributors (human and agentic) must adhere to these standards to maintain the project's technical integrity and performance.

## Core Philosophy

Synopsis is a high-performance library for streaming algorithms and probabilistic data structures. Every implementation must be grounded in academic research and optimized for execution speed and memory efficiency.

## Engineering Standards

### 1. Research-First Implementation
- Every new algorithm or hash function **must** be linked to its original research paper.
- Store relevant papers locally in the `papers/` directory for reference, but do not commit the PDF unless we hold the rights to redistribute it (e.g. we're a co-author, or it's published under a license like CC BY that permits it, listed in `.gitignore`'s exceptions). This repo is public, and most publisher/arXiv-without-CC papers are not ours to redistribute. Link the paper at its original source in `papers/REFERENCES.md` regardless — every entry needs a real **Paper** link whether or not its PDF is committed.
- Update `papers/REFERENCES.md` with every new addition, including the paper title, authors, year, and a brief note on its universality or error bounds.

### 2. Performance & Memory
- **Fixed-Point Sampling**: Prefer fixed-point uint64 arithmetic over Float64 for high-frequency sampling (Alias methods).
- **Safe Power-of-Two Path**: When optimizing hashing for power-of-two widths, always provide a standard modulo fallback for arbitrary theoretical widths to prevent panics.
- **Allocation-Free Hot Paths**: Methods called in loops (e.g., `Update`, `Point`, `Hash`, `Sign`) should avoid allocations. Use pre-allocated buffers in structs where necessary.
- **Hardware Acceleration**: Prefer assembly (`.s` files) for hardware-specific optimizations (like `PCLMULQDQ` for CLHASH) but always provide a `!nosasm` or generic Go fallback.
- **Inline Optimization**: Keep small helper functions simple to encourage the Go compiler to inline them.

### 3. Interface Consistency
- **Generic Foundation**: Use Go 1.25 generics to eliminate interface boxing in performance-critical collections.
- All hash functions **must** implement the `uhash.Uhash` interface.
- All frequency estimation algorithms **must** implement the `frequency.Query` interface. Sketch-based algorithms that support error-bound initialization additionally implement `frequency.Sketch` (which embeds `Query`).
- All samplers **must** implement the `solitaire.Sampler` interface.
- All bitmap implementations **must** implement the `bitmap.Bitmap` interface, and those supporting queries must additionally implement `bitmap.RankSelectBitmap`.
- All cardinality estimators **must** implement the `cardinality.Estimator` interface.
- **Bitvector Exporters for Bitmaps**: All bitmap implementations backed by contiguous bit representations (like `DenseBitmap` or `WAHBitmap`) **should** expose their underlying representation through `Bitvector() bitvector.Bitvector` to support external static rank-select index structures (like `Rank9` or `Clark`).
- **Interface Layering**: Separate execution contracts from configuration contracts. `Query` covers the hot-path methods (`Update`, `Point`, `RangeSum`, `Reset`, `Space`). `Sketch` extends it with initialization and dimension accessors (`Init`, `InitFixed`, `Depth`, `Width`, `Epsilon`, `Delta`, `Base`). Paper-native structures like Spectral Bloom Filters and WavingSketch implement `Query` directly without mimicking sketch initialization APIs.
- **Generics for Performance**: Use Go generics (`[T any]`, `[T cmp.Ordered]`) for high-performance collections and selection algorithms to eliminate `interface{}` boxing and runtime type assertion overhead. This is the primary mechanism for achieving high throughput in reusable structures.
- **Randomness Decoupling**: Components that require randomness should not instantiate their own RNG. Instead, they **must** take a `urand.Source` interface in their `New()` constructor. This allows for high-performance bitwise generators (Xorshift), hardware acceleration (RDRAND), or predictable seed injection for testing.
- **Single-Phase Constructors**: Prefer single-phase, robust constructors `New(...)` that completely initialize structures, handle dependency injections, perform thorough validation of constraints, and return an initialized pointer and error. Avoid two-step `New() + Init(...)` patterns to prevent partially-initialized unsafe states.
- **Stream Model Declarations**: Explicitly document and differentiate between stream models. Hierarchical Heavy Hitter structures and SparseRecovery support the **Turnstile Model** (additions and deletions). Flat trackers (`SpaceSaving`, `MisraGries`, `LossyCounting`, `SketchHeap`) support the **Cash Register Model** (non-negative updates only). Frequency estimation sketches and filters vary: Count-Sketch, SBF, Count-Min, and Count-Median all support the **(strict) Turnstile Model** — decrements are allowed as long as every item's true frequency stays non-negative at all times; their proven error bounds do not require Cash-Register-only (increment-only) streams. Decrementing an item below its true zero point violates that precondition and is a caller error the sketch cannot detect, since it holds no per-item state to validate against.

### 4. Universality & Error Bounds
- The `Universal()` method must return the constant $c$ such that collision probability $P \le c/m$.
- Strictly follow the library's convention for $c$:
    - $c = 1.0$ for strictly universal or $k$-independent families ($k \ge 2$).
    - $c > 1.0$ for almost-universal families based on their specific proofs.

## Testing & Validation

### 1. Statistical Testing
- Every hash function must pass distribution tests (uniformity) for both `Hash` and `Sign` outputs.
- Test with at least $10^7$ runs to ensure `EPSILON` bounds are met.

### 3. Benchmark Integration
- Every new feature must include benchmarks.
- Use `make report` to generate the visual dashboard and verify performance improvements.
- For frequency estimation algorithms, add benchmarks for both `Update` and `Point` queries using the **single best hash engine** (`carterwegman.New2UniP2(mwc.New(seed))`). Do not sweep all hash families in frequency estimation benchmarks.
- Point query benchmarks must fully load the structure (e.g., 100K updates) before timing, and report **AAE** (Average Absolute Error) and **ARE** (Average Relative Error) via `b.ReportMetric`.
- For heavy hitter benchmarks, report **Recall**, **FP Rate**, and **Actual Errors** (items below the `(φ−ε)N` threshold) via `b.ReportMetric`.
- Include "Fixed" size benchmarks to measure raw algorithm performance independent of initialization overhead.
- **Balanced Benchmark Loops**: Divide benchmark suites based on complexity:
  - Use traditional loops `for i := 0; i < b.N; i++` for low-level, high-frequency packages (`pkg/urand`, `pkg/uhash`, `pkg/bitvector`) to ensure full compiler inlining, instruction registers alignment, and absolute nanosecond precision.
  - Use modern range-over-func iterators `for i := 0; b.Loop(); i++` for high-setup packages (`pkg/heavyhitter`, `pkg/frequency`, `pkg/sampling`) to execute dataset loading and matrix allocations exactly once, eliminating scaling calibration overhead.

### 3. Proof of Correctness
- Sketch tests must verify that theoretical error bounds ($\epsilon, \delta$) hold across multiple runs with different seeds.
- **HHH-Constant Bound Rules**: Enforce the theoretical subcritical branching requirement boundary:
  $$\delta_{\text{level}} = \frac{0.5}{k}$$
  for all internal approximate level tree sketches. This ensures the optimal minimal-depth configuration ($d=2$ for $k=2$), preserving cache locality and throughput.

### 4. Modern Toolchain
- **Static Analysis**: The project uses `staticcheck` for linting. All code must pass `staticcheck ./...` before being merged. Avoid legacy tools like `golint` that do not support modern Go features.
- **Error Formatting**: Error strings must be lowercased and not end with punctuation (ST1005).
- **Modern PRNG**: Avoid deprecated global functions like `rand.Seed`. Use local `rand.New(rand.NewSource(seed))` instances for thread-safety and predictability.

## Workflow

1. **Research**: Find and read the paper. Add it to `papers/`.
2. **Design**: Draft the Go struct and interface implementation plan.
3. **Implement**: Prioritize performance and memory safety (`unsafe` is permitted for performance-critical indexing if guarded).
4. **Optimize**: Run profiles (`pprof`) and benchmarks to identify and resolve bottlenecks.
5. **Document**: Update `README.md` and `papers/REFERENCES.md`.
6. **Task Management**: Update `tasks/todo.md` and record any lessons in `tasks/lessons.md`.

