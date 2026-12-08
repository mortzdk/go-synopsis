//
// nonsystematic_benchmark_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package nonsystematic

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// BenchmarkDraw measures the raw per-call cost of Draw() in isolation for
// the small-sum (compressed weight) code path, independent of construction
// overhead. Per AGENTS.md's benchmark convention for pkg/sampling/*, setup
// happens once outside the timed loop using the modern range-over-func
// b.Loop() iterator.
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
	if s.t {
		b.Fatal("expected small-sum case (t == false) for this benchmark's weights")
	}

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		_ = s.Draw()
	}
}

// BenchmarkDrawLargeSum measures the raw per-call cost of Draw() for the
// large-sum (plain weight) code path, triggered when the total weight sum
// exceeds the paper's (*) threshold for the small-sum construction.
func BenchmarkDrawLargeSum(b *testing.B) {
	// n is kept small here, unlike the other benchmarks in this file:
	// triggering the large-sum case (*) needs sum >= 2^(w-c-1)*n, and sum
	// must still fit in a uint64 (n*weight must not overflow), so n and the
	// per-item weight are chosen together to satisfy both constraints.
	n := 16
	weights := make([]uint64, n)
	for i := range weights {
		weights[i] = uint64(1) << 58
	}

	s := New(weights, mwc.New(42))
	if s == nil {
		b.Fatal("New returned nil")
	}
	if !s.t {
		b.Fatal("expected large-sum case (t == true) for this benchmark's weights")
	}

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		_ = s.Draw()
	}
}
