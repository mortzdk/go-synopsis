//
// bytevector_test.go
// Copyright (C) 2022 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package bytevector

import (
	"encoding/binary"
	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"math/bits"
	"testing"
)

func TestBytevectorNew(t *testing.T) {
	q := New(8)
	if cap(q.data) != 1 {
		t.Errorf("Bytevector: expected capacity of 1, got %d", cap(q.data))
	}

	q = New(65)
	if cap(q.data) != 9 {
		t.Errorf("Bytevector: expected capacity of 9, got %d", cap(q.data))
	}
}

func TestBytevectorBits(t *testing.T) {
	q := New(63)
	if q.Bits() != 63 {
		t.Errorf("Bytevector: expected 63 bits, got %d", q.Bits())
	}
}

func TestBytevectorOnesInRange(t *testing.T) {
	q := New(128)
	val := (uint64(1) << 60) - 1
	_, err := q.SetUint64(10, 60, val)
	if err != nil {
		t.Fatalf("SetUint64 failed: %v", err)
	}

	ones, _ := q.OnesInRange(10, 60)
	if ones != 60 {
		t.Errorf("Bytevector: expected 60 ones, got %d", ones)
	}
}

func TestBytevectorLeadingZerosInRange(t *testing.T) {
	q := New(128)
	q.SetUint64(10, 10, 0x3FF)

	lz, _ := q.LeadingZerosInRange(0, 128)
	if lz != 10 {
		t.Errorf("Bytevector: expected 10 leading zeros, got %d", lz)
	}
}

func TestBytevectorTrailingZerosInRange(t *testing.T) {
	q := New(128)
	q.SetUint64(100, 10, 0x3FF)

	tz, _ := q.TrailingZerosInRange(0, 128)
	if tz != 18 {
		t.Errorf("Bytevector: expected 18 trailing zeros, got %d", tz)
	}
}

func TestBytevectorUint(t *testing.T) {
	q := New(128)
	val := uint64(0xDEADBEEFCAFEBABE)
	q.SetUint64(10, 64, val)

	read, _ := q.Uint64(10, 64)
	if read != val {
		t.Errorf("Bytevector: expected 0x%X, got 0x%X", val, read)
	}

	read32, _ := q.Uint32(10, 32)
	var expected uint32
	if bitvector.NativeEndian == binary.BigEndian {
		expected = uint32(val >> 32)
	} else {
		expected = uint32(val)
	}
	if read32 != expected {
		t.Errorf("Bytevector: expected 0x%X, got 0x%X", expected, read32)
	}
}

func TestBytevectorSetRange(t *testing.T) {
	q := New(64)
	data := []byte{0xDE, 0xAD, 0xBE, 0xEF}
	q.SetRange(10, 32, data)

	val, _ := q.Uint32(10, 32)
	var expected uint32
	if bitvector.NativeEndian == binary.BigEndian {
		expected = 0xDEADBEEF
	} else {
		expected = 0xEFBEADDE
	}
	if val != expected {
		t.Errorf("Bytevector: expected 0x%X, got 0x%X", expected, val)
	}
}

func TestBytevectorString(t *testing.T) {
	q := New(10)
	q.SetUint64(0, 10, 0x3FF)
	s := q.String()
	expected := "11111111 11"
	if s != expected {
		t.Errorf("Bytevector: expected %s, got %s", expected, s)
	}
}

func TestBytevectorSkewed(t *testing.T) {
	q := New(256)
	val := uint64(0xAAAAAAAAAAAAAAAA)

	for offset := uint64(0); offset < 64; offset++ {
		// Reset
		for i := range q.data {
			q.data[i] = 0
		}

		_, err := q.SetUint64(offset, 64, val)
		if err != nil {
			t.Fatalf("Offset %d: SetUint64 failed: %v", offset, err)
		}

		read, err := q.Uint64(offset, 64)
		if err != nil {
			t.Fatalf("Offset %d: Uint64 failed: %v", offset, err)
		}
		if read != val {
			t.Errorf("Offset %d: expected 0x%X, got 0x%X", offset, val, read)
		}
	}
}

func TestBytevectorBoundaryCross(t *testing.T) {
	q := New(256)
	val := uint64(0x1234567890ABCDEF)
	q.SetUint64(32, 64, val)

	read, _ := q.Uint64(32, 64)
	if read != val {
		t.Errorf("Boundary cross: expected 0x%X, got 0x%X", val, read)
	}

	ones, _ := q.OnesInRange(32, 64)
	expectedOnes := uint64(bits.OnesCount64(val))
	if ones != expectedOnes {
		t.Errorf("Boundary cross OnesInRange: expected %d, got %d", expectedOnes, ones)
	}
}

func TestBytevectorEmptyRange(t *testing.T) {
	q := New(64)
	ones, _ := q.OnesInRange(10, 0)
	if ones != 0 {
		t.Errorf("Empty range: expected 0 ones, got %d", ones)
	}

	lz, _ := q.LeadingZerosInRange(10, 0)
	if lz != 0 {
		t.Errorf("Empty range: expected 0 leading zeros, got %d", lz)
	}
}

