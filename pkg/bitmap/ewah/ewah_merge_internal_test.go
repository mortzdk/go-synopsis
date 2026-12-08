//
// ewah_merge_internal_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// This file is a white-box (package ewah) test file, kept separate from the
// black-box ewah_test.go file. It differentially fuzzes the new
// compressed-domain mergeEWAH-based Union/Intersection against two
// independent oracles:
//
//  1. unionReference/intersectionReference: a frozen copy of this package's
//     Union/Intersection method bodies exactly as they existed before this
//     change (decompress both operands, bitwise OR/AND the raw bytes,
//     recompress) - years-tested, known-correct, but O(universe size).
//  2. Plain []bool bitsets, combined with a direct boolean AND/OR loop -
//     a ground truth that shares no code with either implementation above.
package ewah

import (
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitmap"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bytevector"
)

// unionReference is a verbatim copy of EWAHBitmap.Union's body prior to the
// introduction of mergeEWAH/unionEWAH, kept only as a differential-fuzz
// oracle.
func (e *EWAHBitmap) unionReference(other bitmap.Bitmap) bitmap.Bitmap {
	res := New()
	maxBits := e.numBits
	if other.Cardinality() > 0 {
		bv1 := e.Decompress()
		d1 := bv1.Data()
		var d2 []byte
		var otherBits uint64
		if oe, ok := other.(*EWAHBitmap); ok {
			bv2 := oe.Decompress()
			d2 = bv2.Data()
			otherBits = oe.numBits
		} else {
			d2 = make([]byte, (other.Cardinality()+7)/8)
			other.ForEach(func(x uint64) {
				byteIdx := x / 8
				bitIdx := x % 8
				if byteIdx >= uint64(len(d2)) {
					nd := make([]byte, byteIdx+1)
					copy(nd, d2)
					d2 = nd
				}
				d2[byteIdx] |= 1 << bitIdx
				if x >= otherBits {
					otherBits = x + 1
				}
			})
		}

		if otherBits > maxBits {
			maxBits = otherBits
		}

		tempBv := bytevector.New(maxBits)
		resData := tempBv.Data()
		resLen := (maxBits + 7) / 8
		for i := uint64(0); i < resLen; i++ {
			var b1, b2 byte
			if i < uint64(len(d1)) {
				b1 = d1[i]
			}
			if i < uint64(len(d2)) {
				b2 = d2[i]
			}
			resData[i] = b1 | b2
		}
		res.Compress(resData, maxBits)
		card, _ := tempBv.OnesInRange(0, maxBits)
		res.cardinality = card
	} else {
		res.numBits = e.numBits
		res.words = make([]uint32, len(e.words))
		copy(res.words, e.words)
		res.cardinality = e.cardinality
		res.activeRLW = res.recomputeActiveRLW()
	}
	return res
}

// intersectionReference is a verbatim copy of EWAHBitmap.Intersection's body
// prior to the introduction of mergeEWAH/intersectionEWAH, kept only as a
// differential-fuzz oracle.
func (e *EWAHBitmap) intersectionReference(other bitmap.Bitmap) bitmap.Bitmap {
	res := New()
	if e.numBits == 0 || other.Cardinality() == 0 {
		return res
	}

	bv1 := e.Decompress()
	d1 := bv1.Data()
	var d2 []byte
	var otherBits uint64
	if oe, ok := other.(*EWAHBitmap); ok {
		bv2 := oe.Decompress()
		d2 = bv2.Data()
		otherBits = oe.numBits
	} else {
		d2 = make([]byte, (other.Cardinality()+7)/8)
		other.ForEach(func(x uint64) {
			byteIdx := x / 8
			bitIdx := x % 8
			if byteIdx >= uint64(len(d2)) {
				nd := make([]byte, byteIdx+1)
				copy(nd, d2)
				d2 = nd
			}
			d2[byteIdx] |= 1 << bitIdx
			if x >= otherBits {
				otherBits = x + 1
			}
		})
	}

	minBits := e.numBits
	if otherBits < minBits {
		minBits = otherBits
	}

	resLen := (minBits + 7) / 8
	tempBv := bytevector.New(minBits)
	resData := tempBv.Data()
	for i := uint64(0); i < resLen; i++ {
		var b1, b2 byte
		if i < uint64(len(d1)) {
			b1 = d1[i]
		}
		if i < uint64(len(d2)) {
			b2 = d2[i]
		}
		resData[i] = b1 & b2
	}
	res.Compress(resData, minBits)
	card, _ := tempBv.OnesInRange(0, minBits)
	res.cardinality = card
	return res
}

