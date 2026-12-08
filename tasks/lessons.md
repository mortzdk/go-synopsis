# Lessons Learned

This file records technical insights, pitfalls, and patterns discovered during development to prevent regression and improve future implementation speed.

## Go Language & Runtime

### 1. 64-bit Constant Overflows
- **Problem**: Large hex constants like `0x9E3779B97F4A7C15` (the golden ratio constant) are untyped and can overflow `int64` if not handled correctly.
- **Lesson**: Use bitwise complement of the negative value (e.g., `^-0x61C8864680B583EB`) or explicit `uint64` casting to represent these constants safely without compilation errors on different architectures.

### 2. Assembly Build Tags
- **Problem**: Go assembly files (`.s`) are included in all builds by default unless restricted. If a Go fallback file has the same function name, the linker will error with "defined in both Go and assembly".
- **Lesson**: **ALWAYS** add build tags to the top of `.s` files (e.g., `//go:build amd64 && !nosasm`) if you are providing a pure Go fallback.

### 3. Nil Pointer Dereference in Lazy Init
- **Problem**: When a struct field (like `rng *rand.Rand`) is initialized in a `New()` function that calls a `Seed()` method, ensure the method handles the case where the field is still nil.
- **Lesson**: Check for nil and initialize lazily in methods that might be called during the constructor's execution.

## Streaming Algorithms & Hashing

### 4. Independence in Multi-Row Sketches
- **Problem**: In Tabulation Hashing, ignoring the `data` parameter in `Hash()` caused all rows of a sketch (Count-Min/Count-Median) to use the exact same hash function.
- **Lesson**: The `data` parameter in the `Uhash` interface exists to provide the unique "random function" instance for that specific row. Ignoring it violates the independence required for $1-\delta$ confidence guarantees.

### 5. Allocation-Free Hot Paths
- **Problem**: Frequent allocations in `Update` or `Hash` (like `make([]byte, 8)`) significantly degrade performance in streaming contexts.
- **Lesson**: Use pre-allocated buffers in the struct (e.g., `buf []byte`) or stack-allocated arrays where possible. Pre-serialize hashing parameters during `Init` to avoid repeat work in the `Update` loop.

### 6. Universality Constant (c)
- **Insight**: The library uses $c$ as the multiplier in the collision bound $P \le c/m$. 
- **Rule**: Standard $k$-independent families ($k \ge 2$) have $c=1.0$. Heuristic or almost-universal hashes must be carefully evaluated against their specific proofs before assigning this value.

### 7. Sketch Init vs InitFixed for Hierarchical Algorithms
- **Problem**: Using `InitFixed(hash, base, w, 1)` with depth=1 for intermediate levels fails for Count-Median because its `InitFixed` back-computes delta from depth, and depth=1 always yields delta > 0.5 (rejected by bounds validation).
- **Lesson**: Use `Init(hash, base, epsilon, delta)` with proper per-level parameters instead. This lets the sketch determine its own width/depth while guaranteeing bounds. For subcritical branching, use `delta_level = alpha/k`.

### 8. Hash State Consistency Across Shared Sketch Instances
- **Insight**: When multiple `sketch.Sketch` instances share the same `uhash.Uhash`, the hash's `Bins`/`M` must be consistent at call time. Sketches created with the same `epsilon` and `base` compute the same width, so `SetBins`/`SetM` are naturally consistent. No dynamic context switching is needed.
- **Rule**: If sketches differ only in `delta` (not `epsilon`/`base`), they share the same width. The shared hash state is safe, and explicit `SetBins`/`SetM` calls in Update/Query can be eliminated.

### 8b. Weighted Lossy Counting Adaptation
- **Insight**: Standard Lossy Counting operates on unit-increment streams ($c = 1$). To seamlessly support Synopsis's weighted `Update(item string, count int64)` interface:
  - Total stream weight $N$ is incremented by `count`.
  - Eviction sweeps are triggered whenever the total elements $N$ crosses a bucket boundary: $\lfloor N / w \rfloor > \lfloor (N - count) / w \rfloor$, where $w = \lceil 1/\epsilon \rceil$.
  - For new entries, `maxError` is set to the bucket index of the element's start point: $\lfloor (N - count) / w \rfloor$.
  - Eviction check removes entries where `count + maxError <= currentBucket`.
- **Lesson**: This preserves the Manku-Motwani mathematical error bounds ($\text{count}_x \le f_x + \epsilon N$) perfectly under arbitrary non-negative weights, preventing estimation drift in weighted data streams.

## Hierarchical Heavy Hitters & Benchmarking

### 9. Decoupling Logarithmic Base and Branching Factor in Tree-based Streaming
- **Insight**: In Hierarchical Heavy Hitter (HHH) algorithms, the logarithmic `base` (for sizing Count-Min sketches) and the tree `branching factor` $k = 2^{\text{granularity}}$ are conceptually and mathematically distinct parameters.
- **Lesson**: Do not couple them in UI visualization, dashboards, or test configurations. Treat the sketch's base as independent, and parameterize HHH tests and filters directly with `granularity` / branching factor `k` and universe size `uni` to ensure maximum scaling flexibility and clarity.

### 10. Large Universe Scale Sweeps for Hierarchical Sketches
- **Problem**: Small universe sizes (like $1024$) are too tiny to accurately measure the scaling properties, cache locality, and branching overhead of Hierarchical Heavy Hitter trees.
- **Lesson**: Use large, realistic universe sizes ($2^{20}$ up to $2^{26}$) in benchmarks. Sweeping these sizes under identical $\phi, \epsilon, \delta$ bounds provides realistic operational insight into hierarchical depth overhead, and guarantees zero-allocation performance holds at production scale.

### 11. Theorem 10: Count-Sketch Width/Epsilon Scaling in HHH
- **Insight**: In heavy hitter algorithms, standard Count-Min sketches have counter width $O(1/\epsilon)$, while standard Count-Sketch sketches have counter width $O(1/\epsilon^2)$. This difference results in extreme memory overhead and a dramatic slowdown for Count-Sketch sketches at small $\epsilon$ values.
- **Lesson**: Per Theorem 10 of the thesis, we can achieve identical $L_1$ error guarantees with Count-Sketch sketches by scaling the input approximation factor $\epsilon_{\text{effective}} = \sqrt{\epsilon}$. This scales the width back down to $O(1/\epsilon)$ to perfectly align with Count-Min width.
- **Crucial Rule**: Because the sketch internal $\epsilon$ parameter is scaled to $\sqrt{\epsilon}$, calling `s.L1Threshold(phi)` would return the incorrect scaled L1 bound `phi - math.Sqrt(epsilon)`. To preserve correct academic error bounds, we must bypass the sketch's L1Threshold method and use the correct `phi - epsilon` threshold manually in the HHH query evaluation.

## Randomness & API Design

### 12. Decoupling Randomness via Source Injection
- **Problem**: Hardcoding RNG initialization (e.g., `rand.New(rand.NewSource(seed))`) inside component constructors makes it impossible to switch RNG implementations (e.g., to hardware-accelerated RDRAND or ultra-fast Xorshift) without modifying the component.
- **Lesson**: Inject a `urand.Source` interface into constructors. This allows components to remain agnostic to the underlying entropy source and performance profile. It also simplifies testing by allowing predictable seed injection at the application level.

### 13. Statistical Validation of RNGs
- **Insight**: High-performance bitwise generators (like Xorshift or MWC) are significantly faster than Go's `math/rand` but must be empirically verified for quality.
- **Lesson**: Use the **Chi-square goodness-of-fit test** across large iteration counts ($10^7$) to verify uniformity. Also, verify **bitwise uniformity** (set bit distribution) to ensure no subtle patterns exist in the generated integers. This provides production-grade confidence in the "randomness" of custom generators.

### 14. Standardizing Constructor Naming
- **Insight**: In a modular library where algorithms live in subpackages (e.g., `pkg/urand/xorshift`), naming the constructor `NewXorshift` is redundant.
- **Lesson**: Use the standard `New` name for constructors when the package name already identifies the implementation (`xorshift.New`). This leads to a cleaner and more consistent API across the entire library.

### 14b. Semantic Adapter Renaming
- **Insight**: When wrapping multiple flat trackers (`SpaceSaving`, `MisraGries`, `SketchHeap`) to support different key types (like converting `int64` to `string`), naming the wrapper "flat" (e.g., `NewFlatHeavyHitterInteger`) can cause architectural confusion with "flat" algorithms vs "hierarchical" range trackers.
- **Lesson**: Renaming the adapter to `NewDeterministicHeavyHitterInteger` highlights that the mapping conversion itself is fully deterministic (preserving key identity) without implying that the underlying tracker is necessarily non-sketch-based.

## Benchmark Visualization & Metadata Parsing

