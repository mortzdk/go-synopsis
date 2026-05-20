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
	"strconv"
	"strings"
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

// OnesInRange counts the amount of ones in the range from offset and width
// bits forward in the bitvector
func (b *Bytevector) OnesInRange(offset uint64, width uint64) (uint64, error) {
	var (
		popcount, startIndex, endIndex, rem uint64
		startBit, endBit                    uint8
		value                               uint8
	)

	if offset+width > b.bits {
		return 0, fmt.Errorf("Range exceed the bits in the bitvector")
	}

	startIndex = offset / uint64(ByteSize)
	endIndex = (offset + width - 1) / ByteSize

	_, rem = bits.Div64(0, offset, ByteSize)
	startBit = uint8(rem)

	_, rem = bits.Div64(0, width+uint64(startBit), ByteSize)
	endBit = uint8(rem)

	// Popcount first byte by itself since this can be skewed
	value = b.data[startIndex]

	if startBit > 0 {
		value &= ((1 << (ByteSize - startBit)) - 1)
	}

	if startIndex == endIndex {
		value = (value >> (ByteSize - endBit))
	}

	popcount = uint64(bits.OnesCount8(value))

	// If start and end are the same we already have done all the work
	if startIndex == endIndex {
		return popcount, nil
	}

	// If there is more than one index between start and end, we have to
	// popcount full bytes. To speedup this process we do the popcount over
	// 64 bits if available else by 32, 16 and lastly 8 bit
	if endIndex-startIndex > 1 {
		fullBytes := uint64((endIndex - 1) - (startIndex + 1))

		// Only used bits.OnesCount64 on 64-bit architectures as the underlying
		// intrinsic probably will not be available for 32-bit architectures.
		i := uint64(0)
		if bits.UintSize == 64 {
			for ; i < fullBytes/8; i++ {
				popcount += uint64(bits.OnesCount64(bitvector.NativeEndian.Uint64([]byte(b.data[startIndex+1+i*8 : startIndex+1+i*8+8]))))
			}
		}

		// 32-bit popcount
		j := uint64(0)
		for ; j < (fullBytes-(i*8))/4; j++ {
			popcount += uint64(bits.OnesCount32(bitvector.NativeEndian.Uint32([]byte(b.data[startIndex+1+i*8+j*4 : startIndex+1+i*8+j*4+4]))))
		}

		// 16-bit popcount
		k := uint64(0)
		for ; k < (fullBytes-(i*8)-(j*4))/2; k++ {
			popcount += uint64(bits.OnesCount16(bitvector.NativeEndian.Uint16([]byte(b.data[startIndex+1+i*8+j*4+k*2 : startIndex+1+i*8+j*4+k*2+2]))))
		}

		// 8-bit popcount
		l := uint64(0)
		for ; l < (fullBytes - (i * 8) - (j * 4) - (k * 2)); l++ {
			popcount += uint64(bits.OnesCount8(uint8(b.data[startIndex+1+i*8+j*4+k*2+l])))
		}
	}

	// Popcount last byte by itself since this can be skewed
	value = b.data[endIndex]
	if endBit > 0 {
		value = (value >> (ByteSize - endBit))
	}
	popcount += uint64(bits.OnesCount8(value))

	return popcount, nil
}

func (b *Bytevector) ZerosInRange(offset uint64, width uint64) (uint64, error) {
	ones, err := b.OnesInRange(offset, width)
	return width - ones, err
}

