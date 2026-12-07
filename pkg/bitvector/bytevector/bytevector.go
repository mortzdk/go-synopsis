//
// bytevector.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package bytevector provides a byte-oriented implementation of the Bitvector
// interface.
package bytevector

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"strings"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
)

const (
	// ByteSize is the number of bits in a byte.
	ByteSize = 8
)

// Bytevector implementation of the Bitvector interface.
type Bytevector struct {
	data []byte
	bits uint64
}

// New creates a new Bytevector of the given size in bits.
func New(size uint64) *Bytevector {
	return &Bytevector{
		data: make([]byte, (size+ByteSize-1)/ByteSize),
		bits: size,
	}
}

// Uint8 returns length bits starting at the given offset as a uint8.
func (b *Bytevector) Uint8(offset, length uint64) (uint8, error) {
	if offset+length > b.bits {
		return 0, errors.New("out of bounds")
	}

	if length > 8 {
		return 0, errors.New("length is greater than 8")
	}

	if length == 0 {
		return 0, nil
	}

	startByte := offset / ByteSize
	endByte := (offset + length - 1) / ByteSize

	if startByte == endByte {
		shift := offset % ByteSize
		val := b.data[startByte] >> shift
		return val & uint8((1<<length)-1), nil
	}

	// Spans two bytes
	shift := offset % ByteSize
	val := uint16(b.data[startByte]) | (uint16(b.data[endByte]) << ByteSize)
	val >>= shift
	return uint8(val & uint16((1<<length)-1)), nil
}

// SetUint8 writes length bits starting at the given offset from a uint8 value.
func (b *Bytevector) SetUint8(offset, length uint64, val uint8) (bitvector.Bitvector, error) {
	if offset+length > b.bits {
		return nil, errors.New("out of bounds")
	}

	if length > 8 {
		return nil, errors.New("length is greater than 8")
	}

	if length == 0 {
		return b, nil
	}

	startByte := offset / ByteSize
	endByte := (offset + length - 1) / ByteSize
	mask := uint8((1 << length) - 1)
	val &= mask

	if startByte == endByte {
		shift := offset % ByteSize
		b.data[startByte] &= ^(mask << shift)
		b.data[startByte] |= (val << shift)
		return b, nil
	}

	// Spans two bytes
	shift := offset % ByteSize
	v := uint16(b.data[startByte]) | (uint16(b.data[endByte]) << ByteSize)
	m := uint16(mask) << shift
	v &= ^m
	v |= (uint16(val) << shift)

	b.data[startByte] = uint8(v)
	b.data[endByte] = uint8(v >> ByteSize)
	return b, nil
}

// Uint16 returns length bits starting at the given offset as a uint16.
func (b *Bytevector) Uint16(offset, length uint64) (uint16, error) {
	if length > 16 {
		return 0, errors.New("length is greater than 16")
	}
	res, err := b.Uint64(offset, length)
	return uint16(res), err
}

// SetUint16 writes length bits starting at the given offset from a uint16 value.
func (b *Bytevector) SetUint16(offset, length uint64, val uint16) (bitvector.Bitvector, error) {
	if length > 16 {
		return nil, errors.New("length is greater than 16")
	}
	return b.SetUint64(offset, length, uint64(val))
}

// Uint32 returns length bits starting at the given offset as a uint32.
func (b *Bytevector) Uint32(offset, length uint64) (uint32, error) {
	if length > 32 {
		return 0, errors.New("length is greater than 32")
	}
	res, err := b.Uint64(offset, length)
	return uint32(res), err
}

// SetUint32 writes length bits starting at the given offset from a uint32 value.
func (b *Bytevector) SetUint32(offset, length uint64, val uint32) (bitvector.Bitvector, error) {
	if length > 32 {
		return nil, errors.New("length is greater than 32")
	}
	return b.SetUint64(offset, length, uint64(val))
}

// Uint64 returns length bits starting at the given offset as a uint64.
func (b *Bytevector) Uint64(offset, length uint64) (uint64, error) {
	if offset+length > b.bits {
		return 0, errors.New("out of bounds")
	}

	if length > 64 {
		return 0, errors.New("length is greater than 64")
	}

	if length == 0 {
		return 0, nil
	}

	startByte := offset / ByteSize
	endByte := (offset + length - 1) / ByteSize
	shift := offset % ByteSize

	var lo, hi uint64
	numBytes := endByte - startByte + 1

	if startByte+8 <= uint64(len(b.data)) {
		lo = binary.LittleEndian.Uint64(b.data[startByte : startByte+8])
		if numBytes > 8 {
			hi = uint64(b.data[startByte+8])
		}
	} else {
		for i := uint64(0); i < numBytes; i++ {
			if i < 8 {
				lo |= uint64(b.data[startByte+i]) << (i * ByteSize)
			} else {
				hi |= uint64(b.data[startByte+i]) << ((i - 8) * ByteSize)
			}
		}
	}

	res := lo >> shift
	if shift > 0 && numBytes > 8 {
		res |= hi << (64 - shift)
	} else if shift > 0 && numBytes == 9 {
		// This case is covered by the above, but being explicit.
		// If numBytes is 9, we definitely have bits in hi.
		res |= hi << (64 - shift)
	}

	if length < 64 {
		res &= (1 << length) - 1
	}

	return res, nil
}

