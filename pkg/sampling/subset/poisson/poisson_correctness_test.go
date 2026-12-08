package poisson_test

import (
	"math"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/sampling/subset/poisson"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// TestPoissonInclusionProbability verifies, per AGENTS.md's "Proof of
// Correctness" requirement, that every item's empirical inclusion frequency
// is close to its target weight (its marginal Bernoulli inclusion
// probability), using the same heterogeneous "skewed" weight mix as
// pkg/sampling/subset's own MaxErr benchmark (10% of items at weight 0.95,
// 90% at weight 0.05).
//
// Conditioning the independent-Bernoulli joint distribution on a fixed
// total drawn count S=s gives, for any two equal-size inclusion sets A, A':
//
//	P(A|S=s) / P(A'|S=s) = prod_{i in A} w_i/(1-w_i) / prod_{i in A'} w_i/(1-w_i)
//
// i.e. the conditional distribution is exactly proportional to each item's
// odds w_i/(1-w_i), not its raw weight w_i. Using raw weight as the alias
// selection weight systematically distorts the relative inclusion chances
// between the two weight tiers; a reference simulation of this exact
// distribution (see commit history) shows MaxErr ~0.20 with the
// uncorrected raw-weight scheme versus ~0.05 with the odds correction - a
// regression back to raw weight would clearly fail the tolerance below.
//
// A residual error remains even with the correct odds weighting: the total
// drawn count S is itself sampled from Poisson(lambda) as an approximation
// to the true Poisson-Binomial distribution, an approximation whose own
// error is bounded by Le Cam's theorem in terms of sum(w_i^2) - not small
// when individual weights aren't small, as here. That residual is an
// inherent, documented property of this approximate algorithm (see
// README.md), not a regression; the tolerance below comfortably admits it
// while still catching the much larger raw-weight regression.
func TestPoissonInclusionProbability(t *testing.T) {
	const (
		n      = 2000
		trials = 3000
		// See the reference-simulation comparison above: odds-corrected
		// MaxErr converges to ~0.05 for this distribution, comfortably
		// under this tolerance; raw-weight MaxErr converges to ~0.20.
		tolerance = 0.10
	)
	weights := make([]float64, n)
	for i := range weights {
		if i%10 == 0 {
			weights[i] = 0.95
		} else {
			weights[i] = 0.05
		}
	}

	counts := make([]int, n)
	src := mwc.New(99)
	s := poisson.New(weights, src)
	if s == nil {
		t.Fatal("Failed to create Poisson sampler")
	}
	for range trials {
		for _, idx := range s.Draw() {
			counts[idx]++
		}
	}

	for i, w := range weights {
		empirical := float64(counts[i]) / float64(trials)
		if math.Abs(empirical-w) > tolerance {
			t.Errorf("item %d (weight %.4f): empirical inclusion probability %.4f, want within %.4f", i, w, empirical, tolerance)
		}
	}
}
