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

## Hierarchical Heavy Hitters & Benchmarking

### 9. Decoupling Logarithmic Base and Branching Factor in Tree-based Streaming
- **Insight**: In Hierarchical Heavy Hitter (HHH) algorithms, the logarithmic `base` (for sizing Count-Min sketches) and the tree `branching factor` $k = 2^{\text{granularity}}$ are conceptually and mathematically distinct parameters.
- **Lesson**: Do not couple them in UI visualization, dashboards, or test configurations. Treat the sketch's base as independent, and parameterize HHH tests and filters directly with `granularity` / branching factor `k` and universe size `uni` to ensure maximum scaling flexibility and clarity.

### 10. Large Universe Scale Sweeps for Hierarchical Sketches
- **Problem**: Small universe sizes (like $1024$) are too tiny to accurately measure the scaling properties, cache locality, and branching overhead of Hierarchical Heavy Hitter trees.
- **Lesson**: Use large, realistic universe sizes ($2^{20}$ up to $2^{26}$) in benchmarks. Sweeping these sizes under identical $\phi, \epsilon, \delta$ bounds provides realistic operational insight into hierarchical depth overhead, and guarantees zero-allocation performance holds at production scale.

### 11. Theorem 10: Count-Median Sketch Width/Epsilon Scaling in HHH
- **Insight**: In heavy hitter algorithms, standard Count-Min sketches have counter width $O(1/\epsilon)$, while standard Count-Median sketches have counter width $O(1/\epsilon^2)$. This difference results in extreme memory overhead and a dramatic slowdown for Count-Median sketches at small $\epsilon$ values.
- **Lesson**: Per Theorem 10 of the thesis, we can achieve identical $L_1$ error guarantees with Count-Median sketches by scaling the input approximation factor $\epsilon_{\text{effective}} = \sqrt{\epsilon}$. This scales the width back down to $O(1/\epsilon)$ to perfectly align with Count-Min width.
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
