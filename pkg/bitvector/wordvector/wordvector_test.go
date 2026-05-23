//
// wordvector_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package wordvector

import (
	"encoding/binary"
	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"math/bits"
	"testing"
)

func TestWordvectorNew(t *testing.T) {
	q := New(64)

	if cap(q.data) != 1 {
		t.Errorf("Wordvector: expected capacity of 1, got %d", cap(q.data))
	}

	q = New(65)
	if cap(q.data) != 2 {
		t.Errorf("Wordvector: expected capacity of 2, got %d", cap(q.data))
	}

	q = New(128)
	if cap(q.data) != 2 {
		t.Errorf("Wordvector: expected capacity of 2, got %d", cap(q.data))
	}
}

func TestWordvectorBits(t *testing.T) {
	q := New(63)
	if q.Bits() != 63 {
		t.Errorf("Wordvector: expected 63 bits, got %d", q.Bits())
	}

	q = New(129)
	if q.Bits() != 129 {
		t.Errorf("Wordvector: expected 129 bits, got %d", q.Bits())
	}
}

func TestWordvectorOnesInRange(t *testing.T) {
	q := New(128)
	val := (uint64(1) << 60) - 1
	_, err := q.SetUint64(10, 60, val)
	if err != nil {
		t.Fatalf("SetUint64 failed: %v", err)
	}

	ones, _ := q.OnesInRange(10, 60)
	if ones != 60 {
		t.Errorf("Wordvector: expected 60 ones, got %d", ones)
	}

	ones, _ = q.OnesInRange(0, 128)
	if ones != 60 {
		t.Errorf("Wordvector: expected 60 ones in total range, got %d", ones)
	}

	ones, _ = q.OnesInRange(5, 10) // Bits 5 to 14. Overlaps with 10..14 (5 bits)
	if ones != 5 {
		t.Errorf("Wordvector: expected 5 ones in overlapping range, got %d", ones)
	}
}

func TestWordvectorLeadingZerosInRange(t *testing.T) {
	q := New(128)
	q.SetUint64(10, 10, 0x3FF) // Bits 10..19 are all ones

	lz, _ := q.LeadingZerosInRange(0, 128)
	if lz != 10 {
		t.Errorf("Wordvector: expected 10 leading zeros, got %d", lz)
	}

	lz, _ = q.LeadingZerosInRange(10, 10)
	if lz != 0 {
		t.Errorf("Wordvector: expected 0 leading zeros starting at bit 10, got %d", lz)
	}

	lz, _ = q.LeadingZerosInRange(15, 10) // Bits 15..24. 15..19 are ones, 20..24 are zeros.
	if lz != 0 {
		t.Errorf("Wordvector: expected 0 leading zeros starting at bit 15, got %d", lz)
	}

	q2 := New(128)
	lz, _ = q2.LeadingZerosInRange(0, 128)
	if lz != 128 {
		t.Errorf("Wordvector: expected 128 leading zeros for empty vector, got %d", lz)
	}
}

func TestWordvectorTrailingZerosInRange(t *testing.T) {
	q := New(128)
	// Bits 100..109 are ones. Total bits 128.
	q.SetUint64(100, 10, 0x3FF)

	tz, _ := q.TrailingZerosInRange(0, 128)
	// Bits 110..127 are zeros (18 bits)
	if tz != 18 {
		t.Errorf("Wordvector: expected 18 trailing zeros, got %d", tz)
	}

	tz, _ = q.TrailingZerosInRange(100, 10)
	if tz != 0 {
		t.Errorf("Wordvector: expected 0 trailing zeros for range [100, 110), got %d", tz)
	}
}

func TestWordvectorUint(t *testing.T) {
	q := New(128)
	val := uint64(0xDEADBEEFCAFEBABE)
	q.SetUint64(10, 64, val)

	read, _ := q.Uint64(10, 64)
	if read != val {
		t.Errorf("Wordvector: expected 0x%X, got 0x%X", val, read)
	}

	read32, _ := q.Uint32(10, 32)
	var expected uint32
	if bitvector.NativeEndian == binary.BigEndian {
		expected = uint32(val >> 32)
	} else {
		expected = uint32(val)
	}
	if read32 != expected {
		t.Errorf("Wordvector: expected 0x%X, got 0x%X", expected, read32)
	}
}

func TestWordvectorRange(t *testing.T) {
	q := New(128)
	q.SetUint64(10, 64, 0xDEADBEEFCAFEBABE)

	r, _ := q.Range(10, 64)
	if r.Bits() != 64 {
		t.Errorf("Wordvector: expected range of 64 bits, got %d", r.Bits())
	}

	val, _ := r.Uint64(0, 64)
	if val != 0xDEADBEEFCAFEBABE {
		t.Errorf("Wordvector: expected 0xDEADBEEFCAFEBABE, got 0x%X", val)
	}
}

func TestWordvectorSetRange(t *testing.T) {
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
		t.Errorf("Wordvector: expected 0x%X, got 0x%X", expected, val)
	}
}

func TestWordvectorString(t *testing.T) {
	q := New(10)
	q.SetUint64(0, 10, 0x3FF)
	s := q.String()
	expected := "1111111111"
	if s != expected {
		t.Errorf("Wordvector: expected %s, got %s", expected, s)
	}
}

