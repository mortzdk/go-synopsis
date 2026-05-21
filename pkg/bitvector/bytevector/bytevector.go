//
// bytevector.go
// Copyright (C) 2022 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// A bitvector implementation. This implementation enables bit manipulation on
// a bitvector (byte slice). This is frequently used in succinct data
// structures.
//
// Distributed under terms of the MIT license.
//

// Package bytevector provides an implementation of a bitvector
package bytevector

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
)

const (
	ByteSize = 8
)

// Bytevector datastructure provides a bitvector implementation using a byte
// slice
type Bytevector struct {
	data []byte
	bits uint64
}

// New creates a new Bytevector
func New(bits uint64) *Bytevector {
	n := uint64(math.Ceil(float64(bits) / float64(ByteSize)))
	return &Bytevector{
		data: make([]byte, n, n),
		bits: bits,
	}
}

// Bits return the amount of bits used by the bitvector
func (b *Bytevector) Bits() uint64 {
	return b.bits
}

// Space return the amount of bytes used by the bitvector
func (b *Bytevector) Space() uint64 {
	return uint64(unsafe.Sizeof(*b)) + uint64(cap(b.data))
}

// OnesInRange counts the amount of ones in the range from offset and width
// bits forward in the bitvector
func (b *Bytevector) OnesInRange(offset uint64, width uint64) (uint64, error) {
	if offset+width > b.bits {
		return 0, fmt.Errorf("Range exceed the bits in the bitvector")
	}

	if width == 0 {
		return 0, nil
	}

	// Optimization: process full uint64 blocks if aligned and large enough
	var count uint64
	currOffset := offset
	remaining := width

	// Align to byte boundary
	for currOffset%ByteSize != 0 && remaining > 0 {
		val, _ := b.Uint8(currOffset, 1)
		count += uint64(val)
		currOffset++
		remaining--
	}

	// Process aligned bytes in uint64 chunks
	startIndex := currOffset / ByteSize
	for remaining >= 64 {
		val := binary.LittleEndian.Uint64(b.data[startIndex : startIndex+8])
		count += uint64(bits.OnesCount64(val))
		startIndex += 8
		currOffset += 64
		remaining -= 64
	}

	// Remaining bits
	for remaining > 0 {
		chunk := uint64(64)
		if chunk > remaining {
			chunk = remaining
		}
		val, _ := b.Uint64(currOffset, chunk)
		count += uint64(bits.OnesCount64(val))
		currOffset += chunk
		remaining -= chunk
	}

	return count, nil
}

// ZerosInRange counts the amount of zeros in the range from offset and width
// bits forward in the bitvector
func (b *Bytevector) ZerosInRange(offset uint64, width uint64) (uint64, error) {
	ones, err := b.OnesInRange(offset, width)
	if err != nil {
		return 0, err
	}
	return width - ones, nil
}

// LeadingZerosInRange return the amount of leading zeros in the bitvector
func (b *Bytevector) LeadingZerosInRange(offset uint64, width uint64) (uint64, error) {
	if offset+width > b.bits {
		return 0, fmt.Errorf("Range exceed the bits in the bitvector")
	}

	if width == 0 {
		return 0, nil
	}

	var leading uint64
	currOffset := offset
	remaining := width

	// Align to byte boundary
	for currOffset%ByteSize != 0 && remaining > 0 {
		val, _ := b.Uint8(currOffset, 1)
		if val != 0 {
			return leading, nil
		}
		leading++
		currOffset++
		remaining--
	}

	// Process aligned bytes in uint64 chunks
	startIndex := currOffset / ByteSize
	for remaining >= 64 {
		var zeros uint64
		if bitvector.NativeEndian == binary.BigEndian {
			val := binary.BigEndian.Uint64(b.data[startIndex : startIndex+8])
			zeros = uint64(bits.LeadingZeros64(val))
		} else {
			val := binary.LittleEndian.Uint64(b.data[startIndex : startIndex+8])
			zeros = uint64(bits.TrailingZeros64(val))
		}
		
		if zeros > 64 {
			zeros = 64
		}
		leading += zeros
		if zeros < 64 {
			return leading, nil
		}
		startIndex += 8
		currOffset += 64
		remaining -= 64
	}

	// Remaining bits
	for remaining > 0 {
		chunk := uint64(64)
		if chunk > remaining {
			chunk = remaining
		}
		val, _ := b.Uint64(currOffset, chunk)
		
		var zeros uint64
		if bitvector.NativeEndian == binary.BigEndian {
			zeros = uint64(bits.LeadingZeros64(val << (64 - chunk)))
		} else {
			// Logical leading on LE is LSB
			if val == 0 {
				zeros = chunk
			} else {
				zeros = uint64(bits.TrailingZeros64(val))
			}
		}

		if zeros > chunk {
			zeros = chunk
		}
		leading += zeros
		if zeros < chunk {
			return leading, nil
		}
		currOffset += chunk
		remaining -= chunk
	}
	return leading, nil
}

