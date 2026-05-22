//
// select_factory_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package bselect

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

func TestSelectFactories(t *testing.T) {
	bv := wordvector.New(64)
	bv.SetUint8(10, 1, 1)

	factories := []struct {
		name string
		f    Factory
	}{
		{"RRR", NewRRR},
		{"Clark", NewClark},
		{"BinarySearch", NewBinarySearch},
		{"Select9", NewSelect9},
		{"Sparse", NewSparse},
	}

	for _, f := range factories {
		s := f.f(bv)
		if s == nil {
			t.Errorf("%s factory returned nil", f.name)
			continue
		}
		pos := s.Select(1)
		if pos != 11 {
			t.Errorf("%s: expected 11, got %d", f.name, pos)
		}
	}
}
