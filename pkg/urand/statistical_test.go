//
// statistical_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package urand_test

import (
	"math"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/urand"
	"github.com/mortzdk/go-synopsis/pkg/urand/gorand"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
	"github.com/mortzdk/go-synopsis/pkg/urand/rdrand"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

// TestUniformDistribution performs a Chi-square goodness-of-fit test
// to verify that the generators distribute uniformly across [0, 1).
func TestUniformDistribution(t *testing.T) {
	numBuckets := 100
	iterations := 10000000 // 10^7 runs
	expected := float64(iterations) / float64(numBuckets)

	// Critical value for Chi-square with 99 degrees of freedom at alpha=0.001
	// is approx 148.23. If the statistic is higher, we reject the null hypothesis (uniformity).
	criticalValue := 150.0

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
			buckets := make([]int, numBuckets)
			for i := 0; i < iterations; i++ {
				val := g.gen.Float64()
				idx := int(val * float64(numBuckets))
				if idx >= numBuckets {
					idx = numBuckets - 1
				}
				buckets[idx]++
			}

			chiSquare := 0.0
			for _, count := range buckets {
				diff := float64(count) - expected
				chiSquare += (diff * diff) / expected
			}

			t.Logf("%s: Chi-square statistic = %f (critical = %f)", g.name, chiSquare, criticalValue)

			if chiSquare > criticalValue {
				t.Errorf("%s failed uniformity test: Chi-square %f > %f", g.name, chiSquare, criticalValue)
			}
		})
	}
}

// TestBitUniformity checks if bits in Uint64 are uniformly distributed.
func TestBitUniformity(t *testing.T) {
	iterations := 1000000
	expectedOnes := float64(iterations) * 64 / 2.0
	// Standard deviation for binomial is sqrt(N * p * (1-p))
	// For N bits (64*1M), p=0.5: stddev = sqrt(64M * 0.25) = sqrt(16M) = 4000.
	// 5 * stddev = 20000.
	tolerance := 30000.0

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
			var totalOnes uint64
			for i := 0; i < iterations; i++ {
				val := g.gen.Uint64()
				// Count ones in current 64-bit word
				var count int
				for val > 0 {
					val &= (val - 1)
					count++
				}
				totalOnes += uint64(count)
			}

			diff := math.Abs(float64(totalOnes) - expectedOnes)
			t.Logf("%s: Total 1s = %d, diff from expected = %f", g.name, totalOnes, diff)

			if diff > tolerance {
				t.Errorf("%s bit distribution is not uniform: diff %f > tolerance %f", g.name, diff, tolerance)
			}
		})
	}
}
