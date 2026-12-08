//
// systematic_benchmark_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package systematic

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// BenchmarkDraw measures the raw per-call cost of Draw() in isolation,
// independent of construction overhead. Per AGENTS.md's benchmark
// convention for pkg/sampling/*, setup happens once outside the timed loop
// using the modern range-over-func b.Loop() iterator.
func BenchmarkDraw(b *testing.B) {
	n := 10000
	weights := make([]uint64, n)
	for i := range weights {
		weights[i] = uint64(i + 1)
	}

	s := New(weights, mwc.New(42))
	if s == nil {
		b.Fatal("New returned nil")
	}

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		_ = s.Draw()
	}
}
