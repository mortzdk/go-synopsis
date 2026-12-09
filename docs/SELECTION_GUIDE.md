# Synopsis Algorithm Selection Guide

This guide helps engineers and researchers select the optimal algorithm for universal hashing, frequency estimation, heavy hitter tracking, and discrete/subset/reservoir sampling based on their specific workload requirements, memory constraints, accuracy bounds, and stream models.

All benchmark performance statistics and space footprints cited in this guide are grounded in actual execution logs of the Synopsis project on an Intel(R) Core(TM) i7-6820HQ CPU @ 2.70GHz.

---

## 1. Universal Hashing ([pkg/uhash](../pkg/uhash))

Universal hash functions are the mathematical foundation of sketches, filters, and randomized selection. Choosing the right hashing algorithm determines your update throughput.

| Family / Algorithm | Independence | Latency (ns/op) | Modulo Division Overhead | Space | Best For |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **[Carter-Wegman (P2)](../pkg/uhash)** | 2-universal | **~6.4 - 7.6 ns** | None (bitwise mask) | 48 B | Power-of-two sketches (Count-Min, SBF) |
| **[Multiply-Shift (P2)](../pkg/uhash)** | 2-universal | **~3.8 - 4.5 ns** | None (bitwise mask) | 48 B | Power-of-two widths, absolute zero allocation |
| **[CLHASH (P2)](../pkg/uhash)** | almost-universal | **~12.6 ns** | None (bitwise mask) | 48 B | High-throughput systems on CPUs with `PCLMULQDQ` |
| **[Poly1305](../pkg/uhash)** | almost-universal | **~32.0 - 39.0 ns** | None | 48 B | Cryptographic-strength universal evaluation |
| **[PM+](../pkg/uhash)** | almost-universal | **~15.1 - 15.2 ns** | Modulo division ($2^{61}-1$) | 48 B | Hashing large integer keys with high statistical uniformity |
| **[Tabulation](../pkg/uhash)** | 3-independent | **~16.6 - 16.7 ns** | None | 16 KB | General-purpose sketches (Cuckoo hashing, Count-Sketch) |
| **[Twisted Tabulation (P2)](../pkg/uhash)** | 2-universal (exact) + stronger Chernoff concentration | comparable to Tabulation | None (bitwise mask) | ~18 KB | Keys that may be adversarially correlated, where simple Tabulation's independence alone isn't a strong enough guarantee |
| **[Zobrist](../pkg/uhash)** | $k$-independent | **~323 - 325 ns** | None | 48 B | Incremental/combinatorial board-game hashing |

### Selection Decision Tree
1. **Are your sketch widths power-of-two (P2)?** 
   - Choose **[Carter-Wegman (P2)](../pkg/uhash)** or **[Multiply-Shift (P2)](../pkg/uhash)**. By avoiding hardware modulo division (`%`), latency drops from **~14 - 15 ns** to **~3.8 - 7.6 ns** depending on family.
2. **Do you require 3-independence?**
   - Choose **[Tabulation](../pkg/uhash)**. Note: Initialization takes **~10 µs** and allocates **16 KB** of table memory, but subsequent hash lookups are very fast (~16.6 ns).
3. **Does your hardware support CLMUL?**
   - Choose **[CLHASH](../pkg/uhash)** for rapid vectorization of large blocks on x86-64.
4. **Do you need incremental hashes for state changes?**
   - Choose **[Zobrist](../pkg/uhash)** (which evaluates state changes step-by-step).
5. **Are your keys potentially adversarially correlated, not just arbitrary/random?**
   - Choose **[Twisted Tabulation](../pkg/uhash)** over plain Tabulation. It keeps the exact same `1/m` pairwise collision bound (`Universal()=1.0`) and a near-identical cost profile, but a low-cost Feistel-style twist proves materially stronger Chernoff-style tail concentration over the whole key universe rather than just the bucket count - useful wherever simple Tabulation's 3-independence alone isn't a strong enough guarantee (e.g. small bucket counts like a coin-toss hash, or keys chosen by an adversary aware of the hash family).

---

## 2. Frequency Estimation / Sketches ([pkg/frequency](../pkg/frequency))

Sketches estimate the frequency of items in a high-velocity stream using sub-linear memory.

