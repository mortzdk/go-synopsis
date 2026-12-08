//
// ewah.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package ewah implements the Enhanced Word-Aligned Hybrid (EWAH) compressed
// bitmap.
package ewah

import (
	"encoding/binary"
	"fmt"
	"math/bits"

	"github.com/mortzdk/go-synopsis/pkg/bitmap"
	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bytevector"
)

// wordBits is the width, in bits, of both marker and dirty (literal) words.
// Section 3 of the grounding paper ("for simplicity, we limit our exposition
// to 32 bit words") and its own 32-bit experiments use this width; it also
// matches pkg/bitmap/wah's word size for a fair side-by-side comparison.
const wordBits = 32

// Marker-word field widths, per the paper's Fig. 1 / Section 3: "the first
// bit indicates which clean word will follow, half the bits (16 bits) are
// used to store the number of clean words, and the rest of the bits (15
// bits) are used to store the number of dirty words following the clean
// words." This matches com.googlecode.javaewah32.RunningLengthWord32's
// RUNNING_LENGTH_BITS=16 constant in Lemire's own reference implementation.
const (
	cleanCountBits = 16
	maxCleanCount  = (uint32(1) << cleanCountBits) - 1        // 65535
	maxDirtyCount  = (uint32(1) << (31 - cleanCountBits)) - 1 // 32767
)

// makeMarker packs a marker word: bit 0 = clean type, bits 1-16 = clean
// word count, bits 17-31 = dirty (literal) word count.
func makeMarker(cleanType, cleanCount, dirtyCount uint32) uint32 {
	return (cleanType & 1) | (cleanCount << 1) | (dirtyCount << (1 + cleanCountBits))
}

func markerCleanType(w uint32) uint32  { return w & 1 }
func markerCleanCount(w uint32) uint32 { return (w >> 1) & maxCleanCount }
func markerDirtyCount(w uint32) uint32 { return w >> (1 + cleanCountBits) }

// EWAHBitmap implements the Enhanced Word-Aligned Hybrid compressed bitmap.
// Grounded in: Daniel Lemire, Owen Kaser, Kamel Aouiche, "Sorting improves
// word-aligned bitmap indexes" (Data & Knowledge Engineering, 2010; arXiv
// 0901.3751), Section 3, attributing the scheme itself to a Wu et al.
// technical report (there called Word-Aligned Bitmap Code, WBC).
//
// Unlike pkg/bitmap/wah's WAH, where every word self-describes its own kind
// via its MSB (a literal word stores 31 bits of real data, wasting 1 bit),
// EWAH's stream is a sequence of "marker" words, each immediately followed
// by however many full 32-bit literal ("dirty") words it declares - a
// marker's own clean-word run is never materialized as separate words at
// all, only counted. This has two consequences the paper states directly:
// EWAH's full-width dirty words mean it "may never (within 0.1%) generate a
// compressed bitmap larger than the uncompressed bitmap" (unlike WAH's up to
// 3% expansion from its wasted bit per literal), and a decoder "can skip a
// sequence of dirty words whereas a WAH decoder must access them all" (WAH
// must check every word's MSB to tell literal from fill; EWAH's marker
// declares the run length up front). The trade-off: EWAH's 16-bit clean-word
// counter caps out sooner than WAH's 30-bit fill-length field, which the
// paper quantifies at "no more than 14%" extra words on long clean runs
// (Table 4) - this implementation does not special-case that threshold,
// since the data structure itself already splits across multiple marker
// words as described, at the same storage cost the paper used to derive
// that number.
type EWAHBitmap struct {
	// words holds the compressed stream: it always starts with a marker
	// word (possibly the empty one, makeMarker(0,0,0)), each immediately
	// followed by exactly as many literal words as its own dirtyCount
	// field declares, then the next marker, and so on.
	words       []uint32
	numBits     uint64
	cardinality uint64
	// activeRLW is the index into words of the marker word construction is
	// currently extending (the last marker in the stream). It is an
	// optimization, not part of the format: Add's common append-growing
	// path uses it to extend the tail in amortized O(1) instead of
	// re-walking the whole stream; any mutation that is not a pure append
	// (Remove, or Add below the current frontier) recomputes it with one
	// forward walk, which costs no more than the array surgery those paths
	// already perform.
	activeRLW int
}