### 15. Normalizing Sub-Benchmark Hierarchies in Go Test Output
- **Problem**: Go sub-benchmarks (e.g., `BenchmarkRank/Classic-8` or `BenchmarkGenerators/MWC/Uint64-8`) use slashes `/` to separate parent and child scopes, whereas other benchmarks might use underscores `_` for parameters. This leads to inconsistent splitting and classification when parsing the benchmark name.
- **Lesson**: Normalize slashes (`/`) to underscores (`_`) at the very beginning of name parsing, and explicitly intercept package-specific prefixes (like mapping `SelectImplementations` to `Select`). Map them to clean, unified categories (`Bitvector`, `Randomness`) and standard fields (`Algorithm`, `Operation`, `Type`) to keep the frontend visualization generic, robust, and elegant.

### 16. Dynamic Visual Filter Pre-Selection under Incompatible Datasets
- **Problem**: When a visual dashboard contains multiple implementations (e.g. Count-Min and Count-Median sketches) with disjoint/incompatible parameter sets in the benchmark logs (e.g., one has base=2 and the other has base=4), switching between them can result in empty visual charts and "No Matching Setups" banners due to stale parameter filter dropdown selections.
- **Lesson**: Implement an automatic selector updating mechanism (`autoSelectValidParams(type, mode)`) that intercepts type or mode changes, sweeps the underlying dataset, and automatically presets valid parameter combinations for the newly selected type. This ensures that the user is immediately presented with active visual metrics instead of empty canvases, while still preserving their ability to make manual parameter adjustments.

### 17. Hashing Strings to Integers in Hierarchical Heavy Hitters (HHH)
- **Problem**: Attempting to adapt HHH (which tracks numerical dyadic ranges) to track flat strings by hashing them via FNV-1a to $[0, M)$ introduces two severe limitations:
  1. **$O(N)$ Space Footprint**: Since sketches throw away keys, mapping a heavy numerical index back to its original string requires storing a dictionary of all seen strings. This grows to $O(N)$ (where $N$ is the number of unique stream items), completely defeating the sub-linear space guarantees of sketches.
  2. **Loss of Hierarchy**: Hashing flat strings to flat integers destroys the prefix/hierarchical relationship of the strings themselves. The tree splits on the random bits of the hash instead of the semantic path hierarchy (e.g. `/api/v1`).
- **Lesson**: Keep HHH strictly focused on numerical universes where mathematical hierarchy is preserved (like IP prefixes). To support multi-type analysis on flat Top-K algorithms (`SpaceSaving`, `MisraGries`, `SketchHeap`), wrap them in an **`IntTopK`** adapter that converts `int64` to string and parses string candidates back to `int64`. This preserves $O(k)$ memory, avoids code duplication, and keeps core algorithms clean.

### 18. Physical Output Redirection for Benchmark Log Integrity
- **Problem**: When running extensive Go benchmarks, terminal outputs are often managed by a pseudo-terminal (PTY) that can wrap lines or truncate output fields if the terminal width is constrained. This truncates long benchmark parameter strings (e.g., width, space, error guarantees) embedded in sub-benchmark names, causing regex failures during visualization parsing.
- **Lesson**: Proactively redirect the benchmark runs directly to a physical file (e.g., `go test -bench . > benchmarks_raw.log`). This bypasses any virtual terminal display width or paging limitations and guarantees complete, pristine logs for the parser.

### 19. Logarithmic Scaling in Space Footprint Visualizations
- **Problem**: In heavy hitter setups, flat trackers (such as Space Saving and Misra-Gries) maintain $O(k)$ memory space which remains extremely small (e.g., ~1.5 KB to ~15 KB). In contrast, hierarchical algorithms (like Standard HHH or Constant HHH using Theorem 10 Count-Median sketches) scale to $O(1/\epsilon^2)$ or $O(1/\epsilon)$ space, requiring gigabytes of memory (e.g., Setup B width scales to ~2.5 GB). Plotting them together on a standard linear chart renders the flat trackers completely invisible (0-pixel bars).
- **Lesson**: Configure visual dashboards to support logarithmic axes (e.g. Chart.js `type: 'logarithmic'`). This keeps the visual proportions readable and preserves high-fidelity comparison across orders of magnitude of difference.

### 20. Single-Phase Constructors for Struct Sanity
- **Problem**: A multi-phase initialization process (`New() + Init(...)`) leads to fragmented validation, fragile unit tests, and allows structs to exist in a partially-initialized, unsafe state.
- **Lesson**: Move all initializations and dependency injection (such as randomness sources, sketch factories, queue factories, and bounds checking) directly into a single robust constructor `New(...)` that returns an initialized pointer and a validation error. This ensures struct sanity, simplifies integration, and aligns perfectly with idiomatic Go design.

### 21. Circular Import Bypass via Test Reflection and Unsafe Pointer
- **Problem**: In Go, writing integration tests inside the target package that require importing subpackages that depend on the target package causes compilation errors due to circular import cycles.
- **Lesson**: Move integration/correctness tests to an independent test package suffix (e.g. `package heavyhitter_test`). To access unexported fields on wrapped types (such as extracting internal count maps from concrete types like `spacesaving.SpaceSaving` wrapped inside a private adapter struct) from outside the package, utilize standard `reflect` and `unsafe.Pointer(reflect.NewAt(...).UnsafeAddr())`. This successfully bypasses package visibility limits for white-box testing without introducing package cycles or dirtying the public API.

### 22. Vacuous Recall Defaults in Mathematical Verification
- **Problem**: When empirically validating correctness metrics (like Recall) under extremely flat workloads (e.g. Zipfian skewness $\alpha = 0.5$ on a wide universe) where no item's count exceeds the threshold frequency $\phi N$, the total number of true heavy hitters is zero. If recall is calculated by simply dividing hits by true heavy hitter count without checking for zero, a division-by-zero or default-zero error will occur, falsely flagging the run as $0\%$ recall.
- **Lesson**: Default recall to $1.0$ (100%) when the number of true heavy hitters is zero. This correctly reflects the vacuous truth of finding all heavy hitters when none exist.

### 23. Testing Unreachable Branches via Internal Package Tests
- **Problem**: Defensive programming checks (such as checks for mathematically impossible bounds under validated constructor constraints or negative total stream norms) are extremely difficult or impossible to trigger under normal production workloads and public interfaces.
- **Lesson**: Implement internal package tests (e.g., test files matching the target package name rather than the `*_test` suffix). This provides direct access to unexported struct fields, helper functions, and private states, permitting tests to manually inject boundary states, mock dependencies, and cleanly trigger edge-case branches without altering production source code.

## Performance & Optimization

### 24. Performance Gains from Go Generics
- **Insight**: Transitioning from `interface{}`-based collections to Go generics (`T any`) eliminates significant runtime overhead.
- **Lesson**: Generics provide a **5x to 7x speedup** for core data structures like queues and stacks by eliminating "boxing" (interface header creation and heap allocations) and avoiding runtime type assertions. This is the single most effective way to optimize reusable collection primitives in Go.

### 25. Legacy Toolchain Limitations (golint vs staticcheck)
- **Problem**: Legacy linting tools like `golint` do not support modern Go features such as generics. Attempting to use generics while maintaining `golint` compatibility results in fatal parsing errors (`expected ']', found any`).
- **Lesson**: Migrate the toolchain to modern equivalents like **`staticcheck`** or `golangci-lint` when adopting new language features. These tools are faster, more robust, and correctly handle modern Go syntax.

### 26. Extreme bitvector Optimization: $O(N)$ to $O(1)$ Rank
- **Insight**: In Elias-Fano succinct representations, the standard approach of linear scanning for bucket boundaries results in $O(N)$ query time, which degrades quickly for large bitvectors.
- **Lesson**: By implementing a secondary **zero-selection index** (using a bit-flipped version of the upper array and a `Clark` index), we can jump directly to the target bucket in $O(1)$ average time. This optimization provided a **55,000x speedup** for large-scale bitvector rank queries.

### 27. Word-Aligned Fast Paths for Bulk Data Extraction
- **Problem**: Reading or writing bits one word at a time via shifts and masks is inefficient for bulk operations like `SetRange` or `Range`.
- **Lesson**: Implement fast paths for word-aligned offsets and widths. Using `encoding/binary` to load 64-bit chunks or `copy()` for multi-word blocks provides a **14x speedup** while maintaining strict cross-platform endianness correctness.

### 28. Benchmark Acceleration via "Pre-calculate and Copy"
- **Problem**: High-overhead setup operations (like shuffling large arrays with a standard library PRNG) inside a benchmark loop can dominate the total execution time, making the test suite extremely slow (80+ seconds for a single package).
- **Lesson**: Pre-randomize a "base" dataset once per benchmark run. Inside the `b.N` loop, use the highly optimized `copy()` function to reset the in-place array. This provides a **5x acceleration** of the test suite's wall-clock time without sacrificing benchmark accuracy.