| Algorithm | Stream Model | Error Bound | Update (P2) | Point (P2) | Space | Best For |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **[Count-Min (CM)](../pkg/frequency)** | Turnstile (strict)* | $L_1$ (overestimation) | **~57.8 ns** | **~49.3 ns** | $O(1/\epsilon \log(1/\delta))$ | Standard streaming frequencies where overestimation is acceptable |
| **[Count-Min with Conservative Update (CMS-CU)](../pkg/frequency)** | Cash-Register | $L_1$ (overestimation, never worse than CM) | ~1.5x CM's Update (extra min-scan) | ~CM's Point | $O(1/\epsilon \log(1/\delta))$ | Cash-register-only streams where CM's overestimation should be minimized at no extra space cost |
| **[Count-Median (CD)](../pkg/frequency)** | Turnstile (strict)* | $L_1$ (reduced bias) | **~1107 ns** | **~1864 ns** | $O(1/\epsilon \log(1/\delta))$ | Minimizing positive collision bias on cash-register streams |
| **[Count-Sketch (CS)](../pkg/frequency)** | Turnstile (strict)* | $L_2$ (unbiased) | **~5836 ns** | **~6080 ns** | $O(1/\epsilon^2 \log(1/\delta))$ | Streams with insertions and deletions, or highly skewed distributions |
| **[WavingSketch](../pkg/frequency)** | Cash-Register | Unbiased (Swapping) | **~35.2 ns** | **~19.9 ns** | $O(\text{buckets})$ | High-throughput, low-error tracking of Zipfian streams |
| **[SBF (Spectral Bloom Filter)](../pkg/frequency)** | Turnstile (strict)* | Compact membership + count | **~98.2 ns** | **~100.8 ns** | Very low | Very small streams, set cardinality checks, or membership counts |

\* "Turnstile (strict)": decrements are allowed as long as every item's true frequency stays non-negative at all times (per `AGENTS.md`'s stream-model convention); decrementing an item below its true zero point is a caller error none of these sketches can detect.

> [!TIP]
> Always prefer power-of-two widths via `InitFixed` (e.g. `countmin.New().InitFixed(hash, base, 1024, depth)`) over `Init`-derived widths when your sizing allows it. Power-of-two widths run up to **2.5x faster** by replacing the modulo-division index with a bitwise `& (w-1)` mask - though the gain varies by sketch: Count-Min, Count-Min-CU, and Count-Median see the full ~1.5-2x; Count-Sketch sees only ~1.0-1.3x since its sign-hash and median-extraction costs dominate.

---

## 3. Cardinality Estimation ([pkg/cardinality](../pkg/cardinality))

Cardinality estimators approximate the number of distinct items seen in a stream using sub-linear memory - from a few dozen bytes up to a few KB, regardless of whether the stream has thousands or billions of distinct values.

| Algorithm | Representation | Add (ns/op) | Estimate (ns/op) | Space (p=12) | Error (ARE) | Best For |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **[HyperLogLog (HLL)](../pkg/cardinality/hyperloglog)** | Dense registers, harmonic mean | **~8.6 ns** | ~8.2 µs | 4,136 B | ~2.8% | The standard default for high-cardinality streaming pipelines |
| **[HyperLogLog++ (HLL++)](../pkg/cardinality/hyperloglogplusplus)** | Sparse list, converts to dense | **~11.1 ns** | ~11.1 µs | 4,192 B (dense) | ~2.8% | Workloads where low-to-moderate cardinalities dominate and the sparse representation's memory savings matter |
| **[LinearCounting](../pkg/cardinality/linear)** | Bitset | ~29.2 ns | **~32.4 ns** | 8,248 B | **~0.5%** | Small-to-moderate, bounded-cardinality streams needing the best accuracy per byte |
| **[AdaptiveCounting](../pkg/cardinality/adaptive)** | LinearCounting + LogLog hybrid | ~9.8 ns | ~6.6 µs | 4,144 B | ~4.3% | Streams whose cardinality isn't known in advance - transitions automatically between the two regimes |
| **[LogLog](../pkg/cardinality/loglog)** | Dense registers, geometric mean | ~9.3 ns | ~6.5 µs | 4,136 B | ~4.3% | Baseline comparison; superseded by HyperLogLog's lower variance at equal space |
| **[MinCount (k-Minimum Values)](../pkg/cardinality/mincount)** | Bounded min-heap of hashes | ~19.5 ns | **~7.1 ns** | 6,072 B | ~2.8% | Workloads that call `Estimate()` far more often than `Add` - its estimate needs no per-call register sweep |
| **[HyperBitBit](../pkg/cardinality/hyperbitbit)** | Two 64-bit words | **~8.5 ns** | ~37.2 ns | **24 B** | ~25.8% | Ultra-constrained memory (a hard cap under 1 KB) where a rough approximation is acceptable |
| **[FM_Sketch (Flajolet-Martin)](../pkg/cardinality/fm)** | Trailing-zero bit vectors | ~17.7 ns | ~52.7 µs | 32,816 B | ~1.0% | Historical/baseline comparison; superseded by every other algorithm here on both space and `Estimate()` latency |

