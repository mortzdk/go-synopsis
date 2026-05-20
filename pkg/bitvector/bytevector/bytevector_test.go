//
// bytevector_test.go
// Copyright (C) 2022 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package bytevector provides an implementation of a bitvector
package bytevector

import (
	"fmt"
	"math/bits"
	"testing"
)

func TestBytevectorNew(t *testing.T) {
	q := New(8)

	if cap(q.data) != 1 {
		t.Error(
			"Bytevector",
			"expected capacity of",
			1,
			"got",
			cap(q.data),
		)
	}

	q = New(63)

	if cap(q.data) != 8 {
		t.Error(
			"Bytevector",
			"expected capacity of",
			8,
			"got",
			cap(q.data),
		)
	}

	q = New(65)

	if cap(q.data) != 9 {
		t.Error(
			"Bytevector",
			"expected capacity of",
			9,
			"got",
			cap(q.data),
		)
	}

	q = New(2049)

	if cap(q.data) != 257 {
		t.Error(
			"Bytevector",
			"expected capacity of",
			257,
			"got",
			cap(q.data),
		)
	}
}

func TestBytevectorBits(t *testing.T) {
	q := New(63)

	if q.Bits() != 63 {
		t.Error(
			"Bytevector",
			"expected capacity of",
			63,
			"got",
			q.Bits(),
		)
	}

	q = New(65)

	if q.Bits() != 65 {
		t.Error(
			"Bytevector",
			"expected capacity of",
			65,
			"got",
			q.Bits(),
		)
	}

	q = New(2049)
	if q.Bits() != 2049 {
		t.Error(
			"Bytevector",
			"expected capacity of",
			2049,
			"got",
			q.Bits(),
		)
	}
}

func TestBytevectorString(t *testing.T) {
	q := New(18)

	if q.String() != "00000000 00000000 00" {
		t.Error(
			"Bytevector",
			"expected string representation of",
			"00000000 00000000 00",
			"got",
			q.String(),
		)
	}

	q = New(63)
	if q.String() != "00000000 00000000 00000000 00000000 00000000 00000000 00000000 0000000" {
		t.Error(
			"Bytevector",
			"expected string representation of",
			"00000000 00000000 00000000 00000000 00000000 00000000 00000000 0000000",
			"got",
			q.String(),
		)
	}
}

func TestBytevectorOnesInRange(t *testing.T) {
	// 1 byte
	q := New(8)

	ones, err := q.OnesInRange(2, 5)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if ones != 0 {
		t.Error(
			"Bytevector",
			"expected amount of ones in range of",
			0,
			"got",
			ones,
		)
	}

	// 2 bytes
	q = New(12)

	ones, err = q.OnesInRange(4, 8)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if ones != 0 {
		t.Error(
			"Bytevector",
			"expected amount of ones in range of",
			0,
			"got",
			ones,
		)
	}

	// 3 bytes
	q = New(18)

	ones, err = q.OnesInRange(0, 20)
	if err == nil {
		t.Error(
			"Bytevector",
			"expected error",
			"got",
			nil,
		)
	}

	ones, err = q.OnesInRange(0, 18)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if ones != 0 {
		t.Error(
			"Bytevector",
			"expected amount of ones in range of",
			0,
			"got",
			ones,
		)
	}

	// 7 bytes
	q = New(63)
	ones, err = q.OnesInRange(2, 61)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if ones != 0 {
		t.Error(
			"Bytevector",
			"expected amount of ones in range of",
			0,
			"got",
			ones,
		)
	}

	// 32 bytes
	q = New(256)
	ones, err = q.OnesInRange(3, 252)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if ones != 0 {
		t.Error(
			"Bytevector",
			"expected amount of ones in range of",
			0,
			"got",
			ones,
		)
	}
}

