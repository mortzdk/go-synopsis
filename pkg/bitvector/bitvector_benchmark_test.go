//
// bitvector_benchmark_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package bitvector_test

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bytevector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
	"github.com/mortzdk/go-synopsis/pkg/pmu"
)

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

const BenchSize = 1000000

func BenchmarkBytevector_OnesInRange(b *testing.B) {
	runBenchmarkOnesInRange(b, func(n uint64) bitvector.Bitvector { return bytevector.New(n) }, BenchSize)
}

func BenchmarkWordvector_OnesInRange(b *testing.B) {
	runBenchmarkOnesInRange(b, func(n uint64) bitvector.Bitvector { return wordvector.New(n) }, BenchSize)
}

func BenchmarkSimdvector_OnesInRange(b *testing.B) {
	runBenchmarkOnesInRange(b, func(n uint64) bitvector.Bitvector { return wordvector.NewSimd(n) }, BenchSize)
}

func BenchmarkBytevector_Uint64(b *testing.B) {
	runBenchmarkUint64(b, func(n uint64) bitvector.Bitvector { return bytevector.New(n) }, BenchSize)
}

func BenchmarkWordvector_Uint64(b *testing.B) {
	runBenchmarkUint64(b, func(n uint64) bitvector.Bitvector { return wordvector.New(n) }, BenchSize)
}

func BenchmarkSimdvector_Uint64(b *testing.B) {
	runBenchmarkUint64(b, func(n uint64) bitvector.Bitvector { return wordvector.NewSimd(n) }, BenchSize)
}

func BenchmarkBytevector_SetUint64(b *testing.B) {
	runBenchmarkSetUint64(b, func(n uint64) bitvector.Bitvector { return bytevector.New(n) }, BenchSize)
}

func BenchmarkWordvector_SetUint64(b *testing.B) {
	runBenchmarkSetUint64(b, func(n uint64) bitvector.Bitvector { return wordvector.New(n) }, BenchSize)
}

func BenchmarkSimdvector_SetUint64(b *testing.B) {
	runBenchmarkSetUint64(b, func(n uint64) bitvector.Bitvector { return wordvector.NewSimd(n) }, BenchSize)
}

func BenchmarkBytevector_LeadingZeros(b *testing.B) {
	runBenchmarkLeadingZeros(b, func(n uint64) bitvector.Bitvector { return bytevector.New(n) }, BenchSize)
}

func BenchmarkWordvector_LeadingZeros(b *testing.B) {
	runBenchmarkLeadingZeros(b, func(n uint64) bitvector.Bitvector { return wordvector.New(n) }, BenchSize)
}

func BenchmarkSimdvector_LeadingZeros(b *testing.B) {
	runBenchmarkLeadingZeros(b, func(n uint64) bitvector.Bitvector { return wordvector.NewSimd(n) }, BenchSize)
}

func BenchmarkBytevector_SetRange(b *testing.B) {
	runBenchmarkSetRange(b, func(n uint64) bitvector.Bitvector { return bytevector.New(n) }, BenchSize)
}

func BenchmarkWordvector_SetRange(b *testing.B) {
	runBenchmarkSetRange(b, func(n uint64) bitvector.Bitvector { return wordvector.New(n) }, BenchSize)
}

func BenchmarkSimdvector_SetRange(b *testing.B) {
	runBenchmarkSetRange(b, func(n uint64) bitvector.Bitvector { return wordvector.NewSimd(n) }, BenchSize)
}