(Measured at precision $p=12$ (4,096 registers / buckets) on a Uniform distribution with ~43,300 true distinct values; see [pkg/cardinality/cardinality_benchmark_test.go](../pkg/cardinality/cardinality_benchmark_test.go). `Estimate()` latency varies by 3+ orders of magnitude across algorithms because several (`HyperLogLog`, `HyperLogLog++`, `LogLog`, `AdaptiveCounting`, `FM_Sketch`) recompute a fresh $O(m)$ pass over every register on each call, while `LinearCounting` and `MinCount` do not - this matters far more than `Add` latency for workloads that query cardinality frequently, e.g. a live dashboard.)

### Selection Decision Tree
1. **Is this a standard high-cardinality pipeline with no unusual constraints?**
   - Choose **[HyperLogLog](../pkg/cardinality/hyperloglog)** at $p=12$ (4,096 registers). It's the industry-standard default for good reason: predictable $1.04/\sqrt{m}$ error, moderate space, and bias correction only matters more at the margins HLL++ targets.
2. **Is memory hard-capped under 1 KB?**
   - Choose **[HyperBitBit](../pkg/cardinality/hyperbitbit)**. Its ~25% error is the price of a 24-byte footprint - acceptable for rough cardinality triggers, not for billing-grade counts.
3. **Is the stream's cardinality small, bounded, or unknown in advance?**
   - Choose **[LinearCounting](../pkg/cardinality/linear)** for the best accuracy-per-byte at small/bounded scale, or **[AdaptiveCounting](../pkg/cardinality/adaptive)** if cardinality could swing between small and large and you don't want to pick in advance.
4. **Do low-to-moderate cardinalities dominate your workload, with memory at a premium while counts stay small?**
   - Choose **[HyperLogLog++](../pkg/cardinality/hyperloglogplusplus)**. Its sparse representation only pays HyperLogLog's full dense-register cost once the stream outgrows it.
5. **Is `Estimate()` called far more often than `Add()` (e.g. a live-updating dashboard)?**
   - Choose **[MinCount](../pkg/cardinality/mincount)**, whose `Estimate()` doesn't re-scan a full register array on every call, unlike the HLL/LogLog family.

---

## 4. Heavy Hitters ([pkg/heavyhitter](../pkg/heavyhitter))

Heavy hitters identify the top-`k` most frequent items in a stream.

