//
// poly1305_extra_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package poly1305

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

func TestPoly1305Methods(t *testing.T) {
	h := New(xorshift.New(0))
	h.SetBins(100)
	h.SetM(10)

	if h.Universal() != 1.0 {
		t.Errorf("Universal: expected 1.0, got %f", h.Universal())
	}

	h.Reset()

	data := h.Gen()
	if len(data) != 16 {
		t.Errorf("Gen: expected 16 bytes, got %d", len(data))
	}

	val := h.Hash(data, 1)
	if val < 0 || val >= 100 {
		t.Errorf("Hash: value %d out of bounds [0, 100)", val)
	}

	sign := h.Sign(data, 1)
	if sign != 1 && sign != -1 {
		t.Errorf("Sign: expected 1 or -1, got %d", sign)
	}
}
