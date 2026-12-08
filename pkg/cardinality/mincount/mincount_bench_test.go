package mincount

import (
	"strconv"
	"testing"
)

// BenchmarkDuplicateAdd isolates the cost this fix targets: re-adding an
// item already present in a *full* top-k heap, repeatedly. This was the
// hot path that used to cost an O(k) linear scan per call (not just for
// true duplicates - for every candidate item, since the old scan ran
// before any duplicate/non-duplicate distinction was made), now O(1)
// average via a hash-set mirror of the heap's contents.
func BenchmarkDuplicateAdd(b *testing.B) {
	for _, k := range []int{64, 1000, 10000} {
		b.Run("k="+strconv.Itoa(k), func(b *testing.B) {
			s, err := New(k)
			if err != nil {
				b.Fatalf("New(%d) failed: %v", k, err)
			}
			// Fill the heap with k distinct items first (untimed setup).
			for i := uint64(0); i < uint64(k); i++ {
				s.Add(i)
			}
			// Now repeatedly re-add one item already in the heap: a pure
			// duplicate check, worst case for the old O(k) linear scan.
			b.ResetTimer()
			for i := 0; b.Loop(); i++ {
				s.Add(0)
			}
		})
	}
}
