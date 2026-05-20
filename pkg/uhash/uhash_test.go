//
// uhash_test.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// An interface used to define methods of c-universal hash functions.
// https://en.wikipedia.org/wiki/Universal_hashing
//
// Distributed under terms of the MIT license.
//

// Package uhash provides interfaces for c-universal hash functions
package uhash

import (
	"math"
	"testing"
)

func TestUint64ToM(t *testing.T) {
	var (
		n int64
		r uint8
		p uint8
	)

	for p = 0; p < 49; p++ {
		n = int64(math.Pow(float64(2), float64(p)))
		r = Uint64ToM(n)

		if r != p {
			t.Error(
				"for",
				n,
				"expected",
				p,
				"got",
				r,
			)
			return
		}

		n--
		r = Uint64ToM(n)

		if r != p-1 && (n > 0 || r != 1) {
			t.Error(
				"for",
				n,
				"expected",
				p-1,
				"got",
				r,
				"log",
				math.Log2(float64(n)),
			)
			return
		}
	}
}