// TrailingZerosInRange return the amount of trailing zeros in the bitvector
func (b *Bytevector) TrailingZerosInRange(offset uint64, width uint64) (uint64, error) {
	if offset+width > b.bits {
		return 0, fmt.Errorf("Range exceed the bits in the bitvector")
	}

	if width == 0 {
		return 0, nil
	}

	var trailing uint64
	for i := int64(width) - 64; ; i -= 64 {
		actualI := i
		actualWidth := uint64(64)
		if actualI < 0 {
			actualWidth = uint64(64 + i)
			actualI = 0
		}

		val, _ := b.Uint64(offset+uint64(actualI), actualWidth)
		
		var zeros uint64
		if bitvector.NativeEndian == binary.BigEndian {
			// Logical trailing is LSB of the word
			zeros = uint64(bits.TrailingZeros64(val | (^uint64(0) << actualWidth)))
			if val == 0 {
				zeros = actualWidth
			} else {
				zeros = uint64(bits.TrailingZeros64(val))
			}
		} else {
			// Logical trailing is MSB of the word
			zeros = uint64(bits.LeadingZeros64(val << (64 - actualWidth)))
		}

		if zeros > actualWidth {
			zeros = actualWidth
		}
		trailing += zeros
		if zeros < actualWidth || actualI == 0 {
			break
		}
	}
	return trailing, nil
}

func (b *Bytevector) uint(offset uint64, width uint64) uint64 {
	startIndex := offset / ByteSize
	startBit := offset % ByteSize

	if bitvector.NativeEndian == binary.BigEndian {
		// MSB-first
		// We read up to 9 bytes if necessary to get 64 bits starting at startBit
		var val uint64
		bytesNeeded := (startBit + width + 7) / ByteSize
		for i := uint64(0); i < bytesNeeded; i++ {
			val = (val << 8) | uint64(b.data[startIndex+i])
		}
		
		// val now contains the bytes we need, left-aligned in the register if we read 8 bytes
		// But we might have read fewer. 
		// Let's simplify: read a full uint64 if possible, else pad.
		var buf [8]byte
		copy(buf[:], b.data[startIndex:])
		res := binary.BigEndian.Uint64(buf[:])
		
		// Shift to remove startBit
		res <<= startBit
		// Shift right to align to the right of the register
		res >>= (64 - width)
		return res
	} else {
		// LSB-first
		var buf [8]byte
		// We need to read enough bytes. If width+startBit > 64, we need more than 8 bytes.
		// But Uint64 only supports width up to 64. 
		// If width=64 and startBit=1, we need bits from Byte 0 to Byte 8.
		if startBit == 0 {
			copy(buf[:], b.data[startIndex:])
			res := binary.LittleEndian.Uint64(buf[:])
			if width < 64 {
				res &= (uint64(1) << width) - 1
			}
			return res
		}

		// Aligned read and shift
		copy(buf[:], b.data[startIndex:])
		low := binary.LittleEndian.Uint64(buf[:])
		
		var high uint64
		if startIndex+8 < uint64(len(b.data)) {
			high = uint64(b.data[startIndex+8])
		}
		
		res := (low >> startBit) | (high << (64 - startBit))
		if width < 64 {
			res &= (uint64(1) << width) - 1
		}
		return res
	}
}

// Uint64 reads an uint64 from the given range
func (b *Bytevector) Uint64(offset uint64, width uint64) (uint64, error) {
	if offset+width > b.bits {
		return 0, fmt.Errorf("Range exceed the bits in the bitvector")
	}
	if width > 64 {
		return 0, fmt.Errorf("Width cannot exceed 64 bits")
	}
	if width == 0 {
		return 0, nil
	}
	return b.uint(offset, width), nil
}

// Uint32 reads an uint32 from the given range
func (b *Bytevector) Uint32(offset uint64, width uint64) (uint32, error) {
	val, err := b.Uint64(offset, width)
	if err != nil {
		return 0, err
	}
	if width > 32 {
		return 0, fmt.Errorf("Width cannot exceed 32 bits")
	}
	return uint32(val), nil
}

// Uint16 reads an uint16 from the given range
func (b *Bytevector) Uint16(offset uint64, width uint64) (uint16, error) {
	val, err := b.Uint64(offset, width)
	if err != nil {
		return 0, err
	}
	if width > 16 {
		return 0, fmt.Errorf("Width cannot exceed 16 bits")
	}
	return uint16(val), nil
}

