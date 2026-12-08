//
// wah.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package wah

import (
	"fmt"
	"math/bits"

	"github.com/mortzdk/go-synopsis/pkg/bitmap"
	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bytevector"
)

// WAHBitmap implements the Word-Aligned Hybrid (WAH) compressed bitmap.
// Grounded in: "An Efficient Compression Scheme For Bitmap Indices" by
// Kesheng Wu, Ekow J. Otoo, and Arie Shoshani (LBNL-49626, 2004). For a
// w-bit word, a literal word has MSB=0 with the remaining w-1 bits as
// literal data; a fill word has MSB=1, the next bit as fill type, and
// the remaining w-2 bits as the run length in literal-groups (Lemma 1).
// It uses 32-bit words where:
// - MSB (bit 31) = 0: Literal word (remaining 31 bits are data).
// - MSB (bit 31) = 1: Fill word.
//   - Bit 30 = Fill type (0 or 1).
//   - Bits 29-0 = Fill length (number of 31-bit blocks).
type WAHBitmap struct {
	words       []uint32
	numBits     uint64
	cardinality uint64
}

// New creates an empty WAHBitmap.
func New() *WAHBitmap {
	return &WAHBitmap{
		words:       []uint32{},
		numBits:     0,
		cardinality: 0,
	}
}

// Add inserts an integer x into the bitmap. Returns true if added, false if already present.
func (w *WAHBitmap) Add(x uint64) bool {
	if w.Contains(x) {
		return false
	}

	w.cardinality++

	if x >= w.numBits {
		// Append path
		currentBlocks := (w.numBits + 30) / 31
		blockIdx := x / 31
		bitIdx := x % 31

		if blockIdx >= currentBlocks {
			gapBlocks := blockIdx - currentBlocks
			if gapBlocks > 0 {
				remaining := gapBlocks
				// Try to top up the last word first if it's a compatible 0-fill.
				if len(w.words) > 0 {
					lastWord := w.words[len(w.words)-1]
					if (lastWord & (1 << 31)) != 0 && (lastWord & (1 << 30)) == 0 {
						lastLen := uint64(lastWord & 0x3FFFFFFF)
						room := uint64(0x3FFFFFFF) - lastLen
						topUp := remaining
						if topUp > room {
							topUp = room
						}
						w.words[len(w.words)-1] += uint32(topUp)
						remaining -= topUp
					}
				}
				// A single fill word can only encode up to 0x3FFFFFFF
				// blocks (30-bit fill-length field); split any larger
				// remainder across as many fill words as needed to avoid
				// the high bits colliding with the fill-marker/fill-type
				// bits (31/30).
				for remaining > 0 {
					chunk := remaining
					if chunk > 0x3FFFFFFF {
						chunk = 0x3FFFFFFF
					}
					w.words = append(w.words, (1<<31)|uint32(chunk))
					remaining -= chunk
				}
			}
			w.words = append(w.words, uint32(1<<bitIdx))
		} else {
			// This means blockIdx == currentBlocks - 1.
			// The last block already exists, so we just set the bit in the last word.
			// Since we know it exists, it must be the last word in w.words.
			lastIdx := len(w.words) - 1
			lastWord := w.words[lastIdx]
			if (lastWord & (1 << 31)) == 0 {
				// It's a literal word, just set the bit
				w.words[lastIdx] |= (1 << bitIdx)
			} else {
				// It's a fill word (must be a 0-fill, since Contains(x) was false).
				fillLen := uint64(lastWord & 0x3FFFFFFF)
				if fillLen > 1 {
					w.words[lastIdx] = (1 << 31) | uint32(fillLen-1)
					w.words = append(w.words, uint32(1<<bitIdx))
				} else {
					w.words[lastIdx] = uint32(1 << bitIdx)
				}
			}
		}
		w.numBits = x + 1
		return true
	}

	// Insert path (x < w.numBits)
	blockIdx := x / 31
	bitIdx := x % 31
	var currentBlock uint64

	for i, word := range w.words {
		if (word & (1 << 31)) == 0 {
			// Literal word: covers 1 block
			if currentBlock == blockIdx {
				w.words[i] |= (1 << bitIdx)
				return true
			}
			currentBlock++
		} else {
			// Fill word: covers fillLen blocks
			fillLen := uint64(word & 0x3FFFFFFF)
			if blockIdx >= currentBlock && blockIdx < currentBlock+fillLen {
				// Since Contains(x) was false, this must be a 0-fill.
				var replacement []uint32
				beforeLen := blockIdx - currentBlock
				if beforeLen > 0 {
					replacement = append(replacement, (1 << 31)|uint32(beforeLen))
				}
				replacement = append(replacement, uint32(1<<bitIdx))

				afterLen := currentBlock + fillLen - 1 - blockIdx
				if afterLen > 0 {
					replacement = append(replacement, (1 << 31)|uint32(afterLen))
				}

				// Replace w.words[i] with replacement
				w.words = append(w.words[:i], append(replacement, w.words[i+1:]...)...)
				return true
			}
			currentBlock += fillLen
		}
	}

	return true
}