| Algorithm | Stream Model | Key Tracking | Update Latency (k=100) | Query Latency (k=100) | Space (k=100) | Best For |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **[Misra-Gries](../pkg/heavyhitter/misragries)** | Cash-Register | Exact Key | **~123.5 ns** | **~2.9 µs** | **2.8 KB** | Minimal-overhead deterministic tracking |
| **[Space Saving](../pkg/heavyhitter/spacesaving)** | Cash-Register | Exact Key | **~130.9 ns** | **~3.6 µs** | **9.1 KB** | Deterministic tracking with low frequency error bounds |
| **[Lossy Counting](../pkg/heavyhitter/lossycounting)** | Cash-Register | Exact Key | **~134.8 ns** | **~0.7 µs** | **3.7 KB** | Simple epoch-based deterministic tracking |
| **[HeavyKeeper](../pkg/heavyhitter/heavykeeper)** | Cash-Register | Approximate (fingerprint) | **~338.6 ns** | **~3.3 µs** | **~57.8 KB** | Skewed streams with many low-frequency "mouse" flows contending for buckets against a few "elephant" flows |
| **[Count-Min Heap](../pkg/heavyhitter/sketchtopk)** | Cash-Register | Approximate | **~269.2 ns** | **~3.4 µs** | **25.8 KB** | Cash-register tracking under high collision risk |
| **[Count-Median Heap](../pkg/heavyhitter/sketchtopk)** | Cash-Register | Approximate | **~2.9 µs** | **~3.3 µs** | **264 KB** | Collision mitigation with low query latency |
| **[Group Testing](../pkg/heavyhitter/grouptesting)** | Turnstile | Randomized | **~406.5 ns** | **~46.9 µs** | **~4.37 MB** | Recovering heavy keys under heavy deletions |
| **[Sparse Recovery](../pkg/heavyhitter/sparserecovery)** | Turnstile | Peeling-based | **~131.5 ns** | **~8.5 µs** | **28.6 KB** | Recovering exact keys from sparse or cancelled streams |
| **[Standard HHH](../pkg/heavyhitter/hierarchical)** | Turnstile | Range (Trie) | **~1,520 ns** | **~18.8 µs** | **~1.53 MB** | Range tracking where the tightest possible false-positive rate matters more than raw speed/space |
| **[Constant-Space HHH](../pkg/heavyhitter/hierarchical-constant)** | Turnstile | Range (Trie) | **~573 ns** | **~9.1 µs** | **~603 KB** | Range tracking in the common case: faster updates/queries and a smaller footprint than Standard HHH, at a marginal false-positive cost |

### Selection Decision Tree
1. **Are you tracking hierarchical keys (ranges/IP prefixes)?**
   - Choose **[Standard HHH](../pkg/heavyhitter/hierarchical)** or **[Constant-Space HHH](../pkg/heavyhitter/hierarchical-constant)**. Both are approximate range trackers that support the Turnstile model.
   - **Performance Trade-off**: Constant-Space HHH's per-level sketches use a fixed, much larger per-level delta (trading worst-case per-level guarantees for a separate, tightly-sized leaf verification sketch - see that package's README), so it is faster to update (**~2.7x**), faster to query (**~2x**), and uses less memory (**~2.5x**) than Standard HHH across the board (averaged over universes 1M-64M, all granularities, sketch backends, and stream distributions). The trade-off is accuracy, not speed: Standard HHH's stricter union-bound delta allocation gives it marginally fewer spurious results per query (averaging 0.09 false positives and 0.01 actual errors per `Query()` call across the same sweep, vs. 0.15 and 0.02 for Constant-Space HHH - both negligible, and both reach 100% recall on average). Pick Constant-Space HHH by default; pick Standard HHH only when that last sliver of false-positive rate is worth the extra time and space.
2. **Are you tracking flat keys (strings/integers)?**
   - **For Cash-Register (insert-only) streams**:
     - Choose **[Misra-Gries](../pkg/heavyhitter/misragries)** for the lowest memory footprint and update latency.
     - Choose **[Space Saving](../pkg/heavyhitter/spacesaving)** for high accuracy on elements near the threshold.
     - Choose **[Lossy Counting](../pkg/heavyhitter/lossycounting)** for simple, stable frequency buckets.
     - Choose **[HeavyKeeper](../pkg/heavyhitter/heavykeeper)** when the exact-key trackers above are prone to swapping out real heavy hitters under heavy collision pressure: its probabilistic exponential-decay eviction specifically biases retention toward high-frequency items instead of evicting deterministically, at the cost of using a fingerprint (not the exact key) to detect bucket matches.
   - **For Turnstile streams (with insertions and deletions)**:
     - Choose **[Group Testing](../pkg/heavyhitter/grouptesting)** to locate heavy hitter keys when keeping a candidate dictionary is not possible.
     - Choose **[Sparse Recovery](../pkg/heavyhitter/sparserecovery)** (IBLT peeling) if the final dataset is sparse and you need exact keys.
   - **Important caveat for Sparse Recovery's `k`**: unlike every other tracker in the table above, `k` here is not a "top-`k`" slot count - it bounds the *total* number of distinct non-zero items anywhere in the stream, heavy or not (see that package's README's Parameters section). The `(k=100)` column assumes a stream that is itself genuinely that sparse in total item count; on a stream with many more distinct items than `k` - even if only a handful are heavy - recovery degrades or fails outright for every item, including the true heavy ones. It is not a drop-in alternative to Group Testing on an unbounded-cardinality stream: choose it only when you can bound how many distinct items the stream will ever contain, not merely how many you expect to be heavy.