// LeadingZerosInRange return the amount of leading zeros in the bitvector
// reading from left to right
func (b *Bytevector) LeadingZerosInRange(offset uint64, width uint64) (uint64, error) {
	var (
		leading, startIndex, endIndex, rem uint64
		startBit, endBit                   uint8
		value                              uint8
	)

	if offset+width > b.bits {
		return 0, fmt.Errorf("Range exceed the bits in the bitvector")
	}

	startIndex = offset / uint64(ByteSize)
	endIndex = (offset + width - 1) / ByteSize

	_, rem = bits.Div64(0, offset, ByteSize)
	startBit = uint8(rem)

	_, rem = bits.Div64(0, width+uint64(startBit), ByteSize)
	endBit = uint8(rem)

	// Count leading zeros of first byte by itself since this can be skewed
	value = b.data[startIndex]
	if startBit > 0 {
		value = ((value << startBit) | ((1 << startBit) - 1))
	}

	if startIndex == endIndex && endBit > 0 {
		value |= ((1 << (ByteSize - (endBit - startBit))) - 1)
	}

	leading += uint64(bits.LeadingZeros8(value))

	// If leading zeros isn't the amount of bits looked at, at the first byte or
	// start and end are the same we already have done all the work
	if leading != uint64(ByteSize-startBit) || startIndex == endIndex {
		return leading, nil
	}

	// If there is more than one index between start and end, we have to
	// count leading zeros on full bytes. To speedup this process we do the zero
	// counting over 64 bits if available else by 32, 16 and lastly 8 bit
	if endIndex-startIndex > 1 {
		fullBytes := uint64(endIndex) - (startIndex + 1)

		// Only used bits.LeadingZeros64 on 64-bit architectures as the underlying
		// intrinsic probably will not be available for 32-bit architectures.
		i := uint64(0)
		if bits.UintSize == 64 {
			zeros := uint64(0)
			for ; i < fullBytes/8; i++ {
				if bitvector.NativeEndian == binary.BigEndian {
					zeros = uint64(bits.LeadingZeros64(bitvector.NativeEndian.Uint64([]byte(b.data[startIndex+1+i*8 : startIndex+1+i*8+8]))))
				} else {
					zeros = uint64(bits.TrailingZeros64(bitvector.NativeEndian.Uint64([]byte(b.data[startIndex+1+i*8 : startIndex+1+i*8+8]))))
				}
				leading += zeros

				if zeros != 64 {
					return leading, nil
				}
			}
		}

		// 32-bit leading
		j := uint64(0)
		for ; j < (fullBytes-(i*8))/4; j++ {
			zeros := uint64(0)
			if bitvector.NativeEndian == binary.BigEndian {
				zeros = uint64(bits.LeadingZeros32(bitvector.NativeEndian.Uint32([]byte(b.data[startIndex+1+i*8+j*4 : startIndex+1+i*8+j*4+4]))))
			} else {
				zeros = uint64(bits.TrailingZeros32(bitvector.NativeEndian.Uint32([]byte(b.data[startIndex+1+i*8+j*4 : startIndex+1+i*8+j*4+4]))))
			}
			leading += zeros

			if zeros != 32 {
				return leading, nil
			}
		}

		// 16-bit leading
		k := uint64(0)
		for ; k < (fullBytes-(i*8)-(j*4))/2; k++ {
			zeros := uint64(0)

			if bitvector.NativeEndian == binary.BigEndian {
				zeros = uint64(bits.LeadingZeros16(bitvector.NativeEndian.Uint16([]byte(b.data[startIndex+1+i*8+j*4+k*2 : startIndex+1+i*8+j*4+k*2+2]))))
			} else {
				zeros = uint64(bits.TrailingZeros16(bitvector.NativeEndian.Uint16([]byte(b.data[startIndex+1+i*8+j*4+k*2 : startIndex+1+i*8+j*4+k*2+2]))))
			}
			leading += zeros

			if zeros != 16 {
				return leading, nil
			}
		}

		// 8-bit leading
		l := uint64(0)
		for ; l < (fullBytes - (i * 8) - (j * 4) - (k * 2)); l++ {
			zeros := uint64(bits.LeadingZeros8(uint8(b.data[startIndex+1+i*8+j*4+k*2+l])))
			leading += zeros

			if zeros != 8 {
				return leading, nil
			}
		}
	}

	// Count zeros of last byte by itself since this can be skewed
	value = b.data[endIndex]
	if endBit > 0 {
		value = (value >> (ByteSize - endBit))
	}
	lz := uint64(bits.LeadingZeros8(value))
	if endBit > 0 {
		extra := uint64(ByteSize - endBit)
		if lz >= extra {
			lz -= extra
		} else {
			lz = 0
		}
	}
	leading += lz

	return leading, nil
}

