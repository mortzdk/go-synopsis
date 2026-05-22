//
// wordvector_endian_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package wordvector

import (
	"encoding/binary"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
)

func TestWordvectorBigEndian(t *testing.T) {
	// Save current endianness
	old := bitvector.NativeEndian
	// Simulate BigEndian
	bitvector.NativeEndian = binary.BigEndian
	defer func() { bitvector.NativeEndian = old }()

	q := New(128)
	val := uint64(0xDEADBEEFCAFEBABE)
	q.SetUint64(10, 64, val)

	read, _ := q.Uint64(10, 64)
	if read != val {
		t.Errorf("BigEndian: expected 0x%X, got 0x%X", val, read)
	}

	ones, _ := q.OnesInRange(10, 64)
	if ones != 46 { // bits.OnesCount64(0xDEADBEEFCAFEBABE) = 46
		t.Errorf("BigEndian OnesInRange: expected 46, got %d", ones)
	}

	lz, _ := q.LeadingZerosInRange(0, 128)
	if lz != 10 {
		t.Errorf("BigEndian LeadingZerosInRange: expected 10, got %d", lz)
	}

	tz, _ := q.TrailingZerosInRange(0, 128)
	if tz != 55 { // 128 - 10 - 64 = 54, plus 1 trailing zero in 0x...E
		t.Errorf("BigEndian TrailingZerosInRange: expected 55, got %d", tz)
	}

	// Test boundary cross in BigEndian
	q.SetUint64(60, 64, 0x1122334455667788)
	read60, _ := q.Uint64(60, 64)
	if read60 != 0x1122334455667788 {
		t.Errorf("BigEndian boundary cross: expected 0x1122334455667788, got 0x%X", read60)
	}

	// Test SetRange in BigEndian
	q2 := New(64)
	data := []byte{0xDE, 0xAD, 0xBE, 0xEF}
	q2.SetRange(10, 32, data)
	val32, _ := q2.Uint32(10, 32)
	if val32 != 0xDEADBEEF {
		t.Errorf("BigEndian SetRange: expected 0xDEADBEEF, got 0x%X", val32)
	}
}