---

## 5. Discrete Distribution Samplers ([pkg/sampling/solitaire](../pkg/sampling/solitaire))

Discrete samplers draw indices from a fixed probability distribution of size $N$.

| Algorithm | Init Time | Draw Latency (ns/op) | Space (N=10000) | Best For |
| :--- | :--- | :--- | :--- | :--- |
| **[Walkers Alias](../pkg/sampling/solitaire/walkers)** | $O(N)$ | **~5.8 ns** | **160 KB** | High-frequency draws from a static distribution |
| **[Vose Alias](../pkg/sampling/solitaire/vose)** | $O(N)$ | **~6.2 ns** | **160 KB** | Standard, stable Alias method implementation |
| **[Quantized Alias](../pkg/sampling/solitaire/quantized)** | $O(N)$ | **~6.5 ns** | **80 KB** | Fixed-point, floating-point-free draw paths on CPU-bound simulations |
| **[FiveTable](../pkg/sampling/solitaire/fivetable)** | $O(N)$ | **~8.4 ns** | **6.8 MB** | Ultra-fast sampling from highly skewed/sparse distributions |
| **[Guide Table](../pkg/sampling/solitaire/guidetable)** | Faster $O(N)$ | **~10.3 ns** | **160 KB** | Medium distributions where initialization cost matters |
| **[Systematic](../pkg/sampling/solitaire/systematic)** | $O(1)$ | **~44.1 ns** | **240 KB** | Stratified interval drawings |
| **[Succinct](../pkg/sampling/solitaire/succinct)** | $O(N)$ | **~67.2 ns** | **83 KB** | Memory-constrained systems (uses **~2x less memory** than standard alias tables) |
| **[Binary Search](../pkg/sampling/solitaire/binary)** | $O(N)$ | **~100.9 ns** | **262 KB** | Direct cumulative distribution function (CDF) searches |
| **[Nonsystematic](../pkg/sampling/solitaire/nonsystematic)** | $O(1)$ | **~101.6 ns** | **76 KB** | Dynamic probability updates |
| **[Venkatraman](../pkg/sampling/solitaire/venkatraman)** | $O(N)$ | **~5.3 µs** | **160 KB** | Alias sampling with alias boundaries verification |
| **[Naive](../pkg/sampling/solitaire/naive)** | $O(N)$ | **~4.9 µs** | **80 KB** | Baseline comparison testing |

---

## 6. Independent Subset Samplers ([pkg/sampling/subset](../pkg/sampling/subset))

Independent subset samplers select a random subset of elements where each element $i$ is included with probability $p_i$.

* **[Linear](../pkg/sampling/subset/linear)**: $O(1)$ init, $O(N)$ draw. Simple, best for small datasets ($N < 1000$).
* **[SSS (Sorted Subset Sampling)](../pkg/sampling/subset/sss)** / **[USS (Unsorted Subset Sampling)](../pkg/sampling/subset/uss)**: $O(N \log N)$ init, $O(\mu \log N)$ expected draw (where $\mu$ is the expected sample size). Ideal for massive datasets ($N \ge 10^5$) where the sample rate is extremely low.
* **[Poisson](../pkg/sampling/subset/poisson)**: $O(1)$ init, $O(S)$ expected draw (where $S$ is sample size). Ensures the chosen sample size follows a Poisson distribution.

---

## 7. Reservoir Samplers ([pkg/sampling/reservoir](../pkg/sampling/reservoir))

Reservoir samplers draw a fixed-size $k$-sample of elements from a streaming source.