### 29. Fast Random Range Selection
- **Insight**: The standard `rand.Intn(n)` is slow due to synchronization and complex modulo logic.
- **Lesson**: For high-performance shuffling or pivot selection, use the **"high-bits of product"** method: `(Uint64() * n) >> 64`. This is faster than modulo-based range selection and provides excellent distribution quality for most non-cryptographic use cases.




### 30. Fixed-Point Alias Sampling for O(1) Throughput
- **Insight**: Traditional alias methods use Float64() for both bucket selection and the internal cutoff comparison, which is relatively slow.
- **Lesson**: Use **fixed-point uint64** for cutoffs and bits.Mul64 for bucket selection. Mapping the [0, 2^64-1] random space to [0, n) and a fractional part using a single 128-bit product is significantly faster and maintains high precision. This optimization yielded a **2.3x speedup** for alias samplers.

### 31. Safe Bit-Shift Optimization Path for Non-Power-of-Two Widths
- **Problem**: Bit-shift hashing optimizations (e.g., res >> (64 - M)) are only correct if the target range is exactly 2^M. Applying them to theoretical sketch widths (e.g., w=800) causes "index out of range" panics.
- **Lesson**: Implement an **auto-detecting bit-shift path**. Use bit-shifts only when (1 << m) == width. This allows users to benefit from hardware-level speed when they intentionally choose power-of-two widths (e.g., via InitFixed), while ensuring 100% safety for exact theoretical parameters.

### 32. 53-bit Mantissa Shift for Precise Float Generation
- **Insight**: Generating a float64 in [0, 1) by simply dividing a uint64 by 2^64 can lead to precision artifacts or slight bias.
- **Lesson**: Use the **53-bit shift method**: float64(Uint64() >> 11) * (1.0 / (1 << 53)). This utilizes the full precision of the IEEE 754 mantissa and is faster than standard library methods for non-cryptographic RNGs.

### 33. Theorem 10: Accurate L1 Estimation with Shrunk Count-Median Sketches
- **Insight**: Count-Median sketches provide L2 guarantees, which are stronger but require O(1/eps^2) space.
- **Lesson**: Per Theorem 10, we can obtain unbiased L1 estimates with O(1/eps) space by scaling the initialization parameter to sqrt(eps). This provides a bridge between the raw speed of Count-Min and the superior unbiased accuracy of Count-Median.

### 34. Comprehensive Benchmark Log Auditing under Sweep Updates
- **Insight**: When updating visualizer dashboards or reporting tools after new benchmark suites are added, never assume changes are restricted to a single class (like heavy hitters). A broader sweep often introduces parallel changes across multiple packages.
- **Rule**: Always perform a complete, systematic audit of the raw benchmark logs (`benchmarks_raw.log` or similar) to verify every unique test prefix/scope against the parsing rules. In this instance, new solitaire sampling workload distribution sweeps (`LargeDistributions`) were also introduced, which would have been silently ignored and categorized as "Other" had we not audited all log prefixes.

### 35. Semantic Distinction between Deterministic and Approximate Trackers
- **Insight**: Classifying all non-hierarchical/flat trackers under a single "Deterministic Tracker" banner creates confusion when sketch-based structures (like Count-Min Heap and Count-Median Heap) are introduced. These structures are flat in their update interface but rely on probabilistic sketches with non-zero error bounds ($\epsilon$, $\delta$), making them conceptually "Approximate" rather than "Deterministic".
- **Lesson**: Rename generalized groups to "Approximate Range Trackers" to cover both hierarchical range trees (Standard HHH, Constant-Space HHH) and flat sketch-based heaps. Reserve the "Deterministic Tracker" label strictly for exact tracking structures (Space Saving, Misra-Gries). This aligns the dashboard labels with their true mathematical characteristics.

### 36. Multi-Axis Performance Visualization Symmetry
- **Insight**: In high-performance algorithm libraries, focusing visualizations solely on running time (latency) or throughput ignores the critical trade-offs analyzed in academic literature. To bridge empirical results with theoretical complexity, every section must compare:
  1. **Amount of CPU operations** (represented by QPS/Throughput as an operational rate).
  2. **Running times** (represented by latency in ns/op).
  3. **Memory usage** (represented by data structure Space footprint or heap allocations in Bytes/op).
- **Lesson**: Standardize all visual dashboard sections on a responsive `three-split` layout (Three-axis columns) showing throughput, latency, and memory footprint side-by-side. For probabilistic data structures like sketches, compute their exact mathematical space footprint (e.g. $w \times d \times 8$ bytes) directly in JavaScript when raw logs only report operation-level allocations, keeping the empirical analysis fully aligned with theoretical expectations.

### Lesson 37: Rebuilding Visual Dashboard Output After Template Edits
- **Context**: When updating generator-based visualization templates (like the HTML/JS embedded in `cmd/benchviz/main.go`), the user's generated output (`benchmark_report.html`) becomes stale and out-of-sync with the visualizer source unless regenerated.
- **Lesson**: Always execute the rebuild/generation command (e.g. `go run cmd/benchviz/main.go -file benchmarks_raw.log -out benchmark_report.html` or the equivalent target in `Makefile`) immediately after modifying templates. Verify that the generated output contains all new DOM elements and script integrations by checking grep results or inspect tools before considering the task done.


### 38. Interface Layering: Execution vs. Configuration Contracts
- **Context**: When adding new frequency estimation algorithms (SBF, WavingSketch) that don't use epsilon/delta initialization, the temptation was to force them into the existing `Sketch` interface by adding stub `Init`/`InitFixed`/`Epsilon`/`Delta` methods.
- **Problem**: This violates the Single Responsibility Principle and makes the interface dishonest — callers can't trust that calling `Init` on an SBF does the same thing as on a Count-Min sketch.
- **Lesson**: Split interfaces by responsibility. `Query` is the hot-path execution contract (`Update`, `Point`, `RangeSum`, `Reset`, `Space`) shared by all algorithms. `Sketch` extends it with configuration methods only for algorithms that natively support error-bound initialization. Paper-native structures implement `Query` directly. The benchmark and test code handles the mapping from (ε, δ) to native parameters externally.

### 39. Paper-Native Constructors vs. Adapter Pattern
- **Context**: Refactoring SBF and WavingSketch to conform to their academic papers rather than the Count-Min initialization model.
- **Problem**: Trying to hide paper-native parameters (SBF's `m`, `k`; WavingSketch's `w`, `d`) behind `Init(eps, delta)` conflates two concerns: the algorithm's theory and the comparison framework's needs.
- **Lesson**: Implement constructors exactly as the paper specifies. Let the calling code (benchmarks, tests, comparison harnesses) perform the external parameter translation. This keeps implementations academically pure, testable against the paper's claims, and free from artificial constraints imposed by other structures. The formula `m = ceil(-ln(δ)/ε)` belongs in the benchmark file, not in `sbf.New`.

### 40. Backward-Compatible Type Aliases for Interface Refactoring
- **Context**: Renaming `SketchFactory` or introducing `Factory` during an interface restructuring that other packages already consume.
- **Problem**: The `pkg/heavyhitter` benchmarks referenced `frequency.Factory` which no longer existed after the refactor, causing a build failure only caught at test time.
- **Lesson**: When restructuring interfaces consumed by other packages, always add a `type NewName = OldName` (or vice versa) alias to maintain backward compatibility. Search for all callers with `grep -r "frequency\." ./pkg` before finalizing a rename. The alias costs nothing and prevents cross-package breakage.