// New creates an empty EWAHBitmap.
func New() *EWAHBitmap {
	return &EWAHBitmap{words: []uint32{0}}
}

// appendCleanRun extends (or starts new marker words for) a run of count
// consecutive all-0 (cleanType=0) or all-1 (cleanType=1) 32-bit blocks at
// the construction frontier.
func (e *EWAHBitmap) appendCleanRun(cleanType uint32, count uint64) {
	for count > 0 {
		marker := e.words[e.activeRLW]
		dirtyCount := markerDirtyCount(marker)
		cleanCount := markerCleanCount(marker)
		if dirtyCount == 0 && (cleanCount == 0 || markerCleanType(marker) == cleanType) && cleanCount < maxCleanCount {
			room := uint64(maxCleanCount - cleanCount)
			take := count
			if take > room {
				take = room
			}
			e.words[e.activeRLW] = makeMarker(cleanType, cleanCount+uint32(take), 0)
			count -= take
			continue
		}
		// The active marker can't take this run (its dirty region is
		// already sealed, its clean type doesn't match, or it's full):
		// start a fresh marker.
		e.words = append(e.words, makeMarker(0, 0, 0))
		e.activeRLW = len(e.words) - 1
	}
}

// appendDirtyWord appends one literal (dirty) 32-bit word at the
// construction frontier, attaching it to the active marker (starting a
// fresh one first if the active marker's dirty-count field is already
// full).
func (e *EWAHBitmap) appendDirtyWord(val uint32) {
	marker := e.words[e.activeRLW]
	dirtyCount := markerDirtyCount(marker)
	if dirtyCount >= maxDirtyCount {
		e.words = append(e.words, makeMarker(0, 0, 0))
		e.activeRLW = len(e.words) - 1
		marker = e.words[e.activeRLW]
		dirtyCount = 0
	}
	e.words = append(e.words, val)
	e.words[e.activeRLW] = makeMarker(markerCleanType(marker), markerCleanCount(marker), dirtyCount+1)
}

// recomputeActiveRLW does a full forward walk to find the index of the last
// marker word in the stream. Used after any mutation (Remove, or Add below
// the current frontier) that can change the stream's length anywhere, not
// just at the tail.
func (e *EWAHBitmap) recomputeActiveRLW() int {
	i := 0
	last := 0
	for i < len(e.words) {
		last = i
		i += 1 + int(markerDirtyCount(e.words[i]))
	}
	return last
}

// blockLocation describes where a 32-bit block lives in the compressed
// stream: either inside a marker's clean run (isLiteral=false, cleanType
// gives every bit's value), or as a literal word (isLiteral=true, literalIdx
// is its index into words).
type blockLocation struct {
	markerIdx   int
	cleanOffset uint64
	isLiteral   bool
	literalIdx  int
	cleanType   uint32
}

// locateBlock walks the stream to find which marker's clean run, or which
// literal word, covers blockIdx.
func (e *EWAHBitmap) locateBlock(blockIdx uint64) (blockLocation, bool) {
	i := 0
	var currentBlock uint64
	for i < len(e.words) {
		marker := e.words[i]
		cleanCount := uint64(markerCleanCount(marker))
		dirtyCount := uint64(markerDirtyCount(marker))

		if blockIdx < currentBlock+cleanCount {
			return blockLocation{markerIdx: i, cleanOffset: blockIdx - currentBlock, cleanType: markerCleanType(marker)}, true
		}
		currentBlock += cleanCount

		if blockIdx < currentBlock+dirtyCount {
			offset := blockIdx - currentBlock
			return blockLocation{markerIdx: i, isLiteral: true, literalIdx: i + 1 + int(offset)}, true
		}
		currentBlock += dirtyCount
		i += 1 + int(dirtyCount)
	}
	return blockLocation{}, false
}