### Online (Streaming) Samplers
* **[Algorithm R (Waterman)](../pkg/sampling/reservoir/algr)**: Standard streaming reservoir sampler. Simple and quick updates, but draws random numbers for every streaming element.
* **[Algorithm L (Li)](../pkg/sampling/reservoir/algl)**: High-performance skipping sampler. Calculates how many elements to skip before the next insertion, resulting in extremely fast updates for large streams.
* **[Algorithm Z (Vitter)](../pkg/sampling/reservoir/vitterz)**: Skip-count/rejection-acceptance streaming sampler. An alternative skip-distance derivation to Algorithm L, with comparable update performance on large streams.
* **[A-Res](../pkg/sampling/reservoir/ares)**: Online weighted reservoir sampler. Fits Efraimidis-Spirakis priority-based weighted stream models.
* **[A-ExpJ](../pkg/sampling/reservoir/aexpj)**: Jump-ahead variant of A-Res that skips rejected items without drawing a key for each one — faster than A-Res on weighted streams with many low-weight items.
* **[AChao](../pkg/sampling/reservoir/achao)**: Online weighted reservoir sampler using Chao's algorithm.
* **[VarOpt_k](../pkg/sampling/reservoir/varopt)**: Cohen, Duffield, Kaplan, Lund & Thorup's variance-optimal weighted reservoir sampler — minimizes the variance of per-item inclusion estimates, best when downstream analysis needs low-variance weighted estimates from the sample.

### Offline Samplers
* **[RSTree](../pkg/sampling/reservoir/rstree)**: High-performance sum-path tree reservoir sampler running in $O(k \log n)$ time — the fastest general-purpose offline weighted sampler in this package, per its own benchmarks (40x to 300,000x faster than traditional exact samplers depending on $k$ and weight distribution).
* **[Chao](../pkg/sampling/reservoir/chao)**: Traditional offline weighted sampler running in $O(N)$ time with $O(k)$ space.
* **[Efraimidis](../pkg/sampling/reservoir/efraimidis)**: Priority queue-based weighted offline sampler.
* **[Exact / ExactWalkers](../pkg/sampling/reservoir/exact)**: Rejection-based offline samplers, best for small $k$ relative to $N$.
* **[Systematic](../pkg/sampling/reservoir/systematic)**: Stratified sampling guaranteeing perfect coverage across intervals.

---

## 8. Bitvectors ([pkg/bitvector](../pkg/bitvector))

Bitvectors provide optimized, allocation-free bit manipulation and query operations.

| Implementation | OnesInRange | Uint64 Get | SetUint64 | LeadingZeros | Space | Best For |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **[Bytevector](../pkg/bitvector/bytevector)** | **~70.6 µs** | **~5.3 ns** | **~7.2 ns** | **~353.4 µs** | Lowest | Small bit arrays where alignment is not needed |
| **[Wordvector](../pkg/bitvector/wordvector)** | **~8.9 µs** | **~6.5 ns** | **~8.4 ns** | **~34.2 µs** | Low | High-frequency set/get operations |
| **[Simdvector](../pkg/bitvector)** | **~6.6 µs** | **~6.9 ns** | **~8.3 ns** | **~3.3 µs** | Low | Large vector sweeps and fast range searches on AMD64 |

### Rank Queries ([pkg/bitvector/rank](../pkg/bitvector/rank))
A rank query returns the number of set bits (1s) in the range `[0, i)` of the bitvector.