// TrailingZerosInRange return the amount of trailing zeros in the bitvector
// reading from left to right
func (b *Bytevector) TrailingZerosInRange(offset uint64, width uint64) (uint64, error) {
	var (
		trailing, startIndex, endIndex, rem uint64
		startBit, endBit                    uint8
		value                               uint8
	)

	if offset+width > b.bits {
		return 0, fmt.Errorf("Range exceed the bits in the bitvector")
	}

	startIndex, _ = bits.Div64(0, offset, ByteSize)
	endIndex, _ = bits.Div64(0, (offset + width - 1), ByteSize)

	_, rem = bits.Div64(0, offset, ByteSize)
	startBit = uint8(rem)

	_, rem = bits.Div64(0, width+uint64(startBit), ByteSize)
	endBit = uint8(rem)

	// Count zeros of last byte by itself since this can be skewed
	value = b.data[endIndex]
	if endBit > 0 {
		value = ((value >> (ByteSize - endBit)) | (((1 << (ByteSize - endBit)) - 1) << int(endBit)))
	}

	// Account for startBit starting in the same byte
	if startIndex == endIndex && startBit > 0 {
		value |= (((1 << (ByteSize - (endBit - startBit))) - 1) << (endBit - startBit))
	}

	trailing += uint64(bits.TrailingZeros8(value))

	// If trailing zeros isn't the amount of bits looked at, at the first byte or
	// start and end are the same we already have done all the work
	if trailing != uint64(endBit) || startIndex == endIndex {
		return trailing, nil
	}

	// If there is more than one index between start and end, we have to
	// count trailing zeros on full bytes. To speedup this process we do the zero
	// counting over 64 bits if available else by 32, 16 and lastly 8 bit
	if endIndex-startIndex > 1 {
		fullBytes := uint64(endIndex) - (startIndex + 1)

		// Only used bits.LeadingZeros64 on 64-bit architectures as the underlying
		// intrinsic probably will not be available for 32-bit architectures.
		i := int64(fullBytes / 8)
		usedBytes := uint64(0)

		if bits.UintSize == 64 {
			zeros := uint64(0)
			for ; i > 0; i-- {
				if bitvector.NativeEndian == binary.BigEndian {
					zeros = uint64(bits.TrailingZeros64(bitvector.NativeEndian.Uint64([]byte(b.data[endIndex-usedBytes-8 : endIndex-usedBytes]))))
				} else {
					zeros = uint64(bits.LeadingZeros64(bitvector.NativeEndian.Uint64([]byte(b.data[endIndex-usedBytes-8 : endIndex-usedBytes]))))
				}
				trailing += zeros
				usedBytes += 8

				if zeros != 64 {
					return trailing, nil
				}
			}
		}

		// 32-bit trailing
		j := int64((fullBytes - usedBytes) / 4)

		for ; j > 0; j-- {
			zeros := uint64(0)
			if bitvector.NativeEndian == binary.BigEndian {
				zeros = uint64(bits.TrailingZeros32(bitvector.NativeEndian.Uint32([]byte(b.data[endIndex-usedBytes-4 : endIndex-usedBytes]))))
			} else {
				zeros = uint64(bits.LeadingZeros32(bitvector.NativeEndian.Uint32([]byte(b.data[endIndex-usedBytes-4 : endIndex-usedBytes]))))
			}
			trailing += zeros
			usedBytes += 4

			if zeros != 32 {
				return trailing, nil
			}
		}

		// 16-bit trailing
		k := int64((fullBytes - usedBytes) / 2)
		for ; k > 0; k-- {
			zeros := uint64(0)
			if bitvector.NativeEndian == binary.BigEndian {
				zeros = uint64(bits.TrailingZeros16(bitvector.NativeEndian.Uint16([]byte(b.data[endIndex-usedBytes-2 : endIndex-usedBytes]))))
			} else {
				zeros = uint64(bits.LeadingZeros16(bitvector.NativeEndian.Uint16([]byte(b.data[endIndex-usedBytes-2 : endIndex-usedBytes]))))
			}
			trailing += zeros
			usedBytes += 2

			if zeros != 16 {
				return trailing, nil
			}
		}

		// 8-bit trailing
		l := int64(fullBytes - usedBytes)
		for ; l > 0; l-- {
			zeros := uint64(bits.TrailingZeros8(uint8(b.data[endIndex-usedBytes-1])))
			trailing += zeros
			usedBytes += 1

			if zeros != 8 {
				return trailing, nil
			}
		}
	}

	// Count trailing zeros of first byte by itself since this can be skewed
	value = b.data[startIndex]
	if startBit > 0 {
		value &= ((1 << (ByteSize - startBit)) - 1)
	}

	tz := uint64(bits.TrailingZeros8(value))
	if tz > uint64(ByteSize-startBit) {
		tz = uint64(ByteSize - startBit)
	}
	trailing += tz

	return trailing, nil
}