// Uint8 reads an uint8 from the given range
func (b *Bytevector) Uint8(offset uint64, width uint64) (uint8, error) {
	val, err := b.Uint64(offset, width)
	if err != nil {
		return 0, err
	}
	if width > 8 {
		return 0, fmt.Errorf("Width cannot exceed 8 bits")
	}
	return uint8(val), nil
}

func (b *Bytevector) setUint(offset uint64, width uint64, value uint64) {
	startIndex := offset / ByteSize
	startBit := offset % ByteSize

	if bitvector.NativeEndian == binary.BigEndian {
		// MSB-first
		if startBit == 0 && width == 8 {
			b.data[startIndex] = uint8(value)
			return
		}

		for i := uint64(0); i < width; i++ {
			bitOff := offset + i
			byteIdx := bitOff / ByteSize
			bitInByte := bitOff % ByteSize
			bitSet := (value & (1 << (width - 1 - i))) != 0
			if bitSet {
				b.data[byteIdx] |= (1 << (7 - bitInByte))
			} else {
				b.data[byteIdx] &= ^(1 << (7 - bitInByte))
			}
		}
	} else {
		// LSB-first
		if startBit == 0 && width == 8 {
			b.data[startIndex] = uint8(value)
			return
		}

		if startBit == 0 && width == 64 {
			binary.LittleEndian.PutUint64(b.data[startIndex:startIndex+8], value)
			return
		}
		
		for i := uint64(0); i < width; i++ {
			bitOff := offset + i
			byteIdx := bitOff / ByteSize
			bitInByte := bitOff % ByteSize
			bitSet := (value & (1 << i)) != 0
			if bitSet {
				b.data[byteIdx] |= (1 << bitInByte)
			} else {
				b.data[byteIdx] &= ^(1 << bitInByte)
			}
		}
	}
}

// SetUint64 sets an uint64 from the given range with the specified width
func (b *Bytevector) SetUint64(offset uint64, width uint64, value uint64) (bitvector.Bitvector, error) {
	if offset+width > b.bits {
		// Dynamically extend if needed?
		// bytevector.go currently extends in Append but SetUint64 expects it to be within range
		// Actually the interface says "Sets an uint64 from the given range"
		return nil, fmt.Errorf("Range exceed the bits in the bitvector")
	}
	if width > 64 {
		return nil, fmt.Errorf("Width cannot exceed 64 bits")
	}
	if bits.Len64(value) > int(width) {
		return nil, fmt.Errorf("Value uses more than width bits")
	}
	b.setUint(offset, width, value)
	return b, nil
}

// SetUint32 sets an uint32 from the given range with the specified width
func (b *Bytevector) SetUint32(offset uint64, width uint64, value uint32) (bitvector.Bitvector, error) {
	return b.SetUint64(offset, width, uint64(value))
}

// SetUint16 sets an uint16 from the given range with the specified width
func (b *Bytevector) SetUint16(offset uint64, width uint64, value uint16) (bitvector.Bitvector, error) {
	return b.SetUint64(offset, width, uint64(value))
}

// SetUint8 sets an uint8 from the given range with the specified width
func (b *Bytevector) SetUint8(offset uint64, width uint64, value uint8) (bitvector.Bitvector, error) {
	return b.SetUint64(offset, width, uint64(value))
}

// Range fetches a given range of the bitvector and returns it as a new bitvector
// instance
func (b *Bytevector) Range(offset uint64, width uint64) (bitvector.Bitvector, error) {
	if offset+width > b.bits {
		return nil, fmt.Errorf("Range exceed the bits in the bitvector")
	}

	res := New(width)
	for i := uint64(0); i < width; {
		chunk := uint64(64)
		if i+chunk > width {
			chunk = width - i
		}
		val, _ := b.Uint64(offset+i, chunk)
		res.SetUint64(i, chunk, val)
		i += chunk
	}
	return res, nil
}

// SetRange sets a given range of the bitvector and dynamically extends it if
// neccessary
func (b *Bytevector) SetRange(offset uint64, width uint64, data []byte) (bitvector.Bitvector, error) {
	if width <= uint64(len(data)*8-8) {
		return nil, fmt.Errorf("The width provided uses less bytes")
	}

	if width > uint64(len(data)*8) {
		return nil, fmt.Errorf("The width provided is longer than the data")
	}

	if offset+width > b.bits {
		newBits := offset + width
		n := uint64(math.Ceil(float64(newBits) / float64(ByteSize)))
		newData := make([]byte, n)
		copy(newData, b.data)
		b.data = newData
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

// String returns the string representation of the bitvector (0's and 1's)
func (b *Bytevector) String() string {
	str := ""
	for i := uint64(0); i < b.bits; i++ {
		if i > 0 && i%8 == 0 {
			str += " "
		}
		val, _ := b.Uint8(i, 1)
		if val == 1 {
			str += "1"
		} else {
			str += "0"
		}
	}
	return str
}
