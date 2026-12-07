//
// wordvector.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// A bitvector implementation using uint64 slices.
//
// Distributed under terms of the MIT license.
//

// Package wordvector provides implementations of a bitvector using uint64
package wordvector

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"strings"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
)

const (
	// WordSize is the number of bits in a word.
	WordSize = 64
)

// Wordvector datastructure provides a bitvector implementation using a uint64
// slice
type Wordvector struct {
	data []uint64
	bits uint64
}

// New creates a new Wordvector
func New(bits uint64) *Wordvector {
	n := uint64(math.Ceil(float64(bits) / float64(WordSize)))
	return &Wordvector{
		data: make([]uint64, n),
		bits: bits,
	}
}

// Bits returns the amount of bits in the bitvector
func (w *Wordvector) Bits() uint64 {
	return w.bits
}

// Data returns the underlying uint64 slice.
func (w *Wordvector) Data() []uint64 {
	return w.data
}

// Bytes returns the amount of bytes in the bitvector
func (w *Wordvector) Bytes() uint64 {
	return uint64(len(w.data)) * 8
}

// Space returns the amount of bytes used in the structure
func (w *Wordvector) Space() uint64 {
	return uint64(unsafe.Sizeof(*w)) + uint64(cap(w.data))*8
}

// OnesInRange counts the amount of ones in the range from offset and width
// bits forward in the bitvector
func (w *Wordvector) OnesInRange(offset uint64, width uint64) (uint64, error) {
	if offset+width > w.bits {
		return 0, fmt.Errorf("range exceed the bits in the bitvector")
	}

	if width == 0 {
		return 0, nil
	}

	startIndex := offset / WordSize
	endIndex := (offset + width - 1) / WordSize

	startBit := offset % WordSize
	endBit := (offset + width - 1) % WordSize

	if startIndex == endIndex {
		val := w.data[startIndex]
		var mask uint64
		if bitvector.NativeEndian == binary.BigEndian {
			mask = ((uint64(1) << width) - 1) << (WordSize - 1 - endBit)
		} else {
			mask = ((uint64(1) << width) - 1) << startBit
		}
		return uint64(bits.OnesCount64(val & mask)), nil
	}

	var count uint64

	// First word
	if bitvector.NativeEndian == binary.BigEndian {
		maskStart := (uint64(1) << (WordSize - startBit)) - 1
		count += uint64(bits.OnesCount64(w.data[startIndex] & maskStart))
	} else {
		maskStart := ^((uint64(1) << startBit) - 1)
		count += uint64(bits.OnesCount64(w.data[startIndex] & maskStart))
	}

	// Middle words
	middleSlice := w.data[startIndex+1 : endIndex]
	for _, val := range middleSlice {
		count += uint64(bits.OnesCount64(val))
	}

	// Last word
	if bitvector.NativeEndian == binary.BigEndian {
		maskEnd := ^((uint64(1) << (WordSize - 1 - endBit)) - 1)
		count += uint64(bits.OnesCount64(w.data[endIndex] & maskEnd))
	} else {
		maskEnd := (uint64(1) << (endBit + 1)) - 1
		count += uint64(bits.OnesCount64(w.data[endIndex] & maskEnd))
	}

	return count, nil
}

// ZerosInRange counts the amount of zeros in the range from offset and width
// bits forward in the bitvector
func (w *Wordvector) ZerosInRange(offset uint64, width uint64) (uint64, error) {
	ones, err := w.OnesInRange(offset, width)
	if err != nil {
		return 0, err
	}
	return width - ones, nil
}

// LeadingZerosInRange returns the amount of leading zeros in the range
func (w *Wordvector) LeadingZerosInRange(offset uint64, width uint64) (uint64, error) {
	if offset+width > w.bits {
		return 0, fmt.Errorf("range exceed the bits in the bitvector")
	}

	if width == 0 {
		return 0, nil
	}

	startIndex := offset / WordSize
	startBit := offset % WordSize

	var leading uint64
	remainingWidth := width

	slice := w.data[startIndex:]
	for i := 0; i < len(slice) && remainingWidth > 0; i++ {
		val := slice[i]
		currentWidth := WordSize - startBit
		if currentWidth > remainingWidth {
			currentWidth = remainingWidth
		}

		var zeros uint64
		if bitvector.NativeEndian == binary.BigEndian {
			shifted := val << startBit
			zeros = uint64(bits.LeadingZeros64(shifted))
		} else {
			shifted := val >> startBit
			zeros = uint64(bits.TrailingZeros64(shifted))
		}

		if zeros > currentWidth {
			zeros = currentWidth
		}

		leading += zeros
		if zeros < currentWidth {
			return leading, nil
		}

		remainingWidth -= currentWidth
		startBit = 0
	}

	return leading, nil
}