func prevPowOf2(n uint64) uint64 {
	k := uint64(1)
	p := k
	for k < n {
		p = k
		k = k << 1
	}
	return p
}

func (b *Bytevector) uint(offset uint64, width uint8, bit uint8) uint64 {
	var (
		data                        [8]byte
		startIndex, endIndex, value uint64
		value32                     uint32
		value16                     uint16
		startBit, value8            uint8
	)

	startIndex, _ = bits.Div64(0, offset, ByteSize)
	endIndex, _ = bits.Div64(0, (offset + uint64(width) - 1), ByteSize)

	_, rem := bits.Div64(0, offset, ByteSize)
	startBit = uint8(rem)

	size := endIndex - startIndex

	switch size {
	case 7, 6, 5, 4:
		if size == 7 {
			value = binary.BigEndian.Uint64(b.data[startIndex : endIndex+1])
		} else {
			copy(data[:], b.data[startIndex:endIndex+1])
			value = binary.BigEndian.Uint64(data[:])
		}

		if startBit > 0 {
			value &= ((1 << (8*ByteSize - startBit)) - 1)
		}

		value >>= (64 - (uint64(startBit) + uint64(width)))
	case 3, 2:
		if size == 3 {
			value32 = binary.BigEndian.Uint32(b.data[startIndex : endIndex+1])
		} else {
			copy(data[:], b.data[startIndex:endIndex+1])
			value32 = binary.BigEndian.Uint32(data[:4])
		}

		if startBit > 0 {
			value32 &= ((1 << (4*ByteSize - startBit)) - 1)
		}

		value32 >>= (32 - (uint32(startBit) + uint32(width)))

		value = uint64(value32)
	case 1:
		value16 = binary.BigEndian.Uint16(b.data[startIndex : endIndex+1])

		fmt.Printf("BigEndian: %d\n", value16)

		if startBit > 0 {
			value16 &= ((1 << (2*ByteSize - startBit)) - 1)
		}

		fmt.Printf("value16 after startBit: %d\n", value16)

		value16 >>= (16 - (uint16(startBit) + uint16(width)))

		fmt.Printf("value16 after endBit: %d\n", value16)

		value = uint64(value16)
	case 0:
		value8 = b.data[startIndex]

		if startBit > 0 {
			value8 &= ((1 << (ByteSize - startBit)) - 1)
		}

		value8 >>= (8 - (startBit + width))

		value = uint64(value8)
	}

	return value
}

// Uint64 returns a uint64 value obtained from the offset and width specified
func (b *Bytevector) Uint64(offset uint64, width uint8) (uint64, error) {
	if offset+uint64(width) > b.bits {
		return 0, fmt.Errorf("Range exceed the bits in the bitvector")
	}

	if width > 64 {
		return 0, fmt.Errorf("Range cannot exceed 64 bits")
	}

	return b.uint(offset, width, 64), nil
}