func TestWordvectorSkewed(t *testing.T) {
	// Test setting and reading at every bit offset to catch alignment issues
	q := New(256)
	val := uint64(0xAAAAAAAAAAAAAAAA)

	for offset := uint64(0); offset < 64; offset++ {
		q.SetUint64(0, 256, 0) // Reset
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

func TestWordvectorBoundaryCross(t *testing.T) {
	// Test operations that cross WordSize (64) boundaries
	q := New(256)

	// Set 64 bits across the boundary of Word 0 and Word 1
	// Bit 32 to 95
	val := uint64(0x1234567890ABCDEF)
	q.SetUint64(32, 64, val)

	read, _ := q.Uint64(32, 64)
	if read != val {
		t.Errorf("Boundary cross: expected 0x%X, got 0x%X", val, read)
	}

	// Test OnesInRange across boundary
	ones, _ := q.OnesInRange(32, 64)
	expectedOnes := uint64(bits.OnesCount64(val))
	if ones != expectedOnes {
		t.Errorf("Boundary cross OnesInRange: expected %d, got %d", expectedOnes, ones)
	}
}

func TestWordvectorEmptyRange(t *testing.T) {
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

func TestWordvectorErrors(t *testing.T) {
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

	// Value uses more than width
	if _, err := q.SetUint64(0, 4, 0x1F); err == nil {
		t.Error("SetUint64: expected error for value > width")
	}

	// SetRange errors
	if _, err := q.SetRange(0, 8, []byte{0, 0}); err == nil {
		t.Error("SetRange: expected error for too much data")
	}
	if _, err := q.SetRange(0, 17, []byte{0, 0}); err == nil {
		t.Error("SetRange: expected error for too little data")
	}
}

func TestWordvectorMethods(t *testing.T) {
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

	zeros, _ := q.ZerosInRange(0, 64)
	if zeros != 22 { // 64 - (OnesCount16(0xABCD)=10 + OnesCount32(0xDEADBEEF)=24 + OnesCount8(0xFF)=8) = 64 - 42 = 22
		t.Errorf("ZerosInRange: expected 22, got %d", zeros)
	}
}

func TestWordvectorData(t *testing.T) {
	q := New(64)
	data := q.Data()
	if len(data) != 1 {
		t.Errorf("Data: expected length 1, got %d", len(data))
	}
}

func TestWordvectorRangeComplex(t *testing.T) {
	q := New(256)
	q.SetUint64(10, 64, 0x1234567890ABCDEF)

	// Unaligned range
	r, _ := q.Range(10, 32)
	val, _ := r.Uint32(0, 32)
	var expected uint32
	if bitvector.NativeEndian == binary.BigEndian {
		expected = 0x12345678
	} else {
		expected = 0x90ABCDEF
	}
	if val != expected {
		t.Errorf("Range unaligned: expected 0x%X, got 0x%X", expected, val)
	}
}

func TestWordvectorSetRangeComplex(t *testing.T) {
	q := New(64)
	data := []byte{0xAA, 0xBB}

	// Skewed set
	q.SetRange(10, 16, data)
	val, _ := q.Uint16(10, 16)
	var expected uint16
	if bitvector.NativeEndian == binary.BigEndian {
		expected = 0xAABB
	} else {
		expected = 0xBBAA
	}
	if val != expected {
		t.Errorf("SetRange skewed: expected 0x%X, got 0x%X", expected, val)
	}

	// Dynamic extend
	q2 := New(10)
	q2.SetRange(20, 16, data)
	if q2.Bits() != 36 {
		t.Errorf("SetRange extend: expected 36 bits, got %d", q2.Bits())
	}

	// Error cases
	if _, err := q.SetRange(0, 7, data); err == nil {
		t.Error("SetRange: expected error for less bytes than width")
	}
}

func TestWordvectorZerosInRange(t *testing.T) {
	q := New(64)
	q.SetUint64(0, 64, 0x1)
	z, _ := q.ZerosInRange(0, 64)
	if z != 63 {
		t.Errorf("ZerosInRange: expected 63, got %d", z)
	}
	if _, err := q.ZerosInRange(60, 10); err == nil {
		t.Error("ZerosInRange: expected error for out of bounds")
	}
}

func TestWordvectorTrailingZerosUnaligned(t *testing.T) {
	q := New(128)
	// Word 0: 0, Word 1: 0. Set bit at 120.
	q.SetUint8(120, 1, 1)

	tz, _ := q.TrailingZerosInRange(0, 128)
	if tz != 7 {
		t.Errorf("TrailingZeros: expected 7, got %d", tz)
	}
}

func TestWordvectorStringSkewed(t *testing.T) {
	q := New(10)
	q.SetUint64(0, 10, 0x1)
	s := q.String()
	// BE: 00000000 01? No, 10 bits.
	if s == "" {
		t.Error("String: expected non-empty")
	}
}

func TestWordvectorSetUint64Full(t *testing.T) {
	q := New(64)
	q.SetUint64(0, 64, 0xFFFFFFFFFFFFFFFF)
	val, _ := q.Uint64(0, 64)
	if val != 0xFFFFFFFFFFFFFFFF {
		t.Errorf("SetUint64 full: expected 0xFFFFFFFFFFFFFFFF, got 0x%X", val)
	}
}

func BenchmarkWordvectorOnesInRange(b *testing.B) {
	q := New(1000000)
	for i := uint64(0); i < 1000000; i += 64 {
		q.SetUint64(i, 64, 0xAAAAAAAAAAAAAAAA)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		q.OnesInRange(0, 1000000)
	}
}