// TrailingZerosInRange returns the amount of trailing zeros in the range
func (w *Wordvector) TrailingZerosInRange(offset uint64, width uint64) (uint64, error) {
	if offset+width > w.bits {
		return 0, fmt.Errorf("range exceed the bits in the bitvector")
	}

	if width == 0 {
		return 0, nil
	}

	endIndex := (offset + width - 1) / WordSize
	endBit := (offset + width - 1) % WordSize

	var trailing uint64
	remainingWidth := width

	slice := w.data[:endIndex+1]
	for i := int64(len(slice)) - 1; i >= 0 && remainingWidth > 0; i-- {
		val := slice[i]

		currentEndBit := endBit
		currentWidth := currentEndBit + 1
		if currentWidth > remainingWidth {
			currentWidth = remainingWidth
		}

		var zeros uint64
		if bitvector.NativeEndian == binary.BigEndian {
			// Bit endBit is at (WordSize - 1 - endBit)
			// Shift so that endBit is at bit 0
			shifted := val >> (WordSize - 1 - endBit)
			mask := (uint64(1) << currentWidth) - 1
			zeros = uint64(bits.TrailingZeros64(shifted & mask))
		} else {
			// Bit endBit is at endBit
			// Shift so that endBit is at bit 63
			shifted := val << (WordSize - 1 - endBit)
			mask := ^((uint64(1) << (WordSize - currentWidth)) - 1)
			zeros = uint64(bits.LeadingZeros64(shifted & mask))
		}

		if zeros > currentWidth {
			zeros = currentWidth
		}

		trailing += zeros
		if zeros < currentWidth {
			return trailing, nil
		}

		remainingWidth -= currentWidth
		endBit = WordSize - 1
	}

	return trailing, nil
}

func (w *Wordvector) uint(offset uint64, width uint64) uint64 {
	startIndex := offset / WordSize
	endIndex := (offset + width - 1) / WordSize
	startBit := offset % WordSize

	if startIndex == endIndex {
		val := w.data[startIndex]
		if bitvector.NativeEndian == binary.BigEndian {
			val >>= (WordSize - 1 - ((offset + width - 1) % WordSize))
		} else {
			val >>= startBit
		}
		if width < 64 {
			val &= (uint64(1) << width) - 1
		}
		return val
	}

	val1 := w.data[startIndex]
	val2 := w.data[endIndex]

	bitsInFirst := WordSize - startBit
	bitsInSecond := width - bitsInFirst

	var res uint64
	if bitvector.NativeEndian == binary.BigEndian {
		res = (val1 & ((uint64(1) << bitsInFirst) - 1)) << bitsInSecond
		res |= (val2 >> (WordSize - bitsInSecond))
	} else {
		res = (val1 >> startBit)
		res |= (val2 & ((uint64(1) << bitsInSecond) - 1)) << bitsInFirst
	}

	return res
}

// Uint64 reads an uint64 from the given range
func (w *Wordvector) Uint64(offset uint64, width uint64) (uint64, error) {
	if offset+width > w.bits {
		return 0, fmt.Errorf("range exceed the bits in the bitvector")
	}
	if width > 64 {
		return 0, fmt.Errorf("width cannot exceed 64 bits")
	}
	if width == 0 {
		return 0, nil
	}
	return w.uint(offset, width), nil
}

// Uint32 reads an uint32 from the given range
func (w *Wordvector) Uint32(offset uint64, width uint64) (uint32, error) {
	if width > 32 {
		return 0, fmt.Errorf("width cannot exceed 32 bits")
	}
	val, err := w.Uint64(offset, width)
	if err != nil {
		return 0, err
	}
	return uint32(val), nil
}

// Uint16 reads an uint16 from the given range
func (w *Wordvector) Uint16(offset uint64, width uint64) (uint16, error) {
	if width > 16 {
		return 0, fmt.Errorf("width cannot exceed 16 bits")
	}
	val, err := w.Uint64(offset, width)
	if err != nil {
		return 0, err
	}
	return uint16(val), nil
}

// Uint8 reads an uint8 from the given range
func (w *Wordvector) Uint8(offset uint64, width uint64) (uint8, error) {
	if width > 8 {
		return 0, fmt.Errorf("width cannot exceed 8 bits")
	}
	val, err := w.Uint64(offset, width)
	if err != nil {
		return 0, err
	}
	return uint8(val), nil
}

