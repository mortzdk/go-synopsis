# Venkatraman

Exact sampling from a discrete distribution via a sorted-by-probability
linear scan of the cumulative distribution function (CDF), minimizing the
expected number of comparisons `Draw()` performs by placing the
heaviest-weight items first.

## Theoretical Foundation

- **Paper**: Unverified attribution — no specific paper by this name could
  be located despite a dedicated search.
- **Authors**: N/A
- **Year**: N/A
- **Venue**: N/A
- **Core Principle**: Sort items by descending probability once at
  construction time, then build a fixed-point CDF over that sorted order
  (the same `bits.Mul64`/`bits.Div64` exact-rescale technique
  [`naive`](../naive) uses). `Draw()` draws one `rng.Uint64()` and scans
  the sorted CDF linearly from the top until it finds the first entry whose
  threshold is `>=` the draw, returning that entry's original index via a
  stored permutation array. Sorting by descending probability minimizes the
  *expected* number of comparisons across draws (heavier items, which are
  selected more often, are checked first), even though the worst case is
  still a full scan.
- **Note**: `papers/REFERENCES.md` documents this attribution as
  unverified rather than silently uncited: "the technique itself — sort
  items by descending probability, then linear-scan the CDF (minimizing
  expected search length) — is a well-known generic optimization with no
  single canonical source found." The source file's own doc comment
  repeats this verbatim. Treat "Venkatraman" here as a package/method name
  this codebase uses for a known generic technique, not as a verified
  citation to a named researcher's publication.

## Complexity

- **Time**: `New` is `O(n log n)` (the one-time descending sort). `Draw` is
  `O(n)` worst case, but its *expected* cost under the probability-sorted
  order is lower than an unsorted scan of the same CDF (see
  [`naive`](../naive)) whenever the weight distribution is skewed, since
  heavily-weighted — and therefore frequently selected — items are checked
  first.
- **Space**: `2N` `uint64` words — one array for the fixed-point CDF
  thresholds (`probs`) and one for the permutation back to original
  indices (`perm`).
- **Measured**: `go test ./pkg/sampling/solitaire/... -bench BenchmarkLargeDistributions`
  shows the expected-case payoff from descending-probability sorting is
  large and strongly distribution-dependent. At `N=10,000`: 9512 ns/op
  (uniform — no distribution-shape benefit, since every item has equal
  probability and the scan still averages roughly `N`/2 entries), 8124
  ns/op (skewed), 1914 ns/op (zipf), 1403 ns/op (sparse). At `N=1,000,000`:
  3,135,544 ns/op (uniform) down to 102,523 ns/op (sparse) and 1,059,813
  ns/op (zipf) — one to two orders of magnitude faster than the uniform
  case at the same `N`, once a small number of items actually dominate the
  weight for the sort to exploit.

## When to Use

Use `Venkatraman` over the unsorted [`naive`](../naive) scan whenever the
weight distribution is skewed (a small number of heavy items dominate the
probability mass) and you can afford the one-time `O(n log n)` sort —
descending-probability ordering substantially reduces the *expected*
number of comparisons per `Draw`, closing much of the gap to `O(1)`
methods for realistic (Zipf-like, skewed) distributions, though it does not
change the `O(n)` worst case. For a uniform or near-uniform distribution
where no sort order helps, prefer `naive` outright: the measured numbers
above show `Venkatraman` is not merely "no better" than `naive` under
uniform weights but measurably *worse* at large `N` (3,135,544 ns/op vs.
`naive`'s 1,117,365 ns/op at `N=1,000,000`) — the extra `perm` indirection
and second array it carries cost real cache pressure with no offsetting
benefit when the sort order carries no information. For guaranteed
logarithmic worst-case time regardless of skew, use [`binary`](../binary)
instead. For true `O(1)` time at the cost
of more construction/space complexity, use one of the alias-method
(`walkers`, `vose`, `quantized`, `guidetable`) or succinct-sampling
(`systematic`, `succinct`, `nonsystematic`) implementations.

## Parameters

`New(weights []uint64, rng urand.Source) *Venkatraman`

- **weights** (`[]uint64`): the per-item, unnormalized weights of the discrete distribution to sample from. Item `i` is drawn with probability `weights[i] / sum(weights)`; `New` sorts a copy of the items by descending probability before building the cumulative table, so heavier items are checked first at draw time. The slice must be non-empty and sum to a non-zero value, or `New` returns `nil`.
- **rng** (`urand.Source`): the pluggable random source used by `Draw()` to pick a uniform point for the sequential scan over the sorted cumulative table. Swap in a fast xorshift/MWC generator for raw throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, deterministic source to make draws reproducible in tests.
