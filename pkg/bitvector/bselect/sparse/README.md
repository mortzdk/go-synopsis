# Sparse

An Elias-Fano based select index: one-bit positions are split into high and
low bit groups, with the high bits unary-coded and the low bits packed
directly, giving a representation whose size scales with the information
content of a sparse bitvector (`O(m log(n/m))` bits for `m` ones in `n` bits)
rather than with `n` itself - at the cost of an extra select query (over the
unary-coded upper bits, answered here by an internal `Select9` index) per
`Select` call.

## Theoretical Foundation

- **Papers**: *Efficient Storage and Retrieval by Content and Address of
  Static Files* (Elias, JACM 21(2), 1974) and *On the Number of Bits Required
  to Implement an Associative Memory* (Fano, MIT Computer Structures Group
  Memo 61, 1971)
- **Authors**: Peter Elias; Robert Fano
- **Years**: 1974; 1971
- **Note on availability**: Per `papers/REFERENCES.md`, no freely-accessible
  copy of either paper was found (JACM-paywalled / unpublished MIT memo), so
  neither has a local PDF in `papers/`; the standard Elias-Fano high/low bit
  split is cited there as matching this implementation's construction
  exactly, the same construction `pkg/bitvector/rank/ef/ef.go` uses.
- **Core Principle**: For `m` one-bit positions in an `n`-bit universe, split
  each position into `L = floor(log2(n/m))` low bits (stored packed, `L`
  bits each) and the remaining high bits (stored unary-coded: the `j`-th
  one-bit's high part contributes to the position of the `j`-th one in a
  separate, larger unary bitvector). Reconstructing a position requires only
  concatenating its low bits with the rank of its corresponding one in the
  unary-coded upper structure.
- **Note**: `pkg/bitvector/bselect/sparse/sparse.go`'s `New` computes `L` from
  the actual input's `n` and `m` (`0` if `n <= m`), stores the low `L` bits of
  every one-bit position packed into a `lowerBits` bitvector, and builds a
  separate `upperBits` unary bitvector of size `(n>>L) + m + 1`, indexed by
  an internal `select9.Select9` (`upperSelect`) - i.e. this package depends
  on `select9` to answer its own `Select` queries, rather than reimplementing
  a second select structure for the upper bits.

## Complexity

- **Time**: `Select` is `O(1)` (one `upperSelect.Select` call plus a single
  `lowerBits.Uint64` read and a bit-shift/OR to recombine).
- **Space**: Minimal - `O(m*L)` bits for the packed low bits plus `O(n/2^L +
  m)` bits for the unary-coded high bits (the information-theoretic minimum
  for representing `m` positions in `n` bits, up to lower-order terms), plus
  whatever the internal `Select9` index over `upperBits` costs.

## When to Use

Use `Sparse` when the bitvector's one-density is low and minimizing memory is
the priority - per the parent package's benchmark table (1M bits, 10%
one-density), it was the only implementation besides `BinarySearch` whose
latency, 687.5ns per `Select`, was clearly behind `Select9`/`RRR`/`Clark`
(343.2-451.9ns), reflecting the cost of the extra indirection through
`upperSelect` and the packed low-bit reconstruction. At much lower densities
than the 10% tested in that table, `Sparse`'s `O(m log(n/m))` space
advantage over the flat directories (`Clark`, `Select9`) grows, since those
structures' space does not shrink with density in the same way; see
[`../README.md`](../README.md)'s "Experimental comparison" note on
`Select9Six` for a related space/density discussion on the `select9` side.
Prefer `Select9`, `RRR`, or `Clark` when raw `Select` latency matters more
than the last constant factor of space, since all three measured faster at
the one density this package's own benchmark table covers.