func (w *Wordvector) setUint(offset uint64, width uint64, value uint64) {
	startIndex := offset / WordSize
	endIndex := (offset + width - 1) / WordSize
	if startIndex == endIndex {
		w.setUintFast(startIndex, offset, width, value)
	} else {
		w.setUintSlow(startIndex, endIndex, offset%WordSize, width, value)
	}
}

func (w *Wordvector) setUintFast(startIndex uint64, offset uint64, width uint64, value uint64) {
	startBit := offset % WordSize
	mask := ^uint64(0) >> (64 - width)

	if bitvector.NativeEndian == binary.BigEndian {
		shift := WordSize - 1 - ((offset + width - 1) % WordSize)
		mask <<= shift
		w.data[startIndex] = (w.data[startIndex] & ^mask) | ((value << shift) & mask)
	} else {
		mask <<= startBit
		w.data[startIndex] = (w.data[startIndex] & ^mask) | ((value << startBit) & mask)
	}
}

//go:noinline
func (w *Wordvector) setUintSlow(startIndex, endIndex, startBit, width, value uint64) {
	bitsInFirst := WordSize - startBit
	bitsInSecond := width - bitsInFirst

	if bitvector.NativeEndian == binary.BigEndian {
		mask1 := (uint64(1) << bitsInFirst) - 1
		w.data[startIndex] = (w.data[startIndex] & ^mask1) | ((value >> bitsInSecond) & mask1)

		mask2 := ^((uint64(1) << (WordSize - bitsInSecond)) - 1)
		w.data[endIndex] = (w.data[endIndex] & ^mask2) | ((value << (WordSize - bitsInSecond)) & mask2)
	} else {
		mask1 := ^((uint64(1) << startBit) - 1)
		w.data[startIndex] = (w.data[startIndex] & ^mask1) | ((value << startBit) & mask1)

		mask2 := (uint64(1) << bitsInSecond) - 1
		w.data[endIndex] = (w.data[endIndex] & ^mask2) | ((value >> bitsInFirst) & mask2)
	}
}

// SetUint64 sets an uint64 from the given range with the specified width
func (w *Wordvector) SetUint64(offset uint64, width uint64, value uint64) (bitvector.Bitvector, error) {
	if offset+width > w.bits {
		return nil, fmt.Errorf("range exceed the bits in the bitvector")
	}
	if width > 64 {
		return nil, fmt.Errorf("width cannot exceed 64 bits")
	}
	if bits.Len64(value) > int(width) {
		return nil, fmt.Errorf("value uses more than width bits")
	}
	if width == 0 {
		return w, nil
	}
	w.setUint(offset, width, value)
	return w, nil
}

// SetUint32 sets an uint32 from the given range with the specified width
func (w *Wordvector) SetUint32(offset uint64, width uint64, value uint32) (bitvector.Bitvector, error) {
	if width > 32 {
		return nil, fmt.Errorf("width cannot exceed 32 bits")
	}
	return w.SetUint64(offset, width, uint64(value))
}

// SetUint16 sets an uint16 from the given range with the specified width
func (w *Wordvector) SetUint16(offset uint64, width uint64, value uint16) (bitvector.Bitvector, error) {
	if width > 16 {
		return nil, fmt.Errorf("width cannot exceed 16 bits")
	}
	return w.SetUint64(offset, width, uint64(value))
}

// SetUint8 sets an uint8 from the given range with the specified width
func (w *Wordvector) SetUint8(offset uint64, width uint64, value uint8) (bitvector.Bitvector, error) {
	if width > 8 {
		return nil, fmt.Errorf("width cannot exceed 8 bits")
	}
	return w.SetUint64(offset, width, uint64(value))
}

// Range fetches a given range of the bitvector and returns it as a new bitvector
// instance
func (w *Wordvector) Range(offset uint64, width uint64) (bitvector.Bitvector, error) {
	if offset+width > w.bits {
		return nil, fmt.Errorf("range exceed the bits in the bitvector")
	}

	res := New(width)

	// Fast path: word-aligned
	if offset%WordSize == 0 && width%WordSize == 0 {
		startIndex := offset / WordSize
		numWords := width / WordSize
		copy(res.data, w.data[startIndex:startIndex+numWords])
		return res, nil
	}

	for i := uint64(0); i < width; {
		chunk := uint64(64)
		if i+chunk > width {
			chunk = width - i
		}
		val, _ := w.Uint64(offset+i, chunk)
		res.SetUint64(i, chunk, val)
		i += chunk
	}
	return res, nil
}