// splitCleanRunAt splits the clean run owned by the marker at loc.markerIdx
// so that exactly the one block at loc.cleanOffset becomes the literal word
// literalVal, preserving every dirty word already attached to that marker.
// Those original dirty words must stay attached to whichever new marker ends
// up last in the replacement (the "after" marker if the clean run continues
// past the split point, otherwise the one holding literalVal itself) - a
// marker's dirty words are only ever the words immediately following it, so
// leaving them trailing after a later marker with its own dirtyCount=0
// would silently orphan them (the next walk would misread the first
// orphaned word as a brand new marker).
func (e *EWAHBitmap) splitCleanRunAt(loc blockLocation, literalVal uint32) {
	marker := e.words[loc.markerIdx]
	cleanType := markerCleanType(marker)
	cleanCount := uint64(markerCleanCount(marker))
	origDirtyCount := markerDirtyCount(marker)
	beforeLen := loc.cleanOffset
	afterLen := cleanCount - loc.cleanOffset - 1

	tail := make([]uint32, origDirtyCount)
	copy(tail, e.words[loc.markerIdx+1:loc.markerIdx+1+int(origDirtyCount)])

	replacement := make([]uint32, 0, 5+int(origDirtyCount))
	if beforeLen > 0 {
		replacement = append(replacement, makeMarker(cleanType, uint32(beforeLen), 0))
	}
	if afterLen > 0 {
		replacement = append(replacement, makeMarker(0, 0, 1), literalVal)
		replacement = append(replacement, makeMarker(cleanType, uint32(afterLen), origDirtyCount))
		replacement = append(replacement, tail...)
	} else {
		replacement = append(replacement, makeMarker(0, 0, 1+origDirtyCount), literalVal)
		replacement = append(replacement, tail...)
	}

	newWords := make([]uint32, 0, len(e.words)-1-int(origDirtyCount)+len(replacement))
	newWords = append(newWords, e.words[:loc.markerIdx]...)
	newWords = append(newWords, replacement...)
	newWords = append(newWords, e.words[loc.markerIdx+1+int(origDirtyCount):]...)
	e.words = newWords
	e.activeRLW = e.recomputeActiveRLW()
}

// locateInActiveSpan attempts, in O(1), to locate blockIdx within the
// active (last) marker's own clean-run or dirty-word span, without walking
// the stream from the start the way locateBlock does. This is the common
// case for Add/Remove calls that touch the block(s) currently under
// construction, or most recently appended, at the tail of the stream - e.g.
// every bit after the first that fills a given 32-bit block during a
// monotonic Add sequence, which previously fell through to locateBlock's
// O(number of marker groups) walk on every call.
//
// It relies on the invariant that the sum of every marker's own
// cleanCount+dirtyCount in the stream always equals the current total block
// count, (numBits+wordBits-1)/wordBits (see the activeRLW field's own doc
// comment: activeRLW is always the last marker, so its own span necessarily
// ends exactly at that total). Returns found=false, mutating nothing, when
// blockIdx lies strictly before that span (or the invariant is ever
// violated, which would otherwise show up as an underflow here rather than
// a wrong answer) so the caller can fall back to the generic locateBlock
// walk.
func (e *EWAHBitmap) locateInActiveSpan(blockIdx uint64) (blockLocation, bool) {
	currentBlocks := (e.numBits + wordBits - 1) / wordBits
	marker := e.words[e.activeRLW]
	cleanCount := uint64(markerCleanCount(marker))
	dirtyCount := uint64(markerDirtyCount(marker))
	spanStart := currentBlocks - cleanCount - dirtyCount

	if blockIdx < spanStart || blockIdx >= currentBlocks {
		return blockLocation{}, false
	}

	offset := blockIdx - spanStart
	if offset < cleanCount {
		return blockLocation{markerIdx: e.activeRLW, cleanOffset: offset, cleanType: markerCleanType(marker)}, true
	}
	literalIdx := e.activeRLW + 1 + int(offset-cleanCount)
	return blockLocation{markerIdx: e.activeRLW, isLiteral: true, literalIdx: literalIdx}, true
}

