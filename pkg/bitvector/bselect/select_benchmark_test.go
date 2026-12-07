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

	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/binarysearch"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/broadword"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/clark"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/naivepopcount"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/rrr"
	bselect9 "github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/select9"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/sparse"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
	"github.com/mortzdk/go-synopsis/pkg/pmu"
)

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
		b.Run(impl.name, func(b *testing.B) {
			b.ResetTimer()
			p := pmu.Start()
			defer p.Stop(b)
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				target := uint64(i%len(ones)) + 1
				b.StartTimer()
				_ = impl.s.Select(target)
			}
			b.ReportMetric(float64(impl.s.Space()), "Space")
		})
	}
}