// Contains checks if the integer x is present.
func (w *WAHBitmap) Contains(x uint64) bool {
	if x >= w.numBits {
		return false
	}

	blockIdx := x / 31
	bitIdx := x % 31
	var currentBlock uint64

	for _, word := range w.words {
		if (word & (1 << 31)) == 0 {
			// Literal word: 31 bits
			if currentBlock == blockIdx {
				return ((word >> bitIdx) & 1) != 0
			}
			currentBlock++
		} else {
			// Fill word
			fillLen := uint64(word & 0x3FFFFFFF)
			if blockIdx >= currentBlock && blockIdx < currentBlock+fillLen {
				fillType := (word & (1 << 30)) != 0
				return fillType
			}
			currentBlock += fillLen
		}
	}
	return false
}

// Remove deletes the integer x from the bitmap. Returns true if removed, false if not present.
func (w *WAHBitmap) Remove(x uint64) bool {
	if !w.Contains(x) {
		return false
	}

	w.cardinality--

	blockIdx := x / 31
	bitIdx := x % 31
	var currentBlock uint64

	for i, word := range w.words {
		if (word & (1 << 31)) == 0 {
			// Literal word
			if currentBlock == blockIdx {
				w.words[i] &= ^(uint32(1) << bitIdx)
				return true
			}
			currentBlock++
		} else {
			// Fill word
			fillLen := uint64(word & 0x3FFFFFFF)
			if blockIdx >= currentBlock && blockIdx < currentBlock+fillLen {
				// Since Contains(x) was true, this must be a 1-fill word.
				var replacement []uint32
				beforeLen := blockIdx - currentBlock
				if beforeLen > 0 {
					replacement = append(replacement, (1 << 31)|(1 << 30)|uint32(beforeLen))
				}
				// Literal word with bitIdx cleared
				replacement = append(replacement, 0x7FFFFFFF &^ (uint32(1) << bitIdx))

				afterLen := currentBlock + fillLen - 1 - blockIdx
				if afterLen > 0 {
					replacement = append(replacement, (1 << 31)|(1 << 30)|uint32(afterLen))
				}

				// Replace w.words[i] with replacement
				w.words = append(w.words[:i], append(replacement, w.words[i+1:]...)...)
				return true
			}
			currentBlock += fillLen
		}
	}

	return true
}

