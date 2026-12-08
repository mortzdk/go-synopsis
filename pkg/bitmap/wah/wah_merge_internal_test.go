//
// wah_merge_internal_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// This file is a white-box (package wah) test file, kept separate from the
// black-box wah_test.go/wah_rankselect_test.go files. It differentially
// fuzzes the new compressed-domain mergeWAH-based Union/Intersection
// against two independent oracles:
//
//  1. unionReference/intersectionReference: a frozen copy of this package's
//     Union/Intersection method bodies exactly as they existed before this
//     change (decompress both operands, bitwise OR/AND the raw bytes,
//     recompress) - years-tested, known-correct, but O(universe size).
//  2. Plain []bool bitsets, combined with a direct boolean AND/OR loop -
//     a ground truth that shares no code with either implementation above.
package wah

import (
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitmap"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bytevector"
)

// unionReference is a verbatim copy of WAHBitmap.Union's body prior to the
// introduction of mergeWAH/unionWAH, kept only as a differential-fuzz
// oracle.
func (w *WAHBitmap) unionReference(other bitmap.Bitmap) bitmap.Bitmap {
	res := New()
	maxBits := w.numBits
	if other.Cardinality() > 0 {
		bv1 := w.Decompress()
		d1 := bv1.Data()
		var d2 []byte
		var otherBits uint64
		if ow, ok := other.(*WAHBitmap); ok {
			bv2 := ow.Decompress()
			d2 = bv2.Data()
			otherBits = ow.numBits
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
				d2[byteIdx] |= (1 << bitIdx)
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
		res.numBits = w.numBits
		res.words = make([]uint32, len(w.words))
		copy(res.words, w.words)
		res.cardinality = w.cardinality
	}
	return res
}

// intersectionReference is a verbatim copy of WAHBitmap.Intersection's body
// prior to the introduction of mergeWAH/intersectionWAH, kept only as a
// differential-fuzz oracle.
func (w *WAHBitmap) intersectionReference(other bitmap.Bitmap) bitmap.Bitmap {
	res := New()
	if w.numBits == 0 || other.Cardinality() == 0 {
		return res
	}

	bv1 := w.Decompress()
	d1 := bv1.Data()
	var d2 []byte
	var otherBits uint64
	if ow, ok := other.(*WAHBitmap); ok {
		bv2 := ow.Decompress()
		d2 = bv2.Data()
		otherBits = ow.numBits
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
			d2[byteIdx] |= (1 << bitIdx)
			if x >= otherBits {
				otherBits = x + 1
			}
		})
	}

	minBits := w.numBits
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

func boolsToBytesWAH(bits []bool) []byte {
	data := make([]byte, (uint64(len(bits))+7)/8)
	for i, b := range bits {
		if b {
			data[i/8] |= 1 << uint(i%8)
		}
	}
	return data
}

func wahFromBools(bits []bool) *WAHBitmap {
	w := New()
	w.Compress(boolsToBytesWAH(bits), uint64(len(bits)))
	return w
}

