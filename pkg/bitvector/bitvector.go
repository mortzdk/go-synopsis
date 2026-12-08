//
// bitvector.go
// Copyright (C) 2017 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package bitvector provides interfaces and implementations for bit-level
// operations and data structures.
package bitvector

import (
	"encoding/binary"
	"unsafe"
)

var (
	// NativeEndian indicates the byte order of the current machine.
	NativeEndian binary.ByteOrder
)

func init() {
	buf := [2]byte{}
	*(*uint16)(unsafe.Pointer(&buf[0])) = uint16(0xABCD)

	switch buf[0] {
	case 0xAB:
		NativeEndian = binary.BigEndian
	case 0xCD:
		NativeEndian = binary.LittleEndian
	default:
		panic("Could not determine native endianness.")
	}
}

// Bitvector defines the common interface for bit-oriented data structures.
// It supports bit-level access (Read/Write) and bulk population counting.
type Bitvector interface {
	// Uint8 reads length bits starting at bit offset and returns them as a uint8.
	Uint8(offset, length uint64) (uint8, error)
	// SetUint8 writes length bits starting at bit offset from a uint8 value.
	SetUint8(offset, length uint64, val uint8) (Bitvector, error)

	// Uint16 reads length bits starting at bit offset and returns them as a uint16.
	Uint16(offset, length uint64) (uint16, error)
	// SetUint16 writes length bits starting at bit offset from a uint16 value.
	SetUint16(offset, length uint64, val uint16) (Bitvector, error)

	// Uint32 reads length bits starting at bit offset and returns them as a uint32.
	Uint32(offset, length uint64) (uint32, error)
	// SetUint32 writes length bits starting at bit offset from a uint32 value.
	SetUint32(offset, length uint64, val uint32) (Bitvector, error)

	// Uint64 reads length bits starting at bit offset and returns them as a uint64.
	Uint64(offset, length uint64) (uint64, error)
	// SetUint64 writes length bits starting at bit offset from a uint64 value.
	SetUint64(offset, length uint64, val uint64) (Bitvector, error)

	// Bits returns the total number of bits in the vector.
	Bits() uint64
	// Bytes returns the total number of bytes in the vector.
	Bytes() uint64

	// OnesInRange counts the amount of ones in the range from offset and width
	// bits forward in the bitvector
	OnesInRange(offset uint64, width uint64) (uint64, error)

	// LeadingZerosInRange returns the amount of leading zeros in the range
	LeadingZerosInRange(offset uint64, width uint64) (uint64, error)

	// TrailingZerosInRange returns the amount of trailing zeros in the range
	TrailingZerosInRange(offset uint64, width uint64) (uint64, error)

	// String returns the string representation of the bitvector
	String() string

	// Space returns the memory usage of the data structure in bytes.
	Space() uint64

	// SetRange sets a given range of the bitvector and dynamically extends it if
	// neccessary
	SetRange(offset uint64, width uint64, data []byte) (Bitvector, error)

	// Union computes the bitwise OR of this bitvector and another, returning a new Bitvector.
	Union(other Bitvector) (Bitvector, error)

	// Intersection computes the bitwise AND of this bitvector and another, returning a new Bitvector.
	Intersection(other Bitvector) (Bitvector, error)
}

// Rank defines a data structure that answers rank queries on a bitvector.
//
// Every implementation in pkg/bitvector/rank is built once, at construction
// time, from a backing Bitvector: some (e.g. rank9) precompute auxiliary
// block/superblock counts from the bitvector's bits at that moment and
// combine them with live reads from the same bitvector on each Rank() call;
// others snapshot it more fully. In both cases the backing bitvector must
// not be mutated after the Rank index is built over it. A later write
// leaves any precomputed counts stale relative to the new bits, silently
// producing wrong Rank() results rather than an error - there is no
// detection mechanism, since the index holds no version/generation counter
// on the bitvector to check against. This is sharper than it sounds: several
// Bitvector methods (SetRange, SetUint8/16/32/64) return a Bitvector because
// a growable implementation may need to reallocate and hand back a new
// value; if the caller reassigns that return value to its own variable
// instead of mutating in place, the Rank index's captured reference is left
// querying the old, now permanently detached instance, not merely stale
// data. Build the Rank index only after the bitvector reaches its final
// content, and never hand the same backing bitvector to a Rank index and
// then go on mutating it through another reference.
type Rank interface {
	// Rank returns the number of 1s in the bitvector up to (but not including) index i.
	Rank(i uint64) uint64
	// Space returns the extra memory in bytes allocated by the rank structure.
	Space() uint64
}

// Select defines an interface for data structures that support efficient
// selection of the i-th set bit in a bitvector.
//
// The same backing-bitvector caveat documented on Rank applies here: build a
// Select index only once its backing Bitvector has reached its final
// content, and never mutate that bitvector (directly, or through a
// SetRange/SetUint* call whose returned, possibly-reallocated Bitvector is
// assigned elsewhere) afterward.
type Select interface {
	// Select returns the position of the i-th set bit (1-based index).
	// Returns 0 if the i-th bit does not exist.
	Select(i uint64) uint64

	// Space returns the memory usage of the index in bytes.
	Space() uint64
}