### 41. Empirical Correctness Metrics in Benchmarks
- **Context**: Adding Recall, FP Rate, and Actual Errors to heavy hitter benchmarks; adding AAE and ARE to frequency estimation benchmarks.
- **Insight**: Go's `testing.B.ReportMetric(value, "MetricName")` embeds custom metrics directly in the benchmark output line as `value MetricName` tokens. These can be parsed by log processors alongside standard `ns/op` and `allocs/op`.
- **Lesson**: Use `ReportMetric` to co-locate empirical accuracy verification with performance benchmarks. This turns benchmarks into dual-purpose tools: performance measurement AND correctness validation under realistic load. The parser must extract these tokens by scanning for a float followed by a non-standard unit string (anything that isn't `ns/op`, `B/op`, `allocs/op`).

### 42. Frontend Code-Cleanup Safeguards During Refactoring
- **Context**: Refactoring embedded templates in large Go source files (such as HTML/CSS/JS inside `cmd/benchviz/main.go`).
- **Problem**: When replacing old loops and inline logic (e.g. `displayList.forEach`) with a unified table renderer registry pattern, nested function bodies or loop scopes can easily be orphaned if closing brackets are mismatched or left behind. Because JS in Go raw strings is not validated by `go build` or `go vet`, syntax errors are completely invisible until execution.
- **Lesson**: Proactively test all template and frontend changes by running the generator command (`make report`) to build the HTML, and lint/audit raw templates. Never assume a Go compilation success covers embedded JavaScript sanity. Make sure all loop body brackets match precisely during a refactor.

### 43. Decoupling Co-Dependent Parameters in Multi-Algorithm Dashboards
- **Context**: Filtering and displaying benchmark records across multiple distinct algorithms (Count-Min, Count-Sketch, WavingSketch, SBF) under comparison views.
- **Problem**: Forcing global filters on parameters that are algorithm-specific (e.g. logarithmic base `b` or `k`) causes serious data omissions when doing comparison sweeps. Because each algorithm might only exist in the benchmark dataset with its own unique base parameter (e.g. `CountSketch` uses base `3`, `SBF` uses `e`), filtering on a single shared base dropdown dropdown results in incompatible matches for all other algorithms. This leaves comparison charts incomplete (zero-values) and individual views blank.
- **Lesson**: Decouple filters that are algorithm-dependent. If each algorithm has exactly one representative representation in the dataset for a given key setup (like `eps` and `delta` or `width` and `depth`), bypass the secondary algorithm-specific filters (like base) in the matching query. This ensures comparison charts remain populated and toggling algorithms never drops into a blank empty-state. Also ensure that toggling modes dynamically switches active visible filter inputs (e.g. dynamic vs. fixed parameters).

### 44. Display mappings and Exclusions for Non-Sketch Heavy Hitter Algorithms
- **Context**: Displaying algorithm types and sketch-engine details for different turn-stile trackers (Hierarchical sketches vs. Group Testing and Sparse Recovery).
- **Problem**: When a parser maps benchmark results of Group Testing and Sparse Recovery to `HierarchicalGroupTesting` and `HierarchicalSparseRecovery` to group them into the turnstile view pane, rendering these raw keys directly in the table looks unpolished and labels them as "Hierarchical", which is mathematically inaccurate. Furthermore, displaying a default sketch-engine name like `countmin` for algorithms that do not utilize sketches (like hypergraph peeling in Sparse Recovery or bitwise partitions in Group Testing) is technically incorrect and confusing.
- **Lesson**: Implement explicit display mapping layers in frontend renderers. Map machine-internal type tags (e.g. `HierarchicalGroupTesting` and `HierarchicalSparseRecovery`) to clean, mathematically correct display labels (`Group Testing` and `Sparse Recovery`). Intercept the rendering of structural fields (like hash engine) to display an empty indicator (`-`) for components that do not leverage them.

### 45. Visual Cue Standards for Accuracy and Error Metrics
- **Context**: Formatting data cells and tracking accuracy parameters in visual tables.
- **Problem**: Inconsistent or inverted color assignments (e.g., using amber/yellow for actual errors and rose/red for false positives) can violate user expectations and reduce readability. Actual errors represent hard correctness anomalies or boundaries, which semantically belong in red/rose (`--accent-rose`). False positives represent conservative estimations and statistical bounds, which are semantically closer to warning states, belonging in yellow/amber (`--accent-amber`).
- **Lesson**: Standardize color codes across all dashboard pages:
  - **Actual Errors** ➔ **Red/Rose** (`--accent-rose`) with emphasis (`font-weight: bold;`).
  - **False Positives** ➔ **Yellow/Amber** (`--accent-amber`).
  Verify color cues systematically across all table templates to ensure unified representation of metrics.

### 46. Scope Management in Multi-Component Template Scripts
- **Context**: Organizing utility helpers and rendering functions in large front-end code blocks.
- **Problem**: Nesting helper functions (like `calculateSketchSpace`) within highly-specialized view controllers (such as `renderSketchView`) prevents other globally-registered components (like table row renderers or sort triggers) from calling them. Since these components reside in the global scope, invoking a locally-scoped helper throws a silent `ReferenceError`, completely halting all script execution and rendering blank states.
- **Lesson**: Move all common calculation engines, theoretical boundaries lookup helpers, and general visual normalizers directly to the global script level. Do not nest functions that are consumed by asynchronous callbacks, row-level processors, or independent table renderers. Keep local scopes focused strictly on the layout's immediate state.

### 47. Subcritical Branching and Bounding Optimization in Constant-Space HHH
- **Insight**: In the Constant-Space HHH (`HierarchicalConstant`) algorithm, the approximate internal tree sketches are mathematically required to satisfy the **subcritical branching requirement** ($k \cdot \delta_{\text{level}} \le \alpha$) to bound error propagation, where $\alpha = 0.5$ is standard.
- **Problem**: A prior refactoring accidentally initialized the internal tree sketches using the standard user-provided `delta` (e.g. $0.05$ or $0.1$) instead of the subcritical branching failure probability `deltaLevel = 0.5 / k`. This forced the internal sketches to allocate a depth of 3 rows (at $k=2$) instead of the theoretically optimal **2 rows** ($d = \lceil \ln(1/0.25) \rceil = 2$), leading to a massive CPU update overhead and a larger memory footprint.
### 48. Historical Delta-Scaling Restoration in Hierarchical HHH
- **Problem**: Large-scale refactoring and modernization updates (such as adoption of generics or restructuring of initialization parameters) can inadvertently drop critical mathematical variables or theoretical scaling parameters that unit tests do not catch (since the code still runs, but is theoretically sub-optimal or incorrect under rigorous bounds).
- **Lesson**: During deep refactoring, strictly audit how inputs (e.g. $\delta$, $\epsilon$) map to internal structures. For standard Hierarchical HHH, individual level sketches must be scaled by the tree height and branching factor ($\delta_{\text{level}} = \frac{\delta \cdot \phi}{k \cdot \log_k m}$) to preserve the union bound over the hierarchy's traversal. Always consult git history tracking (`git log -p -G`) when suspecting a regression in operational parameters compared to academic specifications.

### 49. Hardware 128-bit Product Scaling for Floating-Point Free Sampling
- **Problem**: When scaling a 64-bit random number `r` to a bucket index in $[0, N-1]$, standard integer multiplication `r * N` discards the high 64 bits. Attempting to shift `(r * N) >> 64` always yields `0`, breaking index selection.
- **Lesson**: Use Go's standard library `math/bits.Mul64(r, N)` to calculate the high 64 bits of the 128-bit product. This compiles directly to a single hardware assembly instruction (like `MULX`), allowing blazing-fast, floating-point-free bucket selection in $\mathcal{O}(1)$ time.

### 50. Reusing Sibling Interfaces under Parent Package Namespaces
- **Insight**: When refactoring duplicated internal types or helper algorithms (e.g. an internal `linearSampler` inside SSS) to reuse existing subpackages (e.g. `linear`), we can also reuse sibling interfaces (e.g. `subset.Sampler`) defined in the parent package.
- **Lesson**: Since the parent package does not import the subpackage, the subpackage importing the parent package to use its interfaces will never create an import cycle. This allows us to delete local duplicate interfaces (like `BucketSampler`) and use the unified parent interface (`subset.Sampler`), bringing strict consistency and strong type safety without structural cycle errors.

### 51. Expected-Size Slice Capacity Pre-Allocation in Discrete Samplers
- **Insight**: When drawing random subsets using independent Bernoulli trials (e.g. in linear, binary, SSS, USS, or Poisson subset/reservoir samplers), the hot draw path returns a dynamic slice.
- **Problem**: Dynamically appending to a slice initialized with zero capacity (`make([]byte, 0)`) results in repeated slice extensions and heap allocations in Go's runtime during `append` loops.
- **Lesson**: Calculate the mathematical expected subset size $\mu = \sum p_i$ during initialization or retrieve it from struct trackers (such as the tree root `b.tree[1]` in Binary samplers). Pre-allocate the result slice capacity to `int(sum + 0.5)` (or the bound size `len(pHatSampled)` in USS). This completely eliminates intermediate slice extensions and reallocations on the hot `Draw` path, resulting in massive speedups and minimal GC overhead.

### 52. Universal Hashing Selection Completeness (Carter-Wegman)
- **Problem**: Leaving out classical, theoretically proven hash families (like Carter-Wegman) from selection guides misses a critical implementation class.
- **Lesson**: Always document Carter-Wegman and its specific variations. Emphasize that its power-of-two (P2) variants over Mersenne primes (such as $2^{61}-1$) completely bypass slow CPU modulo divisions in favor of bitwise operations, making it highly competitive for power-of-two sized sketches and filters.

### 53. Stream Model Correctness for Heavy Hitter Trackers (Constant-Space HHH)
- **Problem**: Misclassifying the stream model of an algorithm (such as labeling Constant-Space HHH as Cash-Register instead of Turnstile) leads to mathematical inaccuracy in design documentation and dashboards.
- **Lesson**: Carefully trace the update pathways of algorithms before documenting their stream model. Constant-Space HHH uses level sketches that support both insertions and deletions, making it a Turnstile model algorithm. Update guides and dashboards to reflect this behavior.

### 54. Structural Approximation in Hierarchical Heavy Hitter Algorithms
- **Problem**: Categorizing Standard HHH as a precise/exact tracker while labeling Constant-Space HHH as approximate is mathematically incorrect. Both algorithms utilize frequency estimation sketches (e.g. Count-Min or Count-Median) under the hood to store element frequency estimates.
- **Lesson**: Explicitly document that both Standard HHH and Constant-Space HHH are approximate range trackers. Distinguish them clearly by their structural memory allocation strategies—Standard HHH dynamically scales trie nodes for all active paths in a tree, whereas Constant-Space HHH maintains strict memory boundaries.

### 55. Expected-Size Metrics in Random Subset Benchmarking
- **Lesson**: Proactively calculate the expected size $\mu = \sum p_i$ on setup and report it as a custom benchmark metric (e.g. `b.ReportMetric(expectedSize, "ExpectedSize")`). This makes it immediately clear that SSS/USS throughput is tied to the density ($\mu$) of the selected items, rather than just the total array size $N$.

### 56. Structural HTML Tag Balance in Complex Go Templates
- **Problem**: When embedding large HTML/CSS/JS files inside Go multi-line string templates (such as `cmd/benchviz/main.go`), missing a single closing `</div>` tag for a view pane (e.g., `view-sketch`) can cause subsequent sibling containers (e.g., `view-cardinality`, `view-heavyhitter`, etc.) to nest inside the unclosed element. When the dashboard toggles pane active states, these nested views remain hidden because their parent has `display: none` or is inactive.
- **Lesson**: Ensure all div tags are correctly balanced. Perform DOM structure validation or simple hierarchy checks (e.g., listing child nodes of containers in JSDOM) to verify elements are correctly structured as siblings.

### 57. Wordvector vs Bytevector Choice for Bitvector-backed Bitmaps
- **Insight**: Bitmap operations (Add, Contains, Union, Intersection, Rank, Select) are naturally aligned on 64-bit CPU registers. 
- **Problem**: Backing bitmaps like `DenseBitmap` or `SparseBitmap` segments with a byte-aligned `bytevector.Bytevector` (`[]byte`) forces operations to repeatedly convert bytes to words or perform slow, unaligned byte shifts.
- **Lesson**: Backing these structures with `wordvector.Wordvector` (`[]uint64`) instead completely bypasses intermediate byte-to-word conversion, resulting in **2x to 15x throughput speedups** across all operations. Furthermore, if the segment size is a multiple of 64 (such as `65536` in `SparseBitmap`), there is **exactly zero space penalty** (both backing array size and struct size are identical). Always default to wordvector for performance-critical 64-bit aligned bit indices.

### 58. Utilizing Abstract Interface Methods for Batch Operations
- **Insight**: When iterating over set bits in a bitmap (`ForEach`), performing bit-by-bit checking using `Uint8(i, 1)` results in an $\mathcal{O}(N)$ loop with constant interface and method call overhead.
- **Lesson**: Use higher-level bulk scanning methods defined on the `bitvector.Bitvector` interface itself, such as `LeadingZerosInRange(offset, remaining)`. In concrete implementations like `Wordvector` (which processes 64 bits at a time in CPU registers), this instantly skips non-zero ranges, yielding a **2.6× to 3.0× speedup** without breaking interface boundaries or bypassing abstractions.

### 59. Memory & CPU Optimizations for Small Fixed-Size Sketches
- **Insight**: Small estimators (such as HyperBitBit, which only requires two 64-bit sketches) do not need the complexity or heap allocations of a full slice-backed bitvector struct.
- **Lesson**: Represent them using primitive `uint64` values and bitwise operations (`sketch |= 1 << idx`). This eliminates memory allocations completely, reduces the struct footprint (e.g. from 104 to 24 bytes), and allows the compiler to generate raw bitwise CPU instructions.

### 60. Early-Exit Bounds Checking in Streaming Duplicate Elimination
- **Insight**: Giroire's MinCount algorithm tracks the $k$ smallest normalized hash values in a heap, requiring a linear scan to check for duplicate values.
- **Lesson**: Once the heap is full ($N \ge k$), we can add an early-exit check: `if u >= heap[0] { return }`. Because incoming items must be strictly smaller than the current maximum element in the heap to enter, this single comparison bypasses the linear duplicate check loop for the vast majority of stream updates, increasing throughput by **2.4×** or more.
### 61. Brian Kernighan's Bit-Clearing step for Bitwise Loops
- **Insight**: In bit-by-bit extraction loops (like randomized group testing reconstructors or trackers), extracting set bits one by one using trailing zeros is highly efficient.
- **Problem**: Clearing the lowest set bit using `temp &^= 1 << uint(i)` introduces bit-shifting and boolean NOT operations, adding execution latency.
- **Lesson**: Replace it with `temp = temp & (temp - 1)`. This clears the lowest set bit in a single CPU cycle/instruction, yielding up to **2.67× speedup** on hot update loops.

### 62. Redundant Modulo Elimination on Hashed Indices
- **Insight**: Universal hashing interfaces configure the output range bounds via `SetBins(w)`.
- **Problem**: Algorithms like SBF or WavingSketch performed redundant modulo (`hashVal % width`) or power-of-two mask checks (`hashVal & (width-1)`) on the returned hash value.
- **Lesson**: Because the hash engine's output is already guaranteed to fall within `[0, bins)` by contract, these checks and operations are redundant. Removing them and using direct array assignment eliminates branching and division, yielding up to **1.6× speedup**.

### 63. Doubly-Linked Bucket Tail Pointer in SpaceSaving
- **Insight**: The SpaceSaving algorithm stores elements in a list of frequency buckets sorted ascending.
- **Problem**: Performing a `Query()` required traversing all the way from `bucketHead` (minimum frequency) to the end of the list to find the maximum frequency bucket, which takes up to $O(B)$ steps.
- **Lesson**: By maintaining a `bucketTail` pointer pointing directly to the maximum frequency bucket (updating it during bucket insertion, deletion, and reset), we can jump directly to it in $O(1)$ time, avoiding list traversal overhead.
### 64. Initializing Pre-computed Cutoff Slices to Max Tree Depth
- **Context**: Optimizing hierarchical heavy hitter update loops by pre-computing tree cutoffs/shifts (`cutoffs []uint8` and `offsets []int64`) during initialization.
- **Problem**: When a pre-computed slice (like `cutoffs`) is initialized with length `levels` (the count of deterministic levels) instead of the max tree height `logm + 1`, calling `Update` which iterates and indexes `cutoffs` up to `logm` throws an out-of-bounds index panic at runtime.
- **Lesson**: Always size pre-computed arrays/slices to cover the full range of indices accessed on the hot path. For hierarchical approximate estimators, this means sizing index cutoffs to `logm + 1` and pre-calculating values up to `logm` inclusive, even if the deterministic tracking portion only spans the first `levels` indices.

### 65. Unused Code Detection by Staticcheck in Hot Paths
- **Context**: Struct and interface refactoring for performance optimization (e.g. inline generic heaps, custom root replacements).
- **Problem**: When introducing optimized paths (such as root replacement in custom heaps), older helper methods (such as `heapPop`) may become unused. Failing to prune these unused methods triggers staticcheck's U1000 unused symbol warnings, breaking build pipelines.
- **Lesson**: Proactively audit and clean up unused helper methods after refactoring hot paths, or verify them with staticcheck before concluding optimization steps.

### 66. Go Benchmark Calibration Overheads with Nested Validation Checks
- **Context**: Running benchmarks on offline samplers (like `Efraimidis`) with large input boundaries ($N = 1,000,000$).
- **Problem**: Placing heavy statistical validations (such as calling `Draw()` 2,000 times to compute `MaxErr`) inside the benchmark execution scope (outside but adjacent to the `b.N` loop) causes extreme slowdowns (e.g. 80+ minutes). This is because the Go benchmark orchestrator runs the entire benchmark function body multiple times to calibrate the duration.
- **Lesson**: Avoid placing heavy validation routines or statistical error audits directly in benchmark function bodies unless gated by flag checks or restricted to small configuration sets. Keep benchmarks focused exclusively on performance measurement.

### 67. Fixed-Point CDF Scaling for Solitaire Samplers
- **Insight**: Solitaire samplers (`naive`, `venkatraman`) store a cumulative distribution function (CDF) to select an index proportional to its weight during `Draw()`.
- **Problem**: Comparing a freshly-drawn `rng.Float64()` against a `[]float64` CDF on every `Draw()` call keeps the comparison in floating point, which is slower than an integer compare and inconsistent with this project's "Fixed-Point Sampling" convention (see `AGENTS.md`).
- **Lesson**: Precompute the CDF once at construction as `[]uint64` scaled by `2^64`, forcing the last entry to `^uint64(0)` to guarantee termination, then compare with a single `rng.Uint64() <= probs[i]` in `Draw()`. **Caveat**: non-final entries are computed as `uint64(cumulative * 2^64)`; if float rounding ever drives an intermediate cumulative sum to exactly `1.0`, the cast becomes an out-of-range float64→uint64 conversion (implementation-defined, not guaranteed to saturate in Go). Clamp or special-case intermediate entries that reach `1.0` if this is ever observed in practice.

### 68. `urand.Source.Float64() ∈ [0,1)` Can Legitimately Return Exactly 0.0
- **Insight**: Several reservoir samplers (`vitterz`, `efraimidis`) feed `rng.Float64()` directly into `math.Log()` to derive a skip distance or exponential key.
- **Problem**: `Float64()`'s documented contract is the half-open interval `[0,1)`, which legitimately includes `0.0` (a real, reproducible ~1-in-2^53 event for a 53-bit-mantissa generator, not a theoretical edge case). `math.Log(0)` is `-Inf`, and depending on how that `-Inf` is then used, it can silently become `+Inf` through a sign flip, cascading into an infinite loop (confirmed in `vitterz.go`'s backward-recurrence loop, which never terminates once its loop bound is `+Inf`).
- **Lesson**: Any call site that computes `math.Log(rng.Float64())` must guard against exactly `0.0` with a retry loop (`for u == 0.0 { u = rng.Float64() }`), not just assume the half-open interval excludes it in practice. `efraimidis.go` already had this guard; it had not been applied consistently to every other call site in the same package family — when fixing this class of bug, grep the whole package tree for the same raw pattern (`math.Log(...Float64())`), don't stop at the first instance found.

