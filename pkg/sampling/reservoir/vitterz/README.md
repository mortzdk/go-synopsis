# AlgorithmZ (Vitter's Algorithm Z)

Unweighted reservoir sampling of a fixed-size reservoir over a stream of
unknown length, using skip-distance generation to avoid touching every item
of the stream the way Algorithm R does.

## Theoretical Foundation

- **Paper**: Random Sampling with a Reservoir
- **Author**: Jeffrey S. Vitter
- **Year**: 1985
- **Venue**: ACM Transactions on Mathematical Software, Vol. 11, No. 1, pp. 37-57
- **Core Principle**: Instead of deciding, for every incoming item, whether
  it replaces a random reservoir slot (Algorithm R's O(n) per-item coin
  flip), compute how many items can safely be skipped before the next one
  must be considered for inclusion. Algorithm X evaluates this skip-count
  via a cheap product recurrence while the stream position `t` is still
  small relative to the reservoir size `k` (`t <= 22*k`, a performance
  threshold the paper found favorable over the range `10-40`, not a
  correctness boundary). Once the stream has grown far past the reservoir
  size, Algorithm X's recurrence gets expensive to evaluate per item, so
  Algorithm Z switches to an acceptance-rejection scheme: it draws a
  candidate skip distance from a continuous approximation and accepts it
  via a cheap squeeze test (`h(S)/cg(X)`) that resolves most draws
  immediately, falling back to an exact but more expensive test
  (`f(S)/cg(X)`) only when the squeeze is inconclusive.
- **Note**: This implementation ports the Algorithm Z / Algorithm X pairing
  from PostgreSQL's `src/backend/utils/misc/sampling.c`, itself derived
  from this paper, and was independently re-verified term-for-term against
  the paper's own Section 8 pseudocode (see `papers/REFERENCES.md` for the
  detailed verification note) — every formula in both the skip-count
  recurrence and the rejection loop matches, with one deliberate,
  algebraically equivalent reformulation (`term` recomputed fresh per call
  instead of maintained incrementally).

## Complexity

- **Time**: `New` and `Reset` are O(k). `Update` is O(1) amortized: the
  expected number of random draws needed per *accepted* item is O(1)
  regardless of stream length `n`, since the skip distance lets the
  algorithm bypass runs of non-selected items without visiting each one.
- **Space**: O(k) for the reservoir; O(1) additional state (`W`, the
  running skip counter, and the stream position).

## When to Use

Use `AlgorithmZ` for *unweighted* reservoir sampling of a fixed-size sample
from a stream whose total length is unknown or very large — it is the
asymptotically fastest unweighted reservoir algorithm in this package,
since it is the only one that skips over non-selected items rather than
visiting every item in the stream. If items carry weights that should bias
inclusion probability, use a weighted sampler instead
([`aexpj`](../aexpj), [`ares`](../ares), [`achao`](../achao), or
[`efraimidis`](../efraimidis)).
