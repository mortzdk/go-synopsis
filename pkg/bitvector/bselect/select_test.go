//
// select_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package bselect_test

import (
	"math/rand"
	"strconv"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/binarysearch"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/broadword"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/clark"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/naivepopcount"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/rrr"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/select9"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/sparse"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

func TestSelectImplementations(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	sizes := []uint64{64, 128, 512, 1024, 4096, 10000}

	for _, size := range sizes {
		bv := wordvector.New(size)
		var ones []uint64
		for i := uint64(0); i < size; i++ {
			if r.Float64() < 0.3 {
				bv.SetUint8(i, 1, 1)
				ones = append(ones, i+1) // 1-based index
			}
		}

		if len(ones) == 0 {
			continue
		}

		implementations := []struct {
			name string
			s    bselect.Select
		}{
			{"RRR", rrr.New(bv)},
			{"Clark", clark.New(bv)},
			{"BinarySearch", binarysearch.New(bv)},
			{"Select9", bselect9.New(bv)},
			{"Sparse", sparse.New(bv)},
			{"NaivePopcount", naivepopcount.New(bv)},
			{"Broadword", broadword.New(bv)},
		}

		for _, impl := range implementations {
			t.Run(impl.name, func(t *testing.T) {
				for j, expected := range ones {
					target := uint64(j + 1)
					pos := impl.s.Select(target)
					if pos != expected {
						t.Errorf("%s: size %d, Select(%d) expected %d, got %d", impl.name, size, target, expected, pos)
					}
				}

				// Out of bounds
				pos := impl.s.Select(uint64(len(ones) + 1))
				if pos != 0 {
					t.Errorf("%s: size %d, Select(%d) expected 0, got %d", impl.name, size, uint64(len(ones)+1), pos)
				}
			})
		}
	}
}

func BenchmarkSelectImplementations(b *testing.B) {
	r := rand.New(rand.NewSource(42))
	size := uint64(1000000)
	bv := wordvector.New(size)
	var ones []uint64
	for i := uint64(0); i < size; i++ {
		if r.Float64() < 0.1 {
			bv.SetUint8(i, 1, 1)
			ones = append(ones, i+1)
		}
	}

	implementations := []struct {
		name string
		s    bselect.Select
	}{
		{"RRR", rrr.New(bv)},
		{"Clark", clark.New(bv)},
		{"BinarySearch", binarysearch.New(bv)},
		{"Select9", bselect9.New(bv)},
		{"Sparse", sparse.New(bv)},
		{"NaivePopcount", naivepopcount.New(bv)},
		{"Broadword", broadword.New(bv)},
	}

	for _, impl := range implementations {
		space := impl.s.Space()
		b.Run(impl.name+"/space_"+strconv.FormatUint(space, 10), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				target := uint64(i%len(ones)) + 1
				_ = impl.s.Select(target)
			}
		})
	}
}