* **[Rank9](../pkg/bitvector/rank/rank9)**: **Fastest overall (~148.7 ns/op)**. Interleaved directory with ~25% space overhead.
* **[Interleaved](../pkg/bitvector/rank/interleaved)**: **Fast (~156.8 ns/op)** with ~12.5% space overhead.
* **[Poppy](../pkg/bitvector/rank/poppy)**: **Most space-efficient (~159.1 ns/op)** with ~3.2% space overhead (the paper's real 3-level interleaved L0/L1/L2 directory).
* **[Classic Jacobson](../pkg/bitvector/rank/classic)**: Standard Jacobson lookup table (~192.9 ns/op).
* **[EF (Elias-Fano)](../pkg/bitvector/rank/ef)**: Minimal space, average $O(1)$ rank.
* **[RRR](../pkg/bitvector/rank/rrr)**: Entropy-compressed rank queries (~283.8 ns/op).

### Select Queries ([pkg/bitvector/bselect](../pkg/bitvector/bselect))
A select query returns the 0-indexed position of the `j`-th set bit (1) in the bitvector.

* **[RRR](../pkg/bitvector/bselect/rrr)**: **Fastest (~263.4 ns/op)**. Entropy-compressed, uses class/offset encoding (~218 KB space).
* **[Clark](../pkg/bitvector/bselect/clark)**: **Fast (~288.4 ns/op)**. Adaptive multi-level directory with ~5.8 KB space.
* **[Sparse](../pkg/bitvector/bselect/sparse)**: **Space-efficient (~315.9 ns/op)**. Elias-Fano encoding (~67.7 KB space).
* **[Select9](../pkg/bitvector/bselect/select9)**: Constant-time directory using BMI2 hardware acceleration (~2 KB space at this density); at the 10%-density, 1M-bit workload measured here it costs ~644.4 ns/op, trading per-call latency for worst-case guarantees that stay flat as density drops (see [pkg/bitvector/bselect/README.md](../pkg/bitvector/bselect/README.md)).
* **[BinarySearch](../pkg/bitvector/bselect/binarysearch)**: O(log N) search using an external Rank index (~644.5 ns/op).

---

## 9. Bitmaps ([pkg/bitmap](../pkg/bitmap))

Bitmaps layer set/membership/range operations (Add, Contains, Union, Intersection, Rank, Select) on top of a bitvector, trading representation for different space/speed profiles depending on how dense or clustered the set bits are.

| Implementation | Add (Sequential) | Add (Random) | Contains | Union | Intersection | Best For |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **[Dense (Wordvector)](../pkg/bitmap/dense)** | 22.04 ns | **15.75 ns** | 17.18 ns | 5,826 ns | 5,719 ns | Universes where set bits are common enough that a flat bit array is cheap |
| **[Sparse (Wordvector)](../pkg/bitmap/sparse)** | 30.79 ns | 28.67 ns | 21.26 ns | **4,784 ns** | **4,573 ns** | Scattered bits over a huge universe, when WAH/EWAH/Roaring's extra structure isn't needed |
| **[WAH](../pkg/bitmap/wah)** | **8.812 ns** | 122,481 ns | 397.80 ns | 194,746 ns | 193,581 ns | Long, contiguous runs - its 31-bit fill-word encoding wins hardest exactly there, and `Union`/`Intersection` merge directly in the compressed domain |
| **[EWAH](../pkg/bitmap/ewah)** | 277.4 ns | 117,234 ns | **16.31 ns** | 179,048 ns | 179,114 ns | The same compressed-domain-merge profile as WAH with 32-bit (not 31-bit) literal words - usually a close space/speed tradeoff against WAH, occasionally better on one or the other depending on run structure |
| **[Roaring (Wrapper)](../pkg/bitmap/roaring)** | 38.50 ns | 120.50 ns | 18.87 ns | 5,488 ns | 7,686 ns | General-purpose mixed-density sets - by far the best `Add/Random` latency of the compressed formats, and typically the smallest footprint for scattered data (see space table below) |

### Space Footprint (Bytes, via `Add`, not `Compress`)

| Distribution | Dense | Sparse | WAH | EWAH | Roaring | Optimal choice |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **Dense (Contiguous 10K)** | 2,080 | 8,296 | 1,292 | **1,256** | 8,202 | EWAH |
| **Sparse Scattered (1K over 1M range)** | 158,088 | 132,016 | 7,744 | 11,676 | **2,038** | Roaring |
| **Periodic/Structured (every 10th to 100K)** | 16,416 | 16,544 | 12,904 | **12,504** | 15,096 | EWAH |

(See [pkg/bitmap/README.md](../pkg/bitmap/README.md) for the full benchmark methodology and a Rank/Select comparison across all 5 implementations, including the external static rank/select indexes - e.g. Rank9, Select9 - that `Dense`/`WAH`/`EWAH` can export their backing bitvector to for a large additional speedup over their own built-in uncached Rank/Select.)

### Selection Decision Tree
1. **Do you know your data is dense or contiguous?**
   - Choose **[Dense](../pkg/bitmap/dense)** for raw bit-twiddling speed, or **[EWAH](../pkg/bitmap/ewah)**/**[WAH](../pkg/bitmap/wah)** if long runs dominate and space matters more than random-insert speed.
2. **Is your set sparse and scattered over a huge universe, with unpredictable insert order?**
   - Choose **[Roaring](../pkg/bitmap/roaring)** first - it has by far the best random-insert latency of the compressed formats and is usually smallest for scattered data. Fall back to **[Sparse](../pkg/bitmap/sparse)** if you specifically want to avoid Roaring's external dependency.
3. **Do you need fast `Union`/`Intersection` over compressed, run-length-heavy bitmaps?**
   - Choose **[WAH](../pkg/bitmap/wah)** or **[EWAH](../pkg/bitmap/ewah)** - both merge directly in the compressed domain (no decompress/recompress round-trip), making large-scale set algebra over long runs fast without materializing the full universe.
4. **Is insert order known to be append-only/batch, not random single-bit updates?**
   - Any of `WAH`/`EWAH`'s `Add(Sequential)` numbers above are competitive; avoid them for random-order inserts, where their per-insert cost is 3-4 orders of magnitude worse than Dense/Sparse/Roaring.

---

## 10. Generic Collections ([pkg/collection](../pkg/collection))

Generic collections eliminate runtime interface boxing, optimizing throughput on hot data paths.

| Structure | Mechanics | Heap Allocations | Push/Enqueue Latency | Push + Pop Latency | Best For |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **[Queue (FIFO)](../pkg/collection/queue)** | Ring-buffer | Zero | **~20.0 ns** | **~10.1 ns** | Breadth-First Search (BFS) traversals |
| **[Stack (LIFO)](../pkg/collection/lifo.go)** | Slice-backed | Zero | **~18.2 ns** | **~10.2 ns** | Depth-First Search (DFS) traversals |
| **[List (FIFO)](../pkg/collection/list)** | Doubly-linked | 1 per element | **~147.5 ns** | **~64.1 ns** | Dynamic lists, queue removals |
| **[List (LIFO)](../pkg/collection/list)** | Doubly-linked | 1 per element | **~144.2 ns** | **~63.8 ns** | General-purpose linked stacks |

---

## 11. Selection & Median Finding ([pkg/median](../pkg/median))

Selection algorithms find the $k$-th smallest element (or median) of an unsorted slice in-place.

* **[Floyd-Rivest](../pkg/median)**: Uses a sample-based pivot. **Fastest for larger slices ($N > 600$)**.
* **[Median](../pkg/median)**: General-purpose Hoare partitioning (middle element).
* **[QS](../pkg/median)**: Numerical Recipes version with median-of-three pivot. Excellent for partially sorted arrays.
* **[Wirth](../pkg/median)**: Simplest nested pivot, zero float/PRNG overhead. Fast on small arrays.
* **[RandomizedQS](../pkg/median)**: Randomized pivot accepting local `urand.Source`. Guarantees $O(N)$ average time against adversarial inputs.
* **[Sort (pdqsort)](../pkg/median)**: Pattern-defeating quicksort. Fastest for extremely small slices ($N < 100$).
* **[MedianOfMedians](../pkg/median)** (BFPRT): The only algorithm here with a worst-case (not just expected) $O(N)$ guarantee, at a materially higher constant factor (the package's own benchmarks show it roughly 3-11x slower in practice, depending on input size and competing algorithm, than the expected $O(N)$ algorithms above). Use it only when a hard worst-case bound matters more than typical-case speed, e.g. real-time systems that cannot tolerate QuickSelect's rare $O(N^2)$ adversarial-input case.

---

## 12. Random Number Generators ([pkg/urand](../pkg/urand))

Synopsis decouples entropy via the `urand.Source` interface, allowing pluggable generators optimized for speed or security.

* **[MWC (Multiply-with-carry)](../pkg/urand)**: **Fastest for both ints and floats (~2.9 ns/op uint64, ~3.0 ns/op float64)**. Ideal for Solitaire/Alias draw-path sampling.
* **[Xorshift](../pkg/urand)**: Low-latency bitwise generator (~3.4 ns/op uint64, ~3.5 ns/op float64). Ideal for hashing seeds and hot paths.
* **[GoRand](../pkg/urand)**: Go standard library wrapper (~6.9 ns uint64, ~7.4 ns float64). Ideal for testing and deterministic seed replication.
* **[Hardware (RDRAND)](../pkg/urand)**: Slow (~2.3 µs/op). Cryptographically secure hardware entropy, used for initial seed generation.