### 69. Guard Error-Bound Formulas Against Both Non-Positive Inputs and Near-Singular Boundaries
- **Insight**: Sketch `Init(epsilon, delta, ...)` methods convert error-bound parameters into allocation dimensions (`width`, `depth`) via formulas like `ceil(c/epsilon)` or `ceil(log(1/delta)/denominator)`.
- **Problem**: Two distinct failure modes exist and both must be checked, not just one: (1) non-positive `epsilon`/`delta` make the dimension formula produce a negative or `Inf` result, which Go's `int64(float64)` conversion turns into `math.MinInt64` (not a clean overflow or panic at the cast site) — the actual panic only surfaces later at `make()` with a confusing "negative length" error far from the real cause; (2) a parameter legitimately inside its documented valid range but near a formula's singularity (e.g. `k` just above a `k > 2` boundary where a denominator tends to zero) can produce a *valid-looking* enormous positive dimension that doesn't panic but instead attempts a multi-GB/TB allocation.
- **Lesson**: Validate both ends explicitly — reject non-positive inputs *before* computing the dimension formulas (not after, since Go evaluates `var` block initializers before any guard clause below them), and separately bound the *product* of all resulting dimensions (not each dimension individually) against a fixed sane ceiling before casting to int. Checking dimensions individually is not sufficient: in `countsketch.Init`, `depth` alone passed a `< MaxInt32` check while `depth*width` still demanded a ~1.3 TB allocation — confirmed by actually reproducing the OOM, not just reasoning about it.

