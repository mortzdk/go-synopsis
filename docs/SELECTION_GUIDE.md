# Synopsis Algorithm Selection Guide

This guide helps engineers and researchers select the optimal algorithm for universal hashing, frequency estimation, heavy hitter tracking, and discrete/subset/reservoir sampling based on their specific workload requirements, memory constraints, accuracy bounds, and stream models.

All benchmark performance statistics and space footprints cited in this guide are grounded in actual execution logs of the Synopsis project on an Intel(R) Core(TM) i7-6820HQ CPU @ 2.70GHz.

---

## 1. Universal Hashing ([pkg/uhash](file:///home/mortz/Workspace/Synopsis/pkg/uhash))

Universal hash functions are the mathematical foundation of sketches, filters, and randomized selection. Choosing the right hashing algorithm determines your update throughput.

| Family / Algorithm | Independence | Latency (ns/op) | Modulo Division Overhead | Space | Best For |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **[Carter-Wegman (P2)](file:///home/mortz/Workspace/Synopsis/pkg/uhash)** | 2-universal | **~5.4 - 5.8 ns** | None (bitwise mask) | 48 B | Power-of-two sketches (Count-Min, SBF) |
| **[Multiply-Shift (P2)](file:///home/mortz/Workspace/Synopsis/pkg/uhash)** | 2-universal | **~5.9 - 6.6 ns** | None (bitwise mask) | 48 B | Power-of-two widths, absolute zero allocation |
| **[CLHASH (P2)](file:///home/mortz/Workspace/Synopsis/pkg/uhash)** | almost-universal | **~9.3 ns** | None (bitwise mask) | 48 B | High-throughput systems on CPUs with `PCLMULQDQ` |
| **[Poly1305](file:///home/mortz/Workspace/Synopsis/pkg/uhash)** | almost-universal | **~33.6 ns** | None | 48 B | Cryptographic-strength universal evaluation |
| **[PM+](file:///home/mortz/Workspace/Synopsis/pkg/uhash)** | almost-universal | **~16.7 - 17.9 ns** | Modulo division ($2^{61}-1$) | 48 B | Hashing large integer keys with high statistical uniformity |
| **[Tabulation](file:///home/mortz/Workspace/Synopsis/pkg/uhash)** | 3-independent | **~32.9 ns** | None | 16 KB | General-purpose sketches (Cuckoo hashing, Count-Sketch) |
| **[Zobrist](file:///home/mortz/Workspace/Synopsis/pkg/uhash)** | $k$-independent | **~348.9 ns** | None | 48 B | Incremental/combinatorial board-game hashing |

### Selection Decision Tree
1. **Are your sketch widths power-of-two (P2)?** 
   - Choose **[Carter-Wegman (P2)](file:///home/mortz/Workspace/Synopsis/pkg/uhash)** or **[Multiply-Shift (P2)](file:///home/mortz/Workspace/Synopsis/pkg/uhash)**. By avoiding hardware modulo division (`%`), latency drops from **~18 ns** to **~5.4 ns**.
2. **Do you require 3-independence?**
   - Choose **[Tabulation](file:///home/mortz/Workspace/Synopsis/pkg/uhash)**. Note: Initialization takes **~15 µs** and allocates **16 KB** of table memory, but subsequent hash lookups are very fast (~32.9 ns).
3. **Does your hardware support CLMUL?**
   - Choose **[CLHASH](file:///home/mortz/Workspace/Synopsis/pkg/uhash)** for rapid vectorization of large blocks on x86-64.
4. **Do you need incremental hashes for state changes?**
   - Choose **[Zobrist](file:///home/mortz/Workspace/Synopsis/pkg/uhash)** (which evaluates state changes step-by-step).

---

## 2. Frequency Estimation / Sketches ([pkg/frequency](file:///home/mortz/Workspace/Synopsis/pkg/frequency))

Sketches estimate the frequency of items in a high-velocity stream using sub-linear memory.

| Algorithm | Stream Model | Error Bound | Update (P2) | Point (P2) | Space | Best For |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **[Count-Min (CM)](file:///home/mortz/Workspace/Synopsis/pkg/frequency)** | Cash-Register | $L_1$ (overestimation) | **~32.2 ns** | **~26.7 ns** | $O(1/\epsilon \log(1/\delta))$ | Standard streaming frequencies where overestimation is acceptable |
| **[Count-Median (CD)](file:///home/mortz/Workspace/Synopsis/pkg/frequency)** | Cash-Register | $L_1$ (reduced bias) | **~55.3 ns** | **~66.6 ns** | $O(1/\epsilon \log(1/\delta))$ | Minimizing positive collision bias on cash-register streams |
| **[Count-Sketch (CS)](file:///home/mortz/Workspace/Synopsis/pkg/frequency)** | Turnstile | $L_2$ (unbiased) | **~818.1 ns** | **~1095 ns** | $O(1/\epsilon^2 \log(1/\delta))$ | Streams with insertions and deletions, or highly skewed distributions |
| **[WavingSketch](file:///home/mortz/Workspace/Synopsis/pkg/frequency)** | Cash-Register | Unbiased (Swapping) | **~904.4 ns** | **~1189 ns** | $O(\text{buckets})$ | High-throughput, low-error tracking of Zipfian streams |
| **[SBF (Spectral Bloom Filter)](file:///home/mortz/Workspace/Synopsis/pkg/frequency)** | Cash-Register | Compact membership + count | **~96.4 ns** | **~96.8 ns** | Very low | Very small streams, set cardinality checks, or membership counts |

> [!TIP]
> Always prefer power-of-two (P2) constructors (e.g. `NewCountMinP2`) over standard ones. P2 variants run up to **2.5x faster** due to bitwise division optimizations.

---

## 3. Heavy Hitters ([pkg/heavyhitter](file:///home/mortz/Workspace/Synopsis/pkg/heavyhitter))

Heavy hitters identify the top-$k$ most frequent items in a stream.

| Algorithm | Stream Model | Key Tracking | Update Latency (k=100) | Query Latency (k=100) | Space (k=100) | Best For |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **[Misra-Gries](file:///home/mortz/Workspace/Synopsis/pkg/heavyhitter/misragries)** | Cash-Register | Exact Key | **~131.6 ns** | **~3.6 µs** | **4.6 KB** | Minimal-overhead deterministic tracking |
| **[Space Saving](file:///home/mortz/Workspace/Synopsis/pkg/heavyhitter/spacesaving)** | Cash-Register | Exact Key | **~138.5 ns** | **~1.6 µs** | **9.7 KB** | Deterministic tracking with low frequency error bounds |
| **[Lossy Counting](file:///home/mortz/Workspace/Synopsis/pkg/heavyhitter/lossycounting)** | Cash-Register | Exact Key | **~150.5 ns** | **~1.7 µs** | **6.3 KB** | Simple epoch-based deterministic tracking |
| **[Count-Min Heap](file:///home/mortz/Workspace/Synopsis/pkg/heavyhitter/sketchtopk)** | Cash-Register | Approximate | **~261.3 ns** | **~1.5 µs** | **26.1 KB** | Cash-register tracking under high collision risk |
| **[Count-Median Heap](file:///home/mortz/Workspace/Synopsis/pkg/heavyhitter/sketchtopk)** | Cash-Register | Approximate | **~333.2 ns** | **~1.6 µs** | **26.3 KB** | Collision mitigation with low query latency |
| **[Group Testing](file:///home/mortz/Workspace/Synopsis/pkg/heavyhitter/grouptesting)** | Turnstile | Randomized | **~342.7 ns** | **~38.1 µs** | **624 KB** | Recovering heavy keys under heavy deletions |
| **[Sparse Recovery](file:///home/mortz/Workspace/Synopsis/pkg/heavyhitter/sparserecovery)** | Turnstile | Peeling-based | **~114.3 ns** | **~20.8 µs** | **14.4 MB** | Recovering exact keys from sparse or cancelled streams |
| **[Standard HHH](file:///home/mortz/Workspace/Synopsis/pkg/heavyhitter/hierarchical)** | Turnstile | Range (Trie) | **~484.6 ns** | **~18.1 µs** | **448 KB** | Hierarchical ranges (IPv4 `/24`, `/16`) with stable query queues |
| **[Constant-Space HHH](file:///home/mortz/Workspace/Synopsis/pkg/heavyhitter/hierarchical-constant)** | Turnstile | Range (Trie) | **~621.1 ns** | **~24.1 µs** | **617 KB** | Large-universe subnets where leaf verification saves memory |

### Selection Decision Tree
1. **Are you tracking hierarchical keys (ranges/IP prefixes)?**
   - Choose **[Standard HHH](file:///home/mortz/Workspace/Synopsis/pkg/heavyhitter/hierarchical)** or **[Constant-Space HHH](file:///home/mortz/Workspace/Synopsis/pkg/heavyhitter/hierarchical-constant)**. Both are approximate range trackers that support the Turnstile model.
   - **Performance Trade-off**: In Turnstile model sweeps (universe 1M), **[Constant-Space HHH](file:///home/mortz/Workspace/Synopsis/pkg/heavyhitter/hierarchical-constant)** is faster (**~882 ns** vs **~999 ns**) and uses less memory (**~83 KB** vs **~90 KB**). However, standard HHH has much lower query latency on highly dense datasets because its deep sketches prevent false candidates from swelling the BFS query queue.
2. **Are you tracking flat keys (strings/integers)?**
   - **For Cash-Register (insert-only) streams**:
     - Choose **[Misra-Gries](file:///home/mortz/Workspace/Synopsis/pkg/heavyhitter/misragries)** for the lowest memory footprint and update latency.
     - Choose **[Space Saving](file:///home/mortz/Workspace/Synopsis/pkg/heavyhitter/spacesaving)** for high accuracy on elements near the threshold.
     - Choose **[Lossy Counting](file:///home/mortz/Workspace/Synopsis/pkg/heavyhitter/lossycounting)** for simple, stable frequency buckets.
   - **For Turnstile streams (with insertions and deletions)**:
     - Choose **[Group Testing](file:///home/mortz/Workspace/Synopsis/pkg/heavyhitter/grouptesting)** to locate heavy hitter keys when keeping a candidate dictionary is not possible.
     - Choose **[Sparse Recovery](file:///home/mortz/Workspace/Synopsis/pkg/heavyhitter/sparserecovery)** (IBLT peeling) if the final dataset is sparse and you need exact keys.

---

## 4. Discrete Distribution Samplers ([pkg/sampling/solitaire](file:///home/mortz/Workspace/Synopsis/pkg/sampling/solitaire))

Discrete samplers draw indices from a fixed probability distribution of size $N$.

| Algorithm | Init Time | Draw Latency (ns/op) | Space (N=10000) | Best For |
| :--- | :--- | :--- | :--- | :--- |
| **[Walkers Alias](file:///home/mortz/Workspace/Synopsis/pkg/sampling/solitaire/walkers)** | $O(N)$ | **~5.8 ns** | **160 KB** | High-frequency draws from a static distribution |
| **[Vose Alias](file:///home/mortz/Workspace/Synopsis/pkg/sampling/solitaire/vose)** | $O(N)$ | **~6.2 ns** | **160 KB** | Standard, stable Alias method implementation |
| **[Quantized Alias](file:///home/mortz/Workspace/Synopsis/pkg/sampling/solitaire/quantized)** | $O(N)$ | **~6.5 ns** | **160 KB** | Fixed-point, floating-point-free draw paths on CPU-bound simulations |
| **[FiveTable](file:///home/mortz/Workspace/Synopsis/pkg/sampling/solitaire/fivetable)** | $O(N)$ | **~8.4 ns** | **6.8 MB** | Ultra-fast sampling from highly skewed/sparse distributions |
| **[Guide Table](file:///home/mortz/Workspace/Synopsis/pkg/sampling/solitaire/guidetable)** | Faster $O(N)$ | **~10.3 ns** | **160 KB** | Medium distributions where initialization cost matters |
| **[Systematic](file:///home/mortz/Workspace/Synopsis/pkg/sampling/solitaire/systematic)** | $O(1)$ | **~44.1 ns** | **160 KB** | Stratified interval drawings |
| **[Succinct](file:///home/mortz/Workspace/Synopsis/pkg/sampling/solitaire/succinct)** | $O(N)$ | **~67.2 ns** | **3.2 KB** | Memory-constrained systems (uses **50x less memory**) |
| **[Binary Search](file:///home/mortz/Workspace/Synopsis/pkg/sampling/solitaire/binary)** | $O(N)$ | **~100.9 ns** | **262 KB** | Direct cumulative distribution function (CDF) searches |
| **[Nonsystematic](file:///home/mortz/Workspace/Synopsis/pkg/sampling/solitaire/nonsystematic)** | $O(1)$ | **~101.6 ns** | **76 KB** | Dynamic probability updates |
| **[Venkatraman](file:///home/mortz/Workspace/Synopsis/pkg/sampling/solitaire/venkatraman)** | $O(N)$ | **~5.3 µs** | **160 KB** | Alias sampling with alias boundaries verification |
| **[Naive](file:///home/mortz/Workspace/Synopsis/pkg/sampling/solitaire/naive)** | $O(N)$ | **~4.9 µs** | **80 KB** | Baseline comparison testing |

---

## 5. Independent Subset Samplers ([pkg/sampling/subset](file:///home/mortz/Workspace/Synopsis/pkg/sampling/subset))

Independent subset samplers select a random subset of elements where each element $i$ is included with probability $p_i$.

* **[Linear](file:///home/mortz/Workspace/Synopsis/pkg/sampling/subset/linear)**: $O(1)$ init, $O(N)$ draw. Simple, best for small datasets ($N < 1000$).
* **[SSS (Sorted Subset Hashing)](file:///home/mortz/Workspace/Synopsis/pkg/sampling/subset/sss)** / **[USS (Uniform Subset Hashing)](file:///home/mortz/Workspace/Synopsis/pkg/sampling/subset/uss)**: $O(N \log N)$ init, $O(\mu \log N)$ expected draw (where $\mu$ is the expected sample size). Ideal for massive datasets ($N \ge 10^5$) where the sample rate is extremely low.
* **[Poisson](file:///home/mortz/Workspace/Synopsis/pkg/sampling/subset/poisson)**: $O(1)$ init, $O(S)$ expected draw (where $S$ is sample size). Ensures the chosen sample size follows a Poisson distribution.

---

## 6. Reservoir Samplers ([pkg/sampling/reservoir](file:///home/mortz/Workspace/Synopsis/pkg/sampling/reservoir))

Reservoir samplers draw a fixed-size $k$-sample of elements from a streaming source.

### Online (Streaming) Samplers
* **[Algorithm R (Waterman)](file:///home/mortz/Workspace/Synopsis/pkg/sampling/reservoir/algr)**: Standard streaming reservoir sampler. Simple and quick updates, but draws random numbers for every streaming element.
* **[Algorithm L (Li)](file:///home/mortz/Workspace/Synopsis/pkg/sampling/reservoir/algl)**: High-performance skipping sampler. Calculates how many elements to skip before the next insertion, resulting in extremely fast updates for large streams.
* **[A-Res](file:///home/mortz/Workspace/Synopsis/pkg/sampling/reservoir/ares)**: Online weighted reservoir sampler. Fits Efraimidis-Spirakis priority-based weighted stream models.
* **[AChao](file:///home/mortz/Workspace/Synopsis/pkg/sampling/reservoir/achao)**: Online weighted reservoir sampler using Chao's algorithm.

### Offline Samplers
* **[Chao](file:///home/mortz/Workspace/Synopsis/pkg/sampling/reservoir/chao)**: Traditional offline weighted sampler running in $O(N)$ time with $O(k)$ space.
* **[Efraimidis](file:///home/mortz/Workspace/Synopsis/pkg/sampling/reservoir/efraimidis)**: Priority queue-based weighted offline sampler.
* **[Exact / ExactWalkers](file:///home/mortz/Workspace/Synopsis/pkg/sampling/reservoir/exact)**: Rejection-based offline samplers, best for small $k$ relative to $N$.
* **[Systematic](file:///home/mortz/Workspace/Synopsis/pkg/sampling/reservoir/systematic)**: Stratified sampling guaranteeing perfect coverage across intervals.

---

## 7. Bitvectors ([pkg/bitvector](file:///home/mortz/Workspace/Synopsis/pkg/bitvector))

Bitvectors provide optimized, allocation-free bit manipulation and query operations.

| Implementation | OnesInRange | Uint64 Get | SetUint64 | LeadingZeros | Space | Best For |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **[Bytevector](file:///home/mortz/Workspace/Synopsis/pkg/bitvector/bytevector)** | **~147.1 µs** | **~24.5 ns** | **~39.2 ns** | **~6.3 ms** | Lowest | Small bit arrays where alignment is not needed |
| **[Wordvector](file:///home/mortz/Workspace/Synopsis/pkg/bitvector/wordvector)** | **~19.7 µs** | **~10.9 ns** | **~9.7 ns** | **~48.1 µs** | Low | High-frequency set/get operations |
| **[Simdvector](file:///home/mortz/Workspace/Synopsis/pkg/bitvector)** | **~6.8 µs** | **~7.8 ns** | **~9.6 ns** | **~3.6 µs** | Low | Large vector sweeps and fast range searches on AMD64 |

### Rank Queries ([pkg/bitvector/rank](file:///home/mortz/Workspace/Synopsis/pkg/bitvector/rank))
A rank query returns the number of set bits (1s) in the range `[0, i)` of the bitvector.

* **[Rank9](file:///home/mortz/Workspace/Synopsis/pkg/bitvector/rank/rank9)**: **Fastest overall (~32.5 ns/op)**. Interleaved directory with ~25% space overhead.
* **[Interleaved](file:///home/mortz/Workspace/Synopsis/pkg/bitvector/rank/interleaved)**: **Fast (~39.5 ns/op)** with ~12.5% space overhead.
* **[Poppy](file:///home/mortz/Workspace/Synopsis/pkg/bitvector/rank/poppy)**: **Most space-efficient (~56.1 ns/op)** with < 4% space overhead.
* **[Classic Jacobson](file:///home/mortz/Workspace/Synopsis/pkg/bitvector/rank/classic)**: Standard Jacobson lookup table (~48.9 ns/op).
* **[EF (Elias-Fano)](file:///home/mortz/Workspace/Synopsis/pkg/bitvector/rank/ef)**: Minimal space, average $O(1)$ rank.
* **[RRR](file:///home/mortz/Workspace/Synopsis/pkg/bitvector/rank/rrr)**: Entropy-compressed rank queries (~140.6 ns/op).

### Select Queries ([pkg/bitvector/bselect](file:///home/mortz/Workspace/Synopsis/pkg/bitvector/bselect))
A select query returns the 0-indexed position of the `j`-th set bit (1) in the bitvector.

* **[Clark](file:///home/mortz/Workspace/Synopsis/pkg/bitvector/bselect/clark)**: **Fastest (~66.4 ns/op)**. Adaptive multi-level directory with ~5.8 KB space.
* **[Select9](file:///home/mortz/Workspace/Synopsis/pkg/bitvector/bselect/select9)**: **Fast (~116.1 ns/op)**. Constant-time directory using BMI2 hardware acceleration (~2 KB space).
* **[Sparse](file:///home/mortz/Workspace/Synopsis/pkg/bitvector/bselect/sparse)**: **Space-efficient (~125.8 ns/op)**. Elias-Fano encoding (~67.7 KB space).
* **[RRR](file:///home/mortz/Workspace/Synopsis/pkg/bitvector/bselect/rrr)**: **Entropy-compressed (~275.8 ns/op)**. Uses class/offset encoding (~218 KB space).
* **[BinarySearch](file:///home/mortz/Workspace/Synopsis/pkg/bitvector/bselect/binarysearch)**: O(log N) search using an external Rank index (~434.7 ns/op).

---

## 8. Generic Collections ([pkg/collection](file:///home/mortz/Workspace/Synopsis/pkg/collection))

Generic collections eliminate runtime interface boxing, optimizing throughput on hot data paths.

| Structure | Mechanics | Heap Allocations | Push/Enqueue Latency | Push + Pop Latency | Best For |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **[Queue (FIFO)](file:///home/mortz/Workspace/Synopsis/pkg/collection/queue)** | Ring-buffer | Zero | **~34.0 ns** | **~11.9 ns** | Breadth-First Search (BFS) traversals |
| **[Stack (LIFO)](file:///home/mortz/Workspace/Synopsis/pkg/collection/lifo.go)** | Slice-backed | Zero | **~29.5 ns** | **~12.5 ns** | Depth-First Search (DFS) traversals |
| **[List (FIFO)](file:///home/mortz/Workspace/Synopsis/pkg/collection/list)** | Doubly-linked | 1 per element | **~280.4 ns** | **~116.4 ns** | Dynamic lists, queue removals |
| **[List (LIFO)](file:///home/mortz/Workspace/Synopsis/pkg/collection/list)** | Doubly-linked | 1 per element | **~242.4 ns** | **~111.1 ns** | General-purpose linked stacks |

---

## 9. Selection & Median Finding ([pkg/median](file:///home/mortz/Workspace/Synopsis/pkg/median))

Selection algorithms find the $k$-th smallest element (or median) of an unsorted slice in-place.

* **[Floyd-Rivest](file:///home/mortz/Workspace/Synopsis/pkg/median)**: Uses a sample-based pivot. **Fastest for larger slices ($N > 600$)**.
* **[Median](file:///home/mortz/Workspace/Synopsis/pkg/median)**: General-purpose Hoare partitioning (middle element).
* **[QS](file:///home/mortz/Workspace/Synopsis/pkg/median)**: Numerical Recipes version with median-of-three pivot. Excellent for partially sorted arrays.
* **[Wirth](file:///home/mortz/Workspace/Synopsis/pkg/median)**: Simplest nested pivot, zero float/PRNG overhead. Fast on small arrays.
* **[RandomizedQS](file:///home/mortz/Workspace/Synopsis/pkg/median)**: Randomized pivot accepting local `urand.Source`. Guarantees $O(N)$ average time against adversarial inputs.
* **[Sort (pdqsort)](file:///home/mortz/Workspace/Synopsis/pkg/median)**: Pattern-defeating quicksort. Fastest for extremely small slices ($N < 100$).

---

## 10. Random Number Generators ([pkg/urand](file:///home/mortz/Workspace/Synopsis/pkg/urand))

Synopsis decouples entropy via the `urand.Source` interface, allowing pluggable generators optimized for speed or security.

* **[MWC (Multiply-with-carry)](file:///home/mortz/Workspace/Synopsis/pkg/urand)**: **Fastest for floats (~3.6 ns/op)**, very fast for ints (~3.2 ns/op). Ideal for Solitaire/Alias draw-path sampling.
* **[Xorshift](file:///home/mortz/Workspace/Synopsis/pkg/urand)**: **Fastest for integers (~3.5 ns/op)**, fast for floats (~4.1 ns/op). Ideal for hashing seeds and hot paths.
* **[GoRand](file:///home/mortz/Workspace/Synopsis/pkg/urand)**: Go standard library wrapper (~7.9 ns uint64, ~10.5 ns float64). Ideal for testing and deterministic seed replication.
* **[Hardware (RDRAND)](file:///home/mortz/Workspace/Synopsis/pkg/urand)**: Slow (~2.4 µs/op). Cryptographically secure hardware entropy, used for initial seed generation.
