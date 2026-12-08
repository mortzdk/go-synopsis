# BinarySearch

A select implementation built entirely on top of an external rank structure:
rather than maintaining its own position directory, it binary-searches the
bitvector's index space, using a `Rank9` instance's `Rank` queries to home in
on the bit position whose rank first reaches the target - trading `O(log N)`
query time for an index that reuses whatever rank structure is already
available, instead of building a dedicated select-specific one.

## Theoretical Foundation

This package does not implement a dedicated select paper; it is a generic
"binary search over rank" technique, the standard reduction from select to
rank that is well known in the succinct data structures literature rather
than attributable to one dedicated source. `papers/REFERENCES.md` has no
entry naming `binarysearch` directly, and none is invented here - the rank
structure it is built on (`rank9`) is itself grounded in Vigna's broadword
paper (see [`../select9/README.md`](../select9/README.md)'s own citation of
the same paper for `rank9`'s construction), but that citation covers the
`Rank` structure this package calls, not the binary-search `Select` logic
layered on top of it.

- **Paper**: none dedicated to this reduction
- **Note**: `pkg/bitvector/bselect/binarysearch/binarysearch.go`'s `New`
  constructs a `rank9.New(bv)` instance and stores it as `bitvector.Rank`.
  `Select` first checks `j` against the total one-count (`rank.Rank(N)`),
  then binary-searches the bit index `[0, N)` for the smallest position whose
  `Rank(mid+1) >= j`, and finally re-reads that bit via `Uint8` to confirm it
  is actually set (guarding against `j` landing on a rank plateau with no
  corresponding one-bit).

## Complexity

- **Time**: `Select` is `O(log N)` - a binary search over the bit index,
  with each step costing one `O(1)` `Rank9.Rank` call.
- **Space**: `0*` for this package's own `Space()` (just the struct itself);
  the real space cost is whatever the backing `Rank9` structure allocates,
  which this package does not own or report via its own `Space()`.

## When to Use

Use `BinarySearch` only when a rank structure already exists for other
reasons and a select capability is needed without the cost of building a
second, dedicated select index - per the parent package's benchmark table
(1M bits, 10% one-density), it measured far slower than every other
implementation, 2,024ns per `Select` (`~0.49M` ops/sec) versus 343.2-687.5ns
for `Select9`/`RRR`/`Clark`/`Sparse` (see [`../README.md`](../README.md)).
For any workload where `Select` is called more than incidentally, prefer one
of the dedicated select structures in this package instead - the `O(log N)`
binary search here is asymptotically worse than their `O(1)` guarantees, and
the benchmark table confirms this gap is not just theoretical.