### 70. A Recurrence Parameter Reinitialized Instead of Updated Looks Correct But Defeats the Algorithm's Whole Point
- **Insight**: Li (1994)'s Algorithm L (`pkg/sampling/reservoir/algl`) maintains a running parameter `W` that must shrink monotonically across the stream (`W := W * exp(log(U)/k)` on every replacement) — that decay is literally the mechanism making skip distances grow with `n`, the entire efficiency claim over Algorithm R.
- **Problem**: The implementation called the same `initW()` routine both at initial reservoir-fill time (correct: draw a fresh `W`) and at every subsequent replacement (incorrect: redraw `W` from scratch again instead of multiplying the existing value by a fresh factor). The bug produced plausible-looking output — valid reservoir contents, no panics, no out-of-range values — because the bug only skews the *distribution* of which stream positions get replaced, not any structural invariant a type system or a basic "does it crash" test would catch.
- **Lesson**: When a paper's algorithm defines a recurrence (`X := f(X, draw)`), grep every call site of the function that computes the next value and verify each one actually feeds in the *previous* state rather than a fresh/default one — a shared init-style helper reused for both "first draw" and "subsequent update" is a common place for this to hide. A single differential test that asserts the parameter strictly moves in its expected direction across repeated operations (here: `W` strictly decreases) catches this class of bug directly, independent of any higher-level statistical test.

### 71. Fixing the Conditional-Selection Weight in an Approximate Sampler Can Be Correct Yet Still Leave a Visible Residual Error
- **Insight**: `pkg/sampling/subset/poisson` draws a random total count `S ~ Poisson(lambda)` then uses Walker's Alias method to pick which `S` items are included. Conditioning the independent-Bernoulli joint distribution on a fixed `S=s` shows the *exact* conditional distribution over same-size inclusion sets is proportional to each item's odds `w_i/(1-w_i)`, not its raw weight `w_i` — a direct algebraic identity, not an approximation.
- **Problem**: The code used raw weight `w_i` as the Alias selection weight, which is provably wrong per that identity and empirically produced far worse MaxErr than the raw-weight scheme on heterogeneous-weight distributions. But even after fixing the odds weighting, a second, independent approximation remains: `S` itself is drawn from `Poisson(lambda)` as a stand-in for the true Poisson-Binomial distribution of the independent-Bernoulli sum, an approximation whose own error is bounded by Le Cam's theorem in terms of `sum(w_i^2)` — not small whenever individual weights aren't small. A naive "does MaxErr hit zero now" check would have looked like the fix failed, when in fact it succeeded at the one thing it could fix.
- **Lesson**: When an algorithm is explicitly documented as an *approximation* with a cited theoretical error bound (not an exact method), isolate which specific step a bug lives in before writing a regression test, and calibrate that test's tolerance against a reference simulation of the *fixed* code (not an arbitrarily-chosen tight number) — otherwise the test either passes rare-flakily on an inherent, undocumented-but-expected residual, or quietly demands a level of accuracy the chosen algorithm was never designed to provide. Document the irreducible residual in the package's own README so a future reader doesn't mistake it for an unfixed bug.

### 72. A README's Own Written Derivation Can Disagree With Its Own Boxed Final Formula
- **Insight**: `pkg/heavyhitter/hierarchical-constant` generalizes the thesis's Theorem 5 (proven only for branching factor k=2) to arbitrary k via a `granularity` parameter. The package's own README spelled out the generalized leaf-level union-bound derivation in prose (`E[V] ~ 4k/(delta*phi)`, Markov threshold `2/delta`), but the boxed final result it stated — and the formula actually implemented in code — was `delta^2*phi/(4*k^2)` (quadratic in k), which does not follow from its own stated derivation steps (those give `delta^2*phi/(8*k)`, linear in k). Both formulas coincide exactly at k=2 (the thesis's only proven case), which is exactly why this went unnoticed: nothing exercises k>2 against the thesis's own numbers, since the thesis has none to check against.
- **Problem**: A formula that merely matches a paper's single worked example (here, k=2) is not evidence the general-k version is correct — the worked example is degenerate precisely where the generalization's free parameter has no effect yet. The wrong formula wasn't unsafe (it was *more* conservative — smaller delta, bigger/more accurate bottom sketch — so no error-bound violation resulted), but it was unjustified by any cited or derived math, violating this repo's "every error bound must be grounded" standard.
- **Lesson**: When a package's own documentation shows its work (a derivation, not just a final formula), re-derive the final step yourself and check it against the boxed result — don't assume a present derivation implies the boxed answer was checked against it. When generalizing a paper's proof from a single fixed constant (k=2) to a free parameter, verify the generalized formula at a *second* value of that parameter (k=4 or k=8 here) against a from-scratch re-derivation, not just confirm it reduces correctly at the one value the source paper actually proved.

### 73. A Sequential `Add()` Loop Is Not a Substitute for the Package's Own Bulk `Compress()` When Benchmarking or Testing "Long Run" Behavior
- **Insight**: When adding a benchmark meant to demonstrate that WAH/EWAH's new compressed-domain `Union`/`Intersection` scales with the number of runs rather than universe size, the natural-seeming way to build a "long solid run" test bitmap was a loop of `size` sequential `Add(i)` calls.
- **Problem**: `WAHBitmap.Add`/`EWAHBitmap.Add` only ever append literal/dirty words for newly-touched blocks - they never detect that a just-completed literal block is actually all-0 or all-1 and promote it into a fill/clean run the way the bulk `Compress(data, numBits)` path does. A benchmark built via `size` sequential `Add` calls over an all-set range therefore produced one literal word per ~31/32-bit block (`size/31` separate words), not the single fill/clean run a real compressed representation of that data would have - silently testing the literal-heavy code path instead of the long-run path the benchmark was named for, and showing misleadingly *slow* numbers (milliseconds, scaling with universe size) for what should have been a near-O(1) case.
- **Lesson**: When a benchmark or test needs to exercise a specific compressed-stream shape (a long fill/clean run, a run spanning multiple marker/fill words, etc.), construct it via the package's own bulk encode path (`Compress` on a raw byte buffer) or, for white-box tests, direct struct-literal construction of the exact word stream - never assume an incremental `Add`-based construction produces the same compressed shape a bulk encode would, even when the two are documented to be semantically equivalent (same `Contains`/`Cardinality`/`ForEach` results). Verify the assumption directly (e.g. assert the constructed bitmap's word count or marker count matches the expected compressed shape) rather than trusting it implicitly.