func TestBytevectorZerosInRange(t *testing.T) {
	// 1 byte
	q := New(8)

	zeros, err := q.ZerosInRange(2, 5)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 5 {
		t.Error(
			"Bytevector",
			"expected leading zeros in range of",
			5,
			"got",
			zeros,
		)
	}

	// 2 bytes
	q = New(12)

	zeros, err = q.ZerosInRange(4, 8)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 8 {
		t.Error(
			"Bytevector",
			"expected amount of ones in range of",
			8,
			"got",
			zeros,
		)
	}

	// 3 bytes
	q = New(18)

	zeros, err = q.ZerosInRange(0, 20)
	if err == nil {
		t.Error(
			"Bytevector",
			"expected error",
			"got",
			nil,
		)
	}

	zeros, err = q.ZerosInRange(0, 18)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 18 {
		t.Error(
			"Bytevector",
			"expected leading zeros in range of",
			18,
			"got",
			zeros,
		)
	}

	// 7 bytes
	q = New(63)
	zeros, err = q.ZerosInRange(2, 61)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 61 {
		t.Error(
			"Bytevector",
			"expected leading zeros in range of",
			61,
			"got",
			zeros,
		)
	}

	// 32 bytes
	q = New(256)
	zeros, err = q.ZerosInRange(3, 252)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 252 {
		t.Error(
			"Bytevector",
			"expected leading zeros in range of",
			252,
			"got",
			zeros,
		)
	}
}

func TestBytevectorLeadingZerosInRange(t *testing.T) {
	q := New(8)

	zeros, err := q.LeadingZerosInRange(2, 5)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 5 {
		t.Error(
			"Bytevector",
			"expected leading zeros in range of",
			5,
			"got",
			zeros,
		)
	}

	q = New(12)

	zeros, err = q.LeadingZerosInRange(4, 8)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 8 {
		t.Error(
			"Bytevector",
			"expected leading zeros in range of",
			8,
			"got",
			zeros,
		)
	}

	q = New(18)

	zeros, err = q.LeadingZerosInRange(0, 20)
	if err == nil {
		t.Error(
			"Bytevector",
			"expected error",
			"got",
			nil,
		)
	}

	zeros, err = q.LeadingZerosInRange(0, 18)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 18 {
		t.Error(
			"Bytevector",
			"expected leading zeros in range of",
			18,
			"got",
			zeros,
		)
	}

	q = New(63)
	zeros, err = q.LeadingZerosInRange(2, 61)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 61 {
		t.Error(
			"Bytevector",
			"expected leading zeros in range of",
			61,
			"got",
			zeros,
		)
	}

	q = New(256)
	zeros, err = q.LeadingZerosInRange(3, 252)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 252 {
		t.Error(
			"Bytevector",
			"expected leading zeros in range of",
			252,
			"got",
			zeros,
		)
	}
}

func TestBytevectorTrailingZerosInRange(t *testing.T) {
	// 1 byte
	q := New(8)

	zeros, err := q.TrailingZerosInRange(2, 5)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 5 {
		t.Error(
			"Bytevector",
			"expected trailing zeros in range of",
			5,
			"got",
			zeros,
		)
	}

	// 2 bytes
	q = New(12)

	zeros, err = q.TrailingZerosInRange(4, 8)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 8 {
		t.Error(
			"Bytevector",
			"expected leading zeros in range of",
			8,
			"got",
			zeros,
		)
	}

	// 3 bytes
	q = New(18)

	zeros, err = q.TrailingZerosInRange(0, 20)
	if err == nil {
		t.Error(
			"Bytevector",
			"expected error",
			"got",
			nil,
		)
	}

	zeros, err = q.TrailingZerosInRange(0, 18)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 18 {
		t.Error(
			"Bytevector",
			"expected leading zeros in range of",
			18,
			"got",
			zeros,
		)
	}

	// 7 bytes
	q = New(63)
	zeros, err = q.TrailingZerosInRange(2, 61)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 61 {
		t.Error(
			"Bytevector",
			"expected leading zeros in range of",
			61,
			"got",
			zeros,
		)
	}

	// 32 bytes
	q = New(256)
	zeros, err = q.TrailingZerosInRange(3, 252)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 252 {
		t.Error(
			"Bytevector",
			"expected leading zeros in range of",
			252,
			"got",
			zeros,
		)
	}
}

