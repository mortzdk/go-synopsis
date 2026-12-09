//
// bitvector_benchmark_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package bitvector_test

import (
	"fmt"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bytevector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
	"github.com/mortzdk/go-synopsis/pkg/pmu"
)

// sizes is the bit-length sweep shared by every benchmark below, matching
// the sweep used elsewhere in this repo (e.g.
// pkg/sampling/solitaire's BenchmarkLargeDistributions), so each
// implementation's cost and Space can be compared across N instead of at
// one fixed size.
var sizes = []uint64{10000, 100000, 1000000}

func runBenchmarkOnesInRange(b *testing.B, factory func(uint64) bitvector.Bitvector, size uint64) {
	bv := factory(size)
	// Populate with some data
	for i := uint64(0); i < size; i += 64 {
		_, _ = bv.SetUint64(i, 64, 0xAAAAAAAAAAAAAAAA)
	}
	b.ResetTimer()
	p := pmu.Start()
	defer p.Stop(b)
	for i := 0; i < b.N; i++ {
		_, _ = bv.OnesInRange(0, size)
	}
	b.ReportMetric(float64(bv.Space()), "Space")
}

func runBenchmarkUint64(b *testing.B, factory func(uint64) bitvector.Bitvector, size uint64) {
	bv := factory(size)
	b.ResetTimer()
	p := pmu.Start()
	defer p.Stop(b)
	for i := 0; i < b.N; i++ {
		_, _ = bv.Uint64(0, 64)
	}
	b.ReportMetric(float64(bv.Space()), "Space")
}

func runBenchmarkSetUint64(b *testing.B, factory func(uint64) bitvector.Bitvector, size uint64) {
	bv := factory(size)
	b.ResetTimer()
	p := pmu.Start()
	defer p.Stop(b)
	for i := 0; i < b.N; i++ {
		_, _ = bv.SetUint64(0, 64, 0xDEADBEEFCAFEBABE)
	}
	b.ReportMetric(float64(bv.Space()), "Space")
}

func runBenchmarkLeadingZeros(b *testing.B, factory func(uint64) bitvector.Bitvector, size uint64) {
	bv := factory(size)
	// Set a bit at the end
	_, _ = bv.SetUint8(size-1, 1, 1)
	b.ResetTimer()
	p := pmu.Start()
	defer p.Stop(b)
	for i := 0; i < b.N; i++ {
		_, _ = bv.LeadingZerosInRange(0, size)
	}
	b.ReportMetric(float64(bv.Space()), "Space")
}

func runBenchmarkSetRange(b *testing.B, factory func(uint64) bitvector.Bitvector, size uint64) {
	bv := factory(size)
	data := make([]byte, size/8)
	for i := range data {
		data[i] = 0xAA
	}
	b.ResetTimer()
	p := pmu.Start()
	defer p.Stop(b)
	for i := 0; i < b.N; i++ {
		_, _ = bv.SetRange(0, size, data)
	}
	b.ReportMetric(float64(bv.Space()), "Space")
}

// runVectorSweep runs fn at every size in the sweep, naming each
// sub-benchmark size_<N> so cmd/benchviz's existing underscore-based
// parameter parser (which already understands trailing key_value pairs for
// this Bytevector/Wordvector/Simdvector dispatch) picks up "size" without
// any parser changes.
func runVectorSweep(b *testing.B, factory func(uint64) bitvector.Bitvector, fn func(b *testing.B, factory func(uint64) bitvector.Bitvector, size uint64)) {
	for _, size := range sizes {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			fn(b, factory, size)
		})
	}
}

func BenchmarkBytevector_OnesInRange(b *testing.B) {
	runVectorSweep(b, func(n uint64) bitvector.Bitvector { return bytevector.New(n) }, runBenchmarkOnesInRange)
}

func BenchmarkWordvector_OnesInRange(b *testing.B) {
	runVectorSweep(b, func(n uint64) bitvector.Bitvector { return wordvector.New(n) }, runBenchmarkOnesInRange)
}

func BenchmarkSimdvector_OnesInRange(b *testing.B) {
	runVectorSweep(b, func(n uint64) bitvector.Bitvector { return wordvector.NewSimd(n) }, runBenchmarkOnesInRange)
}

func BenchmarkBytevector_Uint64(b *testing.B) {
	runVectorSweep(b, func(n uint64) bitvector.Bitvector { return bytevector.New(n) }, runBenchmarkUint64)
}

func BenchmarkWordvector_Uint64(b *testing.B) {
	runVectorSweep(b, func(n uint64) bitvector.Bitvector { return wordvector.New(n) }, runBenchmarkUint64)
}

func BenchmarkSimdvector_Uint64(b *testing.B) {
	runVectorSweep(b, func(n uint64) bitvector.Bitvector { return wordvector.NewSimd(n) }, runBenchmarkUint64)
}

func BenchmarkBytevector_SetUint64(b *testing.B) {
	runVectorSweep(b, func(n uint64) bitvector.Bitvector { return bytevector.New(n) }, runBenchmarkSetUint64)
}

func BenchmarkWordvector_SetUint64(b *testing.B) {
	runVectorSweep(b, func(n uint64) bitvector.Bitvector { return wordvector.New(n) }, runBenchmarkSetUint64)
}

func BenchmarkSimdvector_SetUint64(b *testing.B) {
	runVectorSweep(b, func(n uint64) bitvector.Bitvector { return wordvector.NewSimd(n) }, runBenchmarkSetUint64)
}

func BenchmarkBytevector_LeadingZeros(b *testing.B) {
	runVectorSweep(b, func(n uint64) bitvector.Bitvector { return bytevector.New(n) }, runBenchmarkLeadingZeros)
}

func BenchmarkWordvector_LeadingZeros(b *testing.B) {
	runVectorSweep(b, func(n uint64) bitvector.Bitvector { return wordvector.New(n) }, runBenchmarkLeadingZeros)
}

func BenchmarkSimdvector_LeadingZeros(b *testing.B) {
	runVectorSweep(b, func(n uint64) bitvector.Bitvector { return wordvector.NewSimd(n) }, runBenchmarkLeadingZeros)
}

func BenchmarkBytevector_SetRange(b *testing.B) {
	runVectorSweep(b, func(n uint64) bitvector.Bitvector { return bytevector.New(n) }, runBenchmarkSetRange)
}

func BenchmarkWordvector_SetRange(b *testing.B) {
	runVectorSweep(b, func(n uint64) bitvector.Bitvector { return wordvector.New(n) }, runBenchmarkSetRange)
}

func BenchmarkSimdvector_SetRange(b *testing.B) {
	runVectorSweep(b, func(n uint64) bitvector.Bitvector { return wordvector.NewSimd(n) }, runBenchmarkSetRange)
}