### 74. Re-Derive a Fixed-Point Accept/Reject Direction From a Concrete Numeric Example, Don't Trust a Plausible-Looking Plan
- **Insight**: Converting `systematic`/`succinct`/`nonsystematic`'s `Draw()` from a single `rng.Float64()` draw-and-split to `rng.Uint64()` + `bits.Mul64` (matching `vose.go`'s existing pattern) requires translating a float rejection test (`rU1 < k+1-frac`) into a `lo`-vs-`cutoff` `uint64` comparison. Two superficially-reasonable directions exist (`acceptCutoff = frac*2^64` with `accept iff lo < cutoff`, or `acceptCutoff = (1-frac)*2^64` with `accept iff lo >= cutoff`) and only one is correct.
- **Problem**: A plan/summary handed into the task explicitly proposed the first (wrong) direction for all three samplers. It read as plausible because both directions give the *same marginal accept probability* in isolation (`frac` either way) - the bug only shows up once you trace through the *actual* algebraic substitution (`u = rU1 - k` must equal `lo/2^64` exactly, since `rU1 = hi + lo/2^64` bit-for-bit by construction of `bits.Mul64`), not just "does the probability look right".
- **Lesson**: For this exact class of float-to-fixed-point rejection-sampling conversion, don't pattern-match against a cited template or trust a provided derivation at face value - re-derive the accept/reject inequality from the original float formula by direct substitution, then sanity-check it against a tiny hand-computable example (here: a 2-item, 3-slot case solved by explicit renewal-argument arithmetic) and confirm the result matches the *target* distribution, not just that it's self-consistent. Computing the wrong direction here would have silently inverted every rejection test while still appearing to "work" (in-bounds results, no panics, roughly-weighted-looking output) for any single ad-hoc manual test - only a known-answer calculation catches it.

### 75. A Benchmark Regression on a Shared/Laptop CPU Can Be Scheduler Noise, Not the Code Change - Confirm With a Same-Process, Single-CPU A/B
- **Insight**: After converting `succinct.Draw()` to the fixed-point scheme (lesson 74), the naive before/after benchmark comparison (`go test -bench=. -count=5` run as two separate invocations, default `GOMAXPROCS`) showed Draw *regressing* ~9-19%, while the sibling `systematic`/`nonsystematic` conversions showed clear improvements from the same category of change - an inconsistent-enough result to warrant investigation rather than acceptance, per this project's "benchmarks must not just assert no regression, they must prove it" standard.
- **Problem**: Two separate `go test` process invocations, run minutes apart on an 8-thread laptop CPU already warmed up by a preceding slow correctness-test run, are not a controlled comparison - thermal throttling and core/frequency-state drift between runs can easily produce a double-digit-percent delta with zero code difference. Confirmed this was the actual cause (not a real regression) by: (1) reconstructing the pre-conversion code as a second type in the same test binary and running `BenchmarkDrawOld`/`BenchmarkDrawNew` back-to-back in one process, which still showed ~70-90% variance on this machine under default scheduling; (2) re-running both the real old-vs-new comparison (via temporary `git checkout --`/restore-from-backup of the single file under test, never a bare `git stash`) and a dedicated old-vs-new one *with* `-cpu=1` to pin the benchmark goroutine to one logical core, which collapsed variance to single digits and showed the new code 9-45% *faster* across all three samplers, consistent with the other two.
- **Lesson**: On a noisy/shared/laptop CPU, a single pair of separately-invoked `go test -bench` runs is not sufficient evidence of a regression (or an improvement) when the delta is within ~20%: rerun with `-cpu=1` to remove scheduler/thermal variance, and if still in doubt, put both the old and new implementation in the *same* test binary for a same-process A/B rather than trusting two runs separated in time. Keep an exact backup of any file you temporarily revert for this purpose and diff it back after restoring - never rely on memory to reconstruct what you changed.

