//
// urand_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package urand_test

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/pmu"
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"github.com/mortzdk/go-synopsis/pkg/urand/gorand"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
	"github.com/mortzdk/go-synopsis/pkg/urand/rdrand"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

func BenchmarkGenerators(b *testing.B) {
	generators := []struct {
		name string
		gen  urand.Source
	}{
		{"GoRand", gorand.New(42)},
		{"MWC", mwc.New(42)},
		{"Hardware", rdrand.New(42)},
		{"Xorshift", xorshift.New(42)},
	}

	for _, g := range generators {
		b.Run(g.name+"/Uint64", func(b *testing.B) {
			b.ResetTimer()
			p := pmu.Start()
			defer p.Stop(b)
			for i := 0; i < b.N; i++ {
				_ = g.gen.Uint64()
			}
		})
		b.Run(g.name+"/Float64", func(b *testing.B) {
			b.ResetTimer()
			p := pmu.Start()
			defer p.Stop(b)
			for i := 0; i < b.N; i++ {
				_ = g.gen.Float64()
			}
		})
	}
}
