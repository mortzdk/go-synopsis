# EF (Elias-Fano)

A succinct representation of a monotone sequence (here, the sorted
positions of a sparse bitvector's set bits) that stores close to the
information-theoretic minimum number of bits, at the cost of a rank query
whose cost depends on how the set bits are actually distributed rather
than being a fixed constant.

Like every `Rank` implementation in this package, EF builds its
representation once in `New()` from the backing `bitvector.Bitvector` and
never re-derives it afterward. Mutating that bitvector after construction
(directly, or via a `SetRange`/`SetUint*` call whose possibly-reallocated
return value is reassigned elsewhere) leaves `Rank()` silently returning
stale results. See the [parent README](../README.md) for the full hazard
note - it applies identically here.

## Theoretical Foundation

- **Papers**: Efficient Storage and Retrieval by Content and Address of
  Static Files; On the Number of Bits Required to Implement an
  Associative Memory
- **Authors**: Peter Elias; Robert M. Fano
- **Year**: 1974 (Elias); 1971 (Fano)
- **Venue**: JACM 21(2) (Elias); MIT Computer Structures Group Memo 61
  (Fano)
- **Core Principle**: For a monotone sequence of `m` values drawn from a
  universe of size `n` (here, the `m` positions of the set bits among `n`
  total bits), split each position into `L = floor(log2(n/m))` low bits
  and the remaining high bits. The low bits of every element are packed
  directly, `L` bits each, into a `lower` array. The high bits are stored
  in `upper` via unary coding: one bit per element, with runs of zero bits
  encoding gaps between consecutive high-bit buckets. This split, combined
  with the roughly `log2(n/m)`-bit-per-element cost it implies, is what
  lets the encoding approach `m*log2(n/m) + O(m)` bits total - the
  information-theoretic lower bound for representing a monotone sequence
  of this size.
- **Note**: No freely accessible copy of either paper was found (the
  Elias paper is paywalled; the Fano memo appears unpublished online), per
  `papers/REFERENCES.md`. The standard Elias-Fano split implemented here
  matches both papers' constructions as described in the secondary
  literature. `Rank` is answered by using a `Select` structure
  ([`clark`](../../bselect/clark)) over the unary-coded zero bits of
  `upper` to locate the correct high-bucket boundary, then linearly
  scanning that bucket's low bits (`scanBucket`) to count how many fall
  below the query's own low bits. This package also exposes a `Select(i)`
  method directly - unlike the other `Rank`-only entries in this package,
  EF is naturally a select-oriented structure, with rank built on top of
  it.

## Complexity

- **Time**: $O(1)$ average case (with the `upper`/`lower` directory), $O(\log(N/m))$ worst case - the
  average case holds when the set bits are reasonably well spread across
  buckets; a query can degrade toward the worst case if one high-bucket
  collects many elements, since `scanBucket` walks that bucket linearly.
- **Space**: Minimal - approaches the information-theoretic lower bound
  for a sparse monotone sequence (`m*log2(n/m) + O(m)` bits), rather than
  scaling with a fixed fraction of `n` the way the other structures in
  this package do.

## When to Use

Use EF specifically for **sparse** bitvectors, where `m` (the number of
set bits) is much smaller than `n` (the total bit length) - this is the
regime its space bound targets, and where it can beat every other
structure in this package, including [`poppy`](../poppy)'s ~3.2%
overhead, since EF's space scales with `log(n/m)` rather than a fixed
fraction of `n`. It is also the only structure here that doubles as a
`Select` index, which can be convenient if both query types are needed
over the same sparse set. For dense or arbitrary bitvectors without a
sparsity guarantee, prefer [`rank9`](../rank9), [`poppy`](../poppy), or
[`popcount`](../popcount) - EF's worst case, and its measured latency in
the [parent README's benchmark table](../README.md#benchmarks-1m-bits)
(slower than every other indexed structure except
[`naivepopcount`](../naivepopcount)), both stem from the same bucket-scan
behavior that a non-sparse bitvector can trigger more often.
