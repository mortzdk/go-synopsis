//
// uhash_benchmark_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package uhash_test

import (
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/uhash/clhash"
	"github.com/mortzdk/go-synopsis/pkg/uhash/multiplyshift"
	"github.com/mortzdk/go-synopsis/pkg/uhash/pmplus"
	"github.com/mortzdk/go-synopsis/pkg/uhash/poly1305"
	"github.com/mortzdk/go-synopsis/pkg/uhash/tabulation"
	"github.com/mortzdk/go-synopsis/pkg/uhash/zobrist"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

type benchConfig struct {
	name string
	bins int64
}

var benchConfigs = []benchConfig{
	{"Bins100", 100},
	{"Bins128", 128}, // Power of two
	{"Bins1000", 1000},
	{"Bins1024", 1024}, // Power of two
	{"Bins1000000", 1000000},
	{"Bins1048576", 1048576}, // Power of two
}

func runBenchmarkGen(b *testing.B, h uhash.Uhash, config benchConfig) {
	h.SetBins(config.bins)
	h.SetM(uhash.Uint64ToM(config.bins))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = h.Gen()
	}
}

func runBenchmarkHash(b *testing.B, h uhash.Uhash, config benchConfig) {
	h.SetBins(config.bins)
	h.SetM(uhash.Uint64ToM(config.bins))
	data := h.Gen()
	rng := rand.New(rand.NewSource(42))
	const streamSize = 1024
	inputs := make([]int64, streamSize)
	for i := range inputs {
		inputs[i] = rng.Int63()
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = h.Hash(data, inputs[i%streamSize])
	}
}

func runBenchmarkSign(b *testing.B, h uhash.Uhash, config benchConfig) {
	h.SetBins(config.bins)
	h.SetM(uhash.Uint64ToM(config.bins))
	data := h.Gen()
	rng := rand.New(rand.NewSource(42))
	const streamSize = 1024
	inputs := make([]int64, streamSize)
	for i := range inputs {
		inputs[i] = rng.Int63()
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = h.Sign(data, inputs[i%streamSize])
	}
}

func BenchmarkGen(b *testing.B) {
	implementations := []struct {
		name    string
		factory func() uhash.Uhash
	}{
		{"CarterWegman1Uni", func() uhash.Uhash { return carterwegman.New1Uni(xorshift.New(42)) }},
		{"CarterWegman1UniP2", func() uhash.Uhash { return carterwegman.New1UniP2(xorshift.New(42)) }},
		{"CarterWegman2Uni", func() uhash.Uhash { return carterwegman.New2Uni(xorshift.New(42)) }},
		{"CarterWegman2UniP2", func() uhash.Uhash { return carterwegman.New2UniP2(xorshift.New(42)) }},
		{"CLHASH", func() uhash.Uhash { return clhash.New(xorshift.New(42)) }},
		{"MultiplyShift1Uni", func() uhash.Uhash { return multiplyshift.New1Uni(xorshift.New(42)) }},
		{"MultiplyShift2Uni", func() uhash.Uhash { return multiplyshift.New2Uni(xorshift.New(42)) }},
		{"PMPlus", func() uhash.Uhash { return pmplus.New(xorshift.New(42)) }},
		{"Poly1305", func() uhash.Uhash { return poly1305.New(xorshift.New(42)) }},
		{"Tabulation", func() uhash.Uhash { return tabulation.New(xorshift.New(42)) }},
		{"Zobrist", func() uhash.Uhash { return zobrist.New(xorshift.New(42)) }},
	}

	for _, config := range benchConfigs {
		b.Run(config.name, func(b *testing.B) {
			for _, impl := range implementations {
				b.Run(impl.name, func(b *testing.B) {
					runBenchmarkGen(b, impl.factory(), config)
				})
			}
		})
	}
}

func BenchmarkHash(b *testing.B) {
	implementations := []struct {
		name    string
		factory func() uhash.Uhash
	}{
		{"CarterWegman1Uni", func() uhash.Uhash { return carterwegman.New1Uni(xorshift.New(42)) }},
		{"CarterWegman1UniP2", func() uhash.Uhash { return carterwegman.New1UniP2(xorshift.New(42)) }},
		{"CarterWegman2Uni", func() uhash.Uhash { return carterwegman.New2Uni(xorshift.New(42)) }},
		{"CarterWegman2UniP2", func() uhash.Uhash { return carterwegman.New2UniP2(xorshift.New(42)) }},
		{"CLHASH", func() uhash.Uhash { return clhash.New(xorshift.New(42)) }},
		{"MultiplyShift1Uni", func() uhash.Uhash { return multiplyshift.New1Uni(xorshift.New(42)) }},
		{"MultiplyShift2Uni", func() uhash.Uhash { return multiplyshift.New2Uni(xorshift.New(42)) }},
		{"PMPlus", func() uhash.Uhash { return pmplus.New(xorshift.New(42)) }},
		{"Poly1305", func() uhash.Uhash { return poly1305.New(xorshift.New(42)) }},
		{"Tabulation", func() uhash.Uhash { return tabulation.New(xorshift.New(42)) }},
		{"Zobrist", func() uhash.Uhash { return zobrist.New(xorshift.New(42)) }},
	}

	for _, config := range benchConfigs {
		b.Run(config.name, func(b *testing.B) {
			for _, impl := range implementations {
				b.Run(impl.name, func(b *testing.B) {
					runBenchmarkHash(b, impl.factory(), config)
				})
			}
		})
	}
}

func BenchmarkSign(b *testing.B) {
	implementations := []struct {
		name    string
		factory func() uhash.Uhash
	}{
		{"CarterWegman1Uni", func() uhash.Uhash { return carterwegman.New1Uni(xorshift.New(42)) }},
		{"CarterWegman1UniP2", func() uhash.Uhash { return carterwegman.New1UniP2(xorshift.New(42)) }},
		{"CarterWegman2Uni", func() uhash.Uhash { return carterwegman.New2Uni(xorshift.New(42)) }},
		{"CarterWegman2UniP2", func() uhash.Uhash { return carterwegman.New2UniP2(xorshift.New(42)) }},
		{"CLHASH", func() uhash.Uhash { return clhash.New(xorshift.New(42)) }},
		{"MultiplyShift1Uni", func() uhash.Uhash { return multiplyshift.New1Uni(xorshift.New(42)) }},
		{"MultiplyShift2Uni", func() uhash.Uhash { return multiplyshift.New2Uni(xorshift.New(42)) }},
		{"PMPlus", func() uhash.Uhash { return pmplus.New(xorshift.New(42)) }},
		{"Poly1305", func() uhash.Uhash { return poly1305.New(xorshift.New(42)) }},
		{"Tabulation", func() uhash.Uhash { return tabulation.New(xorshift.New(42)) }},
		{"Zobrist", func() uhash.Uhash { return zobrist.New(xorshift.New(42)) }},
	}

	for _, config := range benchConfigs {
		b.Run(config.name, func(b *testing.B) {
			for _, impl := range implementations {
				b.Run(impl.name, func(b *testing.B) {
					runBenchmarkSign(b, impl.factory(), config)
				})
			}
		})
	}
}