func boolsCardinalityWAH(bits []bool) uint64 {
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

// forEachSlice collects every set bit from bm.ForEach in ascending order.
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

// spotCheckWAH verifies Contains/Rank/Select against a plain []bool oracle
// on a sample of indices (every real index boundary, a handful of random
// interior indices, and a few indices past the end).
func spotCheckWAH(t *testing.T, label string, got *WAHBitmap, expected []bool) {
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

	rng := rand.New(rand.NewSource(int64(n) + 12345))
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

// TestWAHMergeFuzzAgainstReferenceAndBools differentially fuzzes the new
// compressed-domain Union/Intersection (mergeWAH) against both the frozen
// decompress-based oracle and an independent plain-[]bool ground truth,
// across varying universe sizes (including ones not an exact multiple of
// WAH's 31-bit block width), densities, and mismatched operand sizes in
// both directions.
func TestWAHMergeFuzzAgainstReferenceAndBools(t *testing.T) {
	sizes := []uint64{0, 1, 5, 30, 31, 32, 61, 62, 93, 100, 1000, 3000, 9999, 50000}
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

		a := wahFromBools(boolsA)
		b := wahFromBools(boolsB)

		// Sanity: the inputs themselves must round-trip correctly before
		// using them to test merge logic.
		if a.Cardinality() != boolsCardinalityWAH(boolsA) {
			t.Fatalf("trial %d: operand A cardinality mismatch: got %d want %d", trial, a.Cardinality(), boolsCardinalityWAH(boolsA))
		}
		if b.Cardinality() != boolsCardinalityWAH(boolsB) {
			t.Fatalf("trial %d: operand B cardinality mismatch: got %d want %d", trial, b.Cardinality(), boolsCardinalityWAH(boolsB))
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
		if newUnion.Cardinality() != boolsCardinalityWAH(wantUnion) {
			t.Fatalf("trial %d: union cardinality mismatch vs []bool ground truth: got %d want %d", trial, newUnion.Cardinality(), boolsCardinalityWAH(wantUnion))
		}
		if gotBits := forEachSlice(newInter); !sameUint64Slice(gotBits, boolsIndices(wantInter)) {
			t.Fatalf("trial %d: intersection ForEach mismatch vs []bool ground truth:\n got  %v\n want %v", trial, gotBits, boolsIndices(wantInter))
		}
		if newInter.Cardinality() != boolsCardinalityWAH(wantInter) {
			t.Fatalf("trial %d: intersection cardinality mismatch vs []bool ground truth: got %d want %d", trial, newInter.Cardinality(), boolsCardinalityWAH(wantInter))
		}

		spotCheckWAH(t, "union", newUnion.(*WAHBitmap), wantUnion)
		spotCheckWAH(t, "intersection", newInter.(*WAHBitmap), wantInter)
	}
}

// TestWAHMergeMismatchedSizesExplicit exercises A-longer-than-B and
// B-longer-than-A explicitly (rather than leaving it to chance in the fuzz
// loop above) for both Union and Intersection.
func TestWAHMergeMismatchedSizesExplicit(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	cases := []struct {
		name   string
		nA, nB uint64
	}{
		{"A much longer", 10000, 37},
		{"B much longer", 37, 10000},
		{"A longer, aligned", 31 * 20, 31 * 3},
		{"B longer, aligned", 31 * 3, 31 * 20},
		{"A longer by one bit", 32, 31},
		{"B longer by one bit", 31, 32},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			boolsA := randomBoolBits(rng, c.nA, 0.3)
			boolsB := randomBoolBits(rng, c.nB, 0.3)
			a := wahFromBools(boolsA)
			b := wahFromBools(boolsB)

			newUnion := a.Union(b)
			newInter := a.Intersection(b)
			refUnion := a.unionReference(b)
			refInter := a.intersectionReference(b)

			compareAgainstReference(t, c.name+"/union", newUnion, refUnion)
			compareAgainstReference(t, c.name+"/intersection", newInter, refInter)

			wantUnion := boolsOR(boolsA, boolsB)
			wantInter := boolsAND(boolsA, boolsB)
			spotCheckWAH(t, c.name+"/union", newUnion.(*WAHBitmap), wantUnion)
			spotCheckWAH(t, c.name+"/intersection", newInter.(*WAHBitmap), wantInter)
		})
	}
}

