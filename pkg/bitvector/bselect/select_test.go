//
// select_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package bselect_test

import (
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/rank9"
	sel "github.com/mortzdk/go-synopsis/pkg/bitvector/bselect"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/binarysearch"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/broadword"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/clark"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/naivepopcount"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/rrr"
	bselect9 "github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/select9"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/sparse"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

func TestSelectImplementations(t *testing.T) {
	sizes := []uint64{64, 128, 1024, 4096, 10000}
	
	for _, size := range sizes {
		// Create a random bitvector
		bv := wordvector.New(size)
		r := rand.New(rand.NewSource(42))
		for i := uint64(0); i < size; i += 64 {
			width := uint64(64)
			if i+width > size {
				width = size - i
			}
			val := r.Uint64()
			if width < 64 {
				val &= (uint64(1) << width) - 1
			}
			_, _ = bv.SetUint64(i, width, val)
		}
		
		totalOnes, _ := bv.OnesInRange(0, size)
		if totalOnes == 0 {
			continue
		}

		rankIndex := rank9.New(bv)

		implementations := []struct {
			name string
			s    sel.Select
		}{
			{"NaivePopcount", naivepopcount.New(bv)},
			{"BinarySearch", binarysearch.New(bv, rankIndex)},
			{"Select9", bselect9.New(bv)},
			{"Broadword", broadword.New(bv)},
			{"Sparse", sparse.New(bv)},
			{"Clark", clark.New(bv)},
			{"RRR", rrr.New(bv)},
		}

		for _, impl := range implementations {
			t.Run(impl.name+"_"+string(rune(size)), func(t *testing.T) {
				for j := uint64(1); j <= totalOnes; j++ {
					got, err := impl.s.Select(j)
					if err != nil {
						t.Errorf("%s: size %d, Select(%d) failed: %v", impl.name, size, j, err)
						continue
					}
					
					// Verify result
					bit, _ := bv.Uint8(got, 1)
					if bit != 1 {
						t.Errorf("%s: size %d, Select(%d) returned index %d which is not a 1 bit", impl.name, size, j, got)
					}
					
					expectedRank, _ := bv.OnesInRange(0, got+1)
					if expectedRank != j {
						t.Errorf("%s: size %d, Select(%d) returned index %d, but Rank(%d) = %d", impl.name, size, j, got, got+1, expectedRank)
					}
				}
			})
		}
	}
}

func BenchmarkSelect(b *testing.B) {
	size := uint64(1000000)
	bv := wordvector.New(size)
	r := rand.New(rand.NewSource(42))
	for i := uint64(0); i < size; i += 64 {
		_, _ = bv.SetUint64(i, 64, r.Uint64())
	}
	
	totalOnes, _ := bv.OnesInRange(0, size)
	rankIndex := rank9.New(bv)

	implementations := []struct {
		name string
		s    sel.Select
	}{
		{"NaivePopcount", naivepopcount.New(bv)},
		{"BinarySearch", binarysearch.New(bv, rankIndex)},
		{"Select9", bselect9.New(bv)},
		{"Broadword", broadword.New(bv)},
		{"Sparse", sparse.New(bv)},
		{"Clark", clark.New(bv)},
		{"RRR", rrr.New(bv)},
	}

	for _, impl := range implementations {
		b.Run(impl.name, func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				query := uint64(rand.Intn(int(totalOnes)) + 1)
				_, _ = impl.s.Select(query)
			}
		})
	}
}