// Uint32 returns a uint32 value obtained from the offset and width specified
func (b *Bytevector) Uint32(offset uint64, width uint8) (uint32, error) {
	if offset+uint64(width) > b.bits {
		return 0, fmt.Errorf("Range exceed the bits in the bitvector")
	}

	if width > 32 {
		return 0, fmt.Errorf("Range cannot exceed 32 bits")
	}

	return uint32(b.uint(offset, width, 32)), nil
}

// Uint16 returns a uint16 value obtained from the offset and width specified
func (b *Bytevector) Uint16(offset uint64, width uint8) (uint16, error) {
	if offset+uint64(width) > b.bits {
		return 0, fmt.Errorf("Range exceed the bits in the bitvector")
	}

	if width > 16 {
		return 0, fmt.Errorf("Range cannot exceed 16 bits")
	}

	return uint16(b.uint(offset, width, 16)), nil
}

// Uint8 returns a uint8 value obtained from the offset and width specified
func (b *Bytevector) Uint8(offset uint64, width uint8) (uint8, error) {
	if offset+uint64(width) > b.bits {
		return 0, fmt.Errorf("Range exceed the bits in the bitvector")
	}

	if width > 8 {
		return 0, fmt.Errorf("Range cannot exceed 8 bits")
	}

	return uint8(b.uint(offset, width, 8)), nil
}

func (b *Bytevector) setUint(offset uint64, width uint8, value uint64, bit uint8) {
	var (
		data     [8]byte
		endIndex uint8
		//lastIndex uint8 = 7
	)

	// Left-align value inside the word of size 'bit'
	value <<= (bit - width)

	// Store uint as byte value
	switch bit {
	case 64:
		binary.BigEndian.PutUint64(data[:], value)
	case 32:
		binary.BigEndian.PutUint32(data[:], uint32(value))
	case 16:
		binary.BigEndian.PutUint16(data[:], uint16(value))
	case 8:
		data[0] = uint8(value)
	}

	fmt.Printf("data: %v\n", data)

	endIndex = uint8((width-1)/ByteSize) + 1

	b.setRange(offset, uint64(width), data[:endIndex])
}

// AppendUint64 sets width bits of an uint64 value from the offset given. If the
// offset + width exceeds the Bytevector more space will be dynamically
// allocated
func (b *Bytevector) AppendUint64(width uint8, value uint64) (*Bytevector, error) {
	if uint8(bits.Len64(value)) > width {
		return nil, fmt.Errorf("The value to be set uses more than width bits to be reprented")
	}

	b.setUint(b.bits, width, value, 64)

	return b, nil
}

// AppendUint64 sets width bits of an uint64 value from the offset given. If the
// offset + width exceeds the Bytevector more space will be dynamically
// allocated
func (b *Bytevector) AppendUint32(width uint8, value uint32) (*Bytevector, error) {
	if uint8(bits.Len32(value)) > width {
		return nil, fmt.Errorf("The value to be set uses more than width bits to be reprented")
	}

	b.setUint(b.bits, width, uint64(value), 32)

	return b, nil
}

// AppendUint64 sets width bits of an uint64 value from the offset given. If the
// offset + width exceeds the Bytevector more space will be dynamically
// allocated
func (b *Bytevector) AppendUint16(width uint8, value uint16) (*Bytevector, error) {
	if uint8(bits.Len16(value)) > width {
		return nil, fmt.Errorf("The value to be set uses more than width bits to be reprented")
	}

	b.setUint(b.bits, width, uint64(value), 16)

	return b, nil
}

// AppendUint8 width bits of an uint8 value from the offset given. If the
// offset + width exceeds the Bytevector more space will be dynamically
// allocated
func (b *Bytevector) AppendUint8(width uint8, value uint8) (*Bytevector, error) {
	if uint8(bits.Len8(value)) > width {
		return nil, fmt.Errorf("The value to be set uses more than width bits to be reprented")
	}

	b.setUint(b.bits, width, uint64(value), 8)

	return b, nil
}