// SetRange sets a given range of the bitvector and dynamically extends it if
// neccessary
func (w *Wordvector) SetRange(offset uint64, width uint64, data []byte) (bitvector.Bitvector, error) {
	if width <= uint64(len(data)*8-8) {
		return nil, fmt.Errorf("the width provided uses less bytes")
	}

	if width > uint64(len(data)*8) {
		return nil, fmt.Errorf("the width provided is longer than the data")
	}

	if offset+width > w.bits {
		newBits := offset + width
		n := uint64(math.Ceil(float64(newBits) / float64(WordSize)))
		newData := make([]uint64, n)
		copy(newData, w.data)
		w.data = newData
		w.bits = newBits
	}

	// Fast path: word-aligned and full bytes
	if offset%WordSize == 0 && width%8 == 0 {
		i := uint64(0)
		// Process 8-byte chunks (64 bits)
		for ; i+8 <= uint64(len(data)); i += 8 {
			word := bitvector.NativeEndian.Uint64(data[i : i+8])
			w.data[(offset+i*8)/WordSize] = word
		}
		// Process remaining bytes
		for ; i < uint64(len(data)); i++ {
			w.SetUint8(offset+i*8, 8, data[i])
		}
		return w, nil
	}

	for i := uint64(0); i < uint64(len(data)); i++ {
		bitsToSet := uint64(8)
		if i*8+bitsToSet > width {
			bitsToSet = width - i*8
		}

		val := data[i]
		if bitvector.NativeEndian == binary.BigEndian {
			if bitsToSet < 8 {
				val >>= (8 - bitsToSet)
			}
		}

		w.SetUint8(offset+i*8, bitsToSet, val)

		if bitsToSet < 8 {
			break
		}
	}

	return w, nil
}

// String returns the string representation of the bitvector (0's and 1's)
func (w *Wordvector) String() string {
	var sb strings.Builder
	for idx, val := range w.data {
		bitsInWord := uint64(WordSize)
		if uint64(idx+1)*WordSize > w.bits {
			bitsInWord = w.bits % WordSize
			if bitsInWord == 0 && w.bits > 0 {
				bitsInWord = WordSize
			}
		}

		if bitvector.NativeEndian == binary.BigEndian {
			if bitsInWord == WordSize {
				sb.WriteString(fmt.Sprintf("%064b ", val))
			} else {
				shifted := val >> (WordSize - bitsInWord)
				format := fmt.Sprintf("%%0%db ", bitsInWord)
				sb.WriteString(fmt.Sprintf(format, shifted))
			}
		} else {
			for i := uint64(0); i < bitsInWord; i++ {
				bitVal, _ := w.Uint8(uint64(idx)*WordSize+i, 1)
				if bitVal == 1 {
					sb.WriteString("1")
				} else {
					sb.WriteString("0")
				}
			}
			sb.WriteString(" ")
		}
	}
	return strings.TrimSuffix(sb.String(), " ")
}

// Union computes the bitwise OR of this bitvector and another, returning a new Bitvector.
func (w *Wordvector) Union(other bitvector.Bitvector) (bitvector.Bitvector, error) {
	if w.bits != other.Bits() {
		return nil, fmt.Errorf("bitvector sizes must match")
	}
	res := New(w.bits)

	if ow, ok := other.(*Wordvector); ok {
		for i := range res.data {
			res.data[i] = w.data[i] | ow.data[i]
		}
		return res, nil
	}

	// General path fallback
	copy(res.data, w.data)
	for i := uint64(0); i < w.bits; i++ {
		val, err := other.Uint8(i, 1)
		if err == nil && val == 1 {
			res.SetUint8(i, 1, 1)
		}
	}
	return res, nil
}

// Intersection computes the bitwise AND of this bitvector and another, returning a new Bitvector.
func (w *Wordvector) Intersection(other bitvector.Bitvector) (bitvector.Bitvector, error) {
	if w.bits != other.Bits() {
		return nil, fmt.Errorf("bitvector sizes must match")
	}
	res := New(w.bits)

	if ow, ok := other.(*Wordvector); ok {
		for i := range res.data {
			res.data[i] = w.data[i] & ow.data[i]
		}
		return res, nil
	}

	// General path fallback
	for i := uint64(0); i < w.bits; i++ {
		val1, err1 := w.Uint8(i, 1)
		val2, err2 := other.Uint8(i, 1)
		if err1 == nil && err2 == nil && val1 == 1 && val2 == 1 {
			res.SetUint8(i, 1, 1)
		}
	}
	return res, nil
}

// Reset clears all bits in the vector.
func (w *Wordvector) Reset() {
	for i := range w.data {
		w.data[i] = 0
	}
}

