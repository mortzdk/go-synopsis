# Research Papers and References

This folder contains the original research papers for the algorithms implemented in this project.

## Frequency Estimation (Sketches)

### Count-Min Sketch
- **Paper**: [An Improved Data Stream Summary: The Count-Min Sketch and its Applications](http://dimacs.rutgers.edu/~graham/pubs/papers/cm-full.pdf)
- **Authors**: Graham Cormode and S. Muthukrishnan
- **Year**: 2005
- **Local Copy**: `papers/count_min_sketch.pdf`
- **Implementation**: `pkg/frequency/countmin/count_min_sketch.go`
- **Note**: Verified against Theorem 1's exact `w = ceil(e/epsilon)`, `d = ceil(ln(1/delta))` sizing (for a pairwise-independent hash, base-e). `Init`'s formulas, `w = ceil(b*c/epsilon)` and `d = ceil(log_b(1/delta))`, are a sound generalization of the same Markov-inequality proof to an arbitrary log base `b` and hash universality constant `c >= 1` (recovering the paper's exact bound at `b=e, c=1`): widening `w` by a factor `b*c` instead of `e` lowers each row's failure probability to `1/b` (by the same Markov argument, since a `c`-almost-universal hash only weakens the per-row collision bound by that factor), and `d = log_b(1/delta)` independent rows then drive the combined (all-rows-fail) probability down to `delta`. `Update`/`Point` match the paper's update and min-estimator procedures (§4.1) exactly. `RangeSum` here is a self-documented naive per-element loop, not the paper's dyadic range-tree construction (Theorem 4/§4.2) - no accuracy claim is made for it beyond the sum of per-item `Point` errors.

### Count-Min Sketch with Conservative Update (CMS-CU)
- **Origin**: Cristian Estan and George Varghese, "New Directions in Traffic Measurement and Accounting: Focusing on the Elephants, Ignoring the Mice" (ACM SIGCOMM 2002; journal version ACM Transactions on Computer Systems, Vol. 21, No. 3, August 2003, pp. 270-313) - introduces "conservative update" for multistage filters, the same update rule later adapted to Count-Min.
- **Formal analysis**: [A Formal Analysis of the Count-Min Sketch with Conservative Updates](https://arxiv.org/pdf/2203.14549)
- **Authors**: Younes Ben Mazziane, Sara Alouf, Giovanni Neglia
- **Year**: 2022 (arXiv:2203.14549)
- **Local Copy**: `papers/estan_varghese_2003_tocs.pdf` (origin paper), `papers/ben_mazziane_alouf_neglia_2022_cms_cu.pdf` (formal analysis)
- **Implementation**: `pkg/frequency/countmincu/count_min_cu_sketch.go`
- **Note**: Sizing (`Init`/`InitFixed`, width/depth formulas) is identical to plain Count-Min - Conservative Update changes only the `Update` rule: find the current minimum estimate across all `d` rows first, then raise only the counters still below `(minimum + count)` up to it, leaving any row already at or above that value untouched (vs. plain Count-Min's unconditional per-row increment). This strictly reduces (never increases) overestimation error for the same stream, hash seed, and dimensions - verified directly in `TestCountMinCUNeverWorseThanCountMin`, which runs CMS-CU and plain Count-Min side by side over 30 seeded Zipfian trials and asserts every single point estimate from CMS-CU is `<=` the corresponding plain Count-Min estimate (and still `>=` the true frequency), with at least one strict improvement observed. Cash-Register model only (matching this repo's flat trackers `SpaceSaving`/`MisraGries`/`LossyCounting`): "raise up to the new minimum" has no sound inverse for a decrement, so `Update` silently no-ops on `count <= 0`, per `TestCountMinCUSketchNegativeCountIsNoOp`.

### Count-Sketch
- **Paper**: [Finding frequent items in data streams](https://www.cs.princeton.edu/~moses/papers/frequent.pdf)
- **Authors**: Moses Charikar, Kevin Chen, and Martin Farach-Colton
- **Year**: 2002
- **Implementation**: `pkg/frequency/countsketch/count_sketch.go`
- **Note**: Provides an $L_2$-norm (unbiased) frequency estimate and supports turnstile (insert/delete) streams, unlike Count-Min's one-sided $L_1$ estimate. The paper's own analysis fixes specific constants (e.g. bucket width `b >= 8k`, per-row success probability 5/8); this implementation generalizes to an arbitrary Chebyshev deviation parameter `k > 2` (failure probability `q = 1/k` per row) and derives depth `d` via a general Hoeffding bound on the row-majority vote, `d = ceil(ln(1/delta) / (2*(0.5-1/k)^2))`. A prior version of this depth formula, `1/6 - 1/(3k)`, is the exact Chernoff bound for the specific case `k=3` (it coincides with the Hoeffding formula only there, and is also the source of `pkg/frequency/theoretical_bounds_test.go`'s WavingSketch L2 test constant `18 = 1/(1/6-1/9)`) but had been generalized to arbitrary `k` without re-deriving it, under-provisioning depth for `k` between 2 and 3: confirmed via exact binomial-tail computation that at `k=2.1, delta=0.01` it picked `d=581`, whose true failure probability is ~0.125, over 12x the promised delta. Fixed to the general Hoeffding form, which is exact at `k=3` (no change to already-tested `k=3,4` behavior beyond a tighter, still-safe depth at `k=4`) and valid for all `k>2`.

### Count-Median Sketch
- **Thesis Reference**: Morten Houmøller Nygaard's Master's Thesis (2016) — see Theses section below.
- **Implementation**: `pkg/frequency/countmedian/count_median_sketch.go`
- **Note**: A reduced-bias variant of Count-Min that takes the median (rather than the minimum) across rows. Found and fixed a genuine bug, not just a citation issue: `Init`/`InitFixed` reused Count-Min's depth formula verbatim (`d = ceil(log_b(1/delta))`), which is only valid for a MIN estimator, where the sketch fails only if ALL `d` rows fail simultaneously. `Point` here takes the MEDIAN, which instead fails once a MAJORITY of rows fail - a materially different (and much weaker) probability event for the same per-row failure rate. Confirmed via exact binomial-tail computation that this massively under-provisioned depth: at `b=2.0` (this package's own pre-existing tests used exactly this base), claimed `delta=0.01` but the true worst-case median failure probability was `0.5` (50x worse), and even at `b=4` it was 5x too high. Fixed by deriving the correct Hoeffding majority-vote bound used elsewhere in this repo for the same reason (`pkg/frequency/countsketch`'s own depth formula, fixed earlier in this review): `d = ceil(ln(1/delta) / (2*(0.5-1/b)^2))`, requiring `b > 2` (previously `b >= 2`, which included the now-excluded degenerate `b=2` case where the bound is infinite). Verified the fix meets the bound exactly via `TestCountMedianSketchDepthMeetsHoeffdingBound`, mirroring Count-Sketch's own regression test.

### Spectral Bloom Filter (SBF)
- **Paper**: Spectral Bloom Filters
- **Authors**: Saar Cohen and Yossi Matias
- **Year**: 2003
- **Venue**: ACM SIGMOD 2003, pp. 241-252
- **Local Copy**: `papers/spectral_bloom_filters.pdf` (Stanford tech report version)
- **Implementation**: `pkg/frequency/sbf/sbf.go`
- **Note**: Re-verified against the paper's §2.2 "basic construction and maintenance": `Update` increments all `k` hashed counters on insert (and would decrement on delete), `Point` returns the minimum ("Minimum Selection", the paper's baseline estimator `f̂x = mx`). This implements that basic variant only - not the paper's more accurate but non-trivial-to-implement "Minimal Increase" (increment only counters currently at the row-minimum) or "Recurring Minimum" (secondary SBF for recurring-minimum items) optimizations from §3.

### WavingSketch
- **Paper**: WavingSketch: An Unbiased and Generic Sketch for Finding Top-k Items in Data Streams
- **Authors**: Jizhou Li, Zikun Li, Yifei Xu, Shiqi Jiang, Tong Yang, Bin Cui, Yafei Dai, Gong Zhang
- **Year**: 2020
- **Venue**: ACM KDD 2020, pp. 1574-1584
- **Local Copy**: `papers/wavingsketch_kdd2020.pdf`
- **Implementation**: `pkg/frequency/wavingsketch/wavingsketch.go`
- **Note**: The previous author list (Zhuochen Liu, Yuanpeng Chen, Yuan Wan, Tong Yang, et al.) was fabricated - confirmed via the paper's own PDF and DBLP that none of those names (besides Tong Yang) appear as authors; corrected above. Separately, found and fixed a much larger issue: the previous implementation was architecturally a Count-Sketch variant (a width x depth matrix of independent hash rows combined by median, one candidate per bucket, noise accumulator reset to zero on every replacement), not the paper's actual algorithm. Reimplemented to match Algorithm 1 (Appendix A) exactly: a single array of `l` buckets, each with a `d`-cell "Heavy Part" (tracked candidate items, Space-Saving-style) plus one **persistent** "Waving Counter" that is never reset and folds a confirmed item's full mass back in at the moment it is evicted from the Heavy Part - this persistence (not a reset) is what gives the sketch its unbiased point-query guarantee for evicted items. Verified the exact case-by-case bookkeeping (lines 1-16) by hand against a deterministic mock hash (`TestWavingSketchAlgorithm1CaseTrace`), and confirmed the new implementation still passes the existing statistical L2-error-bound test. The paper does not give a closed-form epsilon/delta sizing formula for `d` (the Heavy Part size per bucket, unlike Count-Sketch's row count) - it fixes `d=16` experimentally (Appendix C.1) as a precision/throughput trade-off, which the repo's parameter-sizing tests and benchmarks now do too; `l` (bucket count) is sized the same way as Count-Sketch's width, since the paper's own variance bound (Theorem D.1) has the same 1/l collision-variance form.

## Heavy Hitters

### Misra-Gries (Frequent)
- **Paper**: [Finding Repeated Elements](https://users.cs.utah.edu/~pandey/courses/cs6968/spring23/papers/mg.pdf)
- **Authors**: J. Misra and David Gries
- **Year**: 1982
- **Venue**: Science of Computer Programming, Vol. 2, pp. 143-152, North-Holland
- **Local Copy**: `papers/misra_gries_1982.pdf`
- **Implementation**: `pkg/heavyhitter/misragries/misragries.go`
- **Note**: The paper's Algorithm (2) presents the invariant via a `(value, count)` pair set with an auxiliary threshold `s`; our code (and most modern references) uses the provably equivalent, simpler "decrement all k-1 counters by the new item's weight, delete any that hit zero" formulation. Cash-Register model (non-negative updates only).

### Space Saving
- **Paper**: [Efficient Computation of Frequent and Top-k Elements in Data Streams](https://cse.hkust.edu.hk/~raywong/comp5331/References/EfficientComputationOfFrequentAndTop-kElementsInDataStreams.pdf)
- **Authors**: Ahmed Metwally, Divyakant Agrawal, and Amr El Abbadi
- **Year**: 2005
- **Venue**: ICDT 2005 (also UCSB Technical Report 2005-23)
- **Local Copy**: `papers/space_saving_2005.pdf`
- **Implementation**: `pkg/heavyhitter/spacesaving/spacesaving.go`
- **Note**: Implements the paper's "Stream-Summary" data structure exactly: buckets ordered by counter value, each holding a doubly-linked list of monitored elements; on overflow the minimum-bucket's element is evicted and its old count becomes the replacement's `maxError` (the paper's epsilon). Cash-Register model (non-negative updates only).

### Lossy Counting
- **Paper**: [Approximate frequency counts over data streams](https://www.vldb.org/conf/2002/S10P03.pdf)
- **Authors**: Gurmeet Singh Manku and Rajeev Motwani
- **Year**: 2002
- **Local Copy**: `papers/manku_motwani_2002.pdf`
- **Implementation**: `pkg/heavyhitter/lossycounting/lossycounting.go`
- **Note**: Re-verified against the paper's §2.1/§4.1 pseudocode: bucket width `w = ceil(1/epsilon)`, current bucket id `b_current = ceil(N/w)`, `Delta` assigned at insertion equals `b_current - 1`, and an entry is pruned once `count + Delta <= b_current` at a bucket boundary. The implementation computes the insertion offset via floor division (`n/w` before incrementing `n`); confirmed mathematically equivalent to the paper's ceiling form via the identity `floor(x/w) = ceil((x+1)/w) - 1`. No changes needed.

### Randomized Group Testing
- **Paper**: [What's Hot and What's Not: Tracking Most Frequent Items Dynamically](https://www.cs.ox.ac.uk/people/graham.cormode/pubs/papers/whatshot-tods.pdf)
- **Authors**: Graham Cormode and S. Muthukrishnan
- **Year**: 2005 (ACM Transactions on Database Systems 30(1); conference version at PODS 2003)
- **Local Copy**: `papers/cormode_muthukrishnan_tods2005.pdf`
- **Implementation**: `pkg/heavyhitter/grouptesting/grouptesting.go`
- **Note**: The prior implementation diverged from the paper's Figure 3 `GroupTest` procedure in three ways, all now fixed: (1) bit reconstruction used a per-bucket majority test instead of the paper's fixed global threshold `t = n/(k+1)` applied to both sides of each bit's split, with the group rejected outright whenever the split is ambiguous (neither or both sides clear `t`); (2) candidate verification used majority-of-rows consensus instead of the paper's requirement that every one of the `T` independent rows pass; (3) the row count `T` was computed as `ceil(ln(1/delta))`, omitting the paper's `k`-dependence entirely and using natural log instead of log base 2 (Lemma 3.3/3.4 give `T = ceil(log2(k/delta))`), and the hash family's universality constant `c` (validated at construction but otherwise unused) was never applied to scale the paper's `W >= 2k` and `W >= 2/epsilon` bounds for non-2-universal families (`W >= 2kc` and `W >= 2c/epsilon`). Reimplemented to match Figure 3 exactly.

### Hierarchical Heavy Hitters
- **Paper**: [Finding Hierarchical Heavy Hitters in Data Streams](https://www.vldb.org/conf/2003/papers/S15P01.pdf)
- **Authors**: Graham Cormode, Flip Korn, S. Muthukrishnan, and Divesh Srivastava
- **Year**: 2003 (VLDB, pp. 464-475)
- **Local Copy**: `papers/cormode_korn_muthukrishnan_srivastava_vldb2003.pdf`
- **Implementation**: `pkg/heavyhitter/hierarchical/hierarchical.go`, `pkg/heavyhitter/hierarchical-constant/hierarchical_constant.go`
- **Note**: The previous URL (`S14P01.pdf`) pointed to an unrelated paper ("Combi-Operator"); corrected to the right paper in this VLDB 2003 proceedings volume (`S15P01.pdf`). `QueryHierarchical`'s top-down oracle search (compute a node's raw weight `w`, recursively find `W` = the sum of its already-reported HHH descendants' weights, report the node and propagate `w` upward if `w-W` still clears the threshold, otherwise propagate `W`) was re-verified by hand-tracing nested and sibling HHH cases against §4.1's "Search Algorithm" (the flattened, subtract-from-every-ancestor-directly loop is mathematically equivalent to that section's single-step recursion, confirmed by induction over the subtraction identity `claimed(ancestor) = sum of each reported descendant's own already-discounted residual`). The `threshold = (phi-epsilon)*L1` convention matches §2.1's general "report items with proportion in `(phi-epsilon, phi)`" approximate-HH definition (Figure 8's literal `floor(phiN)` is written for the idealized exact-oracle model of §4.1, not the realistic approximate-sketch one). Two intentional generalizations beyond the paper: (1) any `frequency.Sketch` (Count-Sketch, Count-Min, etc.) may back each level, not just the paper's specific "Random Subset Sums" construction, which §4.1 itself presents as one oracle realization among options; (2) `delta` is explicitly split across levels via a union bound (`delta*phi/(branching*logm)`), a stricter allocation than Proposition 7's single shared `delta`, needed because the search issues many per-node sketch queries rather than the one Proposition 7 analyzes in isolation.

### Hierarchical Constant Heavy Hitters
- **Paper**: [Heavy Hitters via Cluster-Preserving Clustering](https://arxiv.org/abs/1604.01357) (Appendix B: the "b-tree"/Hierarchical CountSketch analysis)
- **Authors**: Kasper Green Larsen, Jelani Nelson, Huy L. Nguyễn, and Mikkel Thorup
- **Year**: 2016 (FOCS 2016, pp. 61-70)
- **Local Copy**: `papers/larsen_nelson_nguyen_thorup_2016.pdf`
- **Thesis Reference**: Jonas Nicolai Hovmand & Morten Houmøller Nygaard (Aarhus University, 2016), §4.6 "Hierarchical Constant-Min Structure" (Theorem 5), which states this data structure "is from Larsen et al. [22]" - i.e. this paper.
- **Implementation**: `pkg/heavyhitter/hierarchical-constant/hierarchical_constant.go`
- **Note**: Shares its `QueryHierarchical` top-down discounting search with `pkg/heavyhitter/hierarchical` above (same §4.1 Cormode-Korn-Muthukrishnan-Srivastava "Search Algorithm" grounding and verification). The structure's distinguishing feature, per Theorem 5/this paper's Appendix B: internal (non-leaf) levels use a sketch per level with a *constant* failure probability (the paper fixes `delta=1/4` for its binary-tree, `k=2` analysis), trading worst-case per-query guarantees for an expected-case query time bound, while a separate, more precisely error-scaled sketch at the leaf level (the `sketch` field, this paper's "CountMin sketch on x with failure probability 1/poly(n)") performs final verification to discard the false-positive paths the constant-probability internal levels let through. The thesis's own Theorem 5 proof (Markov's inequality step, bounding the bottom sketch's expected query count then its per-query failure probability) derives, for the `k=2` case, a concrete bottom-sketch failure probability `(delta')^2*phi/16`; the implementation's `deltaVerification = delta^2*phi/(8*branching)` recovers this exactly at `branching=2` (`8*2=16`) and is this project's own generalization to arbitrary `branching`, algebraically re-derived from the same Markov-inequality-plus-union-bound steps as the thesis (linear in `branching`, not quadratic - an earlier version of this formula and the package's own README mistakenly stated a quadratic `delta^2*phi/(4*branching^2)`, which happened to agree with the correct linear form only at the thesis's own proven `branching=2` case; both have since been corrected) - the thesis explicitly flags that "changing the branching factor k ... does not imply the same trade-offs ... since the constant delta must be scaled appropriately according to k" without itself giving the general-k formula, so this generalization (together with `deltaLevel = 0.5/branching` for the internal per-level constant, recovering the paper's own `delta=1/4` at `branching=2`; see AGENTS.md's "HHH-Constant Bound Rules") is Synopsis's own extension, not stated in either source for general k. Confirmed this matches the implementation's `Query`/`New` structure (constant-delta `tree` levels, separately-scaled `sketch` leaf verification) exactly.

### Sparse Recovery (IBLT)
- **Paper**: [Invertible Bloom Lookup Tables](https://arxiv.org/abs/1101.2245)
- **Authors**: Michael T. Goodrich and Michael Mitzenmacher
- **Year**: 2011 (revised 2015)
- **Local Copy**: `papers/iblt.pdf`
- **Implementation**: `pkg/heavyhitter/sparserecovery/sparserecovery.go`
- **Note**: The paper's per-cell `count`/`keySum`/`valueSum` fields and its robust fingerprint extension (`hashkeySum` via an auxiliary hash) map directly to the code's `S0`/`S1`/`S2`. The paper's `LIST ENTRIES` decoding (repeatedly extract singleton cells) is explicitly identified by the paper itself as equivalent to peeling the 2-core of a random hypergraph, matching this package's own naming. Synopsis generalizes the paper's `count ∈ {1}` singleton (insert/delete) test to arbitrary weighted, turnstile-model counts, using `S0` as the divisor and `S1/S0` as the recovered index.

### HeavyKeeper
- **Paper**: [HeavyKeeper: An Accurate Algorithm for Finding Top-k Elephant Flows](https://www.usenix.org/system/files/atc18-gong.pdf)
- **Authors**: Junzhi Gong, Tong Yang, Haowei Zhang, Hao Li, Steve Uhlig, Shigang Chen, Lorna Uden, Xiaoming Li
- **Year**: 2018
- **Venue**: USENIX ATC 2018, pp. 909-921
- **Local Copy**: `papers/gong_etal_2018_heavykeeper.pdf`
- **Implementation**: `pkg/heavyhitter/heavykeeper/heavykeeper.go`
- **Note**: Implements the paper's "count-with-exponential-decay" strategy exactly (§4, Figure 2 cases 1-3): a d x w matrix of (fingerprint, counter) buckets; an empty bucket (C=0) is claimed outright; a fingerprint match increments the counter; a fingerprint mismatch applies "exponential-weakening decay" - the counter is decremented with probability `P_decay = b^(-C)` (paper's eq., b≈1.08), and only on reaching 0 is the bucket reclaimed by the new flow (fingerprint replaced, counter reset to 1). Verified against a deterministic mock hash forcing a controlled bucket collision (`TestDecayRuleMatchesPaperFormula`), checking the exact eviction boundary on both sides of `P_decay`. Per the paper ("if a flow is held at multiple buckets, HeavyKeeper reports the maximum counter field"), the point estimate is the max count among the d buckets whose fingerprint matches the queried item. Top-K candidate tracking reuses this repo's existing min-heap-over-estimate technique (`pkg/heavyhitter/sketchtopk`). Cash-Register model (non-negative updates only) - the decay rule has no sound inverse for decrements, so (like SpaceSaving/MisraGries/LossyCounting) it cannot support deletions. The paper gives no closed-form epsilon/delta sizing formula for width/depth (same situation as WavingSketch's experimentally-fixed Heavy Part size); they are caller-provided capacity parameters.

### Time lower bounds for nonadaptive turnstile streaming algorithms
- **Paper**: [Time lower bounds for nonadaptive turnstile streaming algorithms](https://arxiv.org/abs/1407.2151)
- **Authors**: Kasper Green Larsen, Jelani Nelson, and Huy L. Nguyễn
- **Year**: 2014
- **Local Copy**: `papers/larsen_nelson_nguyen_2014_time_lower_bounds.pdf`
- **Implementation**: none - this is a pure lower-bound/impossibility paper (it proves no non-adaptive turnstile algorithm can update faster than a stated bound; it does not propose a data structure), so nothing in this repository "implements" it.
- **Note**: Corrected a misattribution: this entry previously described `pkg/heavyhitter/hierarchical-constant`’s constant-sketch-per-level construction and its generalized width/delta formulas as if they came from this paper (and cited a local copy, `papers/1407.2151.pdf`, that did not exist in the repository). That construction is actually from a different Larsen-coauthored paper, "Heavy Hitters via Cluster-Preserving Clustering" (Larsen, Nelson, Nguyễn & Thorup, 2016) - see the "Hierarchical Constant Heavy Hitters" entry above, which now carries the corrected citation and generalization note. This paper is cited in the thesis (Hovmand & Nygaard, 2016, Chapter 5 "Update Lower Bounds", Theorem 8/9) purely as theoretical validation that the repository’s Count-Min/Count-Median/hierarchical structures’ update times are already near this paper’s proven lower bound, not as a source of any implemented algorithm.

## Cardinality Estimation

### HyperLogLog
- **Paper**: [HyperLogLog: the analysis of a near-optimal cardinality estimation algorithm](http://algo.inria.fr/flajolet/Publications/FlFuGaMe07.pdf)
- **Authors**: Philippe Flajolet, Éric Fusy, Olivier Gandouet, and Frédéric Meunier
- **Year**: 2007
- **Venue**: AofA 2007, DMTCS proc. AH, pp. 127-146
- **Local Copy**: `papers/hyperloglog.pdf`
- **Implementation**: `pkg/cardinality/hyperloglog/hyperloglog.go`
- **Note**: Alpha-m bias-correction constants, the rho (leading-zero-run) register update, the harmonic-mean raw estimator, and the small-range Linear Counting fallback (E <= 2.5m) all match the paper. The paper's large-range correction for 32-bit hash saturation is not needed here, since this implementation hashes to the full 64-bit space.

### HyperLogLog++
- **Paper**: [HyperLogLog in Practice: Algorithmic Engineering of a State of The Art Cardinality Estimation Algorithm](https://research.google.com/pubs/archive/40671.pdf)
- **Authors**: Stefan Heule, Marc Nunkesser, Alexander Hall
- **Year**: 2013
- **Venue**: EDBT 2013, pp. 683-692
- **Local Copy**: `papers/heule_nunkesser_hall_2013_hyperloglog_in_practice.pdf`
- **Implementation**: `pkg/cardinality/hyperloglogplusplus/hyperloglogplusplus.go`
- **Note**: Implements two of the paper's three improvements over plain HyperLogLog. (1) Empirical bias correction (Section 5.2): `biasdata.go` embeds the paper's own published `rawEstimateData`/`biasData`/threshold tables verbatim (precisions 4-16, from the paper's dual CC-BY-4.0/Apache-2.0-licensed appendix at https://docs.google.com/document/d/1gyjfMHy43U9OWBXxfaeG-3MjGzejW1dlpyMwEYAAWEI), and `estimateBias` performs the paper's exact 6-nearest-neighbor interpolation procedure; the final estimate switches between LinearCounting and the bias-corrected raw estimate at the paper's own empirically-determined per-precision threshold, matching "HllFinal" exactly. (2) Sparse representation (Section 5.3): a sorted, deduplicated list of (index, rho) pairs is used instead of the dense register array below a quarter of the dense size, converting to dense permanently past that point; `Estimate()` in sparse mode is plain LinearCounting with zeros = m - (distinct indices in the list), matching the paper's stated computation for the sparse case. Not implemented: the paper's higher sparse-mode precision p' with varint+difference byte encoding (Sections 5.3.1-5.3.2) exists specifically to let sketches built at different precisions be merged; `cardinality.Estimator` has no `Merge` method, so nothing in this repo could use that extra precision, and the sparse list here stores (index, rho) at the same precision p the dense mode uses instead. The paper's 64-bit-hashing improvement (Section 3) was also not newly needed: `pkg/cardinality/hyperloglog` already hashes to the full 64-bit space via `cardinality.HashUint64`/`HashBytes`, for the same reason noted in that package's own entry above. A head-to-head empirical comparison against plain HyperLogLog at p=11 (64-bit hashing, uniform random stream) showed comparable bias at every tested cardinality, including near the p=11 switchover threshold (n=1800) where the paper's own showcase (32-bit hashing) shows the largest gap - consistent with most of that gap coming from the 32-bit-vs-64-bit-hash difference this repo's plain HyperLogLog had already closed, not from bias correction itself; the sparse representation's memory reduction at low cardinality remains a real, independently-verified benefit regardless (see `TestHyperLogLogPlusPlusSparseStaysSparseAtLowCardinality`).

### Linear Counting
- **Paper**: [A Linear-Time Probabilistic Counting Algorithm for Database Applications](https://dblab.kaist.ac.kr/Prof/pdf/ACM90_TODS_v15n2.pdf)
- **Authors**: Kyu-Young Whang, Brad T. Vander-Zanden, and Howard M. Taylor
- **Year**: 1990
- **Venue**: ACM Transactions on Database Systems, Vol. 15, No. 2, pp. 208-229
- **Local Copy**: `papers/linear_counting.pdf`
- **Implementation**: `pkg/cardinality/linear/linear.go`
- **Note**: The implementation's bit-map hashing and maximum-likelihood estimator `n_hat = -m * ln(V/m)` (V = fraction of still-empty bits) match the paper's linear counting estimator directly. The source file's own "Grounded in" comment previously cited two incorrect titles; corrected to match this paper.

### HyperBitBit64
- **Paper**: [Bit-array-based alternatives to HyperLogLog](https://doi.org/10.1016/j.tcs.2025.115450)
- **Authors**: Svante Janson, Jérémie Lumbroso, and Robert Sedgewick
- **Year**: 2025 (journal) / 2024 (conference version, AofA 2024, DOI 10.4230/LIPIcs.AofA.2024.5)
- **Venue**: Theoretical Computer Science, Vol. 1054, Article 115450
- **Local Copy**: `papers/hyperbitbit.pdf`
- **Implementation**: `pkg/cardinality/hyperbitbit/hyperbitbit.go`
- **Note**: The source file's previous "Grounded in" comment cited a non-existent title ("Cardinals of the Stream", Sedgewick, 2013) and the implementation itself was a port of a third-party community library (`github.com/seiflotfy/hyperbitbit`) using an unanalyzed heuristic estimator (`2^(T+5.4+ones/32)`, T incremented by 1 at 50% full) with no proven error bound - not this paper's actual `HyperBitBit64` (Algorithm 2: M=64, two 64-bit sketches, T incremented by 4 when 97% full, estimate `2^T * M * ln(1/beta)`). Reimplemented to match Algorithm 2 directly. **Correctness note**: Algorithm 2's own published code listing uses a strict `r(x) > T` comparison, but this contradicts the paper's own prose ("we start by selecting all items with at least T trailing 1s... each item is selected with probability 2^-T", i.e. `r(x) >= T`) and its own later Appendix B code listing, which correctly uses `r(x) >= T`. Implemented with `>=`, confirmed empirically: the literal `>` halves the true per-item selection probability relative to what the closed-form estimate assumes, producing a systematic ~40-50% underestimate at every scale tested (verified both with synthetic i.i.d. trailing-ones sequences and with the repo's real hash function, N = 100 through 1,000,000); `>=` eliminates this bias, centering within a few percent of the true count, consistent with the paper's stated ~18.5% relative standard error for M=64.

### Adaptive Counting
- **Paper**: [Fast and Accurate Traffic Matrix Measurement Using Adaptive Cardinality Counting](https://web.archive.org/web/2020/http://gridsec.usc.edu/files/tr/tr-2005-12.pdf)
- **Authors**: Min Cai, Jianping Pan, Yu-Kwong Kwok, and Kai Hwang
- **Year**: 2005
- **Venue**: MineNet '05 (ACM SIGCOMM workshop on Mining Network Data), pp. 205-206
- **Local Copy**: `papers/adaptive_counting.pdf`
- **Implementation**: `pkg/cardinality/adaptive/adaptive.go`
- **Note**: The source file's previous "Grounded in" comment cited a non-existent title ("Fast Cardinality Estimation in Self-Similarity Checking"); corrected. The implementation's LogLog-style registers, Durand-Flajolet alpha_m=0.39701 constant, and the empty-bucket-ratio switch between Linear Counting (`beta >= 0.051`, i.e. small cardinalities) and LogLog (`beta < 0.051`, large cardinalities) match the paper's Equation 8 exactly.

### MinCount (k-Minimum Values)
- **Paper**: [Order statistics and estimating cardinalities of massive data sets](https://dmtcs.episciences.org/3353/pdf)
- **Authors**: Frédéric Giroire
- **Year**: 2005
- **Venue**: 2005 International Conference on Analysis of Algorithms, DMTCS proc. AD, pp. 157-166
- **Local Copy**: `papers/giroire_mincount.pdf`
- **Implementation**: `pkg/cardinality/mincount/mincount.go`
- **Note**: The source file's previous "Grounded in" comment said "multisets" where the real title says "massive data sets"; corrected. Implements the paper's "inverse family" estimator: a max-heap of the k smallest normalized hash values, with cardinality estimate `(k-1)/U_(k)` where `U_(k)` is the k-th smallest value - matches the paper's estimator exactly. **Found and fixed a performance issue**: `Add`'s duplicate-item check (needed since, unlike register-based estimators such as HLL, an explicit top-k list isn't naturally idempotent under a repeated `Add` of the same item) was an O(k) linear scan over the entire heap on every call, not just on true duplicates. Replaced with a `map[uint64]struct{}` mirroring exactly the raw hashes currently held in the heap (bounded at k entries, so no space-complexity change), giving O(1) average duplicate detection; confirmed via a dedicated benchmark showing the old code scaling linearly with k (k=64: ~110ns, k=1000: ~780ns, k=10000: ~12,500ns) against the new code's flat ~30-38ns regardless of k.

### LogLog
- **Paper**: [Loglog Counting of Large Cardinalities](http://algo.inria.fr/flajolet/Publications/DuFl03-LNCS.pdf)
- **Authors**: Marianne Durand and Philippe Flajolet
- **Year**: 2003
- **Venue**: ESA 2003, LNCS 2832, pp. 605-617
- **Local Copy**: `papers/loglog.pdf`
- **Implementation**: `pkg/cardinality/loglog/loglog.go`
- **Note**: The source file's previous "Grounded in" comment cited an incorrect title. Implementation matches the paper's basic LogLog algorithm exactly: registers store the max leading-zero-run+1 per bucket, and the estimate is `E = alpha_m * m * 2^avg`, with `alpha_infinity = 0.39701` (the paper's own constant, usable in place of the exact `alpha_m` "without much detectable bias").

### FM Sketch (Flajolet-Martin, PCSA)
- **Paper**: [Probabilistic Counting Algorithms for Data Base Applications](https://www.gwern.net/doc/cs/algorithm/1985-flajolet.pdf)
- **Authors**: Philippe Flajolet and G. Nigel Martin
- **Year**: 1985
- **Venue**: Journal of Computer and System Sciences, Vol. 31, pp. 182-209
- **Local Copy**: `papers/flajolet_martin_1985.pdf`
- **Implementation**: `pkg/cardinality/fm/fm.go`
- **Note**: This citation was already essentially correct. Implementation is a precise match for the paper's "PCSA" algorithm (Fig. 1): bucket selection from part of the hash, `p(y)` (position of the first 1-bit) sets a bit in that bucket's bitmap, and the estimate reads `R` (position of the first 0-bit) per bucket and computes `E = trunc(m/phi * 2^(S/m))` with the paper's own magic constant `phi = 0.77351`.

## Random Number Generation

### Multiply-With-Carry (MWC)
- **Paper**: [Random Number Generators](https://jmasm.com/index.php/jmasm/article/download/57/56/2246)
- **Authors**: George Marsaglia
- **Year**: 2003
- **Venue**: Journal of Modern Applied Statistical Methods, Vol. 2, Iss. 1, Article 2
- **Local Copy**: `papers/marsaglia_rng_2003.pdf`
- **Implementation**: `pkg/urand/mwc/mwc.go`
- **Note**: Generalizes Marsaglia's lag-1 MWC recurrence `x_n = (a*x_(n-1) + c_(n-1)) mod b` to base `b = 2^64`. The theoretical maximal-period requirement - that `a*b-1` be a "safe prime" - is due to Couture, R. & L'Ecuyer, P., "Distribution properties of multiply-with-carry random number generators," Mathematics of Computation 66(218), 1997, DOI 10.1090/S0025-5718-97-00827-2 (bibliographic reference only; no freely-accessible copy found, so no local PDF). The code's multiplier was `4294967118`, which is only safe-prime-verified for base `b = 2^32` (confirmed via direct primality check: `4294967118*2^32-1` is prime, `4294967118*2^64-1` is not) while the code's `x`/`c` state and `bits.Mul64`-based update actually compute the base-`2^64` recurrence. Fixed to `a = 2^64-742`, the documented maximal multiplier for which `a*2^64-1` is a safe prime (both `a*2^64-1` and `(a*2^64-2)/2` verified prime).

### Xorshift
- **Paper**: [Xorshift RNGs](https://www.jstatsoft.org/index.php/jss/article/view/v008i14/xorshift.pdf)
- **Authors**: George Marsaglia
- **Year**: 2003
- **Venue**: Journal of Statistical Software, Vol. 8, Iss. 14
- **Local Copy**: `papers/xorshift.pdf`
- **Implementation**: `pkg/urand/xorshift/xorshift.go`
- **Note**: The shift triple `(13, 7, 17)` matches the paper's own recommended example code exactly (`x^=(x<<13); x^=(x>>7); return (x^=(x<<17));`) and appears in the paper's table of validated full-period 64-bit triples.

## Median / Selection

### Floyd-Rivest Selection Algorithm
- **Paper**: [Expected Time Bounds for Selection](https://people.csail.mit.edu/rivest/pubs/FR75a.pdf)
- **Authors**: Robert W. Floyd and Ronald L. Rivest
- **Year**: 1975
- **Venue**: Communications of the ACM, Vol. 18, No. 3, pp. 165-172
- **Local Copy**: `papers/floyd_rivest_1975.pdf`
- **Implementation**: `pkg/median/median.go` (`FloydRivest`/`floydRivestSelect`)
- **Note**: The `N > 600` sampling threshold and the `z = ln(n); s = 0.5*exp(2z/3); sd = 0.5*sqrt(z*s*(n-s)/n)` narrowing formula match the paper's own account of its algorithm exactly - the paper states sampling was found experimentally "worthwhile only for values of N greater than 600... due to the expense of computing square-roots, logarithms, etc," confirming both the threshold and the log/exp/sqrt-based formula are from the original algorithm (detailed in its companion ALGOL 60 listing, "Algorithm 489", referenced in the paper but not separately obtained).

### Quickselect (Numerical Recipes variant)
- **Reference**: Press, W.H., Teukolsky, S.A., Vetterling, W.T., Flannery, B.P., *Numerical Recipes in C*, 2nd ed., Cambridge University Press, 1992, Section 8.5, ISBN 0-521-43108-5
- **Implementation**: `pkg/median/median.go` (`QS`)
- **Note**: Already cited inline in the source; not independently re-verified against the book in this pass.

### Wirth's Selection Algorithm
- **Reference**: Wirth, N., *Algorithms + Data Structures = Programs*, Prentice-Hall, 1976, p. 84
- **Implementation**: `pkg/median/median.go` (`Wirth`)
- **Note**: Already cited inline in the source; not independently re-verified against the book in this pass.

### Median-of-Medians (BFPRT / "PICK")
- **Paper**: [Time Bounds for Selection](https://people.csail.mit.edu/rivest/pubs/BFPRT73.pdf)
- **Authors**: Manuel Blum, Robert W. Floyd, Vaughan Pratt, Ronald L. Rivest, Robert E. Tarjan
- **Year**: 1973
- **Venue**: Journal of Computer and System Sciences, Vol. 7, No. 4, pp. 448-461
- **Local Copy**: `papers/blum_floyd_pratt_rivest_tarjan_1973.pdf`
- **Implementation**: `pkg/median/median.go` (`MedianOfMedians`/`medianOfMediansSelect`/`medianOfMediansPivot`)
- **Note**: Added to close a gap identified by a pre-public-release comparison-algorithm audit: this is the standard worst-case-linear-time deterministic selection algorithm, normally included alongside QuickSelect/Floyd-Rivest/Wirth for comparison. The paper's general PICK algorithm is parameterized by a column size `c` and proves (Sec. 2) that `c >= 5` is required for the recursion to be linear; this implementation fixes `c = 5`, the standard "groups of 5" presentation, matching the paper's own column-size-5 specialization (its headline bound: at most 5.4305n comparisons). Verified correct against sort-based ground truth across many sizes (including group-of-5 boundary cases) and on structured non-random inputs (sorted/reverse-sorted/organ-pipe); the O(n) worst-case bound itself rests on the paper's proof that the group-of-5 pivot discards >= ~3n/10 elements on every recursive step, not on timing measurements (see `MedianOfMedians`'s doc comment and `TestMedianOfMediansAdversarialPatterns` for the honest scope of what was and wasn't empirically verified). Found and fixed, during implementation, a genuine infinite-loop bug in an initial two-way Hoare-partition version: when the group-of-5 pivot value coincided with the current range's extreme element, a single partition pass could converge with zero swaps and no progress, looping forever on the next iteration with an unchanged range. Fixed by switching to a three-way (Dutch national flag) partition, whose equal-to-pivot bucket is always non-empty (the pivot's own source value is always present in range), guaranteeing bounded progress on every iteration regardless of duplicates or where the pivot's value falls.

## Universal Hashing

### Carter-Wegman (Universal Hashing)
- **Paper**: [Universal Classes of Hash Functions](https://dl.acm.org/doi/10.1145/800135.804414)
- **Authors**: J. Lawrence Carter and Mark N. Wegman
- **Year**: 1979
- **Local Copy**: `papers/carter_wegman_1979.pdf`
- **Implementation**: `pkg/uhash/carterwegman/carter_wegman.go`
- **Note**: A freely-accessible scanned copy (Journal of Computer and System Sciences 18, 143-154, 1979) was located and added, superseding the earlier "ACM-paywalled, no local PDF" state; confirmed via its own text (title, authors, journal/volume/page numbers, and its Section 2 "universal2" definition: a class H is universal2 if for all distinct x,y, the number of collision-causing functions in H is at most |H|/|B|, i.e. Pr[h(x)=h(y)] <= 1/m, matching this entry's `c=1.0` claim exactly). Four variants are implemented, two universality classes each over a prime-field (`New1Uni`/`New2Uni`, modulus `p=2^63-25`) and a Mersenne-prime power-of-two-bins fast path (`New1UniP2`/`New2UniP2`, modulus `2^61-1`): the `1Uni` pair is the classic affine `h(x)=(ax+b) mod p`, the `2Uni` pair is the simpler multiplicative-only `h(x)=ax mod p` (no `b`). Verified by exhaustive brute force over small prime fields (`p` in `{13,17,23,31}`, `m` in `{2,3,4,5}`) that the multiplicative-only family's true worst-case collision probability, while not always tight, never exceeds the claimed `Universal()=2.0` (`c<=2/m`); the affine family's `c=1.0` claim is the standard, well-established Carter-Wegman strict-2-universality result for `h(x)=(ax+b) mod p`. Found and fixed a genuine universality-breaking bug in `New1UniP2`/`New2UniP2`: `Hash` computed `(a*ui+b) & uint64(mersenne)`, a plain Go `uint64` multiplication (silently truncating the true 128-bit product `a*ui` to its low 64 bits) masked against `mersenne`'s all-ones low 61 bits rather than an actual modular reduction, so two inputs whose true product differed only at bit position 61+ collided with probability 1 (`i=0` vs `i=1<<62` collided 100% of the time, not the claimed ~1/1024). A first fix attempt folded the two 64-bit limbs together via `2^64 = 8 (mod mersenne)` and stopped there, leaving a value that could still be ~8x the modulus - mirroring `New1Uni`/`New2Uni`'s own `p=2^63-25` folding, but that prime is only ~2x smaller than `2^64` so one fold suffices, whereas `2^61-1` is ~8x smaller so it does not. This first attempt still passed the adversarial-pair collision test (which checks only whether two `Hash` outputs are *equal*; an incompletely-reduced-but-still-congruent value can under-report a real collision but never manufacture a false one) despite being numerically wrong for roughly half of random inputs when checked directly against exact modular arithmetic (`math/big`). Fixed by adding a second fold that collapses the 64-bit intermediate down into the 61-bit domain via `2^61 = 1 (mod mersenne)` (`v = (v & mersenne) + (v >> 61)`, applied twice), verified to exactly match `math/big`'s modulo across 5,000,000 random 128-bit inputs; added `TestReduceMersenne61MatchesBigIntModulo` as a permanent regression test, since the collision-comparison test alone cannot prove a reduction is exactly correct, only that it is not collision-biased for the specific pairs it samples.

### Multiply-Shift Hashing
- **Paper**: [A Reliable Randomized Algorithm for the Closest-Pair Problem](https://cglab.ca/~morin/teaching/484/notes/universal.pdf)
- **Authors**: Martin Dietzfelbinger, Torben Hagerup, Jyrki Katajainen, and Martti Penttonen
- **Year**: 1997 (Journal of Algorithms 25(1), pp. 19-51)
- **Local Copy**: `papers/dietzfelbinger_hagerup_katajainen_penttonen_1997.pdf`
- **Implementation**: `pkg/uhash/multiplyshift/multiply_shift.go`
- **Note**: The previous URL (math.mit.edu mirror) 404s; replaced with a working mirror and added a local copy. The paper's own Lemma 2.4 defines exactly `New2Uni`'s construction: `h_a(x) = (ax mod 2^k) div 2^(k-l)` for a single random odd multiplier `a` (no additive term), proving `Pr[collision] <= 1/2^(l-1) = 2/m` - matching `Universal()=2.0` exactly. The paper does not itself present an affine (`+b`) variant; `New1Uni`'s claimed `Universal()=1.0` for `h_{a,b}(x)=(ax+b mod 2^w)>>(w-l)` (single-width `a,b`, both odd/random, no width-doubling) was independently verified by exhaustive brute force (several `(w,l)` pairs up to `w=7`) to be exactly `1/m` in the worst case, confirming the standard "multiply-add-shift" strengthening is correctly labeled even though it is not the specific construction this cited paper analyzes.

### Tabulation Hashing
- **Paper**: [The Power of Simple Tabulation Hashing](https://arxiv.org/abs/1011.5200)
- **Authors**: Mihai Pătrașcu and Mikkel Thorup
- **Year**: 2011
- **Local Copy**: `papers/patrascu_thorup_2011_simple_tabulation.pdf`
- **Implementation**: `pkg/uhash/tabulation/tabulation.go`
- **Note**: Corrected the title (previously mistitled "Tabulation-based 5-independent hashing" for this same, correct arxiv URL/authors/year - the real paper, confirmed by its own abstract page, describes "simple" tabulation, not a separate 5-independent construction). The code's own file-header comment separately cited an unverifiable third title, "Tabulation Hashing with 64-bit Keys and 32-bit Hashes" (Thorup) - no such paper was found; corrected to cite this paper instead, which is confirmed to match exactly: the paper's own construction, "keys viewed as c characters, c tables T1..Tc mapping characters to random hash codes, a key hashed to T1[x1] xor ... xor Tc[xc]", matches `Hash`'s 8 tables of 256 `uint64` entries (one per byte of a 64-bit key), XOR-combined. The paper states explicitly, citing Wegman & Carter 1981, that "simple tabulation is only 3-independent" - matching this entry's existing note.

### Twisted Tabulation Hashing
- **Paper**: Twisted Tabulation Hashing (SODA 2013, pp. 209-228). No freely-accessible copy of this specific paper was found (not on arXiv, not open-access via ACM/SIAM). Verified instead against the full construction and Theorem 5 as restated, with proof, in the freely-accessible survey below, co-authored by one of the original paper's authors.
- **Authors**: Mihai Pătrașcu and Mikkel Thorup
- **Year**: 2013
- **Secondary source (used for verification)**: [Fast and Powerful Hashing using Tabulation](https://arxiv.org/abs/1505.01523), Mikkel Thorup, 2015 (arXiv), §3 "Twisted tabulation"
- **Local Copy**: `papers/thorup_2015_fast_powerful_hashing_tabulation.pdf`
- **Implementation**: `pkg/uhash/twistedtabulation/twisted_tabulation.go`
- **Note**: Implements equation (9) of the survey exactly: for a key split into a head byte `x0` and tail bytes `x1..x7`, each tail byte indexes both an ordinary 64-bit hash table `Hi` and a one-byte "twister" table `Ti`; `h_{>0} = H1[x1]^...^H7[x7]`, `t = T1[x1]^...^T7[x7]`, and the final hash is `h_{>0} ^ H0[x0^t]` - the head's own table is indexed by the *twisted* head, not the raw one. Splitting the paper's single (twister, hash)-pair table per tail position into two independent tables is a verified-equivalent reformulation (a uniformly random function into a product space is the same distribution as two independent uniformly random functions into each factor), chosen to avoid manual bit-packing. `Universal()=1.0` is justified exactly as simple tabulation's is: twisting is proven (in the source paper, confirmed via the survey) to be a permutation of the key space (a single-round Feistel permutation using simple tabulation as the round function), so it inherits simple tabulation's exact `1/m` pairwise collision bound for any two distinct keys. The actual point of this package - materially stronger Chernoff-style concentration (error `u^-gamma` over the whole key universe rather than simple tabulation's `m^-gamma` over just the bin count, mattering when bins are few, e.g. 2 for a coin toss) - is Theorem 5 in the source paper and is not captured by the single `Universal()` scalar; a direct empirical before/after concentration comparison against plain simple tabulation was considered but not added, since the paper's advantage is specifically for adversarially-correlated key sets, not generic random keys, and a convincing adversarial construction was out of scope for a repro test here.

### CLHASH
- **Paper**: [Faster 64-bit universal hashing using carry-less multiplications](https://arxiv.org/abs/1503.03465)
- **Authors**: Daniel Lemire and Owen Kaser
- **Year**: 2016 (Journal of Cryptographic Engineering)
- **Local Copy**: `papers/clhash.pdf`
- **Implementation**: `pkg/uhash/clhash/clhash.go`
- **Note**: Title corrected (was "Speeding up universal hashing using carry-less multiplication", which is not this paper's actual title). More importantly, a genuine code bug was found and fixed here, not just a citation issue: `Hash()` reduced the 128-bit carry-less product `x=hi:lo` down to 64 bits with a naive `hi ^ lo` XOR-fold. That fold is not a valid reduction modulo the paper's p=2^64+27 and does not achieve the claimed `Universal()=1.0` bound - brute-force verification (both a small-scale Python model and a full 64-bit Go program replicating the repo's own `clmul`) showed the adversarial pair i=0 and i=0xFFFFFFFFFFFFFFFF collides with ~50% probability for any key, instead of the expected near-`1/m` rate. Fixed by implementing the paper's actual Lemma 6 / Algorithm 4 "modulo" reduction: since p=2^64+r (r=27=x^4+x^3+x+1), 2^64 ≡ r (mod p), so z = hi (x) r (carry-less), and x mod p = (w (x) r) xor (z mod 2^64) xor (x mod 2^64), where w = z's high part (degree <= 3, so a second small carry-less multiplication by r suffices - no lookup table needed, matching the paper's own `modulo()` C intrinsics listing, whose 16-entry pshufb table was verified byte-for-byte to equal `w*r` for w=0..15). Both multiplications reuse the existing `clmul()` primitive (confirmed correct, unchanged, on both the PCLMULQDQ assembly and generic Go fallback paths) - only the combining logic in `Hash()` needed to change. Regression test: `TestCLHASHAdversarialPairNoCollisionBias` in `clhash_test.go`.

### Zobrist Hashing
- **Paper**: [A New Hashing Method With Application for Game Playing](https://minds.wisc.edu/handle/1793/57624)
- **Authors**: Albert L. Zobrist
- **Year**: 1970 (University of Wisconsin-Madison CS Technical Report #88; reprinted ICCA Journal 13(2), 1990)
- **Local Copy**: `papers/zobrist_1970.pdf`
- **Implementation**: `pkg/uhash/zobrist/zobrist.go`
- **Note**: Fixed both the title (was "A New Hashing Method", missing "With Application for Game Playing") and the URL (was `dl.acm.org/doi/10.1145/321592.321596`, which resolves to an unrelated 1970 paper, "Optimization of Memory Hierarchies in Multiprogrammed Systems" by Ramamoorthy & Chandy). Zobrist's 1970 report predates k-independence theory - it proposes the XOR-random-value-per-feature technique for board-game hashing on a practical basis, with no formal independence proof. The repo's construction (one random 64-bit value per bit position, XORed in when that bit of the key is set) is a linear map over GF(2); this was verified directly (not via the general tabulation-hashing literature) to be exactly pairwise/XOR-universal, justifying `Universal()=1.0`: for any x != y, h(x) xor h(y) is the XOR of >=1 independent uniform random table entries (one per differing bit), hence itself exactly uniform, giving `Pr[h(x)=h(y)]=1/2^m` exactly for power-of-two widths. The old note's claim of "3-independence" (borrowed from general simple-tabulation hashing with alphabets of size > 2, e.g. Patrascu-Thorup 2011) is false for this 2-symbol-alphabet degenerate case: a direct counterexample (x=1, y=2, z=x^y=3) shows `Hash(z) = Hash(x) ^ Hash(y)` always, by linearity, which a 3-independent family must not satisfy. Corrected to document exact 2-universality only, not 3-independence. No code change - `Universal()=1.0` was already correct.

### Poly1305 / PolyHash
- **Paper**: [The Poly1305-AES message-authentication code](https://cr.yp.to/mac/poly1305-20050329.pdf)
- **Authors**: Daniel J. Bernstein
- **Year**: 2005
- **Local Copy**: `papers/poly1305.pdf`
- **Implementation**: `pkg/uhash/poly1305/poly1305.go`
- **Note**: Strong universal hashing based on polynomial evaluation in a prime field. The actual `Hash`/`Sign` construction is Dietzfelbinger-style multiply-shift hashing (`h(x) = (r*x+s) mod 2^64`, reduced to `bins`), which requires its multiplier `r` to be odd for the universality guarantee to hold; `Gen()` previously generated `r` from the raw RNG output with no parity constraint, so an even `r` (confirmed reproducible) collapsed `Sign()` to a constant output for every input. Fixed by forcing `r` odd in `Gen()`. Separately found and fixed a second bug in the power-of-two-bins branch of `Hash`: it extracted the LOW `m` bits of `r*i+s` (`lo & (bins-1)`), but with an odd multiplier the low bits of a multiply-shift product are only weakly mixed - e.g. for any `i` that is a multiple of `2^62`, the low 61 bits of `r*i+s mod 2^64` equal the low 61 bits of `s` for every `r`, so `i=0` and `i=1<<62` collided with probability 1 (confirmed via the new `TestPoly1305UniversalityCollisionRate`). The correct Dietzfelbinger construction takes the TOP `m` bits instead (`lo >> (64-m)`), which is what `pkg/uhash/carterwegman`'s `cw1uni`/`cw2uni` already did correctly for their own power-of-two branch; fixed to match. The pre-existing `TestPoly1305EvenRNoSignBias` regression test used a stub RNG yielding tiny sequential values, which (after this fix) kept `r*i+s` far below the extracted top-bit range for every `i` in the test's loop regardless of parity; updated the stub to a splitmix64-style mix (still forced even) so it exercises realistic-magnitude values.

### PM+ (Pseudo-Mersenne Plus)
- **Paper**: [Regular and almost universal hashing: an efficient implementation](https://arxiv.org/abs/1609.09840)
- **Authors**: Daniel Lemire, Dmytro Ivanchykhin, and Sergey Ignatchenko
- **Year**: 2017 (Software: Practice and Experience)
- **Local Copy**: `papers/lemire_ivanchykhin_ignatchenko_2017_pmplus.pdf`
- **Implementation**: `pkg/uhash/pmplus/pmplus.go`
- **Note**: Corrected two errors: the previous URL (`1707.01452`) pointed to an unrelated astrophysics paper (gamma-ray burst redshifts), and the section title's acronym expansion ("Polynomial Multiplication Plus") was wrong - the paper's own name for the family is "Pseudo+Mersenne-Multilinear (PM+-Multilinear)". The code's own file-header comment separately cited a non-existent "Universal Hashing with P+M" by Dietzfelbinger et al.; corrected to cite this paper. Verified the construction matches: the paper's affine PM+-Multilinear family `h(x)=(ax+b) mod p` over a pseudo-Mersenne prime `p` (proven `1/(p-1-kappa)`-almost universal, where `kappa` is the prime's small offset from a power of two) matches `Hash`'s `(a*x+b) mod p` with `p=2^61-1`, the paper's own example pseudo-Mersenne (here an exact Mersenne) prime - at this `p`, `1/(p-1-kappa)` is indistinguishable from the ideal `1/p` at floating-point precision, so `Universal()=1.0` is correct in practice (not exactly 1.0 in the paper's own almost-universal sense, consistent with how this codebase already treats other Mersenne-prime-based hash families elsewhere).

## Bitmap Indexes

### Roaring Bitmaps
- **Paper**: [Consistently faster and smaller compressed bitmaps with Roaring](https://arxiv.org/abs/1603.06549)
- **Authors**: Daniel Lemire, Gregory Ssi-Yan-Kai, and Owen Kaser
- **Year**: 2016 (Software: Practice and Experience, 46(11), 1547-1569)
- **Local Copy**: `papers/lemire_ssiyankai_kaser_2016_roaring.pdf`
- **Implementation**: `pkg/bitmap/roaring/roaring.go`
- **Note**: Fixed the arXiv ID (was `1603.06543`, which resolves to an unrelated astrophysics paper on three-body orbital motion; the correct ID is `1603.06549`, confirmed against the fetched PDF's title/author list). The implementation is a thin wrapper around the independently maintained `github.com/RoaringBitmap/roaring` library, which implements this paper's hybrid array/bitmap/run-container format directly; no paper-vs-code algorithmic verification was needed here beyond confirming the delegation.

### WAH Bitmap (Word-Aligned Hybrid)
- **Paper**: [An Efficient Compression Scheme For Bitmap Indices](https://sdm.lbl.gov/~kewu/ps/LBNL-49626.pdf)
- **Authors**: Kesheng Wu, Ekow J. Otoo, and Arie Shoshani
- **Year**: 2004 (Lawrence Berkeley National Laboratory Technical Report LBNL-49626)
- **Local Copy**: `papers/wu_otoo_shoshani_2004_wah.pdf`
- **Implementation**: `pkg/bitmap/wah/wah.go`
- **Note**: Replaced the URL (the IEEE Xplore document id `1339893` could not be verified - IEEE Xplore returned an empty HTTP 202 on every fetch attempt, and no bibliographic database search surfaced a matching ICDE/IEEE record under this title) with the authors' own open-access LBNL technical report PDF, confirmed to be the same paper (title, authors, and 2004 date all match). Verified the implementation's bit layout matches the paper exactly: for a w-bit word (w=32 here), a literal word has MSB=0 and the lower w-1=31 bits hold literal bitmap bits; a fill word has MSB=1, the next bit is the fill type (0-fill/1-fill), and the remaining w-2=30 bits hold the fill length in literal-groups, matching Lemma 1's bound of a single fill word covering up to 2^(w-2)-1 = 0x3FFFFFFF literal groups (exactly the repo's fill-length cap/splitting logic in `Compress`/`Add`). Also found and fixed: `Union`/`Intersection` previously decompressed both operands, OR/AND'd the raw bytes, and recompressed - O(universe size), ignoring this very paper's central contribution (compressed-domain merging of two run-length streams without materializing either operand). Added `mergeWAH`, a cursor/builder-based zipper merge that walks both operands' word streams directly, combining whichever side has the shorter remaining fill run or a literal block at a time, in O(number of runs); the old decompress-based bodies are kept only as a frozen `unionReference`/`intersectionReference` fuzz oracle (`wah_merge_internal_test.go`) and as the fallback for a mixed-type `bitmap.Bitmap` operand.

### EWAH Bitmap (Enhanced Word-Aligned Hybrid)
- **Paper**: [Sorting improves word-aligned bitmap indexes](https://arxiv.org/abs/0901.3751) (arXiv:0901.3751)
- **Authors**: Daniel Lemire, Owen Kaser, Kamel Aouiche
- **Year**: 2010
- **Local Copy**: `papers/lemire_kaser_aouiche_2010_ewah.pdf`
- **Implementation**: `pkg/bitmap/ewah/ewah.go`
- **Note**: The paper attributes the EWAH scheme itself to a Wu et al. technical report (there called Word-Aligned Bitmap Code, WBC) but this is the standard citation used for it in the literature, and Section 3 gives the exact bit layout implemented here: each 32-bit marker word packs a clean-run type bit (bit 0), a 16-bit clean-word count (bits 1-16), and a 15-bit dirty/literal-word count (bits 17-31) — confirmed against both the paper's prose ("half the bits...rest of the bits") and Lemire's own reference implementation (`RunningLengthWord32.RUNNING_LENGTH_BITS = 16`). Unlike WAH, dirty words are full 32-bit (not 31-bit with an MSB tag), so they are not self-describing; mutating an existing marker's clean run therefore requires a positional walk (`locateBlock`) and an explicit split (`splitCleanRunAt`) rather than WAH's bit-pattern dispatch. The initial `splitCleanRunAt` implementation had a real bug: it appended a split marker's original trailing dirty words after the new "after" marker without declaring them in that marker's own `dirtyCount` field, orphaning them in the word stream; a later structural walk then misread an orphaned literal word's raw bit pattern as a bogus marker and panicked. Fixed by always attaching the original dirty words to whichever marker ends up last in the replacement sequence, with that count folded into its own `dirtyCount`; verified via randomized Add/Remove/Contains fuzzing and dedicated marker-field-overflow tests at the 2^16 clean-count and 2^15 dirty-count boundaries the paper calls out. Also found and fixed: `Union`/`Intersection` previously decompressed both operands, OR/AND'd the raw bytes, and recompressed - O(universe size), the same gap as WAH's (see above) and likewise ignoring this scheme's own point. Added `mergeEWAH`, a cursor-based zipper merge over both operands' marker-structured streams that assembles its output via the existing `appendCleanRun`/`appendDirtyWord` construction helpers (not a second hand-rolled encoder), combining whichever side has the shorter remaining clean run or a dirty word at a time, in O(number of runs); the old decompress-based bodies are kept only as a frozen `unionReference`/`intersectionReference` fuzz oracle (`ewah_merge_internal_test.go`) and as the fallback for a mixed-type `bitmap.Bitmap` operand.

## Bitvectors (Rank / Select)

### Practical Implementation of Rank and Select Queries
- **Paper**: Practical Implementation of Rank and Select Queries
- **Authors**: Rodrigo González, Szymon Grabowski, Veli Mäkinen, and Gonzalo Navarro
- **Year**: 2005
- **Local Copy**: `papers/practical_implementation_of_rank_and_select_queries.pdf`
- **Implementation**: `pkg/bitvector/rank/popcount/popcount.go`, `pkg/bitvector/rank/interleaved/interleaved.go`
- **Note**: Describes the two-level (superblock/block) directory structure `popcount.go` is built on, and recommends word-aligned relative counts over exactly `log(n)`-bit ones since the latter can cross word boundaries. `interleaved.go` packs four 256-bit block counts of a 1024-bit superblock as word-aligned 16-bit fields in one 64-bit word, a direct instance of that recommendation.

### Succinct Static Data Structures
- **Paper**: [Succinct Static Data Structures](https://gwern.net/doc/cs/algorithm/information/compression/1988-jacobson.pdf) (PhD thesis)
- **Authors**: Guy Joseph Jacobson
- **Institution**: Carnegie Mellon University
- **Year**: 1988
- **Local Copy**: `papers/jacobson_1988.pdf`
- **Implementation**: `pkg/bitvector/rank/classic/classic.go`
- **Note**: The classic two-level directory with `b = log(N)/2`, `s = b*log(N)`, and a full lookup table of all `2^b` block permutations matches this thesis's foundational rank construction, the starting point of the field.

### Broadword Implementation of Rank/Select Queries
- **Paper**: [Broadword Implementation of Rank/Select Queries](https://vigna.di.unimi.it/ftp/papers/Broadword.pdf)
- **Authors**: Sebastiano Vigna
- **Year**: 2008 (WEA); author-revised 2023
- **Local Copy**: `papers/vigna_broadword_2008.pdf`
- **Implementation**: `pkg/bitvector/rank/rank9/rank9.go`, `pkg/bitvector/bselect/select9/select9.go`, `pkg/bitvector/bselect/select9/select9six.go`, `pkg/bitvector/bselect/broadword/broadword.go`
- **Note**: `rank9.go`'s 8-word (512-bit) basic block with 7 interleaved 9-bit relative counts packed into one 64-bit word (`count[pos+1] |= (c-count[pos]) << (63-9*j)`) matches the paper's rank9 construction exactly. `select9.go`'s 512-one sampling interval matches the paper's primary inventory (Section 5, "Selecting over the whole bit array"). Two secondary-inventory variants of `select9` now exist side by side, for an explicit performance/space comparison (see `tasks/todo.md` for the measured numbers):
  - `select9.go`'s `Select9` is a **simplified two-tier adaptation** of the paper's scheme, not a faithful reproduction: a block's span (in 64-bit words, against `secondaryWordSpanThreshold`, default 32) is either below the threshold (fall back to the pre-existing linear scan, no secondary storage) or at/above it (store every one's absolute bit position explicitly in a flat `uint64` array). This trades a larger, simpler space cost (one full `uint64` per one-bit once a block is sparse enough) for lower implementation risk.
  - `select9six.go`'s `Select9Six` is a **faithful six-tier reproduction** of the paper's actual construction: `s<2` (span<8 words, no secondary data, direct scan), `s<16` (span<64 words, a single-level 8-lane packed `uint16` index, 2 words), `s<128` (span<512 words, a two-level 8x8-lane packed `uint16` index, 18 words -- matching the paper's own count exactly), `s<256` (span<1024 words, explicit `uint16` relative offsets -- fits exactly, since the largest possible offset below that span is 65535), `s<512` (span<2048 words, explicit `uint32` relative offsets), otherwise explicit `uint64` absolute positions (the same encoding `Select9`'s two-tier scheme uses unconditionally above its own, much lower, threshold). The paper's own `s` (derived from `(q\d)\alpha - (p\d)\alpha`, d=64, alpha=4) is approximated directly from the block's word span W (`s ~= W/alpha`), the same quantity `Select9`'s own threshold already measures, rather than reconstructing the nested-division `s` bit-for-bit; this is equivalent up to rounding at the exact tier boundaries.
  - Measured on a 20M-bit universe (`BenchmarkSelect9TierComparisonDensitySweep`, `pkg/bitvector/bselect/select_benchmark_test.go`): at 10% density, `Select9Six` uses **24x less secondary-index space** than `Select9` (682KB vs. 16.6MB, i.e. 0.27x vs. 6.64x the raw bitmap's own bytes) at a real but modest **~2.2x time cost** (461ns vs. 210ns per `Select`); at 1% density, ~3.6x less space for ~15% more time; by 0.1%-0.01% density both variants converge to nearly identical space and time, since almost every block falls back to the same absolute-position encoding either way. `select9six.go`'s packed-index tiers (2 and 3) are real, measurable extra cost relative to a flat array index, not a wash -- the space win is concentrated exactly where the two-tier scheme's own doc comment already flagged it as weakest (dense bitmaps), and the time cost stays bounded (not density-dependent) throughout, preserving the O(1) guarantee both schemes exist to provide.
  `broadword.go`'s BMI2-accelerated in-word selection matches the paper's broadword word-select technique.

### Succinct Indexable Dictionaries with Applications to Encoding k-ary Trees, Prefix Sums and Multisets
- **Paper**: [Succinct Indexable Dictionaries with Applications to Encoding k-ary Trees, Prefix Sums and Multisets](https://arxiv.org/abs/0705.0552)
- **Authors**: Rajeev Raman, Venkatesh Raman, and S. Srinivasa Rao
- **Year**: 2002 (SODA); extended arXiv version
- **Local Copy**: `papers/raman_raman_rao_2002.pdf`
- **Implementation**: `pkg/bitvector/rank/rrr/rrr.go`, `pkg/bitvector/bselect/rrr/rrr.go`
- **Note**: The RRR (Raman-Raman-Rao) construction: each block is stored as a `(class, offset)` pair, where `class` is the block's popcount and `offset` is its combinatorial rank among all blocks of that class, via the standard combinatorial number system (`computeOffset`/`decodeOffset` using a binomial-coefficient table). `BlockSize = 15` is the standard practical choice (keeps offsets within 16 bits).

### Space-Efficient, High-Performance Rank & Select Structures on Uncompressed Bit Sequences
- **Paper**: [Space-Efficient, High-Performance Rank & Select Structures on Uncompressed Bit Sequences](https://www.cs.cmu.edu/~dga/papers/zhou-sea2013.pdf)
- **Authors**: Dong Zhou, David G. Andersen, and Michael Kaminsky
- **Year**: 2013
- **Venue**: SEA 2013 (12th International Symposium on Experimental Algorithms)
- **Local Copy**: `papers/zhou_andersen_kaminsky_2013.pdf`
- **Implementation**: `pkg/bitvector/rank/poppy/poppy.go`
- **Note**: The prior implementation did not actually implement Poppy: it stored one full 64-bit absolute counter per 512-bit basic block, which is exactly the paper's own rejected "strawman design" (12.5% space overhead) - the `L0Step`/`L1Step` constants implying the real multi-level structure were declared but never used. Reimplemented per the paper's actual design (its "Optimization II", Fig. 4): an L0 array of 64-bit absolute counts per `2^32`-bit upper block, and an interleaved `l1l2` array with one 64-bit word per 2048-bit lower block, packing a 32-bit L1 count (cumulative within the upper block) with three 10-bit L2 counts (raw popcount of the lower block's first three 512-bit basic blocks) - the same interleaving technique as Vigna's rank9, which this paper explicitly credits. Measured space overhead at n=1,000,000 bits: 3.19%, matching the paper's claimed ~3.1-3.2% (vs. the prior code's ~12.5%).

### David Clark's Select Structure
- **Reference**: Clark, D., *Compact Pat Trees*, PhD thesis, University of Waterloo, 1996 (Theorem 2.2: constant-time select via a multi-level auxiliary directory)
- **Local Copy**: `papers/clark_1996.pdf`
- **Implementation**: `pkg/bitvector/bselect/clark/clark.go`
- **Note**: Samples every 1024th one-bit position (`L1Step`); within a sampled range, stores either explicit absolute positions ("sparse", when the span exceeds `MaxSpan`) or relative offsets every 64 positions ("dense"). Matches the thesis's Theorem 2.2 constant-time select construction. The source file's inline comment said "(1998)"; corrected to 1996, the thesis's own title-page year (UWSpace's catalog record lists 1997 as the deposit year).

### Efficient Storage and Retrieval by Content and Address of Static Files / On the Number of Bits Required to Implement an Associative Memory
- **Papers**: "Efficient Storage and Retrieval by Content and Address of Static Files" (Elias, JACM 21(2), 1974); "On the Number of Bits Required to Implement an Associative Memory" (Fano, MIT Computer Structures Group Memo 61, 1971)
- **Implementation**: `pkg/bitvector/rank/ef/ef.go`, `pkg/bitvector/bselect/sparse/sparse.go`
- **Note**: No freely-accessible copy of either found (JACM-paywalled / unpublished MIT memo; no local PDF). The standard Elias-Fano split (`L = floor(log2(n/m))`, high bits unary-coded, low `L` bits packed) matches both files' constructions exactly.

## Sampling Algorithms

### Reservoir Sampling in a Non-Streaming Environment
- **Paper**: [Reservoir Sampling in a Non-Streaming Environment](https://www.cs.au.dk/~gerth/madalgo/posters/16/pdf/kasper.pdf) (MADALGO research poster)
- **Authors**: Kasper Green Larsen, Morten Nygaard, and Kasper Eenberg
- **Institution**: Aarhus University / MADALGO (Center for Massive Data Algorithmics, Danish National Research Foundation)
- **Year**: 2016
- **Local Copy**: `papers/reservoir_sampling_non_streaming_poster.pdf`
- **Implementation**: `pkg/sampling/reservoir/rstree/rstree.go`
- **Note**: Investigates weighted reservoir sampling in the offline (non-streaming) setting, where all weights are known upfront. Proposes bucketing elements by weight (within a factor two per bucket), building a tree of per-bucket weight sums over the buckets, and sampling via tree descent with maximal-element rejection, compared experimentally against Algorithm U, the Alias method, and a binary-tree baseline.

### Generating Discrete Random Variables in a Computer
- **Paper**: Generating Discrete Random Variables in a Computer
- **Authors**: George Marsaglia
- **Year**: 1963
- **Venue**: Communications of the ACM, Vol. 6, No. 1, pp. 37-38
- **Implementation**: `pkg/sampling/solitaire/additive/additive.go`
- **Note**: No freely-accessible copy found (no local PDF). Implements the basic "condensed table-lookup" idea this paper introduced (and the 1964 NBS handbook advocated): a flat table of size `ceil(1/epsilon)`, with each entry assigned proportionally to its item's weight; drawing is then a single table lookup. Confirmed via Marsaglia, Tsang & Wang (2004) (see below), whose "Method I" section explicitly attributes this baseline technique to Marsaglia (1963).

### A Linear Algorithm for Generating Random Numbers with a Given Distribution
- **Paper**: A Linear Algorithm for Generating Random Numbers with a Given Distribution
- **Authors**: Michael D. Vose
- **Year**: 1991
- **Venue**: IEEE Transactions on Software Engineering, Vol. 17, No. 9, pp. 972-975
- **Implementation**: `pkg/sampling/solitaire/vose/vose.go`, `pkg/sampling/solitaire/quantized/quantized.go`
- **Note**: No freely-accessible copy found (IEEE-paywalled; no local PDF). `vose.go`'s small/large-stack construction (scale probabilities by n, pop one small and one large element, redistribute the excess, repeat) is the standard textbook rendition of this algorithm. `quantized.go` is the same alias-table construction with fixed-point quantized weights instead of float64 (no separate paper; same citation applies).

### On Generating Random Variates from an Empirical Distribution
- **Paper**: On Generating Random Variates from an Empirical Distribution
- **Authors**: H. C. Chen and Y. Asau
- **Year**: 1974
- **Venue**: AIIE Transactions, Vol. 6, No. 2, pp. 163-166
- **Implementation**: `pkg/sampling/solitaire/guidetable/guidetable.go`
- **Note**: No freely-accessible copy found (Taylor & Francis-paywalled; no local PDF). The paper's core idea - an index/guide table so only part of the CDF must be linearly scanned - matches `guidetable.go`'s construction exactly (a guide table maps a bucketed quantile to a starting CDF index, then a short linear scan finds the exact match).

### Fast Generation of Discrete Random Variables
- **Paper**: [Fast Generation of Discrete Random Variables](https://www.jstatsoft.org/index.php/jss/article/view/v011i03/v11i03.pdf)
- **Authors**: George Marsaglia, Wai Wan Tsang, and Jingbo Wang
- **Year**: 2004
- **Venue**: Journal of Statistical Software, Vol. 11, Iss. 3
- **Local Copy**: `papers/marsaglia_tsang_wang_2004.pdf`
- **Implementation**: `pkg/sampling/solitaire/fivetable/fivetable.go`
- **Note**: `fivetable.go`'s `Draw()` (`if j < t1 { return aa[j>>24] }`, ...) is a verbatim match of the paper's own C code listing (`if(j<t1) return AA[j>>24];`), including the 30-bit-probability/base-64-digit/five-table construction.

### Efficient Sampling Methods for Discrete Distributions
- **Paper**: [Efficient Sampling Methods for Discrete Distributions](https://people.mpi-inf.mpg.de/~kbringma/paper/J2017ALGO-2.pdf)
- **Authors**: Karl Bringmann and Konstantinos Panagiotou
- **Year**: 2016 (preliminary version at ICALP 2012); journal version in Algorithmica 2017
- **Local Copy**: `papers/bringmann_panagiotou_2016.pdf`
- **Implementation**: `pkg/sampling/subset/sss/sss.go` (`SortedSubsetSampling`), `pkg/sampling/subset/uss/uss.go` (`UnsortedSubsetSampling`)
- **Note**: The paper's own problem names, `SortedSubsetSampling` and `UnsortedSubsetSampling`, match the repo's `SSS`/`USS` type names exactly. `uss.go`'s doc comment previously said "Uniform Subset Sampling", which is incorrect (and inconsistent with `New` accepting arbitrary, non-uniform `[]float64` weights) - corrected to "Unsorted Subset Sampling" per the paper.

### An Approximation Theorem for the Poisson Binomial Distribution
- **Paper**: [An approximation theorem for the Poisson binomial distribution](https://msp.org/pjm/1960/10-4/pjm-v10-n4-p11-s.pdf)
- **Authors**: Lucien Le Cam
- **Year**: 1960
- **Venue**: Pacific Journal of Mathematics, Vol. 10, No. 4, pp. 1181-1197
- **Local Copy**: `papers/lecam_1960_poisson_binomial.pdf`
- **Implementation**: `pkg/sampling/subset/poisson/poisson.go`
- **Note**: Provides the theoretical justification (Le Cam's theorem, bounding the total-variation distance between a Poisson-Binomial sum and a Poisson approximation of the same mean in terms of `sum(p_i^2)`) for drawing the total sample count `S ~ Poisson(lambda)` instead of scanning all N items. **Found and fixed a correctness bug**: the subsequent step - which specific items are selected given a drawn count `S=s` - was using each item's raw weight `w_i` as its Alias-method selection weight. Conditioning the independent-Bernoulli joint distribution on `S=s` shows the *exact* conditional distribution over same-size inclusion sets is proportional to each item's **odds** `w_i/(1-w_i)`, not `w_i` directly (for sets A, A' of equal size, `P(A|S=s)/P(A'|S=s) = prod_{i in A} w_i/(1-w_i) / prod_{i in A'} w_i/(1-w_i)`, a direct identity from the joint Bernoulli probability). Fixed `poisson.go` to scale odds instead of raw weight, and to treat weight-1 items as deterministic certainties (since their odds diverge) rather than passing them through the Alias method. Verified via a Monte-Carlo inclusion-probability test and a reference simulation showing MaxErr dropping from ~0.20 to ~0.05 on a heterogeneous weight mix; a residual error remains for individual weights that are not small, which is the expected, Le-Cam-bounded behavior of this approximate algorithm outside its documented sparse-weight regime (see `pkg/sampling/subset/poisson/README.md`), not a further implementation bug.

### Venkatraman's Method (unverified attribution)
- **Implementation**: `pkg/sampling/solitaire/venkatraman/venkatraman.go`
- **Note**: No specific paper by this name could be located despite a dedicated search. The technique itself - sort items by descending probability, then linear-scan the CDF (minimizing expected search length) - is a well-known generic optimization with no single canonical source found. Documented here, and in the source file, as an unverified attribution rather than silently left uncited.

### On the Alias Method for Generating Random Variables from a Discrete Distribution
- **Paper**: On the Alias Method for Generating Random Variables from a Discrete Distribution
- **Authors**: Richard A. Kronmal and Arthur V. Peterson, Jr.
- **Year**: 1979
- **Venue**: The American Statistician, Vol. 33, No. 4, pp. 214-218
- **Local Copy**: `papers/improved_walkers.pdf`
- **Implementation**: `pkg/sampling/solitaire/walkers/walkers.go`
- **Note**: Improves the preprocessing time of Walker's original alias method construction.

### Succinct Sampling from Discrete Distributions
- **Paper**: Succinct Sampling from Discrete Distributions
- **Authors**: Karl Bringmann and Kasper Green Larsen
- **Year**: 2013
- **Venue**: ACM STOC 2013
- **Local Copy**: `papers/succinct_sampling.pdf`
- **Implementation**: `pkg/sampling/solitaire/succinct/succinct.go`, `pkg/sampling/solitaire/systematic/systematic.go`, `pkg/sampling/solitaire/nonsystematic/nonsystematic.go`
- **Note**: Reduces the redundancy of Walker's alias method from $O(n \log n)$ to as little as a single redundant bit, in both the systematic and non-systematic read-only settings.

### A General Purpose Unequal Probability Sampling Plan
- **Paper**: A general purpose unequal probability sampling plan
- **Authors**: M. T. Chao
- **Year**: 1982
- **Venue**: Biometrika, Vol. 69, No. 3, pp. 653-656
- **Local Copy**: `papers/achao.pdf`
- **Implementation**: `pkg/sampling/reservoir/chao/chao.go`, `pkg/sampling/reservoir/achao/achao.go`
- **Note**: `chao.go` implements the paper's basic one-step transition (Lemma 1, the "no items yet at probability 1" case): a new item is accepted into the fixed-size-k reservoir with probability `k*w / S` (S = running weight sum including the new item), and on acceptance a uniformly random reservoir slot is replaced - this was independently re-derived from Lemma 1's recursion and confirmed correct. **Found and fixed a genuine bug** in `achao.go` (a second implementation of the same algorithm): its acceptance test, `rng()*wsum <= weight`, computes probability `w/S` - missing the `k` factor entirely. Verified wrong via both a direct inductive re-derivation and Monte-Carlo simulation of both formulas against the paper's target weight-proportional inclusion probability: for weights `[2,2,1]` (`S=5, k=2`), the correct per-item inclusion probabilities are `[0.8, 0.8, 0.4]`, but the unfixed formula produced `~[0.9, 0.9, 0.2]`. (A 2010 Efraimidis survey, "Weighted Random Sampling over Data Streams", arXiv:1012.0256, gives a "sketch" of this same algorithm using exactly the unfixed `p=w/S` form - this appears to be an imprecise simplification in that secondary source, since it fails the same inductive and empirical check; the original 1982 paper's own Lemma 1 is unambiguous.) Fixed `achao.go` to `rng()*wsum <= k*weight`, matching `chao.go`. Neither implementation tracks the paper's full certainty-set (`A_k`/`B_k`) bookkeeping for items whose target inclusion probability would exceed 1 - both only handle the case where all weights stay "feasible" relative to the reservoir size, a documented simplification common to secondary treatments of this algorithm (not unique to this repo).

### Weighted Random Sampling with a Reservoir
- **Paper**: Weighted random sampling with a reservoir
- **Authors**: Pavlos S. Efraimidis and Paul G. Spirakis
- **Year**: 2006
- **Venue**: Information Processing Letters 97 (2006), pp. 181-185
- **Local Copy**: `papers/eframidi_spirakis.pdf`
- **Implementation**: `pkg/sampling/reservoir/efraimidis/efraimidis.go`, `pkg/sampling/reservoir/ares/ares.go`, `pkg/sampling/reservoir/aexpj/aexpj.go`
- **Note**: Introduces the A-Res (exponential-key) and A-ExpJ (jump-ahead) weighted reservoir sampling algorithms.

### An Efficient Method for Weighted Sampling Without Replacement
- **Paper**: An efficient method for weighted sampling without replacement
- **Authors**: C. K. Wong and M. C. Easton
- **Year**: 1980
- **Venue**: SIAM Journal on Computing, Vol. 9, No. 1, pp. 111-113
- **Local Copy**: `papers/wong_easton.pdf`
- **Implementation**: `pkg/sampling/reservoir/exact/exact.go`
- **Note**: `exact.go`'s binary tree of weight sums, with tree-descent drawing and O(log n) ancestor-sum updates after zeroing a sampled leaf, matches this paper's $O(K \log n)$ tree-based renormalization approach.

### Random Sampling with a Reservoir
- **Paper**: Random Sampling with a Reservoir
- **Authors**: Jeffrey S. Vitter
- **Year**: 1985
- **Venue**: ACM Transactions on Mathematical Software, Vol. 11, No. 1, pp. 37-57
- **Local Copy**: `papers/vitter_1985_reservoir.pdf`
- **Implementation**: `pkg/sampling/reservoir/vitterz/vitterz.go`
- **Note**: `vitterz.go` ports Algorithm Z / Algorithm X from PostgreSQL's `src/backend/utils/misc/sampling.c`, itself based on this paper. Re-verified directly against the paper's own optimized Pascal-like pseudocode (Section 8), not just against the Postgres port: the Algorithm X skip-count recurrence (`quot *= (t-k)/t` after each `t++`, derived from the `num = t-n` invariant), the threshold switch at `t <= T*k` (paper recommends `T` in 10-40, `T=22` used in their own measurements - a performance choice, not a correctness constraint), and every formula in Algorithm Z's rejection loop (`X = t*(W-1)`, the `h(S)/cg(X)` squeeze test's `lhs`/`rhs`, the `f(S)/cg(X)` fallback test's `y` and its `denom`/`numerLim` product loop, and the `W` regeneration) all match the paper's pseudocode term-for-term. The one difference - `term := t-k+1` is recomputed fresh each call here instead of maintained incrementally via `term := term+S+1` - is an algebraically equivalent reformulation (given the `term = t-n+1` invariant, `t_new - n + 1 = term_old + S + 1`), not a bug. No discrepancies found.

### Reservoir-Sampling Algorithms of Time Complexity O(n(1+log(N/n)))
- **Paper**: [Reservoir-sampling algorithms of time complexity O(n(1+log(N/n)))](https://dl.acm.org/doi/10.1145/198429.198435)
- **Authors**: Kim-Hung Li
- **Year**: 1994
- **Venue**: ACM Transactions on Mathematical Software, Vol. 20, No. 4, pp. 481-493
- **Local Copy**: None - paywalled on the ACM Digital Library; no freely-hosted author copy found.
- **Implementation**: `pkg/sampling/reservoir/algl/algl.go`
- **Note**: Implements the paper's Algorithm L. **Found and fixed a correctness bug**: `W` (the paper's running skip-distance parameter) was being redrawn from scratch, `W = exp(log(U)/k)`, on every reservoir replacement, instead of updated multiplicatively as the paper specifies, `W := W * exp(log(U)/k)`. Since `W` must shrink monotonically across the stream for the algorithm's skip distances to grow with `n` (the entire mechanism by which Algorithm L beats Algorithm R's per-item cost), resetting it biased which stream positions were considered for replacement. Fixed by splitting `initW()` (first draw, after the reservoir fills) from a new `updateW()` (multiplicative update, called only on replacement); both call a shared `computeNext()` to draw the next skip distance from the current `W`. Verified via `TestWNeverResets` (white-box: `W` strictly decreases on every replacement) and `TestAlgorithmLInclusionProbability` (black-box: 40,000-trial Monte-Carlo check that every stream position has marginal inclusion probability `k/n`, uniformly across the whole stream, not just early positions).

### Stream Sampling for Variance-Optimal Estimation of Subset Sums
- **Paper**: [Stream sampling for variance-optimal estimation of subset sums](https://arxiv.org/abs/0803.0473) (arXiv:0803.0473)
- **Authors**: Edith Cohen, Nick Duffield, Haim Kaplan, Carsten Lund, Mikkel Thorup
- **Year**: 2008
- **Local Copy**: `papers/cohen_duffield_kaplan_lund_thorup_2008_varopt.pdf`
- **Implementation**: `pkg/sampling/reservoir/varopt/varopt.go`
- **Note**: VarOpt_k maintains a fixed-size-k reservoir that is unbiased (marginal inclusion probability `min(1, w_i/tau)` for the reservoir's own threshold `tau`) and variance-optimal among all such unbiased schemes for subset-sum estimation (no pair of items has positive covariance between their Horvitz-Thompson estimators). **Found and fixed a complexity bug, not just a missing citation**: the package previously had no citation at all (a Research-First violation) and its `Update` was `O(k)` per item - a full linear scan of the light-item set `T` for the weighted discard, plus an unconditional rewrite of every single `T` item's stored weight to the new threshold on every update, even though all of `T` always shares one identical adjusted weight (the threshold itself). Rewrote `Update` to follow the paper's own Section 4.3 "simpler and faster amortized implementation" (Algorithm 1): `T` is now a bare slice with the shared threshold stored once as a scalar `tau` field (nothing to rewrite), and the large-item set `L` is a binary min-heap, with items moved between `L` and a temporary working set `X` per Equation (9) and the new threshold computed via `tau_new = W/(|T|+|X|-1)` (Equation (7), Section 4.1 - the `-1` is the count of survivors after the single discard that always follows; the paper's own Section 4.3 prose paragraph momentarily drops it, but its own Algorithm 1 pseudocode and the rigorously derived Equation (7) both keep it, so this implementation follows those rather than the prose). This is a standard binary heap, not Thorup's specialized integer/floating-point priority queue the paper uses for its headline `O(log log k)` amortized bound (a separate paper's data structure, not implemented here, nor is Section 4.1's balanced-tree `O(log k)` worst-case variant) - the complexity this implementation actually achieves is `O(log k)` amortized per item (Theorem 15's own argument that any k consecutive items cause only `O(k)` total heap operations holds for any priority queue, just at `O(log k)` instead of `O(log log k)` per operation with an ordinary binary heap), a large improvement over the prior `O(k)` per item regardless. Verified via `TestVaropt_TauIsDeterministic` (the final threshold depends only on the weight multiset, per Lemma 8, independent of random discard choices - checked against an independently solved reference threshold) and `TestVaropt_InclusionProbability` (empirical inclusion frequency converges to `min(1, w_i/tau)` for that reference threshold).

### Background Reading (Sampling)
- **Paper**: Sequential Reservoir Sampling with a Non-Uniform Distribution
- **Authors**: M. Kolonko and D. Wäsch
- **Year**: 2004
- **Institution**: Technical University of Clausthal
- **Local Copy**: `papers/KolonkoWaesch2004.pdf`
- **Note**: Kept as background reading on single-pass, unknown-population-size weighted reservoir sampling. No single implementation file in this repository maps cleanly to it; its territory overlaps with the Efraimidis-Spirakis algorithms above. Not attributed to a specific file.

## Theses

### Estimating Frequencies and Finding Heavy Hitters
- **Paper**: [Estimating Frequencies and Finding Heavy Hitters](https://cs.au.dk/~gerth/advising/thesis/jonas-nicolai-hovmand_morten-houmoeller-nygaard.pdf) (Master's Thesis, Computer Science)
- **Authors**: Jonas Nicolai Hovmand & Morten Houmøller Nygaard
- **Institution**: Aarhus University
- **Year**: 2016
- **Supervisors**: Gerth Stølting Brodal (main), Kasper Green Larsen (project)
- **Local Copy**: `papers/thesis.pdf`
- **Implementation**: `pkg/heavyhitter/sketchtopk/sketchtopk.go`
- **Note**: This thesis provides the analytical foundation and experimental evaluation for several of the implementations in this repository. Its Theorem 10 (Count-Median Sketch L1 guarantee: a width of `O(1/epsilon)`, matching Count-Min's sizing rather than a native L2-type `O(1/epsilon^2)`, still yields a valid L1-norm bound) is specific to Count-Median; `sketchtopk.NewCountSketchHeap` applies the same L2-to-L1 conversion technique by analogy to Count-Sketch (scaling epsilon to sqrt(epsilon)) - a prior version of the code's own comment incorrectly attributed this directly to Theorem 10, which the thesis never states for Count-Sketch (the thesis does not cover Count-Sketch at all); corrected.