// --- test helpers ---

func randomBoolBits(rng *rand.Rand, n uint64, density float64) []bool {
	out := make([]bool, n)
	for i := range out {
		out[i] = rng.Float64() < density
	}
	return out
}

func boolsToBytesEWAH(bits []bool) []byte {
	data := make([]byte, (uint64(len(bits))+7)/8)
	for i, b := range bits {
		if b {
			data[i/8] |= 1 << uint(i%8)
		}
	}
	return data
}

func ewahFromBools(bits []bool) *EWAHBitmap {
	e := New()
	e.Compress(boolsToBytesEWAH(bits), uint64(len(bits)))
	return e
}

func boolsCardinalityEWAH(bits []bool) uint64 {
	var c uint64
	for _, b := range bits {
		if b {
			c++
		}
	}
	return c
}

func boolsOR(a, b []bool) []bool {
	n := len(a)
	if len(b) > n {
		n = len(b)
	}
	out := make([]bool, n)
	for i := 0; i < n; i++ {
		var av, bv bool
		if i < len(a) {
			av = a[i]
		}
		if i < len(b) {
			bv = b[i]
		}
		out[i] = av || bv
	}
	return out
}

func boolsAND(a, b []bool) []bool {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	out := make([]bool, n)
	for i := 0; i < n; i++ {
		out[i] = a[i] && b[i]
	}
	return out
}

func forEachSlice(bm bitmap.Bitmap) []uint64 {
	var out []uint64
	bm.ForEach(func(x uint64) { out = append(out, x) })
	return out
}

func boolsIndices(bits []bool) []uint64 {
	var out []uint64
	for i, b := range bits {
		if b {
			out = append(out, uint64(i))
		}
	}
	return out
}

