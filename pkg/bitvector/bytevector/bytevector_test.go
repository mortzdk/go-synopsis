//
// bytevector_test.go
// Copyright (C) 2022 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package bytevector

import (
	"encoding/binary"
	"math/bits"
	"testing"
	"github.com/mortzdk/go-synopsis/pkg/bitvector"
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
