//
// urand_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package urand_test

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"github.com/mortzdk/go-synopsis/pkg/urand/gorand"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
	"github.com/mortzdk/go-synopsis/pkg/urand/rdrand"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
	"testing"
)

func TestGenerators(t *testing.T) {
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
		t.Run(g.name, func(t *testing.T) {
			// Basic health check
			for i := 0; i < 1000; i++ {
				val := g.gen.Float64()
				if val < 0 || val >= 1 {
					t.Errorf("Value %f out of range [0, 1)", val)
				}
			}
		})
	}
}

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
			for i := 0; i < b.N; i++ {
				_ = g.gen.Uint64()
			}
		})
		b.Run(g.name+"/Float64", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_ = g.gen.Float64()
			}
		})
	}
}
