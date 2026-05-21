//
// bitvector.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.dk>
//
// An interface used to define methods of a bitvector/bitset.
//
// Distributed under terms of the MIT license.
//

// Package bitvector provides interfaces and types for a bitvector
package bitvector

import (
	"encoding/binary"
	"unsafe"
)

var (
	NativeEndian binary.ByteOrder
)

func init() {
	buf := [2]byte{}
	*(*uint16)(unsafe.Pointer(&buf[0])) = uint16(0xABCD)

	switch buf {
	case [2]byte{0xCD, 0xAB}:
		NativeEndian = binary.LittleEndian
	case [2]byte{0xAB, 0xCD}:
		NativeEndian = binary.BigEndian
	default:
		panic("Could not determine native endianness.")
	}
}

// Bitvector is the common interface implemented by all implementations of a
// bitvector
type Bitvector interface {
	// Returns the amount of ones in the given range of the bitvector
	OnesInRange(offset uint64, width uint64) (uint64, error)

	// Returns the amount of zeros in the given range of the bitvector
	ZerosInRange(offset uint64, width uint64) (uint64, error)

	// Returns the amount of leading zeros in the give range of the bitvector
	LeadingZerosInRange(offset uint64, width uint64) (uint64, error)

	// Returns the amount of trailing zeros in the give range of the bitvector
	TrailingZerosInRange(offset uint64, width uint64) (uint64, error)

	// Reads an uint64 from the given range
	Uint64(offset uint64, width uint64) (uint64, error)

	// Reads an uint64 from the given range
	Uint32(offset uint64, width uint64) (uint32, error)

	// Reads an uint64 from the given range
	Uint16(offset uint64, width uint64) (uint16, error)

	// Reads an uint64 from the given range
	Uint8(offset uint64, width uint64) (uint8, error)

	// Sets an uint64 from the given range with the specified width
	SetUint64(offset uint64, width uint64, value uint64) (Bitvector, error)

	// Sets an uint32 from the given range with the specified width
	SetUint32(offset uint64, width uint64, value uint32) (Bitvector, error)

	// Sets an uint16 from the given range with the specified width
	SetUint16(offset uint64, width uint64, value uint16) (Bitvector, error)

	// Sets an uint8 from the given range with the specified width
	SetUint8(offset uint64, width uint64, value uint8) (Bitvector, error)

	// Fetches a given range of the bitvector and returns it as a new bitvector
	// instance
	Range(offset uint64, width uint64) (Bitvector, error)

	// Sets a given range of the bitvector and dynamically extends it if
	// neccessary
	SetRange(offset uint64, width uint64, data []byte) (Bitvector, error)

	// Return the amount if bits in use in the bitvector
	Bits() uint64

	// Returns the string representation of the bitvector (0's and 1's)
	String() string

	// Bytes used in structure
	Space() uint64
}

// Factory defines a function that returns a Bitvector implementation
type Factory func() Bitvector
