# Broadword

A zero-index, sequential-scan select implementation: it keeps no auxiliary
directory at all, instead walking the bitvector one 64-bit word at a time and
resolving the final in-word bit position with a single hardware-accelerated
broadword operation. It trades `O(N)` query time for `O(1)` extra space and
zero preprocessing cost.

## Theoretical Foundation

- **Paper**: *Broadword Implementation of Rank/Select Queries*
- **Author**: Sebastiano Vigna
- **Year**: 2008 (WEA); author-revised 2023
- **Venue**: Workshop on Experimental Algorithms (WEA) 2008
- **Core Principle**: The paper's broadword word-select technique locates the
  position of the `j`-th set bit within a single machine word using only a
  small, fixed sequence of word-parallel bit operations, avoiding any
  bit-by-bit loop. This package accelerates that final step with the BMI2
  `PDEP`/`TZCNT` hardware instructions instead of the paper's own portable
  broadword formulas.
- **Note**: `Select64` (`pkg/bitvector/bselect/broadword/broadword.go`)
  dispatches to a BMI2 assembly fast path (`select64BMI2`, in `bmi2_amd64.s`)
  when the hardware supports it, detected via `hasBMI2`
  (`bmi2_amd64.go`/`bmi2_generic.go`); on platforms without BMI2 it falls back
  to a simple bit-by-bit scan loop over the word - the generic fallback the
  project's `!nosasm`/hardware-acceleration convention requires. `Select`
  itself has no auxiliary index: it walks the bitvector in 64-bit chunks via
  `bitvector.OnesInRange`/`Uint64`, accumulating a running count until the
  target chunk is found, then calls `Select64` on that single word.

## Complexity

- **Time**: `Select` is `O(N)` - a full linear scan of the bitvector in the
  worst case, with each 64-bit word resolved in `O(1)` via the BMI2 fast path
  (or a 64-iteration fallback loop without BMI2).
- **Space**: `O(1)` (`0` auxiliary bytes beyond the struct itself) - no index
  is built or stored.

## When to Use

Use `Broadword` when the bitvector is queried rarely enough, or built/mutated
often enough, that paying any index-construction cost up front
(`Clark`, `Select9`/`Select9Six`, `RRR`, `Sparse`, `BinarySearch`'s backing
rank structure) is not worthwhile - it is the only implementation in this
package with zero preprocessing and zero extra space. It is also the building
block several of the indexed implementations (`Clark`, `Select9`,
`Select9Six`) call internally via `Select64` to resolve the final in-word bit
once their own directory has narrowed the search to a single word, so its
hardware-accelerated word-select is already on the hot path of those faster
structures even when `Broadword` itself is not used directly. For a workload
with many repeated `Select` calls against a fixed bitvector, one of the
indexed implementations in [`../README.md`](../README.md)'s comparison table
will answer queries faster at the cost of that one-time index build.