// SetUint64 sets width bits of an uint64 value from the offset given. If the
// offset + width exceeds the Bytevector more space will be dynamically
// allocated
func (b *Bytevector) SetUint64(offset uint64, width uint8, value uint64) (*Bytevector, error) {
	if offset >= b.bits {
		return nil, fmt.Errorf("The offset cannot exceed the capacity of the bitvector further than the next bit")
	}

	if uint8(bits.Len64(value)) > width {
		return nil, fmt.Errorf("The value to be set uses more than width bits to be reprented")
	}

	b.setUint(offset, width, value, 64)

	return b, nil
}

// SetUint64 sets width bits of an uint64 value from the offset given. If the
// offset + width exceeds the Bytevector more space will be dynamically
// allocated
func (b *Bytevector) SetUint32(offset uint64, width uint8, value uint32) (*Bytevector, error) {
	if offset >= b.bits {
		return nil, fmt.Errorf("The offset cannot exceed the capacity of the bitvector further than the next bit")
	}

	if uint8(bits.Len32(value)) > width {
		return nil, fmt.Errorf("The value to be set uses more than width bits to be reprented")
	}

	b.setUint(offset, width, uint64(value), 32)

	return b, nil
}

// SetUint64 sets width bits of an uint64 value from the offset given. If the
// offset + width exceeds the Bytevector more space will be dynamically
// allocated
func (b *Bytevector) SetUint16(offset uint64, width uint8, value uint16) (*Bytevector, error) {
	if offset >= b.bits {
		return nil, fmt.Errorf("The offset cannot exceed the capacity of the bitvector further than the next bit")
	}

	if uint8(bits.Len16(value)) > width {
		return nil, fmt.Errorf("The value to be set uses more than width bits to be reprented")
	}

	fmt.Println("SETTING UINT16")

	b.setUint(offset, width, uint64(value), 16)

	return b, nil
}

// SetUint68sets width bits of an uint8 value from the offset given. If the
// offset + width exceeds the Bytevector more space will be dynamically
// allocated
func (b *Bytevector) SetUint8(offset uint64, width uint8, value uint8) (*Bytevector, error) {
	if offset >= b.bits {
		return nil, fmt.Errorf("The offset cannot exceed the capacity of the bitvector further than the next bit")
	}

	if uint8(bits.Len8(value)) > width {
		return nil, fmt.Errorf("The value to be set uses more than width bits to be reprented")
	}

	b.setUint(offset, width, uint64(value), 8)

	return b, nil
}

// Range returns a new bitvector of containing the specified range of the
// current bitvector
func (b *Bytevector) Range(offset uint64, width uint64) (*Bytevector, error) {
	var (
		v                         *Bytevector
		startIndex, endIndex, rem uint64
		startBit                  uint8
		value                     uint16
	)

	if offset+width > b.bits {
		return nil, fmt.Errorf("Range exceed the bits in the bitvector")
	}

	v = New(width)

	if endIndex-startIndex+1 > uint64(cap(b.data)) {
		v.data = make([]byte, endIndex-startIndex+1)
	}

	startIndex = offset / uint64(ByteSize)
	endIndex = (offset + width - 1) / ByteSize

	_, rem = bits.Div64(0, offset, ByteSize)
	startBit = uint8(rem)

	copy(v.data, b.data[startIndex:endIndex])

	v.data[0] = (v.data[0] << int(startBit))

	// TODO: do rotation in larger steps
	for i := uint64(1); i < width/uint64(ByteSize); i++ {
		value = (uint16(v.data[i]) << int(startBit))
		v.data[i-1] |= byte((value >> 8))
		v.data[i] = byte(value & 0xFF)
	}

	return v, nil
}