func sameUint64Slice(a, b []uint64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// spotCheckEWAH verifies Contains/Rank/Select against a plain []bool oracle
// on a sample of indices (every real index boundary, a handful of random
// interior indices, and a few indices past the end).
func spotCheckEWAH(t *testing.T, label string, got *EWAHBitmap, expected []bool) {
	t.Helper()
	n := uint64(len(expected))

	prefix := make([]uint64, n+1)
	var ones []uint64
	for i := uint64(0); i < n; i++ {
		prefix[i+1] = prefix[i]
		if expected[i] {
			prefix[i+1]++
			ones = append(ones, i)
		}
	}

	rng := rand.New(rand.NewSource(int64(n) + 98765))
	idxs := map[uint64]struct{}{}
	if n > 0 {
		idxs[0] = struct{}{}
		idxs[n-1] = struct{}{}
	}
	idxs[n] = struct{}{}
	idxs[n+1] = struct{}{}
	for i := 0; i < 25; i++ {
		if n == 0 {
			break
		}
		idxs[uint64(rng.Intn(int(n)))] = struct{}{}
	}

	for idx := range idxs {
		want := idx < n && expected[idx]
		if got.Contains(idx) != want {
			t.Fatalf("%s: Contains(%d): got %v want %v", label, idx, got.Contains(idx), want)
		}
		var wantRank uint64
		if idx < n {
			wantRank = prefix[idx+1]
		} else {
			wantRank = prefix[n]
		}
		if gotRank := got.Rank(idx); gotRank != wantRank {
			t.Fatalf("%s: Rank(%d): got %d want %d", label, idx, gotRank, wantRank)
		}
	}

	card := uint64(len(ones))
	ks := map[uint64]struct{}{}
	if card > 0 {
		ks[1] = struct{}{}
		ks[card] = struct{}{}
		for i := 0; i < 10; i++ {
			ks[uint64(rng.Intn(int(card)))+1] = struct{}{}
		}
	}
	for k := range ks {
		gotIdx, err := got.Select(k)
		if err != nil {
			t.Fatalf("%s: Select(%d) unexpected error: %v", label, k, err)
		}
		wantIdx := ones[k-1]
		if gotIdx != wantIdx {
			t.Fatalf("%s: Select(%d): got %d want %d", label, k, gotIdx, wantIdx)
		}
	}
}

// compareAgainstReference checks that got and ref (bitmap.Bitmap results
// from the new vs. the frozen-old implementation) agree on ForEach output
// and Cardinality.
func compareAgainstReference(t *testing.T, label string, got, ref bitmap.Bitmap) {
	t.Helper()
	if got.Cardinality() != ref.Cardinality() {
		t.Fatalf("%s: cardinality mismatch vs reference: got %d want %d", label, got.Cardinality(), ref.Cardinality())
	}
	gotBits := forEachSlice(got)
	refBits := forEachSlice(ref)
	if !sameUint64Slice(gotBits, refBits) {
		t.Fatalf("%s: ForEach mismatch vs reference:\n got  %v\n want %v", label, gotBits, refBits)
	}
}

// TestEWAHMergeFuzzAgainstReferenceAndBools differentially fuzzes the new
// compressed-domain Union/Intersection (mergeEWAH) against both the frozen
// decompress-based oracle and an independent plain-[]bool ground truth,
// across varying universe sizes (including ones not an exact multiple of
// EWAH's 32-bit block width), densities, and mismatched operand sizes in
// both directions.
func TestEWAHMergeFuzzAgainstReferenceAndBools(t *testing.T) {
	sizes := []uint64{0, 1, 5, 31, 32, 33, 63, 64, 95, 100, 1000, 3000, 9999, 50000}
	densities := []float64{0.0, 1.0, 0.0005, 0.02, 0.1, 0.5, 0.9}

	rng := rand.New(rand.NewSource(42))

	trials := 1000
	for trial := 0; trial < trials; trial++ {
		nA := sizes[rng.Intn(len(sizes))]
		nB := sizes[rng.Intn(len(sizes))]
		dA := densities[rng.Intn(len(densities))]
		dB := densities[rng.Intn(len(densities))]

		boolsA := randomBoolBits(rng, nA, dA)
		boolsB := randomBoolBits(rng, nB, dB)

		a := ewahFromBools(boolsA)
		b := ewahFromBools(boolsB)

		if a.Cardinality() != boolsCardinalityEWAH(boolsA) {
			t.Fatalf("trial %d: operand A cardinality mismatch: got %d want %d", trial, a.Cardinality(), boolsCardinalityEWAH(boolsA))
		}
		if b.Cardinality() != boolsCardinalityEWAH(boolsB) {
			t.Fatalf("trial %d: operand B cardinality mismatch: got %d want %d", trial, b.Cardinality(), boolsCardinalityEWAH(boolsB))
		}

		newUnion := a.Union(b)
		newInter := a.Intersection(b)
		refUnion := a.unionReference(b)
		refInter := a.intersectionReference(b)

		compareAgainstReference(t, "union", newUnion, refUnion)
		compareAgainstReference(t, "intersection", newInter, refInter)

		wantUnion := boolsOR(boolsA, boolsB)
		wantInter := boolsAND(boolsA, boolsB)

		if gotBits := forEachSlice(newUnion); !sameUint64Slice(gotBits, boolsIndices(wantUnion)) {
			t.Fatalf("trial %d: union ForEach mismatch vs []bool ground truth:\n got  %v\n want %v", trial, gotBits, boolsIndices(wantUnion))
		}
		if newUnion.Cardinality() != boolsCardinalityEWAH(wantUnion) {
			t.Fatalf("trial %d: union cardinality mismatch vs []bool ground truth: got %d want %d", trial, newUnion.Cardinality(), boolsCardinalityEWAH(wantUnion))
		}
		if gotBits := forEachSlice(newInter); !sameUint64Slice(gotBits, boolsIndices(wantInter)) {
			t.Fatalf("trial %d: intersection ForEach mismatch vs []bool ground truth:\n got  %v\n want %v", trial, gotBits, boolsIndices(wantInter))
		}
		if newInter.Cardinality() != boolsCardinalityEWAH(wantInter) {
			t.Fatalf("trial %d: intersection cardinality mismatch vs []bool ground truth: got %d want %d", trial, newInter.Cardinality(), boolsCardinalityEWAH(wantInter))
		}

		spotCheckEWAH(t, "union", newUnion.(*EWAHBitmap), wantUnion)
		spotCheckEWAH(t, "intersection", newInter.(*EWAHBitmap), wantInter)
	}
}

// TestEWAHMergeMismatchedSizesExplicit exercises A-longer-than-B and
// B-longer-than-A explicitly (rather than leaving it to chance in the fuzz
// loop above) for both Union and Intersection.
func TestEWAHMergeMismatchedSizesExplicit(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	cases := []struct {
		name   string
		nA, nB uint64
	}{
		{"A much longer", 10000, 37},
		{"B much longer", 37, 10000},
		{"A longer, aligned", 32 * 20, 32 * 3},
		{"B longer, aligned", 32 * 3, 32 * 20},
		{"A longer by one bit", 33, 32},
		{"B longer by one bit", 32, 33},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			boolsA := randomBoolBits(rng, c.nA, 0.3)
			boolsB := randomBoolBits(rng, c.nB, 0.3)
			a := ewahFromBools(boolsA)
			b := ewahFromBools(boolsB)

			newUnion := a.Union(b)
			newInter := a.Intersection(b)
			refUnion := a.unionReference(b)
			refInter := a.intersectionReference(b)

			compareAgainstReference(t, c.name+"/union", newUnion, refUnion)
			compareAgainstReference(t, c.name+"/intersection", newInter, refInter)

			wantUnion := boolsOR(boolsA, boolsB)
			wantInter := boolsAND(boolsA, boolsB)
			spotCheckEWAH(t, c.name+"/union", newUnion.(*EWAHBitmap), wantUnion)
			spotCheckEWAH(t, c.name+"/intersection", newInter.(*EWAHBitmap), wantInter)
		})
	}
}