func TestBytevectorUint8FullByte(t *testing.T) {
	offset := uint64(0)
	number := uint8(7)
	size := uint64(ByteSize)
	// 1 byte
	vector := New(uint64(size))

	vector.SetUint8(offset, uint8(size), number)

	zeros, err := vector.TrailingZerosInRange(offset, size)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 0 {
		t.Error(
			"Bytevector",
			"expected amount of trailing zeros to be",
			0,
			"got",
			zeros,
		)
	}

	zeros, err = vector.LeadingZerosInRange(offset, size)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 5 {
		t.Error(
			"Bytevector",
			"expected amount of leading zeros to be",
			5,
			"got",
			zeros,
		)
	}

	val, err := vector.Uint8(offset, 8)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if val != number {
		t.Error(
			"Bytevector",
			"expected Uint8 to return",
			number,
			"got",
			val,
		)
	}
}

func TestBytevectorUint8SkewedByte(t *testing.T) {
	number := uint8(7)
	size := uint64(bits.Len8(number))
	offset := uint64(3)
	vector := New(ByteSize)

	vector.SetUint8(offset, uint8(size), number)

	fmt.Println(vector.String())

	zeros, err := vector.TrailingZerosInRange(offset, size)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 0 {
		t.Error(
			"Bytevector",
			"expected amount of trailing zeros to be",
			0,
			"got",
			zeros,
		)
	}

	zeros, err = vector.LeadingZerosInRange(offset, size)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 0 {
		t.Error(
			"Bytevector",
			"expected amount of leading zeros to be",
			0,
			"got",
			zeros,
		)
	}

	val, err := vector.Uint8(offset, uint8(size))
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if val != number {
		t.Error(
			"Bytevector",
			"expected Uint8 to return",
			number,
			"got",
			val,
		)
	}
}

func TestBytevectorUint8SkewedOver2Bytes(t *testing.T) {
	number := uint8(14)
	size := uint64(bits.Len8(number))
	offset := uint64(7)
	vector := New(2 * ByteSize)

	vector.SetUint8(offset, uint8(size), number)

	zeros, err := vector.TrailingZerosInRange(offset, size)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 1 {
		t.Error(
			"Bytevector",
			"expected amount of trailing zeros to be",
			1,
			"got",
			zeros,
		)
	}

	zeros, err = vector.LeadingZerosInRange(offset, size)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 0 {
		t.Error(
			"Bytevector",
			"expected amount of leading zeros to be",
			0,
			"got",
			zeros,
		)
	}

	val, err := vector.Uint8(offset, uint8(size))
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if val != number {
		t.Error(
			"Bytevector",
			"expected Uint8 to return",
			number,
			"got",
			val,
		)
	}
}

func TestBytevectorUint16SkewedOver3Bytes(t *testing.T) {
	number := uint16(2180)
	size := uint64(bits.Len16(number))
	offset := uint64(6)
	vector := New(3 * ByteSize)

	vector.SetUint16(offset, uint8(size), number)

	zeros, err := vector.TrailingZerosInRange(offset, size)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 2 {
		t.Error(
			"Bytevector",
			"expected amount of trailing zeros to be",
			2,
			"got",
			zeros,
		)
	}

	zeros, err = vector.LeadingZerosInRange(offset, size)
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if zeros != 0 {
		t.Error(
			"Bytevector",
			"expected amount of leading zeros to be",
			0,
			"got",
			zeros,
		)
	}

	val, err := vector.Uint16(offset, uint8(size))
	if err != nil {
		t.Error(
			"Bytevector",
			"expected no error",
			"got",
			err,
		)
	}

	if val != number {
		t.Error(
			"Bytevector",
			"expected Uint8 to return",
			number,
			"got",
			val,
		)
	}
}
