//
// solitaire_benchmark_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package solitaire_test

import (
	"strconv"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/additive"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/binary"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/fivetable"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/guidetable"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/naive"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/nonsystematic"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/succinct"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/systematic"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/venkatraman"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/vose"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/walkers"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func BenchmarkLargeDistributions(b *testing.B) {
	n := 10000
	distributions := []string{"uniform", "skewed", "zipf", "sparse"}

	for _, dist := range distributions {
		weights := generateWeights(n, dist)

		samplers := []struct {
			name    string
			factory func() solitaire.Sampler
		}{
			{"Walkers", func() solitaire.Sampler { return walkers.New(weights, mwc.New(42)) }},
			{"Vose", func() solitaire.Sampler { return vose.New(weights, mwc.New(42)) }},
			{"GuideTable", func() solitaire.Sampler { return guidetable.New(weights, mwc.New(42)) }},
			{"Systematic", func() solitaire.Sampler { return systematic.New(weights, mwc.New(42)) }},
			{"Venkatraman", func() solitaire.Sampler { return venkatraman.New(weights, mwc.New(42)) }},
			{"Binary", func() solitaire.Sampler { return binary.New(weights, mwc.New(42)) }},
			{"Succinct", func() solitaire.Sampler { return succinct.New(weights, mwc.New(42)) }},
			{"Nonsystematic", func() solitaire.Sampler { return nonsystematic.New(weights, mwc.New(42)) }},
			{"Additive", func() solitaire.Sampler { return additive.New(weights, 0.01, mwc.New(42)) }},
			{"FiveTable", func() solitaire.Sampler { return fivetable.New(weights, mwc.New(42)) }},
			{"Naive", func() solitaire.Sampler { return naive.New(weights, mwc.New(42)) }},
		}

		for _, s := range samplers {
			sampler := s.factory()
			space := sampler.Space()
			b.Run(dist+"/"+s.name+"/space_"+strconv.FormatUint(space, 10), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = sampler.Draw()
				}
			})
		}
	}
}

func BenchmarkSamplers(b *testing.B) {
	n := 1000
	weights := make([]uint64, n)
	for i := 0; i < n; i++ {
		weights[i] = uint64(i + 1)
	}

	samplers := []struct {
		name    string
		factory func() solitaire.Sampler
	}{
		{"Walkers", func() solitaire.Sampler { return walkers.New(weights, mwc.New(42)) }},
		{"Vose", func() solitaire.Sampler { return vose.New(weights, mwc.New(42)) }},
		{"GuideTable", func() solitaire.Sampler { return guidetable.New(weights, mwc.New(42)) }},
		{"Systematic", func() solitaire.Sampler { return systematic.New(weights, mwc.New(42)) }},
		{"Venkatraman", func() solitaire.Sampler { return venkatraman.New(weights, mwc.New(42)) }},
		{"Binary", func() solitaire.Sampler { return binary.New(weights, mwc.New(42)) }},
		{"Succinct", func() solitaire.Sampler { return succinct.New(weights, mwc.New(42)) }},
		{"Nonsystematic", func() solitaire.Sampler { return nonsystematic.New(weights, mwc.New(42)) }},
		{"Additive", func() solitaire.Sampler { return additive.New(weights, 0.01, mwc.New(42)) }},
		{"FiveTable", func() solitaire.Sampler { return fivetable.New(weights, mwc.New(42)) }},
		{"Naive", func() solitaire.Sampler { return naive.New(weights, mwc.New(42)) }},
	}

	for _, s := range samplers {
		sampler := s.factory()
		space := sampler.Space()
		b.Run(s.name+"/space_"+strconv.FormatUint(space, 10), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = sampler.Draw()
			}
		})
	}
}