// TestWAHMergeFillLengthCapSplit directly constructs two WAHBitmaps whose
// word streams are already at/near the 30-bit fill-length cap (0x3FFFFFFF
// blocks per fill word) - too large to reach by actually encoding that many
// real bits in a test - and verifies mergeWAH's builder splits the merged
// run across multiple fill words exactly like Compress's own flushFill,
// instead of overflowing the 30-bit field.
func TestWAHMergeFillLengthCapSplit(t *testing.T) {
	const cap30 = uint64(0x3FFFFFFF)
	totalBlocks := cap30 + 100
	numBits := totalBlocks * 31

	// a: a single solid 0-run spanning totalBlocks blocks, pre-split across
	// two fill words (as Compress itself would produce).
	a := &WAHBitmap{
		words:       []uint32{uint32(1<<31) | uint32(cap30), uint32(1<<31) | uint32(100)},
		numBits:     numBits,
		cardinality: 0,
	}
	// b: a single solid 1-run of the same total length.
	b := &WAHBitmap{
		words:       []uint32{uint32(1<<31) | uint32(1<<30) | uint32(cap30), uint32(1<<31) | uint32(1<<30) | uint32(100)},
		numBits:     numBits,
		cardinality: numBits,
	}

	union := a.unionWAH(b)
	if union.numBits != numBits {
		t.Fatalf("union numBits: got %d want %d", union.numBits, numBits)
	}
	if union.cardinality != numBits {
		t.Fatalf("union cardinality: got %d want %d (0-run OR 1-run should be all-1)", union.cardinality, numBits)
	}
	if len(union.words) < 2 {
		t.Fatalf("expected the merged run to split across >=2 fill words (cap=%d, total=%d), got %d word(s)", cap30, totalBlocks, len(union.words))
	}
	var sum uint64
	for _, word := range union.words {
		if word&(1<<31) == 0 {
			t.Fatalf("expected only fill words in a pure 1-run union, got literal %#x", word)
		}
		if word&(1<<30) == 0 {
			t.Fatalf("expected a 1-fill word, got a 0-fill word %#x", word)
		}
		fl := uint64(word & 0x3FFFFFFF)
		if fl == 0 || fl > cap30 {
			t.Fatalf("fill word length %d out of range (0, %d]", fl, cap30)
		}
		sum += fl
	}
	if sum != totalBlocks {
		t.Fatalf("total blocks across split fill words: got %d want %d", sum, totalBlocks)
	}

	inter := a.intersectionWAH(b)
	if inter.cardinality != 0 {
		t.Fatalf("intersection of solid-0 and solid-1 runs should be empty, got cardinality %d", inter.cardinality)
	}
	if inter.numBits != numBits {
		t.Fatalf("intersection numBits: got %d want %d", inter.numBits, numBits)
	}

	// Cross-check against the (expensive but correct) reference/oracle too,
	// using a much smaller prefix to keep the decompress-based oracle's
	// O(universe size) cost bounded: the oracle only needs to confirm the
	// *leading* behavior matches, since both operands are pure uniform runs
	// identical through their full length.
	const smallBlocks = uint64(50)
	smallNumBits := smallBlocks * 31
	smallA := &WAHBitmap{words: []uint32{uint32(1<<31) | uint32(smallBlocks)}, numBits: smallNumBits, cardinality: 0}
	smallB := &WAHBitmap{words: []uint32{uint32(1<<31) | uint32(1<<30) | uint32(smallBlocks)}, numBits: smallNumBits, cardinality: smallNumBits}
	refUnion := smallA.unionReference(smallB)
	refInter := smallA.intersectionReference(smallB)
	smallUnion := smallA.unionWAH(smallB)
	smallInter := smallA.intersectionWAH(smallB)
	compareAgainstReference(t, "small-prefix-union", smallUnion, refUnion)
	compareAgainstReference(t, "small-prefix-intersection", smallInter, refInter)
}

// buildWAHPairForBench builds two *WAHBitmap operands over a size-bit
// universe: stride==0 produces a single long solid 1-run on both (via
// Compress on an all-0xFF buffer - Add never promotes a completed literal
// block into a fill word, only Compress's bulk encode does that detection,
// so this is the only way to get a genuinely compressed long run here);
// stride!=0 produces a sparse pattern (via Add, which does correctly emit
// real 0-fill words between touched blocks), with the second operand using
// a slightly different stride so the two are not bit-for-bit identical.
func buildWAHPairForBench(size, stride uint64) (*WAHBitmap, *WAHBitmap) {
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

// BenchmarkWAHUnionOldVsNew and BenchmarkWAHIntersectionOldVsNew compare the
// old decompress-then-recompress approach (unionReference/
// intersectionReference, the frozen pre-rewrite bodies) against the new
// compressed-domain mergeWAH-based implementation (Union/Intersection), at
// the same 2,000,000-bit universe, for both a very sparse and a very dense
// (single long fill-run) distribution. The old path is O(universe size)
// regardless of distribution; the new path is O(number of runs), which the
// Dense case (a single fill word per operand) shows most starkly.
func BenchmarkWAHUnionOldVsNew(b *testing.B) {
	size := uint64(2000000)
	for _, d := range []struct {
		name   string
		stride uint64
	}{{"Sparse", 10007}, {"Dense", 0}} {
		a, c := buildWAHPairForBench(size, d.stride)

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

// BenchmarkWAHIntersectionOldVsNew is BenchmarkWAHUnionOldVsNew's
// Intersection counterpart; see its doc comment.
func BenchmarkWAHIntersectionOldVsNew(b *testing.B) {
	size := uint64(2000000)
	for _, d := range []struct {
		name   string
		stride uint64
	}{{"Sparse", 10007}, {"Dense", 0}} {
		a, c := buildWAHPairForBench(size, d.stride)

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