// Add inserts an integer x into the bitmap. Returns true if added, false if
// already present.
func (e *EWAHBitmap) Add(x uint64) bool {
	if e.Contains(x) {
		return false
	}
	e.cardinality++

	blockIdx := x / wordBits
	bitIdx := uint32(x % wordBits)
	currentBlocks := (e.numBits + wordBits - 1) / wordBits

	if blockIdx >= currentBlocks {
		gap := blockIdx - currentBlocks
		if gap > 0 {
			e.appendCleanRun(0, gap)
		}
		e.appendDirtyWord(uint32(1) << bitIdx)
		e.numBits = x + 1
		return true
	}

	loc, found := e.locateInActiveSpan(blockIdx)
	if !found {
		loc, found = e.locateBlock(blockIdx)
	}
	if found {
		if loc.isLiteral {
			e.words[loc.literalIdx] |= uint32(1) << bitIdx
		} else {
			e.splitCleanRunAt(loc, uint32(1)<<bitIdx)
		}
	}
	if x+1 > e.numBits {
		e.numBits = x + 1
	}
	return true
}

// Contains checks if the integer x is present.
func (e *EWAHBitmap) Contains(x uint64) bool {
	if x >= e.numBits {
		return false
	}
	blockIdx := x / wordBits
	bitIdx := uint32(x % wordBits)

	loc, found := e.locateBlock(blockIdx)
	if !found {
		return false
	}
	if loc.isLiteral {
		return (e.words[loc.literalIdx]>>bitIdx)&1 != 0
	}
	return loc.cleanType == 1
}

// Remove deletes the integer x from the bitmap. Returns true if removed,
// false if not present.
func (e *EWAHBitmap) Remove(x uint64) bool {
	if !e.Contains(x) {
		return false
	}
	e.cardinality--

	blockIdx := x / wordBits
	bitIdx := uint32(x % wordBits)

	loc, found := e.locateInActiveSpan(blockIdx)
	if !found {
		loc, _ = e.locateBlock(blockIdx) // guaranteed found: Contains(x) was true
	}

	if loc.isLiteral {
		e.words[loc.literalIdx] &^= uint32(1) << bitIdx
		return true
	}
	e.splitCleanRunAt(loc, uint32(0xFFFFFFFF)&^(uint32(1)<<bitIdx))
	return true
}

// readBlock reads 32 bits of raw data starting at bit offset blockIdx*32,
// treating any bit beyond numBits as 0. Since wordBits (32) is byte-aligned,
// every full in-bounds block is read with a single 4-byte load instead of
// 32 individual bit tests; only the stream's final, possibly-truncated block
// (or a block for which data itself is too short) falls back to the
// bit-by-bit path.
func readBlock(data []byte, blockIdx uint64, numBits uint64) uint32 {
	startBit := blockIdx * wordBits
	if startBit+wordBits <= numBits {
		byteIdx := startBit / 8
		if byteIdx+4 <= uint64(len(data)) {
			return binary.LittleEndian.Uint32(data[byteIdx : byteIdx+4])
		}
	}

	var val uint32
	for i := uint64(0); i < wordBits; i++ {
		bitPos := startBit + i
		if bitPos >= numBits {
			break
		}
		byteIdx := bitPos / 8
		bitIdx := bitPos % 8
		if byteIdx < uint64(len(data)) && (data[byteIdx]&(1<<bitIdx)) != 0 {
			val |= 1 << i
		}
	}
	return val
}

// Compress encodes the raw bit bytes into EWAH compressed words.
func (e *EWAHBitmap) Compress(data []byte, numBits uint64) {
	e.words = []uint32{0}
	e.activeRLW = 0
	e.numBits = numBits
	e.cardinality = 0

	totalBlocks := (numBits + wordBits - 1) / wordBits
	for blockIdx := uint64(0); blockIdx < totalBlocks; blockIdx++ {
		blockVal := readBlock(data, blockIdx, numBits)
		e.cardinality += uint64(bits.OnesCount32(blockVal))
		switch blockVal {
		case 0:
			e.appendCleanRun(0, 1)
		case 0xFFFFFFFF:
			e.appendCleanRun(1, 1)
		default:
			e.appendDirtyWord(blockVal)
		}
	}
}

