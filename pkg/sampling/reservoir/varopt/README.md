# VarOpt_k Sampling

VarOpt_k is a streaming-reservoir weighted sampling algorithm that maintains a fixed-size $k$ sample which is simultaneously **unbiased** and **variance-optimal** for subset-sum estimation: among all unbiased schemes producing a sample of size $k$, it minimizes the variance of every Horvitz-Thompson subset-sum estimator (no pair of items has positive covariance).

## Theoretical Foundation

- **Paper**: *"Stream sampling for variance-optimal estimation of subset sums"*
- **Authors**: Edith Cohen, Nick Duffield, Haim Kaplan, Carsten Lund, Mikkel Thorup
- **Year**: 2008 (arXiv:0803.0473)
- **Local Copy**: `papers/cohen_duffield_kaplan_lund_thorup_2008_varopt.pdf`
- **Implementation**: `pkg/sampling/reservoir/varopt/varopt.go` — Section 4.3, "Simpler and faster amortized implementation" (Algorithm 1).

## Algorithm

The reservoir $R = L \cup T$ is split into two sets:

- **$L$ (large)**: items whose weight exceeds the current threshold $\tau$, held in a binary min-heap (`varoptHeap`) keyed by weight, giving $O(1)$ peek-min and $O(\log k)$ push/pop.
- **$T$ (small)**: items whose *adjusted* weight equals the current threshold $\tau$ exactly. Every item in $T$ shares this one value, so `T` is stored as a bare `[]T` slice with a single scalar `tau` field on the struct — **not** a per-item weight. This is the key difference from a naive implementation: since every member of $T$ has the identical adjusted weight $\tau$, there is nothing per-item to store or rewrite when $\tau$ changes. A prior version of this package stored a `weight` field per `T` item and rewrote all of them to the new threshold on every single update — an $O(k)$ per-item cost for information ($\tau$) that is already fully captured by one scalar.

Per new item $i$ with weight $w_i$ (once the reservoir has filled to size $k$):

1. If $w_i > \tau$, push $i$ into $L$; otherwise start a working set $X = \{i\}$.
2. While $L$ is non-empty and moving its minimum-weight item $h$ into $X$ is still consistent with Equation (9) of the paper ($W \ge w_h \cdot (|T|+|X|-1)$, where $W$ is the running sum of adjusted weights in $T \cup X$), pop $h$ from $L$ into $X$.
3. Compute the new threshold $\tau_{\text{new}} = W / (|T|+|X|-1)$ — the $-1$ is the count of survivors *after* the single discard that happens next (Equation (7), Section 4.1 — the paper's own Section 4.3 prose momentarily drops the $-1$, but its own pseudocode and the earlier, rigorously derived Equation (7) both keep it; this implementation follows the proven formula).
4. Discard exactly one item: with probability proportional to $(1 - w_x/\tau_{\text{new}})$ for each $x \in X$, the discard happens inside $X$; otherwise discard a uniformly random item from the *old* $T$ (valid since every old $T$ item already shares one weight, the old $\tau$, so uniform and weighted-by-equal-weight are identical).
5. Set $\tau \leftarrow \tau_{\text{new}}$ and move the survivors of $X$ into $T$ as bare items.

## Complexity

This package implements the **standard-binary-heap** variant of VarOpt_k (Section 4.3), not the paper's $O(\log k)$-worst-case balanced-tree variant (Section 4.1, custom order-statistics trees with split/concatenate) and not Thorup's specialized integer/floating-point priority queue the paper uses to claim $O(\log\log k)$ amortized time (Theorem 15; that queue is a separate paper's data structure and is not implemented here).

With an ordinary binary min-heap, the honest bound this implementation achieves is:

- **$O(\log k)$ amortized** per stream item.

The reasoning: Theorem 15's own argument — that across any $k$ consecutive stream items, $L$ receives only $O(k)$ total push/pop operations (each new item is pushed at most once, and the total ever removed is bounded by what was ever inserted plus the initial fill) — holds for *any* priority queue implementation, not just Thorup's. With a binary heap, each of those $O(k)$ operations costs $O(\log k)$ instead of $O(\log\log k)$, so the proven $O(1)$-amortized-operations-per-item bound becomes $O(\log k)$ amortized time per item overall, rather than the paper's $O(\log \log k)$. This is still an asymptotic improvement over the $O(k)$ worst-case cost of the naive full-rescan implementation this package previously used.

## Testing

`varopt_correctness_test.go` verifies two structural properties proved in the paper:

- **Determinism of $\tau$** (Lemma 8): the final threshold depends only on the multiset of weights seen, never on the algorithm's internal random discard choices — confirmed against an independently solved reference threshold (the "water-filling" solution of $\sum_i \min(1, w_i/\tau) = k$).
- **Marginal inclusion probability**: every item's empirical inclusion frequency converges to $\min(1, w_i/\tau)$ for that reference $\tau$.

It also checks the basic reservoir-size invariant: $|L|+|T|$ never exceeds $k$, and equals $\min(k, \text{items seen so far})$ after every update.

## Parameters

`New[T any](k int, rng urand.Source) *Varopt[T]`

- **k** (`int`): the fixed reservoir size — the number of items retained across $L$ (large) and $T$ (small) at any time. A larger `k` gives a larger sample with lower subset-sum estimator variance, at the cost of more memory and a slightly more expensive heap/threshold update on each item once the reservoir has filled. Must be positive, or `New` returns `nil`.
- **rng** (`urand.Source`): the pluggable random source used for the per-item discard decision once the reservoir is full. Swap in a fast xorshift/MWC generator for throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, predictable source to make sampling runs reproducible in tests.