func (b *Bytevector) setRange(offset uint64, width uint64, data []byte) (*Bytevector, error) {
	fmt.Printf("width: %v\n", width)
	fmt.Printf("DATA: %v\n", data)
	var (
		startIndex, endIndex, capacity, val, rem, bytes uint64
		val32                                           uint32
		val16                                           uint16
		lastByte, firstByte, startBit, endBit           uint8
	)

	startIndex = offset / uint64(ByteSize)
	endIndex = (offset + width - 1) / ByteSize
	bytes = endIndex - startIndex + 1

	_, rem = bits.Div64(0, offset, ByteSize)
	startBit = uint8(rem)

	_, rem = bits.Div64(0, width+uint64(startBit), ByteSize)
	endBit = uint8(rem)

	fmt.Printf("startBit: %v\n", startBit)
	fmt.Printf("endBit: %v\n", endBit)

	capacity = uint64(cap(b.data) * 8)

	// We need to do bit manipulation in order to fit the data supplied
	// into the current bitvector since the startbit is not at the start
	// of a byte. We'll do it in steps of 64, 32, 16 and finally 8 bit to
	// maximize performance.
	if startBit > 0 {
		// Handle case where data to be stored reach over more bytes than used
		// to represent it
		if bytes > uint64(len(data)) {
			data = append(data, 0)
		}

		fmt.Printf("Bytes: %d\n", bytes)

		// 64-bit steps
		currentBits := uint64(0)
		if bits.UintSize == 64 {
			for i := 0; currentBits+8*ByteSize < bytes*ByteSize; i += 1 {
				// Store last byte, since data in this byte is getting erased in
				// the shift below
				lastByte = (data[i*8+7] << int(ByteSize-startBit))

				// Shift value and put it back
				val = binary.BigEndian.Uint64(data[i*8:i*8+8]) >> startBit
				binary.BigEndian.PutUint64(data[i*8:i*8+8], val)

				if currentBits > 0 {
					data[i*8] += firstByte
				}

				firstByte = lastByte
				currentBits += 8 * ByteSize
			}
		}

		// 32-bit steps
		for i := uint64(0); currentBits+4*ByteSize <= bytes*ByteSize; i += 1 {
			// Store last byte, since data in this byte is getting erased in
			// the shift below
			lastByte = (data[currentBits/8+i*4+3] << (ByteSize - startBit))

			// Shift value and put it back
			val32 = binary.BigEndian.Uint32(data[currentBits/8+i*4:currentBits/8+i*4+4]) >> startBit
			binary.BigEndian.PutUint32(data[currentBits/8+i*4:currentBits/8+i*4+4], val32)

			if currentBits > 0 {
				data[currentBits/8+i*4] += firstByte
			}

			firstByte = lastByte
			currentBits += 4 * ByteSize
		}

		fmt.Printf("data: %08b\n", data)

		// 16-bit steps
		for i := uint64(0); currentBits+2*ByteSize <= bytes*ByteSize; i += 1 {
			fmt.Printf("16-bit step\n")
			// Store last byte, since data in this byte is getting erased in
			// the shift below
			fmt.Printf("lastByte: %d\n", data[currentBits/8+i*2+1])

			lastByte = (data[currentBits/8+i*2+1] << (ByteSize - startBit))

			fmt.Printf("lastByte after: %d\n", lastByte)

			// Shift value and put it back
			fmt.Printf("before: %08b\n", data[currentBits/8+i*2:currentBits/8+i*2+2])
			val16 = binary.BigEndian.Uint16(data[currentBits/8+i*2 : currentBits/8+i*2+2])
			val16 >>= startBit
			binary.BigEndian.PutUint16(data[currentBits/8+i*2:currentBits/8+i*2+2], val16)
			fmt.Printf("after: %08b\n", data[currentBits/8+i*2:currentBits/8+i*2+2])

			if currentBits > 0 {
				data[currentBits/8+i*2] += firstByte
			}

			firstByte = lastByte
			currentBits += 2 * ByteSize
		}

		// byte steps
		for i := uint64(0); currentBits+ByteSize <= bytes*ByteSize; i += 1 {
			fmt.Printf("8-bit step\n")

			// Store last byte, since data in this byte is getting erased in
			// the shift below
			lastByte = (data[currentBits/8+i] << (ByteSize - startBit))

			// Shift value and put it back
			data[currentBits/8+i] = data[currentBits/8+i] >> startBit

			if currentBits > 0 {
				data[currentBits/8+i] += firstByte
			}

			firstByte = lastByte
			currentBits += ByteSize
		}
	}

	// Handle case where bitvector is to be extended
	if offset+width > capacity {
		// If the mutation happens in the same byte append this data, since the
		// previous conditions ensures that offset >= capacity
		if startIndex == endIndex {
			b.data = append(b.data, data[0])
			return b, nil
		}

		j := startIndex
		i := 0

		// If the data is skewed add the first byte
		if startBit > 0 && j < capacity/ByteSize {
			b.data[j] &= ^((1 << (ByteSize - startBit)) - 1)
			b.data[j] += data[0]
			j++
			i++
		}

		if j < capacity/ByteSize {
			copy(b.data[j:], data[i:capacity/ByteSize-j])
		}

		b.data = append(b.data, data[capacity/ByteSize-j:]...)
		b.bits += width
		return b, nil
	}

	// Update the existing bitvector

	// Solve 1 byte operations by it self
	if startIndex == endIndex {
		if startBit > 0 && endBit > 0 {
			b.data[startIndex] &= ^(1 << (ByteSize - startBit)) | ((1 << (ByteSize - endBit)) - 1)
		} else if startBit > 0 {
			b.data[startIndex] &= ^(1 << (ByteSize - startBit))
		} else if endBit > 0 {
			b.data[startIndex] &= (1 << (ByteSize - endBit)) - 1
		} else {
			b.data[startIndex] = 0
		}
		b.data[startIndex] += data[0]
		return b, nil
	}

	fmt.Printf("DATA to set: %08b\n", data)

	// If the data is skewed add the first byte
	if startBit > 0 {
		b.data[startIndex] &= ^((1 << (ByteSize - startBit)) - 1)
		b.data[startIndex] += data[0]
	} else {
		b.data[startIndex] = data[0]
	}

	if bytes > 2 {
		copy(b.data[startIndex+1:endIndex], data[1:endIndex-startIndex])
	}

	// If end data is skewed set the bits of last byte
	if endBit > 0 {
		b.data[endIndex] &= ((1 << (ByteSize - endBit)) - 1)
		b.data[endIndex] += data[endIndex-startIndex]
	} else {
		b.data[endIndex] = data[endIndex-startIndex]
	}

	b.bits += width

	return b, nil
}

