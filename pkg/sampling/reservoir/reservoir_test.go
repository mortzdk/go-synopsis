package reservoir_test

import (
	"math"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/chao"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/efraimidis"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/exact"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/exactwalkers"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/rstree"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/systematic"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func TestFixedSizeReservoirSamplers_Correctness(t *testing.T) {
	rng := mwc.New(54321)
	weightsF := []float64{10.0, 30.0, 60.0} // sum is 100.0, target ratio is 0.1, 0.3, 0.6
	weightsU := []uint64{10, 30, 60}
	k := 2
	iterations := 100000

	samplers := []struct {
		name    string
		sampler reservoir.OfflineSampler
	}{
		{"Exact", exact.New(k, weightsF, rng)},
		{"ExactWalkers", exactwalkers.New(k, weightsU, rng)},
		{"RSTree", rstree.New(k, weightsF, rng)},
		{"Efraimidis", efraimidis.New(k, weightsF, rng)},
		{"Chao", chao.New(k, weightsF, rng)},
		{"Systematic", systematic.New(k, weightsF, rng)},
	}

	for _, tc := range samplers {
		t.Run(tc.name, func(t *testing.T) {
			firstCounts := make([]int, len(weightsF))
			overallCounts := make([]int, len(weightsF))

			for i := 0; i < iterations; i++ {
				drawn := tc.sampler.Draw()
				if len(drawn) != k {
					t.Fatalf("Expected exactly %d elements, got %d", k, len(drawn))
				}

				// Check uniqueness (without replacement)
				seen := make(map[uint64]bool)
				for _, idx := range drawn {
					if idx >= uint64(len(weightsF)) {
						t.Fatalf("Sampled index out of bounds: %d", idx)
					}
					if seen[idx] {
						t.Fatalf("Duplicate index found in draw: %d", idx)
					}
					seen[idx] = true
					overallCounts[idx]++
				}

				// Record first element selection for probability checking
				if len(drawn) > 0 {
					firstCounts[drawn[0]]++
				}
			}

			// Verify counts match expected math
			maxErr := 0.0
			tolerance := 0.01

			if tc.name == "Chao" || tc.name == "Systematic" {
				// For Chao and Systematic (which shuffle the final output), we verify overall inclusion probabilities.
				var expectedOverall []float64
				if tc.name == "Chao" {
					// Chao streaming uniform replacement on N=3 yields exactly {0.5, 0.5, 1.0}
					expectedOverall = []float64{0.5, 0.5, 1.0}
				} else {
					// Systematic Stratified pre-extracts certainty units and systematically selects remaining from {10, 30} with strict weights ratio: {0.25, 0.75, 1.0}
					expectedOverall = []float64{0.25, 0.75, 1.0}
				}

				for i, exp := range expectedOverall {
					empProb := float64(overallCounts[i]) / float64(iterations)
					err := math.Abs(empProb - exp)
					if err > maxErr {
						maxErr = err
					}
				}
			} else {
				// For standard exact/PPS samplers, verify first-selected element matches expected weights ratio:
				expectedFirst := []float64{0.1, 0.3, 0.6}
				for i, exp := range expectedFirst {
					empProb := float64(firstCounts[i]) / float64(iterations)
					err := math.Abs(empProb - exp)
					if err > maxErr {
						maxErr = err
					}
				}
			}

			if maxErr > tolerance {
				t.Errorf("Max error %.6f exceeded tolerance %.6f for %s", maxErr, tolerance, tc.name)
			}
		})
	}
}

func TestReservoirSamplers_LargeDataset(t *testing.T) {
	rng := mwc.New(12345)
	n := 1000
	k := 100

	// Generate random float and uint64 weights
	weightsF := make([]float64, n)
	weightsU := make([]uint64, n)
	for i := 0; i < n; i++ {
		weightsF[i] = float64(i+1) / float64(n)
		weightsU[i] = uint64(i + 1)
	}

	samplers := []struct {
		name    string
		sampler reservoir.OfflineSampler
	}{
		{"Exact", exact.New(k, weightsF, rng)},
		{"ExactWalkers", exactwalkers.New(k, weightsU, rng)},
		{"RSTree", rstree.New(k, weightsF, rng)},
		{"Efraimidis", efraimidis.New(k, weightsF, rng)},
		{"Chao", chao.New(k, weightsF, rng)},
		{"Systematic", systematic.New(k, weightsF, rng)},
	}

	for _, tc := range samplers {
		drawn := tc.sampler.Draw()
		if len(drawn) != k {
			t.Errorf("%s expected %d drawn elements, got %d", tc.name, k, len(drawn))
		}
		// Verify uniqueness
		seen := make(map[uint64]bool)
		for _, idx := range drawn {
			if idx >= uint64(n) {
				t.Errorf("%s drawn invalid index: %d", tc.name, idx)
			}
			if seen[idx] {
				t.Errorf("%s produced duplicate index: %d", tc.name, idx)
			}
			seen[idx] = true
		}
	}
}