// SetUint64 writes length bits starting at the given offset from a uint64 value.
func (b *Bytevector) SetUint64(offset, length uint64, val uint64) (bitvector.Bitvector, error) {
	if offset+length > b.bits {
		return nil, errors.New("out of bounds")
	}

	if length > 64 {
		return nil, errors.New("length is greater than 64")
	}

	if length == 0 {
		return b, nil
	}

	startByte := offset / ByteSize
	endByte := (offset + length - 1) / ByteSize
	shift := offset % ByteSize

	mask := uint64(math.MaxUint64)
	if length < 64 {
		mask = (uint64(1) << length) - 1
	}
	val &= mask

	// Read relevant bytes into a uint128 (simulated by two uint64)
	var lo, hi uint64
	numBytes := endByte - startByte + 1

	if startByte+8 <= uint64(len(b.data)) {
		lo = binary.LittleEndian.Uint64(b.data[startByte : startByte+8])
		if numBytes > 8 {
			hi = uint64(b.data[startByte+8])
		}
	} else {
		for i := uint64(0); i < numBytes; i++ {
			if i < 8 {
				lo |= uint64(b.data[startByte+i]) << (i * ByteSize)
			} else {
				hi |= uint64(b.data[startByte+i]) << ((i - 8) * ByteSize)
			}
		}
	}

	// Apply mask and value
	mLo := mask << shift
	mHi := uint64(0)
	if shift > 0 {
		mHi = mask >> (64 - shift)
	}

	lo &= ^mLo
	hi &= ^mHi
	lo |= (val << shift)
	if shift > 0 {
		hi |= (val >> (64 - shift))
	}

	// Write back
	if startByte+8 <= uint64(len(b.data)) {
		binary.LittleEndian.PutUint64(b.data[startByte:startByte+8], lo)
		if numBytes > 8 {
			b.data[startByte+8] = uint8(hi)
		}
	} else {
		for i := uint64(0); i < numBytes; i++ {
			if i < 8 {
				b.data[startByte+i] = uint8(lo >> (i * ByteSize))
			} else {
				b.data[startByte+i] = uint8(hi >> ((i - 8) * ByteSize))
			}
		}
	}

	return b, nil
}

// Bits returns the total number of bits in the vector.
func (b *Bytevector) Bits() uint64 {
	return b.bits
}

// Bytes returns the total number of bytes in the vector.
func (b *Bytevector) Bytes() uint64 {
	return uint64(len(b.data))
}

// OnesInRange returns the number of set bits in the range [offset, offset+width).
func (b *Bytevector) OnesInRange(offset uint64, width uint64) (uint64, error) {
	if offset+width > b.bits {
		return 0, errors.New("out of bounds")
	}
	if width == 0 {
		return 0, nil
	}

	start := offset
	end := offset + width - 1

	var count uint64

	// Handle partial start byte
	startByte := start / ByteSize
	startBit := start % ByteSize
	if startBit != 0 {
		val := b.data[startByte]
		mask := ^uint8((1 << startBit) - 1)

		// If range ends in this same byte
		endByte := end / ByteSize
		if startByte == endByte {
			endBit := end % ByteSize
			mask &= uint8((1 << (endBit + 1)) - 1)
			return uint64(bits.OnesCount8(val & mask)), nil
		}

		count += uint64(bits.OnesCount8(val & mask))
		startByte++
	}

	// Handle partial end byte
	endByte := end / ByteSize
	endBit := end % ByteSize

	// Fast path: bulk count whole bytes
	middleSlice := b.data[startByte:endByte]
	for _, val := range middleSlice {
		count += uint64(bits.OnesCount8(val))
	}

	if endBit != 7 || startByte > endByte {
		val := b.data[endByte]
		mask := uint8((1 << (endBit + 1)) - 1)
		if startByte > endByte {
			// Already counted above or partial byte case
			return count, nil
		}
		count += uint64(bits.OnesCount8(val & mask))
	} else if startByte <= endByte {
		count += uint64(bits.OnesCount8(b.data[endByte]))
	}

	return count, nil
}