### 76. Preserving "Existing Semantics Exactly" During an Arithmetic-Only Conversion Can Mean Preserving a Severe, Pre-Existing Bug - Verify, Don't Assume, That the Algorithm Was Correct Before Converting It
- **Insight**: `pkg/sampling/solitaire/succinct`'s `Draw()` is supposed to run its rejection test exactly once per item, on that item's first slot in the conceptual array (mirroring `systematic.go`'s `k == 0 || a[k-1] != res` check). Instead it checks the bit *after* the current slot (`bv.Uint8(k+1, 1)`), which identifies an item's *last* slot, not its first - except item 0, which is additionally forced via an explicit `k == 0` clause regardless of whether slot 0 is actually item 0's last slot.
- **Problem**: For any item whose run spans more than one slot, this mismatch means the rejection test fires either 0 or 2 times instead of exactly once per item. Item 0 is hit hardest: if its run spans more than one slot, the test fires at *both* ends; if its acceptance fraction (`frac0`, derived from how `weights[0]*n/sum` splits into an integer and fractional part) happens to land on exactly 0 - a common, not edge-case, occurrence, e.g. any uniform-weights input - item 0 is starved to *exactly* zero probability. Confirmed empirically (not just derived): 5 equal weights, 2,000,000 draws, item 0 selected 0 times. This was pre-existing in the unconverted float64 code (confirmed by reverting to it and re-running the same probe) - the fixed-point conversion task's own scope explicitly said "preserve existing math/semantics, only change the arithmetic representation", so this bug was deliberately left in place, not fixed, and flagged prominently in the task's final report instead.
- **Lesson**: Before converting an algorithm's *arithmetic representation* (float to fixed-point, or any similar representation-preserving refactor), verify with a concrete worked example or an empirical probe that the *pre-conversion* algorithm actually produces the distribution/invariant it's documented to produce - don't assume "it already works" just because existing tests pass, especially when those tests use a tolerance loose enough (here, an absolute 0.02 at n=10,000, where per-item true probabilities are ~0.0001-0.001) to never detect the bug in question. A `go test` suite passing is not proof of algorithmic correctness if its tolerance was calibrated for a different purpose (catching gross breakage at scale) than the one now being asked of it (certifying a conversion preserves correct behavior).

### 77. A "Duplicate Check" Guard Can Cost O(k) on Every Call, Not Just on Actual Duplicates
- **Insight**: `pkg/cardinality/mincount` keeps an explicit top-k list of smallest hash values (unlike register-based estimators like HyperLogLog, whose per-register max/set update is naturally idempotent under a repeated `Add` with no extra check needed at all). Re-adding the same item here needed an explicit duplicate guard to avoid double-counting it.
- **Problem**: The guard was a linear scan over the *entire current heap* (`for i := 0; i < s.count; i++ { if s.heap[i] == u {...} }`), and it ran unconditionally on every `Add` call that passed the initial `u >= heap[0]` fast-reject check - i.e. for every genuine candidate item, not just for the rare true duplicate. A benchmark reusing the existing shared cross-estimator benchmark (which re-adds the same bounded data array across calibration-induced `b.N` growth, eventually wrapping into heavy repeat traffic) would have partly exercised this, but gave noisy, hard-to-attribute numbers; an isolated microbenchmark (fill the heap once, then time only repeated re-adds of one already-present item) cleanly showed the old code scaling linearly with k (k=64: ~110ns, k=1000: ~780ns, k=10000: ~12,500ns) against a flat ~30-38ns after the fix.
- **Lesson**: When a correctness guard needs to check "have I already recorded this specific value among a bounded working set," prefer an auxiliary structure that mirrors *exactly* that bounded working set (here: a `map[uint64]struct{}` kept in lockstep with every heap insert/evict/swap, so it never exceeds the same O(k) space budget the sketch already allocates) over a linear scan - the scan's cost is paid by every caller, not just the ones triggering the condition it guards against. When benchmarking a fix like this, don't rely solely on a pre-existing shared benchmark that reuses one estimator instance across many calibration iterations with wraparound data (`data[i % streamSize]` against a growing `b.N`) - it conflates steady-state behavior with recalibration noise; write a dedicated microbenchmark that isolates the exact operation sequence the fix targets.

### 78. A Claimed O(1) Select Can Hide an Un-Indexed Linear Fallback That Only Shows Up at Low Density
- **Insight**: `pkg/bitvector/bselect/select9` had a primary inventory (one sampled absolute position per 512 ones) exactly matching Vigna (2008)'s select9, but the paper's construction is *two*-level - a secondary inventory indexing positions *within* each primary block is what actually bounds the between-samples gap to O(1) ("four cache misses" worst case). The implementation only had the primary level; between two samples it fell back to a plain word-by-word linear scan with nothing bounding how many words that scan could touch.
- **Problem**: This bug is invisible at any single density and invisible to a unit test that only checks correctness - `Select` returns the right answer regardless of how many words it has to scan to find it. It only shows up as a *performance* regression, and only once density gets low enough that "words until the next sampled one" becomes large - a dense (10%) benchmark run looks perfectly fine (hundreds of ns), masking a cost that grows roughly linearly in `1/density` and reaches hundreds of microseconds per call at realistic sparse densities (0.01%). A README/doc-comment table had been confidently annotating this as "$O(1)$" the whole time, because nobody had benchmarked it across a density sweep - only at one fixed, moderately dense setting.
- **Lesson**: For any structure whose paper-cited complexity bound is supposed to be density/distribution-independent (rank/select directories, succinct indexes, sketches with "worst case" claims), don't trust a single benchmark density as evidence the bound actually holds - sweep density (or whatever parameter the bound claims independence from) by at least 2-3 orders of magnitude and confirm the cost stays flat before believing a doc comment's complexity claim, your own or an existing one. When the fix only needs to bound the worst case (not match the paper's exact space-optimal encoding), a deliberately simplified adaptation (here: two tiers instead of the paper's six, a single word-span threshold instead of density-dependent bit-packing) is a legitimate, lower-risk choice as long as it's documented as a simplification, not a reproduction, and structured (isolated fields/consts, a dedicated threshold-sweep benchmark) so a later, more faithful implementation can be compared against it on equal footing.

### 79. A Prior Session's OCR Text Extraction Mislabeled the Very Quantity It Was Extracting, and Only a Direct PDF Re-Read Caught It
- **Insight**: Implementing `Select9Six` (the paper's full six-tier secondary-inventory scheme, as a follow-up comparison against the already-merged simplified two-tier `Select9`) started from a prior session's plain-text PDF extraction of the relevant paper section, which listed the six tier conditions as if the threshold variable `s` were measured directly in 64-bit words ("span <2 words", "span <16 words", ...). Re-reading `papers/vigna_broadword_2008.pdf` pages 7-9 directly (image rendering, not the text extraction) showed `s` is actually defined as `(q\d)\alpha - (p\d)\alpha` with d=64 (word size) and alpha=4 - i.e. `s` is the span measured in units of *4-word chunks*, not single words. The real word-span boundaries are `s`'s stated thresholds (2, 16, 128, 256, 512) each multiplied by alpha=4: 8, 64, 512, 1024, 2048 words - a uniform 4x rescaling the extraction had silently dropped.
- **Problem**: Had the extraction's numbers been used as-is, every tier boundary would have been wrong by a factor of 4 - not a crash, not a test failure (the implementation would still be internally self-consistent and pass every correctness test, since tier assignment is just an internal performance-routing decision, not something user-visible), just a quietly mis-tuned structure that gives up most of the six-tier scheme's actual benefit (far more blocks would fall into the explicit-position tiers than the paper intends, eroding exactly the space advantage the whole exercise exists to demonstrate) while still *appearing* to work and to "implement all six tiers." This is the dangerous failure mode for research-grounded code: a plausible-looking, silently-wrong constant that no test will ever catch because it doesn't violate any invariant the tests check.
- **Lesson**: When a task explicitly says "verify against the actual PDF, the extraction may have OCR/layout artifacts," treat that as load-bearing even when the extraction *looks* clean and specific (exact numbers, no garbled OCR characters) - a wrong *unit* or *scaling factor* is a much more dangerous and harder-to-spot failure than garbled text, because it reads as confidently as the correct version. For any paper-derived formula involving more than one named constant (here: d and alpha both appearing in the threshold derivation), re-derive the formula from the source text yourself rather than trust a second-hand restatement of just its final numbers, and sanity-check the derived constants against something independently known (here: the paper's own worked example, "d=64, alpha=4 ... we can get to the point where we are recording the positions of all d*sqrt(d)=512 bits using 128 words of secondary storage" - 128 words is exactly the s<128 tier's own boundary times 1, confirming s is already in "words available," not "words of span," a second independent check beyond just re-reading the enumerated list).

### 80. A Deterministic Test Bitmap's "First Block" Can Silently Disobey the Construction Rule Every Other Block Follows
- **Insight**: Testing `Select9Six`'s exact tier boundaries required constructing primary blocks (the span between two consecutive 512-one samples) with a precisely chosen word span, by spacing 512 ones evenly across a fixed bit range per block. The intended invariant - "block b spans exactly `blockBits` bits" - telescopes correctly for blocks 1..n-1 (each one measured from the *previous* block's last sampled bit), but block 0 has no predecessor: it's measured from absolute bit 0 to its own last sample, which sits `spacing-1` bits short of `blockBits` (the last 512th-indexed one lands at `(step-1)*spacing`, not `step*spacing`). For coarse spacing values this shortfall was enough to push block 0's measured span into the tier *below* the one every other identically-constructed block actually landed in.
- **Problem**: A test asserting "every block in this deterministically-constructed bitmap should land in tier X" failed specifically and only on block 0, for the two largest tier boundaries tested (1024 and 2048 words) - not because the implementation was wrong (blocks 1 and 2 were correctly classified), but because the test's own construction didn't produce a uniform bitmap the way it was implicitly assumed to. Debugging this requires distinguishing "the code under test is wrong" from "the deterministic fixture the test builds doesn't actually satisfy the invariant the test assumes" - the second is just as common with hand-constructed boundary-condition fixtures as the first is with the code itself.
- **Lesson**: When hand-constructing a deterministic fixture meant to exercise a specific boundary condition via a repeating/telescoping pattern (every block/record/chunk "the same" by construction), don't assume the *first* instance is representative - it's frequently the one instance with no predecessor to telescope from, and so measures differently from every instance after it. Either special-case it out of boundary assertions (check instances 1..n-1, as done here) or construct the fixture so the first instance also has an explicit predecessor (e.g. a throwaway leading block before the ones actually being measured).

### 81. Fixed, and Verified by Reproducing the Bug First: `succinct.go`'s First-Occurrence Check Was Off By One Slot
- **Insight**: Lesson #76 documented, but deliberately left unfixed (out of scope for that task), `pkg/sampling/solitaire/succinct`'s item-0-starvation bug: `Draw()` checked `bv.Uint8(k+1, 1)` to decide whether slot `k` is an item's designated rejection-test slot. The boundary bits this package sets (one per item, at that item's *starting* offset, via `bv.SetUint8(offset, 1, 1)` in `New`) mark the *first* slot of items 1..n-1 - so the correct check is `bv.Uint8(k, 1)` (the slot itself), matching `systematic.go`'s `k == 0 || a[k-1] != res` first-occurrence check via a different (direct-marking) encoding. The one-slot offset meant the test fired on each item's *last* slot instead, and for item 0 specifically fired at *both* the forced `k == 0` case and (whenever item 0's run spans more than one slot) its actual last slot too - double-testing it while every other item was tested once, at the wrong slot.
- **Problem**: Verifying a one-line arithmetic fix like this by reasoning alone isn't enough - re-introduced the bug (reverted the fix, re-ran the new regression test) and confirmed it reproduces the exact reported symptom (item 0: 0/2,000,000 selections, items 1-4 each inflated from 0.20 to ~0.25) before re-applying the fix, so the new test is confirmed to actually catch this specific bug rather than passing vacuously regardless of which line is in effect.
- **Lesson**: When fixing a bug a prior task found, documented, and deliberately left unfixed (not one freshly introduced by your own change), don't just apply the one-line fix and trust the existing test suite to validate it - write a regression test that targets the bug's own exact pathological case (here: uniform weights, which make every item's acceptance fraction exactly 0), and prove the test is load-bearing by temporarily reverting the fix and confirming the test fails with the originally-reported symptom, not just that it passes with the fix in place. A test that passes both before and after a fix proves nothing about the fix itself.