func TestBytevectorErrors(t *testing.T) {
	q := New(64)

	// Out of bounds
	if _, err := q.Uint8(60, 5); err == nil {
		t.Error("Uint8: expected error for out of bounds")
	}
	if _, err := q.SetUint8(60, 5, 0); err == nil {
		t.Error("SetUint8: expected error for out of bounds")
	}
	if _, err := q.Uint64(60, 5); err == nil {
		t.Error("Uint64: expected error for out of bounds")
	}
	if _, err := q.SetUint64(60, 5, 0); err == nil {
		t.Error("SetUint64: expected error for out of bounds")
	}
	if _, err := q.OnesInRange(60, 5); err == nil {
		t.Error("OnesInRange: expected error for out of bounds")
	}
	if _, err := q.LeadingZerosInRange(60, 5); err == nil {
		t.Error("LeadingZerosInRange: expected error for out of bounds")
	}
	if _, err := q.TrailingZerosInRange(60, 5); err == nil {
		t.Error("TrailingZerosInRange: expected error for out of bounds")
	}

	// Invalid length
	if _, err := q.Uint8(0, 9); err == nil {
		t.Error("Uint8: expected error for length > 8")
	}
	if _, err := q.SetUint8(0, 9, 0); err == nil {
		t.Error("SetUint8: expected error for length > 8")
	}
	if _, err := q.Uint16(0, 17); err == nil {
		t.Error("Uint16: expected error for length > 16")
	}
	if _, err := q.SetUint16(0, 17, 0); err == nil {
		t.Error("SetUint16: expected error for length > 16")
	}
	if _, err := q.Uint32(0, 33); err == nil {
		t.Error("Uint32: expected error for length > 32")
	}
	if _, err := q.SetUint32(0, 33, 0); err == nil {
		t.Error("SetUint32: expected error for length > 32")
	}
	if _, err := q.Uint64(0, 65); err == nil {
		t.Error("Uint64: expected error for length > 64")
	}
	if _, err := q.SetUint64(0, 65, 0); err == nil {
		t.Error("SetUint64: expected error for length > 64")
	}

	// SetRange errors
	if _, err := q.SetRange(0, 8, []byte{0, 0}); err == nil {
		t.Error("SetRange: expected error for too much data")
	}
	if _, err := q.SetRange(0, 17, []byte{0, 0}); err == nil {
		t.Error("SetRange: expected error for too little data")
	}
}

func TestBytevectorMethods(t *testing.T) {
	q := New(64)
	q.SetUint16(0, 16, 0xABCD)
	val16, _ := q.Uint16(0, 16)
	if val16 != 0xABCD {
		t.Errorf("Uint16: expected 0xABCD, got 0x%X", val16)
	}

	q.SetUint32(16, 32, 0xDEADBEEF)
	val32, _ := q.Uint32(16, 32)
	if val32 != 0xDEADBEEF {
		t.Errorf("Uint32: expected 0xDEADBEEF, got 0x%X", val32)
	}

	q.SetUint8(48, 8, 0xFF)
	val8, _ := q.Uint8(48, 8)
	if val8 != 0xFF {
		t.Errorf("Uint8: expected 0xFF, got 0x%X", val8)
	}

	if q.Bytes() != 8 {
		t.Errorf("Bytes: expected 8, got %d", q.Bytes())
	}

	if q.Space() == 0 {
		t.Error("Space: expected non-zero")
	}

	q.Reset()
	ones, _ := q.OnesInRange(0, 64)
	if ones != 0 {
		t.Errorf("Reset: expected 0 ones, got %d", ones)
	}
}

func TestBytevectorUnionIntersection(t *testing.T) {
	bv1 := New(10)
	bv2 := New(10)

	bv1.SetUint8(1, 1, 1)
	bv1.SetUint8(3, 1, 1)

	bv2.SetUint8(3, 1, 1)
	bv2.SetUint8(5, 1, 1)

	// Union
	u, err := bv1.Union(bv2)
	if err != nil {
		t.Fatalf("Union failed: %v", err)
	}
	if u.Bits() != 10 {
		t.Errorf("Union Bits: expected 10, got %d", u.Bits())
	}
	// Expected bits set: 1, 3, 5
	for _, idx := range []uint64{1, 3, 5} {
		val, _ := u.Uint8(idx, 1)
		if val != 1 {
			t.Errorf("Union: expected bit %d to be set", idx)
		}
	}
	val0, _ := u.Uint8(0, 1)
	val2, _ := u.Uint8(2, 1)
	if val0 != 0 || val2 != 0 {
		t.Error("Union: unexpected bit set")
	}

	// Intersection
	intersect, err := bv1.Intersection(bv2)
	if err != nil {
		t.Fatalf("Intersection failed: %v", err)
	}
	// Expected bits set: 3
	val3, _ := intersect.Uint8(3, 1)
	if val3 != 1 {
		t.Error("Intersection: expected bit 3 to be set")
	}
	ones, _ := intersect.OnesInRange(0, 10)
	if ones != 1 {
		t.Errorf("Intersection: expected 1 bit set, got %d", ones)
	}

	// Test size mismatch error
	bv3 := New(11)
	if _, err := bv1.Union(bv3); err == nil {
		t.Error("Union: expected error for size mismatch")
	}
	if _, err := bv1.Intersection(bv3); err == nil {
		t.Error("Intersection: expected error for size mismatch")
	}
}