// LeadingZerosInRange returns the amount of leading zeros in the range
func (b *Bytevector) LeadingZerosInRange(offset uint64, width uint64) (uint64, error) {
	if offset+width > b.bits {
		return 0, fmt.Errorf("range exceed the bits in the bitvector")
	}
	if width == 0 {
		return 0, nil
	}

	startIndex := offset / ByteSize
	startBit := offset % ByteSize

	var leading uint64
	remainingWidth := width
	slice := b.data[startIndex:]

	for i := 0; i < len(slice) && remainingWidth > 0; i++ {
		val := slice[i]
		currentWidth := ByteSize - startBit
		if currentWidth > remainingWidth {
			currentWidth = remainingWidth
		}

		shifted := val >> startBit
		mask := uint8((1 << currentWidth) - 1)

		zeros := uint64(bits.TrailingZeros8(shifted & mask))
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
func (b *Bytevector) TrailingZerosInRange(offset uint64, width uint64) (uint64, error) {
	if offset+width > b.bits {
		return 0, fmt.Errorf("range exceed the bits in the bitvector")
	}
	if width == 0 {
		return 0, nil
	}

	endIndex := (offset + width - 1) / ByteSize
	endBit := (offset + width - 1) % ByteSize

	var trailing uint64
	remainingWidth := width
	slice := b.data[:endIndex+1]

	for i := int64(len(slice)) - 1; i >= 0 && remainingWidth > 0; i-- {
		val := slice[i]

		currentEndBit := endBit
		currentWidth := currentEndBit + 1
		if currentWidth > remainingWidth {
			currentWidth = remainingWidth
		}

		shifted := val << (7 - endBit)
		mask := ^((uint8(1) << (ByteSize - currentWidth)) - 1)

		zeros := uint64(bits.LeadingZeros8(shifted & mask))
		if zeros > currentWidth {
			zeros = currentWidth
		}

		trailing += zeros
		if zeros < currentWidth {
			return trailing, nil
		}

		remainingWidth -= currentWidth
		endBit = ByteSize - 1
	}

	return trailing, nil
}

// SetRange sets a given range of the bitvector and dynamically extends it if
// neccessary
func (b *Bytevector) SetRange(offset uint64, width uint64, data []byte) (bitvector.Bitvector, error) {
	if width <= uint64(len(data)*8-8) {
		return nil, fmt.Errorf("the width provided uses less bytes")
	}

	if width > uint64(len(data)*8) {
		return nil, fmt.Errorf("the width provided is longer than the data")
	}

	if offset+width > b.bits {
		newBits := offset + width
		newVector := make([]byte, (newBits+ByteSize-1)/ByteSize)
		copy(newVector, b.data)
		b.data = newVector
		b.bits = newBits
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

		b.SetUint8(offset+i*8, bitsToSet, val)

		if bitsToSet < 8 {
			break
		}
	}

	return b, nil
}

// String returns the string representation of the bitvector
func (b *Bytevector) String() string {
	var sb strings.Builder
	for i := uint64(0); i < b.bits; i++ {
		if i > 0 && i%8 == 0 {
			sb.WriteString(" ")
		}
		bit, _ := b.Uint8(i, 1)
		if bit == 1 {
			sb.WriteString("1")
		} else {
			sb.WriteString("0")
		}
	}
	return sb.String()
}

// Reset clears all bits in the vector.
func (b *Bytevector) Reset() {
	for i := range b.data {
		b.data[i] = 0
	}
}

// Space returns the memory usage of the data structure in bytes.
func (b *Bytevector) Space() uint64 {
	return uint64(unsafe.Sizeof(*b)) + uint64(cap(b.data))
}

// Data returns the underlying byte slice of the Bytevector.
func (b *Bytevector) Data() []byte {
	return b.data
}

// Union computes the bitwise OR of this bitvector and another, returning a new Bitvector.
func (b *Bytevector) Union(other bitvector.Bitvector) (bitvector.Bitvector, error) {
	if b.bits != other.Bits() {
		return nil, errors.New("bitvector sizes must match")
	}
	res := New(b.bits)

	if ob, ok := other.(*Bytevector); ok {
		for i := range res.data {
			res.data[i] = b.data[i] | ob.data[i]
		}
		return res, nil
	}

	// General path fallback
	copy(res.data, b.data)
	for i := uint64(0); i < b.bits; i++ {
		val, err := other.Uint8(i, 1)
		if err == nil && val == 1 {
			res.SetUint8(i, 1, 1)
		}
	}
	return res, nil
}

// Intersection computes the bitwise AND of this bitvector and another, returning a new Bitvector.
func (b *Bytevector) Intersection(other bitvector.Bitvector) (bitvector.Bitvector, error) {
	if b.bits != other.Bits() {
		return nil, errors.New("bitvector sizes must match")
	}
	res := New(b.bits)

	if ob, ok := other.(*Bytevector); ok {
		for i := range res.data {
			res.data[i] = b.data[i] & ob.data[i]
		}
		return res, nil
	}

	// General path fallback
	for i := uint64(0); i < b.bits; i++ {
		val1, err1 := b.Uint8(i, 1)
		val2, err2 := other.Uint8(i, 1)
		if err1 == nil && err2 == nil && val1 == 1 && val2 == 1 {
			res.SetUint8(i, 1, 1)
		}
	}
	return res, nil
}
