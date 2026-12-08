# NaivePopcount

The simplest possible select implementation: no auxiliary index at all, just
a sequential 64-bit-word scan using the backing bitvector's own
`OnesInRange`/`Uint8` accessors, with the final in-word bit found by a
bit-by-bit test loop rather than any hardware-accelerated word-select. It
exists as the baseline the other implementations in this package are
measured against.

## Theoretical Foundation

This is a straightforward baseline scanning technique, not an implementation
of a published algorithm - `papers/REFERENCES.md` has no entry for
`naivepopcount`, and none is invented here. It differs from
[`broadword`](../broadword) only in how the final bit within the matching
64-bit word is located: `broadword.Select64` uses BMI2 `PDEP`/`TZCNT`
hardware intrinsics (falling back to a bit-scan loop without BMI2), while
`naivepopcount.Select` always tests each bit one at a time via
`bitvector.Uint8`, which also makes it the only implementation in this
package that never calls `Select64` at all.

- **Paper**: none
- **Note**: No dedicated research paper is cited or claimed for this
  implementation; see the "Theoretical Foundation" section above.

## Complexity

- **Time**: `Select` is `O(N)` - a full linear scan of the bitvector's
  64-bit-word chunks via `OnesInRange` to find the target chunk, followed by
  a bit-by-bit test of up to 64 individual bits via `Uint8` within that
  chunk.
- **Space**: `O(1)` (`0` auxiliary bytes beyond the struct itself) - no index
  is built or stored.

## When to Use

Use `NaivePopcount` only as a correctness baseline or for testing against the
other, faster implementations in this package - it has no preprocessing
cost, like [`Broadword`](../broadword), but its bit-by-bit final scan has no
hardware acceleration, so it is strictly dominated by `Broadword` for any
workload where both are applicable. It is not included in the parent
package's benchmark table ([`../README.md`](../README.md)); reach for
`Broadword` instead whenever a zero-index, scan-based select is actually
needed in a hot path.