// Decompress decodes the EWAH compressed words back into a Bytevector.
//
// Since wordBits (32) is byte-aligned, every block boundary in the output is
// also byte-aligned: clean runs are therefore filled in bulk via direct byte
// writes (memset-style) instead of one SetUint8 call per bit, and literal
// (dirty) words are written with a single 4-byte store instead of 32. Only
// the stream's final, possibly-truncated block (when numBits is not a
// multiple of 32, or the underlying byte slice is too short for a full
// 4-byte store) falls back to the bit-by-bit path.
func (e *EWAHBitmap) Decompress() *bytevector.Bytevector {
	if e.numBits == 0 {
		return bytevector.New(0)
	}
	bv := bytevector.New(e.numBits)
	data := bv.Data()
	var bitPos uint64

	// writeClean bulk-fills count consecutive wordBits-wide blocks (every
	// bit equal to cleanType) starting at the (always byte-aligned) bitPos,
	// clipping to e.numBits, then advances bitPos by count*wordBits.
	writeClean := func(cleanType uint32, count uint64) {
		total := count * wordBits
		if count == 0 {
			return
		}
		if bitPos >= e.numBits {
			bitPos += total
			return
		}
		avail := total
		if bitPos+avail > e.numBits {
			avail = e.numBits - bitPos
		}

		var fill byte
		if cleanType == 1 {
			fill = 0xFF
		}
		startByte := bitPos / 8
		fullBytes := avail / 8
		for i := uint64(0); i < fullBytes; i++ {
			data[startByte+i] = fill
		}
		rem := avail % 8
		if rem > 0 {
			bv.SetUint8(bitPos+fullBytes*8, rem, fill&uint8((1<<rem)-1))
		}
		bitPos += total
	}

	// writeLiteral writes val's low wordBits bits starting at the (always
	// byte-aligned) bitPos with a single 4-byte store, falling back to a
	// per-bit store only for the stream's final, possibly-truncated block.
	writeLiteral := func(val uint32) {
		if bitPos >= e.numBits {
			bitPos += wordBits
			return
		}
		byteIdx := bitPos / 8
		if bitPos+wordBits <= e.numBits && byteIdx+4 <= uint64(len(data)) {
			binary.LittleEndian.PutUint32(data[byteIdx:byteIdx+4], val)
			bitPos += wordBits
			return
		}
		for i := uint64(0); i < wordBits; i++ {
			if bitPos >= e.numBits {
				return
			}
			if (val>>i)&1 != 0 {
				bv.SetUint8(bitPos, 1, 1)
			}
			bitPos++
		}
	}

	i := 0
	for i < len(e.words) {
		marker := e.words[i]
		cleanCount := uint64(markerCleanCount(marker))
		dirtyCount := uint64(markerDirtyCount(marker))
		writeClean(markerCleanType(marker), cleanCount)
		i++
		for d := uint64(0); d < dirtyCount; d++ {
			writeLiteral(e.words[i])
			i++
		}
	}
	return bv
}