// TestEWAHMergeCleanCountCapSplit builds two EWAHBitmaps whose encoded
// clean runs span well past the 16-bit clean-count cap (65535 32-bit
// blocks per marker) via real Compress calls on large all-0/all-1 byte
// buffers (practical here, unlike WAH's ~33-billion-bit 30-bit fill cap),
// verifying mergeEWAH's output correctly spans multiple marker words.
func TestEWAHMergeCleanCountCapSplit(t *testing.T) {
	const blocksPerMarker = uint64(maxCleanCount) // 65535
	totalBlocks := blocksPerMarker + 500
	numBits := totalBlocks * wordBits

	allZero := make([]bool, numBits)
	allOne := make([]bool, numBits)
	for i := range allOne {
		allOne[i] = true
	}

	a := ewahFromBools(allZero)
	b := ewahFromBools(allOne)

	// Confirm the inputs themselves already needed to split across
	// multiple markers to represent a single uniform run this long.
	if countMarkers(a.words) < 2 {
		t.Fatalf("test setup: expected operand A's own encoding to span >=2 markers at %d blocks, got %d", totalBlocks, countMarkers(a.words))
	}

	union := a.unionEWAH(b)
	if union.cardinality != numBits {
		t.Fatalf("union cardinality: got %d want %d (0-run OR 1-run should be all-1)", union.cardinality, numBits)
	}
	if countMarkers(union.words) < 2 {
		t.Fatalf("expected the merged run to split across >=2 markers (cap=%d, total=%d), got %d marker(s)", blocksPerMarker, totalBlocks, countMarkers(union.words))
	}
	if blocks := countBlocksCovered(union.words); blocks != totalBlocks {
		t.Fatalf("total blocks across split markers: got %d want %d", blocks, totalBlocks)
	}

	inter := a.intersectionEWAH(b)
	if inter.cardinality != 0 {
		t.Fatalf("intersection of solid-0 and solid-1 runs should be empty, got cardinality %d", inter.cardinality)
	}

	// Cross-check a small, cheaply-decompressible prefix-equivalent pair
	// against the reference/oracle too.
	const smallBlocks = uint64(50)
	smallBits := smallBlocks * wordBits
	smallZero := make([]bool, smallBits)
	smallOne := make([]bool, smallBits)
	for i := range smallOne {
		smallOne[i] = true
	}
	smallA := ewahFromBools(smallZero)
	smallB := ewahFromBools(smallOne)
	refUnion := smallA.unionReference(smallB)
	refInter := smallA.intersectionReference(smallB)
	smallUnion := smallA.unionEWAH(smallB)
	smallInter := smallA.intersectionEWAH(smallB)
	compareAgainstReference(t, "small-prefix-union", smallUnion, refUnion)
	compareAgainstReference(t, "small-prefix-intersection", smallInter, refInter)
}

