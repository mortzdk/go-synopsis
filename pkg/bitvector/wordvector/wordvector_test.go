//
// wordvector_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package wordvector

import (
	"encoding/binary"
	"math/bits"
	"testing"
	"github.com/mortzdk/go-synopsis/pkg/bitvector"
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