// Union computes the union of this bitmap and another, returning a new Bitmap.
//
// When other is also a *EWAHBitmap, this walks both compressed
// marker-structured streams simultaneously (see mergeEWAH) in O(number of
// runs) instead of decompressing either operand. Mixed-type operands fall
// back to the decompress/bitwise-OR/recompress path below.
func (e *EWAHBitmap) Union(other bitmap.Bitmap) bitmap.Bitmap {
	if oe, ok := other.(*EWAHBitmap); ok {
		return e.unionEWAH(oe)
	}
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

// Intersection computes the intersection of this bitmap and another, returning a new Bitmap.
//
// When other is also a *EWAHBitmap, this walks both compressed
// marker-structured streams simultaneously (see mergeEWAH) in O(number of
// runs) instead of decompressing either operand. Mixed-type operands fall
// back to the decompress/bitwise-AND/recompress path below.
func (e *EWAHBitmap) Intersection(other bitmap.Bitmap) bitmap.Bitmap {
	if oe, ok := other.(*EWAHBitmap); ok {
		return e.intersectionEWAH(oe)
	}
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

// Cardinality returns the number of set bits in the bitmap.
func (e *EWAHBitmap) Cardinality() uint64 {
	return e.cardinality
}

// Reset clears all elements.
func (e *EWAHBitmap) Reset() {
	e.words = []uint32{0}
	e.numBits = 0
	e.cardinality = 0
	e.activeRLW = 0
}

// ForEach calls f for each set bit in the bitmap in ascending order.
func (e *EWAHBitmap) ForEach(f func(uint64)) {
	var bitPos uint64
	i := 0
	for i < len(e.words) {
		marker := e.words[i]
		cleanCount := uint64(markerCleanCount(marker))
		dirtyCount := uint64(markerDirtyCount(marker))

		if markerCleanType(marker) == 1 {
			for c := uint64(0); c < cleanCount; c++ {
				for b := uint32(0); b < wordBits; b++ {
					idx := bitPos + uint64(b)
					if idx >= e.numBits {
						return
					}
					f(idx)
				}
				bitPos += wordBits
			}
		} else {
			bitPos += cleanCount * wordBits
		}
		i++

		for d := uint64(0); d < dirtyCount; d++ {
			val := e.words[i]
			temp := val
			for temp != 0 {
				tz := bits.TrailingZeros32(temp)
				idx := bitPos + uint64(tz)
				if idx < e.numBits {
					f(idx)
				}
				temp &= temp - 1
			}
			bitPos += wordBits
			i++
		}
	}
}

// Rank returns the number of elements in the bitmap that are <= x.
func (e *EWAHBitmap) Rank(x uint64) uint64 {
	if x >= e.numBits {
		return e.cardinality
	}
	targetBlock := x / wordBits
	targetBitIdx := uint32(x % wordBits)

	var rank uint64
	var currentBlock uint64
	i := 0
	for i < len(e.words) {
		marker := e.words[i]
		cleanCount := uint64(markerCleanCount(marker))
		dirtyCount := uint64(markerDirtyCount(marker))
		cleanType := markerCleanType(marker)

		if targetBlock < currentBlock+cleanCount {
			if cleanType == 1 {
				blocksBefore := targetBlock - currentBlock
				rank += blocksBefore * wordBits
				rank += uint64(targetBitIdx) + 1
			}
			return rank
		}
		if cleanType == 1 {
			rank += cleanCount * wordBits
		}
		currentBlock += cleanCount
		i++

		if targetBlock < currentBlock+dirtyCount {
			offset := targetBlock - currentBlock
			for d := uint64(0); d < offset; d++ {
				rank += uint64(bits.OnesCount32(e.words[i+int(d)]))
			}
			val := e.words[i+int(offset)]
			mask := (uint32(1) << (targetBitIdx + 1)) - 1
			rank += uint64(bits.OnesCount32(val & mask))
			return rank
		}
		for d := uint64(0); d < dirtyCount; d++ {
			rank += uint64(bits.OnesCount32(e.words[i+int(d)]))
		}
		currentBlock += dirtyCount
		i += int(dirtyCount)
	}
	return rank
}

// Select returns the k-th smallest element (1-based).
func (e *EWAHBitmap) Select(k uint64) (uint64, error) {
	if k == 0 || k > e.cardinality {
		return 0, fmt.Errorf("index out of bounds: %d", k)
	}

	var accumulated uint64
	var currentBlock uint64
	i := 0
	for i < len(e.words) {
		marker := e.words[i]
		cleanCount := uint64(markerCleanCount(marker))
		dirtyCount := uint64(markerDirtyCount(marker))

		if markerCleanType(marker) == 1 {
			ones := cleanCount * wordBits
			if accumulated+ones >= k {
				targetK := k - accumulated
				blockOffset := (targetK - 1) / wordBits
				bitOffset := (targetK - 1) % wordBits
				return (currentBlock+blockOffset)*wordBits + bitOffset, nil
			}
			accumulated += ones
		}
		currentBlock += cleanCount
		i++

		for d := uint64(0); d < dirtyCount; d++ {
			val := e.words[i]
			ones := uint64(bits.OnesCount32(val))
			if accumulated+ones >= k {
				targetK := k - accumulated
				temp := val
				for j := uint64(0); j < targetK-1; j++ {
					temp &= temp - 1
				}
				tz := bits.TrailingZeros32(temp)
				return currentBlock*wordBits + uint64(tz), nil
			}
			accumulated += ones
			currentBlock++
			i++
		}
	}
	return 0, fmt.Errorf("element not found")
}

// Space returns the space (memory footprint) of the bitmap in bytes.
func (e *EWAHBitmap) Space() uint64 {
	return uint64(len(e.words) * 4)
}

// Bitvector returns the decompressed Bitvector representation.
func (e *EWAHBitmap) Bitvector() bitvector.Bitvector {
	return e.Decompress()
}

// --- Compressed-domain merge (Union/Intersection between two *EWAHBitmap) ---
//
// The methods and helpers below implement the "zipper merge" technique that
// is EWAH's central performance claim over a plain bitmap (and the standard
// technique used by Lemire's own javaewah reference implementation's
// EWAHIterator-based and/or): two compressed, marker-structured streams are
// walked simultaneously, one 32-bit block at a time, and a homogeneous
// clean run on both sides merges in O(1) regardless of its length - only
// genuine dirty (literal) words ever need a per-block combine. Neither
// operand's full decompressed bitmap is ever materialized, making
// Union/Intersection O(number of runs) instead of O(universe size).

// ewahCursor walks an EWAHBitmap's compressed word stream one "chunk" at a
// time: either the remainder of the current marker's clean run (some type,
// some block-length) or a single dirty (literal) word. done is true once
// the stream is exhausted; a done cursor conceptually contributes an all-0
// block forever (there is no more data), which the merge loop below encodes
// directly rather than by querying chunkLen/cleanType on it.
type ewahCursor struct {
	words     []uint32
	idx       int // index of the next marker to load
	done      bool
	cleanType uint32
	cleanLeft uint64
	dirtyLeft uint64
	dirtyIdx  int // index into words of the next dirty word to read
}

func newEwahCursor(words []uint32) *ewahCursor {
	c := &ewahCursor{words: words}
	c.loadMarker()
	return c
}

// loadMarker reads the marker at c.idx and positions the cursor at the
// start of its span (clean run first, then dirty words), skipping over an
// entirely empty marker (cleanCount=0, dirtyCount=0 - only ever the sole
// placeholder word of a brand-new/empty EWAHBitmap; see New()/Reset()).
func (c *ewahCursor) loadMarker() {
	if c.idx >= len(c.words) {
		c.done = true
		c.cleanLeft = 0
		c.dirtyLeft = 0
		return
	}
	marker := c.words[c.idx]
	cleanCount := uint64(markerCleanCount(marker))
	dirtyCount := uint64(markerDirtyCount(marker))
	c.cleanType = markerCleanType(marker)
	c.cleanLeft = cleanCount
	c.dirtyLeft = dirtyCount
	c.dirtyIdx = c.idx + 1
	c.idx = c.idx + 1 + int(dirtyCount)
	if cleanCount == 0 && dirtyCount == 0 {
		c.loadMarker()
	}
}

// chunkLen returns the number of blocks available in the current chunk
// before the cursor must move on (always 1 for a dirty word).
func (c *ewahCursor) chunkLen() uint64 {
	if c.done {
		return 0
	}
	if c.cleanLeft > 0 {
		return c.cleanLeft
	}
	return 1
}

// isDirty reports whether the current chunk is a literal (dirty) word
// rather than part of a homogeneous clean run.
func (c *ewahCursor) isDirty() bool {
	return !c.done && c.cleanLeft == 0 && c.dirtyLeft > 0
}

// literal returns the current dirty word's raw value (only valid when
// isDirty() is true).
func (c *ewahCursor) literal() uint32 {
	return c.words[c.dirtyIdx]
}

// advance consumes n blocks (n <= chunkLen()) from the current chunk,
// loading the next marker once both the clean run and any dirty words it
// owns are fully consumed.
func (c *ewahCursor) advance(n uint64) {
	if c.done {
		return
	}
	if c.cleanLeft > 0 {
		c.cleanLeft -= n
	} else {
		c.dirtyLeft--
		c.dirtyIdx++
	}
	if c.cleanLeft == 0 && c.dirtyLeft == 0 {
		c.loadMarker()
	}
}

// mergeEWAH performs the compressed-domain zipper merge described above,
// assembling the result via appendCleanRun/appendDirtyWord - the same
// construction helpers Add uses - rather than a second, hand-rolled stream
// encoder. Produces totalBlocks worth of 32-bit blocks combined with OR
// (isUnion) or AND (!isUnion). At each step it takes whichever side has the
// shorter remaining homogeneous run (or exactly one block, when either side
// is a dirty word) and processes a chunk of exactly that length.
func mergeEWAH(aWords, bWords []uint32, totalBlocks uint64, isUnion bool) (*EWAHBitmap, uint64) {
	a := newEwahCursor(aWords)
	b := newEwahCursor(bWords)
	res := New()

	var processed uint64
	var cardinality uint64
	for processed < totalBlocks {
		remaining := totalBlocks - processed

		aLen := remaining
		if !a.done {
			aLen = a.chunkLen()
		}
		bLen := remaining
		if !b.done {
			bLen = b.chunkLen()
		}

		aDirty := a.isDirty()
		bDirty := b.isDirty()

		chunk := remaining
		if aLen < chunk {
			chunk = aLen
		}
		if bLen < chunk {
			chunk = bLen
		}

		if aDirty || bDirty {
			// At least one side is a dirty word for this block: it does
			// not participate in a multi-block run, so always materialize
			// exactly one combined dirty word.
			chunk = 1
			var aVal, bVal uint32
			switch {
			case aDirty:
				aVal = a.literal()
			case !a.done && a.cleanType == 1:
				aVal = 0xFFFFFFFF
			}
			switch {
			case bDirty:
				bVal = b.literal()
			case !b.done && b.cleanType == 1:
				bVal = 0xFFFFFFFF
			}
			var rVal uint32
			if isUnion {
				rVal = aVal | bVal
			} else {
				rVal = aVal & bVal
			}
			res.appendDirtyWord(rVal)
			cardinality += uint64(bits.OnesCount32(rVal))
		} else {
			// Both sides are homogeneous (a clean run, or exhausted/absent,
			// which behaves as an all-0 clean run): the combined run's type
			// is known without touching a single dirty word.
			aType := !a.done && a.cleanType == 1
			bType := !b.done && b.cleanType == 1
			var set bool
			if isUnion {
				set = aType || bType
			} else {
				set = aType && bType
			}
			var cleanType uint32
			if set {
				cleanType = 1
			}
			res.appendCleanRun(cleanType, chunk)
			if set {
				cardinality += chunk * wordBits
			}
		}

		if !a.done {
			a.advance(chunk)
		}
		if !b.done {
			b.advance(chunk)
		}
		processed += chunk
	}

	return res, cardinality
}

// unionEWAH computes the union of e and other by walking both compressed
// streams simultaneously (see mergeEWAH), in O(number of runs) rather than
// O(universe size).
func (e *EWAHBitmap) unionEWAH(other *EWAHBitmap) *EWAHBitmap {
	maxBits := e.numBits
	if other.numBits > maxBits {
		maxBits = other.numBits
	}
	totalBlocks := (maxBits + wordBits - 1) / wordBits
	res, card := mergeEWAH(e.words, other.words, totalBlocks, true)
	res.numBits = maxBits
	res.cardinality = card
	return res
}

// intersectionEWAH computes the intersection of e and other by walking both
// compressed streams simultaneously (see mergeEWAH), in O(number of runs)
// rather than O(universe size). Per the existing decompress-based
// convention, the result is truncated to min(e.numBits, other.numBits).
func (e *EWAHBitmap) intersectionEWAH(other *EWAHBitmap) *EWAHBitmap {
	minBits := e.numBits
	if other.numBits < minBits {
		minBits = other.numBits
	}
	if minBits == 0 {
		return New()
	}
	totalBlocks := (minBits + wordBits - 1) / wordBits
	res, card := mergeEWAH(e.words, other.words, totalBlocks, false)
	res.numBits = minBits
	res.cardinality = card
	return res
}