// countMarkers walks an EWAH word stream and counts how many marker words
// it contains.
func countMarkers(words []uint32) int {
	count := 0
	i := 0
	for i < len(words) {
		count++
		dirty := int(markerDirtyCount(words[i]))
		i += 1 + dirty
	}
	return count
}

// countBlocksCovered sums every marker's cleanCount+dirtyCount across the
// stream.
func countBlocksCovered(words []uint32) uint64 {
	var total uint64
	i := 0
	for i < len(words) {
		clean := uint64(markerCleanCount(words[i]))
		dirty := uint64(markerDirtyCount(words[i]))
		total += clean + dirty
		i += 1 + int(dirty)
	}
	return total
}

// buildEWAHPairForBench builds two *EWAHBitmap operands over a size-bit
// universe: stride==0 produces a single long solid 1-run on both (via
// Compress on an all-0xFF buffer); stride!=0 produces a sparse pattern (via
// Add, which correctly emits real clean runs between touched blocks), with
// the second operand using a slightly different stride so the two are not
// bit-for-bit identical.
func buildEWAHPairForBench(size, stride uint64) (*EWAHBitmap, *EWAHBitmap) {
	if stride == 0 {
		data := make([]byte, (size+7)/8)
		for i := range data {
			data[i] = 0xFF
		}
		a := New()
		a.Compress(data, size)
		c := New()
		c.Compress(data, size)
		return a, c
	}
	a := New()
	for i := uint64(0); i < size; i += stride {
		a.Add(i)
	}
	c := New()
	for i := uint64(0); i < size; i += stride + 5003 {
		c.Add(i)
	}
	return a, c
}

// BenchmarkEWAHUnionOldVsNew and BenchmarkEWAHIntersectionOldVsNew compare
// the old decompress-then-recompress approach (unionReference/
// intersectionReference, the frozen pre-rewrite bodies) against the new
// compressed-domain mergeEWAH-based implementation (Union/Intersection), at
// the same 2,000,000-bit universe, for both a very sparse and a very dense
// (single long clean-run) distribution. The old path is O(universe size)
// regardless of distribution; the new path is O(number of runs), which the
// Dense case (a single marker per operand) shows most starkly.
func BenchmarkEWAHUnionOldVsNew(b *testing.B) {
	size := uint64(2000000)
	for _, d := range []struct {
		name   string
		stride uint64
	}{{"Sparse", 10007}, {"Dense", 0}} {
		a, c := buildEWAHPairForBench(size, d.stride)

		b.Run("Old/"+d.name, func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = a.unionReference(c)
			}
		})
		b.Run("New/"+d.name, func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = a.Union(c)
			}
		})
	}
}

// BenchmarkEWAHIntersectionOldVsNew is BenchmarkEWAHUnionOldVsNew's
// Intersection counterpart; see its doc comment.
func BenchmarkEWAHIntersectionOldVsNew(b *testing.B) {
	size := uint64(2000000)
	for _, d := range []struct {
		name   string
		stride uint64
	}{{"Sparse", 10007}, {"Dense", 0}} {
		a, c := buildEWAHPairForBench(size, d.stride)

		b.Run("Old/"+d.name, func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = a.intersectionReference(c)
			}
		})
		b.Run("New/"+d.name, func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = a.Intersection(c)
			}
		})
	}
}