// Union computes the union of this bitmap and another, returning a new Bitmap.
//
// When other is also a *WAHBitmap, this walks both compressed run-length
// streams simultaneously (see mergeWAH) - the core algorithmic contribution
// of Wu, Otoo & Shoshani 2004 - in O(number of runs) instead of
// decompressing either operand. Mixed-type operands fall back to the
// decompress/bitwise-OR/recompress path below.
func (w *WAHBitmap) Union(other bitmap.Bitmap) bitmap.Bitmap {
	if ow, ok := other.(*WAHBitmap); ok {
		return w.unionWAH(ow)
	}
	res := New()
	maxBits := w.numBits
	if other.Cardinality() > 0 {
		// General path: decompress both, bitwise OR, and compress
		bv1 := w.Decompress()
		d1 := bv1.Data()
		var d2 []byte
		var otherBits uint64
		if ow, ok := other.(*WAHBitmap); ok {
			bv2 := ow.Decompress()
			d2 = bv2.Data()
			otherBits = ow.numBits
		} else {
			// Convert other to slice using ForEach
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
		// other is empty, copy this
		res.numBits = w.numBits
		res.words = make([]uint32, len(w.words))
		copy(res.words, w.words)
		res.cardinality = w.cardinality
	}
	return res
}

// Intersection computes the intersection of this bitmap and another, returning a new Bitmap.
//
// When other is also a *WAHBitmap, this walks both compressed run-length
// streams simultaneously (see mergeWAH) in O(number of runs) instead of
// decompressing either operand. Mixed-type operands fall back to the
// decompress/bitwise-AND/recompress path below.
func (w *WAHBitmap) Intersection(other bitmap.Bitmap) bitmap.Bitmap {
	if ow, ok := other.(*WAHBitmap); ok {
		return w.intersectionWAH(ow)
	}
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

// Cardinality returns the number of set bits in the bitmap.
func (w *WAHBitmap) Cardinality() uint64 {
	return w.cardinality
}

// Reset clears all elements.
func (w *WAHBitmap) Reset() {
	w.words = w.words[:0]
	w.numBits = 0
	w.cardinality = 0
}

// Compress encodes the raw bit bytes into WAH compressed words.
func (w *WAHBitmap) Compress(data []byte, numBits uint64) {
	w.words = w.words[:0]
	w.numBits = numBits
	w.cardinality = 0
	if numBits == 0 {
		return
	}

	// Read bits in 31-bit blocks
	totalBlocks := (numBits + 30) / 31
	var currentFill uint32 // 0 for 0-fill, 1 for 1-fill, 2 for literal accumulation
	var fillLen uint32

	flushFill := func() {
		if fillLen > 0 {
			// Fill word format: MSB=1, Bit 30=fill type, Bits 29-0=fill len
			word := uint32(1 << 31)
			if currentFill == 1 {
				word |= (1 << 30)
			}
			word |= (fillLen & 0x3FFFFFFF)
			w.words = append(w.words, word)
			fillLen = 0
		}
	}

	// src wraps the raw input bytes in a Bytevector so each full 31-bit block
	// can be read with a single batched Uint32 call instead of 31 individual
	// bit tests; only the stream's final, possibly-truncated block falls
	// back to the bit-by-bit path below.
	src := bytevector.New(numBits)
	copy(src.Data(), data)

	for blockIdx := uint64(0); blockIdx < totalBlocks; blockIdx++ {
		// Read 31 bits from byte slice starting at bit offset blockIdx * 31
		var blockVal uint32
		startBit := blockIdx * 31
		if startBit+31 <= numBits {
			blockVal, _ = src.Uint32(startBit, 31)
		} else {
			for i := uint64(0); i < 31; i++ {
				bitPos := startBit + i
				if bitPos >= numBits {
					break
				}
				byteIdx := bitPos / 8
				bitIdx := bitPos % 8
				if byteIdx < uint64(len(data)) {
					if (data[byteIdx] & (1 << bitIdx)) != 0 {
						blockVal |= (1 << i)
					}
				}
			}
		}

		w.cardinality += uint64(bits.OnesCount32(blockVal))

		// Categorize the block
		if blockVal == 0 {
			if fillLen > 0 && currentFill == 0 {
				fillLen++
				if fillLen == 0x3FFFFFFF {
					flushFill()
				}
			} else {
				flushFill()
				currentFill = 0
				fillLen = 1
			}
		} else if blockVal == 0x7FFFFFFF {
			if fillLen > 0 && currentFill == 1 {
				fillLen++
				if fillLen == 0x3FFFFFFF {
					flushFill()
				}
			} else {
				flushFill()
				currentFill = 1
				fillLen = 1
			}
		} else {
			flushFill()
			// Literal word format: MSB=0, Bits 30-0=data
			w.words = append(w.words, blockVal&0x7FFFFFFF)
		}
	}
	flushFill()
}

// fillBits sets n consecutive bits starting at bitPos in bv to all-0 (ones
// false) or all-1 (ones true), in up-to-64-bit chunks via SetUint64 instead
// of one call per bit (or per 31-bit block). WAH's 31-bit blocks are not
// byte-aligned, so unlike EWAH this cannot memset whole bytes directly, but
// batching in 64-bit chunks still turns an O(n) bit-by-bit (or O(n/31)
// block-by-block) fill into O(n/64) calls.
func fillBits(bv *bytevector.Bytevector, bitPos uint64, n uint64, ones bool) {
	var full uint64
	if ones {
		full = ^uint64(0)
	}
	for n > 0 {
		chunk := uint64(64)
		if chunk > n {
			chunk = n
		}
		val := full
		if chunk < 64 {
			val &= (uint64(1) << chunk) - 1
		}
		bv.SetUint64(bitPos, chunk, val)
		bitPos += chunk
		n -= chunk
	}
}

// Decompress decodes the WAH compressed words back into a Bytevector.
//
// Literal (non-fill) blocks are written with a single 31-bit batched
// SetUint32 call instead of 31 individual bit stores; fill runs - which can
// span many blocks - are bulk-filled via fillBits instead of being expanded
// block-by-block. Only the stream's final, possibly-truncated block falls
// back to the bit-by-bit path.
func (w *WAHBitmap) Decompress() *bytevector.Bytevector {
	if w.numBits == 0 {
		return bytevector.New(0)
	}

	bv := bytevector.New(w.numBits)
	var bitPos uint64

	writeLiteral := func(val uint32) {
		if bitPos >= w.numBits {
			return
		}
		if bitPos+31 <= w.numBits {
			bv.SetUint32(bitPos, 31, val)
			bitPos += 31
			return
		}
		for i := uint64(0); i < 31; i++ {
			if bitPos >= w.numBits {
				return
			}
			if (val & (1 << i)) != 0 {
				bv.SetUint8(bitPos, 1, 1)
			}
			bitPos++
		}
	}

	writeFill := func(fillType bool, fillLen uint64) {
		total := fillLen * 31
		if !fillType || bitPos >= w.numBits {
			bitPos += total
			return
		}
		avail := total
		if bitPos+avail > w.numBits {
			avail = w.numBits - bitPos
		}
		fillBits(bv, bitPos, avail, true)
		bitPos += total
	}

	for _, word := range w.words {
		if (word & (1 << 31)) == 0 {
			// Literal word
			writeLiteral(word & 0x7FFFFFFF)
		} else {
			// Fill word
			fillType := (word & (1 << 30)) != 0
			fillLen := uint64(word & 0x3FFFFFFF)
			writeFill(fillType, fillLen)
		}
	}

	return bv
}

// ForEach calls f for each set bit in the bitmap.
func (w *WAHBitmap) ForEach(f func(uint64)) {
	var bitPos uint64
	for _, word := range w.words {
		if (word & (1 << 31)) == 0 {
			// Literal word: 31 bits
			val := word & 0x7FFFFFFF
			temp := val
			for temp > 0 {
				tz := bits.TrailingZeros32(temp)
				idx := bitPos + uint64(tz)
				if idx < w.numBits {
					f(idx)
				}
				temp &= temp - 1
			}
			bitPos += 31
		} else {
			// Fill word
			fillType := (word & (1 << 30)) != 0
			fillLen := uint64(word & 0x3FFFFFFF)
			if fillType {
				for i := uint64(0); i < fillLen; i++ {
					for j := uint64(0); j < 31; j++ {
						idx := bitPos + j
						if idx >= w.numBits {
							return
						}
						f(idx)
					}
					bitPos += 31
				}
			} else {
				bitPos += fillLen * 31
			}
		}
	}
}

// Rank returns the number of elements in the bitmap that are <= x.
func (w *WAHBitmap) Rank(x uint64) uint64 {
	if x >= w.numBits {
		return w.cardinality
	}

	targetBlock := x / 31
	targetBitIdx := x % 31
	var currentBlock uint64
	var rank uint64

	for _, word := range w.words {
		if (word & (1 << 31)) == 0 {
			// Literal word
			if currentBlock == targetBlock {
				val := word & 0x7FFFFFFF
				mask := (uint32(1) << (targetBitIdx + 1)) - 1
				rank += uint64(bits.OnesCount32(val & mask))
				return rank
			}
			rank += uint64(bits.OnesCount32(word & 0x7FFFFFFF))
			currentBlock++
		} else {
			// Fill word
			fillType := (word & (1 << 30)) != 0
			fillLen := uint64(word & 0x3FFFFFFF)
			if targetBlock >= currentBlock && targetBlock < currentBlock+fillLen {
				if fillType {
					blocksBefore := targetBlock - currentBlock
					rank += blocksBefore * 31
					rank += uint64(targetBitIdx) + 1
				}
				return rank
			}
			if fillType {
				rank += fillLen * 31
			}
			currentBlock += fillLen
		}
	}
	return rank
}

// Select returns the k-th smallest element (1-based).
func (w *WAHBitmap) Select(k uint64) (uint64, error) {
	if k == 0 || k > w.cardinality {
		return 0, fmt.Errorf("index out of bounds: %d", k)
	}

	var accumulated uint64
	var currentBlock uint64

	for _, word := range w.words {
		if (word & (1 << 31)) == 0 {
			// Literal word
			ones := uint64(bits.OnesCount32(word & 0x7FFFFFFF))
			if accumulated+ones >= k {
				targetK := k - accumulated
				temp := word & 0x7FFFFFFF
				for j := uint64(0); j < targetK-1; j++ {
					temp &= temp - 1
				}
				tz := bits.TrailingZeros32(temp)
				return currentBlock*31 + uint64(tz), nil
			}
			accumulated += ones
			currentBlock++
		} else {
			// Fill word
			fillType := (word & (1 << 30)) != 0
			fillLen := uint64(word & 0x3FFFFFFF)
			if fillType {
				ones := fillLen * 31
				if accumulated+ones >= k {
					targetK := k - accumulated
					blockOffset := (targetK - 1) / 31
					bitOffset := (targetK - 1) % 31
					return (currentBlock + blockOffset)*31 + bitOffset, nil
				}
				accumulated += ones
			}
			currentBlock += fillLen
		}
	}
	return 0, fmt.Errorf("element not found")
}

// Space returns the space (memory footprint) of the bitmap in bytes.
func (w *WAHBitmap) Space() uint64 {
	return uint64(len(w.words) * 4)
}

// Bitvector returns the decompressed Bitvector representation.
func (w *WAHBitmap) Bitvector() bitvector.Bitvector {
	return w.Decompress()
}

// --- Compressed-domain merge (Union/Intersection between two *WAHBitmap) ---
//
// The methods and helpers below implement the "zipper merge" technique that
// is WAH's (Wu, Otoo & Shoshani 2004) central performance claim over a plain
// bitmap: two compressed run-length streams are walked simultaneously, one
// block (31-bit literal-group) at a time, and a homogeneous fill run on
// both sides merges in O(1) regardless of its length - only genuine literal
// data ever needs a per-block combine. Neither operand's full decompressed
// bitmap is ever materialized, making Union/Intersection O(number of runs)
// instead of O(universe size).

// wahCursor walks a WAHBitmap's compressed word stream one "chunk" at a
// time, where a chunk is either the remainder of the current fill run (some
// type, some block-length) or a single literal block. done is true once the
// stream is exhausted; a done cursor conceptually contributes an all-0
// block forever (there is no more data), which the merge loop below encodes
// directly rather than by querying chunkLen/fillType on it.
type wahCursor struct {
	words    []uint32
	idx      int
	done     bool
	isFill   bool
	fillType bool
	fillLeft uint64
	literal  uint32
}

func newWahCursor(words []uint32) *wahCursor {
	c := &wahCursor{words: words}
	c.load()
	return c
}

func (c *wahCursor) load() {
	if c.idx >= len(c.words) {
		c.done = true
		return
	}
	word := c.words[c.idx]
	c.idx++
	if word&(1<<31) == 0 {
		c.isFill = false
		c.literal = word & 0x7FFFFFFF
		return
	}
	fl := uint64(word & 0x3FFFFFFF)
	if fl == 0 {
		// Defensive: Compress/Add never emit a zero-length fill word, but
		// skip rather than mis-chunk on one if it ever occurred.
		c.load()
		return
	}
	c.isFill = true
	c.fillType = word&(1<<30) != 0
	c.fillLeft = fl
}

// chunkLen returns the number of blocks available in the current chunk
// before the next word must be loaded (always 1 for a literal).
func (c *wahCursor) chunkLen() uint64 {
	if c.done {
		return 0
	}
	if c.isFill {
		return c.fillLeft
	}
	return 1
}

// advance consumes n blocks (n <= chunkLen()) from the current chunk,
// loading the next word once it is fully consumed.
func (c *wahCursor) advance(n uint64) {
	if c.done {
		return
	}
	if c.isFill {
		c.fillLeft -= n
		if c.fillLeft == 0 {
			c.load()
		}
		return
	}
	c.load()
}

// wahBuilder assembles a WAHBitmap's compressed word stream incrementally,
// coalescing consecutive same-type fill runs exactly like Compress's own
// flushFill, so merge output stays maximally compressed, and splitting any
// run longer than the 30-bit fill-length field across multiple fill words.
type wahBuilder struct {
	words       []uint32
	cardinality uint64
	haveFill    bool
	fillType    bool
	fillLen     uint64
}

func (b *wahBuilder) flushFill() {
	if !b.haveFill {
		return
	}
	remaining := b.fillLen
	for remaining > 0 {
		chunk := remaining
		if chunk > 0x3FFFFFFF {
			chunk = 0x3FFFFFFF
		}
		word := uint32(1 << 31)
		if b.fillType {
			word |= 1 << 30
		}
		word |= uint32(chunk)
		b.words = append(b.words, word)
		remaining -= chunk
	}
	b.haveFill = false
	b.fillLen = 0
}

func (b *wahBuilder) appendRun(fillType bool, count uint64) {
	if count == 0 {
		return
	}
	if b.haveFill && b.fillType == fillType {
		b.fillLen += count
	} else {
		b.flushFill()
		b.haveFill = true
		b.fillType = fillType
		b.fillLen = count
	}
	if fillType {
		b.cardinality += count * 31
	}
}

func (b *wahBuilder) appendLiteral(val uint32) {
	b.flushFill()
	v := val & 0x7FFFFFFF
	b.words = append(b.words, v)
	b.cardinality += uint64(bits.OnesCount32(v))
}

// mergeWAH performs the compressed-domain zipper merge described above,
// producing totalBlocks worth of 31-bit blocks combined with OR (isUnion)
// or AND (!isUnion). At each step it takes whichever side has the shorter
// remaining homogeneous run (or exactly one block, when either side is a
// literal word) and processes a chunk of exactly that length.
func mergeWAH(aWords, bWords []uint32, totalBlocks uint64, isUnion bool) ([]uint32, uint64) {
	a := newWahCursor(aWords)
	b := newWahCursor(bWords)
	bld := &wahBuilder{words: []uint32{}}

	var processed uint64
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

		aLiteral := !a.done && !a.isFill
		bLiteral := !b.done && !b.isFill

		chunk := remaining
		if aLen < chunk {
			chunk = aLen
		}
		if bLen < chunk {
			chunk = bLen
		}

		if aLiteral || bLiteral {
			// At least one side is a literal word for this block: it does
			// not participate in a multi-block run, so always materialize
			// exactly one combined literal word.
			chunk = 1
			var aVal, bVal uint32
			switch {
			case aLiteral:
				aVal = a.literal
			case !a.done && a.fillType:
				aVal = 0x7FFFFFFF
			}
			switch {
			case bLiteral:
				bVal = b.literal
			case !b.done && b.fillType:
				bVal = 0x7FFFFFFF
			}
			if isUnion {
				bld.appendLiteral(aVal | bVal)
			} else {
				bld.appendLiteral(aVal & bVal)
			}
		} else {
			// Both sides are homogeneous (a fill run, or exhausted/absent,
			// which behaves as an all-0 fill): the combined run's type is
			// known without touching a single literal word.
			aType := !a.done && a.fillType
			bType := !b.done && b.fillType
			var resType bool
			if isUnion {
				resType = aType || bType
			} else {
				resType = aType && bType
			}
			bld.appendRun(resType, chunk)
		}

		if !a.done {
			a.advance(chunk)
		}
		if !b.done {
			b.advance(chunk)
		}
		processed += chunk
	}

	bld.flushFill()
	return bld.words, bld.cardinality
}

// unionWAH computes the union of w and other by walking both compressed
// streams simultaneously (see mergeWAH), in O(number of runs) rather than
// O(universe size).
func (w *WAHBitmap) unionWAH(other *WAHBitmap) *WAHBitmap {
	maxBits := w.numBits
	if other.numBits > maxBits {
		maxBits = other.numBits
	}
	totalBlocks := (maxBits + 30) / 31
	words, card := mergeWAH(w.words, other.words, totalBlocks, true)
	return &WAHBitmap{words: words, numBits: maxBits, cardinality: card}
}

// intersectionWAH computes the intersection of w and other by walking both
// compressed streams simultaneously (see mergeWAH), in O(number of runs)
// rather than O(universe size). Per the existing decompress-based
// convention, the result is truncated to min(w.numBits, other.numBits).
func (w *WAHBitmap) intersectionWAH(other *WAHBitmap) *WAHBitmap {
	minBits := w.numBits
	if other.numBits < minBits {
		minBits = other.numBits
	}
	if minBits == 0 {
		return New()
	}
	totalBlocks := (minBits + 30) / 31
	words, card := mergeWAH(w.words, other.words, totalBlocks, false)
	return &WAHBitmap{words: words, numBits: minBits, cardinality: card}
}
