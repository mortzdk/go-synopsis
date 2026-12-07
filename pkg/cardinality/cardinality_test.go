//
// correctness_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package cardinality_test

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/cardinality/hyperbitbit"
)

// TestHyperBitBitNoSystematicBias guards against a regression where the
// selection condition in HyperBitBit64's Add used a strict "r(x) > T"
// comparison, matching a typo in the published Algorithm 2 listing
// ("Bit-array-based alternatives to HyperLogLog", Janson, Lumbroso &
// Sedgewick) that contradicts the paper's own stated selection probability
// ("at least T trailing 1s" is selected with probability 2^-T, i.e.
// r(x) >= T) and its own Appendix B code, which correctly uses >=. The
// strict form halves the true selection probability, producing a
// systematic ~40-50% underestimate at every scale tested, not just higher
// variance -- averaging many independent trials isolates this from
// ordinary per-run noise, which a single-run accuracy test would not
// reliably catch.
func TestHyperBitBitNoSystematicBias(t *testing.T) {
	for _, n := range []int{1000, 100000} {
		const trials = 100
		var sumRelBias float64
		for trial := 0; trial < trials; trial++ {
			s := hyperbitbit.New()
			for i := uint64(0); i < uint64(n); i++ {
				s.Add(i*1000003 + uint64(trial)*7919 + 1)
			}
			sumRelBias += (float64(s.Estimate()) - float64(n)) / float64(n)
		}
		meanRelBias := sumRelBias / trials
		if meanRelBias < -0.2 || meanRelBias > 0.2 {
			t.Errorf("n=%d: mean relative bias over %d trials = %.2f%%, want within +/-20%% (systematic bias, not just per-run variance)", n, trials, meanRelBias*100)
		}
	}
}