// SetRange sets a given range of the bitvector and dynamically extends it if
// neccessary. The precondition is that if width does not fit the byte slice
// perfectly the bits in the byte not fittet must be places from left to right.
func (b *Bytevector) SetRange(offset uint64, width uint64, data []byte) (*Bytevector, error) {
	if width <= uint64(len(data)*8-8) {
		return nil, fmt.Errorf("The width provided uses less bytes")
	}

	if width > uint64(len(data)*8) {
		return nil, fmt.Errorf("The width provided is longer than the data")
	}

	if offset > uint64(cap(b.data)*8) {
		return nil, fmt.Errorf("The offset provided is beyond the capacity of the data")
	}

	b.setRange(offset, width, data)

	return b, nil
}

// String returns a string of 0's and 1's representing the binary
// representation of the bitvector
func (b *Bytevector) String() string {
	str := ""

	_, endBit := bits.Div64(0, b.bits, ByteSize)
	for idx, bt := range b.data {
		if endBit != 0 && len(b.data)-1 == idx {
			bit := strconv.FormatUint(endBit, 10)
			str += fmt.Sprintf("%0"+bit+"b ", bt)
		} else {
			str += fmt.Sprintf("%08b ", bt)
		}
	}

	return strings.TrimSuffix(str, " ")
}

// Bits return the amount of bits used by the bitvector
func (b *Bytevector) Bits() uint64 {
	return b.bits
}

// Space return the amount of bytes used by the bitvector
func (b *Bytevector) Space() uint64 {
	return uint64(unsafe.Sizeof(*b)) + uint64(cap(b.data))
}
