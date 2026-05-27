//
// turnstile_correctness_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package heavyhitter_test

import (
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/collection/queue"
	"github.com/mortzdk/go-synopsis/pkg/frequencyestimation/countmedian"
	"github.com/mortzdk/go-synopsis/pkg/frequencyestimation/countmin"
	"github.com/mortzdk/go-synopsis/pkg/frequencyestimation/countsketch"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/grouptesting"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical"
	constant "github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical-constant"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/sparserecovery"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

type distType string

const (
	distUniform distType = "Uniform"
	distSkewed  distType = "Skewed"
	distSparse  distType = "Sparse"
)

type update struct {
	item  int64
	delta int64
}

// generateStrictTurnstileStream generates a stream of updates (additions and deletions)
// where the cumulative frequency of any item is guaranteed to never drop below 0.
func generateStrictTurnstileStream(dtype distType, streamSize int, universe int64, seed int64) ([]update, map[int64]int64) {
	rng := rand.New(rand.NewSource(seed))
	currentFreqs := make(map[int64]int64)
	updates := make([]update, 0, streamSize)

	// Helper to generate a key according to the distribution
	var genKey func() int64
	switch dtype {
	case distUniform:
		genKey = func() int64 {
			return rng.Int63n(universe) + 1
		}
	case distSkewed:
		zipf := rand.NewZipf(rng, 1.1, 1.0, uint64(universe-1))
		genKey = func() int64 {
			return int64(zipf.Uint64()) + 1
		}
	case distSparse:
		// 95% of updates are concentrated on a few heavy hitters, 5% on others
		genKey = func() int64 {
			if rng.Float64() < 0.95 {
				return rng.Int63n(5) + 1 // Heavy hitters
			}
			return rng.Int63n(universe) + 1
		}
	}

	for i := 0; i < streamSize; i++ {
		key := genKey()
		freq := currentFreqs[key]

		// strict turnstile: if frequency is > 0, we can choose to delete/decrement with some probability
		if freq > 0 && rng.Float64() < 0.3 {
			// Decrement update
			updates = append(updates, update{item: key, delta: -1})
			currentFreqs[key]--
		} else {
			// Increment update
			updates = append(updates, update{item: key, delta: 1})
			currentFreqs[key]++
		}
	}

	// Filter out elements that ended up with 0 frequency
	finalFreqs := make(map[int64]int64)
	for k, v := range currentFreqs {
		if v > 0 {
			finalFreqs[k] = v
		}
	}

	return updates, finalFreqs
}

func TestTurnstileHeavyHitters(t *testing.T) {
	phi := 0.1
	epsilon := 0.02
	delta := 0.1
	streamSize := 10000
	universe := int64(100)

	distributions := []distType{distUniform, distSkewed, distSparse}

	for _, dtype := range distributions {
		t.Run(string(dtype), func(t *testing.T) {
			updates, trueFreqs := generateStrictTurnstileStream(dtype, streamSize, universe, 42)

			// Compute total final L1 count (sum of all positive frequencies)
			var totalL1 int64 = 0
			for _, freq := range trueFreqs {
				totalL1 += freq
			}

			// Instantiate heavy hitter trackers supporting the Turnstile model
			h_cm := carterwegman.New2UniP2(mwc.New(101))
			hhh_cm, _ := hierarchical.New(countmin.New, h_cm, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], phi, epsilon, delta, 2.0, universe+1, 2)
			hchh_cm, _ := constant.New(countmin.New, h_cm, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], phi, epsilon, delta, 2.0, universe+1, 2)

			h_cs := carterwegman.New2UniP2(mwc.New(102))
			hhh_cs, _ := hierarchical.New(countsketch.New, h_cs, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], phi, epsilon, delta, 3.0, universe+1, 2)
			hchh_cs, _ := constant.New(countsketch.New, h_cs, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], phi, epsilon, delta, 3.0, universe+1, 2)

			h_cmed := carterwegman.New2UniP2(mwc.New(103))
			hhh_cmed, _ := hierarchical.New(countmedian.New, h_cmed, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], phi, epsilon, delta, 3.0, universe+1, 2)
			hchh_cmed, _ := constant.New(countmedian.New, h_cmed, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], phi, epsilon, delta, 3.0, universe+1, 2)

			hashGT := carterwegman.New2UniP2(mwc.New(104))
			gt, _ := grouptesting.New(hashGT, phi, epsilon, delta)

			trackers := []struct {
				name    string
				tracker heavyhitter.Integer
			}{
				{"Hierarchical_CountMin", hhh_cm},
				{"Hierarchical_Constant_CountMin", hchh_cm},
				{"Hierarchical_CountSketch", hhh_cs},
				{"Hierarchical_Constant_CountSketch", hchh_cs},
				{"Hierarchical_CountMedian", hhh_cmed},
				{"Hierarchical_Constant_CountMedian", hchh_cmed},
				{"GroupTesting", gt},
			}

			for _, tc := range trackers {
				t.Run(tc.name, func(t *testing.T) {
					// 1. Stream the turnstile updates
					for _, up := range updates {
						tc.tracker.Update(up.item, up.delta)
					}

					// Verify active total L1 matches
					if tc.tracker.L1() != uint64(totalL1) {
						t.Errorf("expected L1 of %d, got %v", totalL1, tc.tracker.L1())
					}

					// 2. Query heavy hitter candidates
					results := tc.tracker.Query()
					returnedKeys := make(map[int64]bool)
					for _, res := range results {
						returnedKeys[res] = true
					}

					// 3. Define the correctness/accuracy thresholds
					thresholdHeavy := phi * float64(totalL1)
					thresholdError := (phi - epsilon) * float64(totalL1)

					trueHeavyHitters := make(map[int64]bool)
					for key, freq := range trueFreqs {
						if float64(freq) >= thresholdHeavy {
							trueHeavyHitters[key] = true
						}
					}

					// 4. Verify Recall (every true heavy hitter is returned)
					hits := 0
					for th := range trueHeavyHitters {
						if returnedKeys[th] {
							hits++
						}
					}

					recall := 1.0
					if len(trueHeavyHitters) > 0 {
						recall = float64(hits) / float64(len(trueHeavyHitters))
					}

					if recall < 1.0 {
						t.Errorf("Recall is %f (expected 100%%). Hits: %d, True heavy hitters expected: %d", recall, hits, len(trueHeavyHitters))
					}

					// 5. Verify Error bounds (no item with frequency strictly below (phi-epsilon)*N is returned)
					for key := range returnedKeys {
						freq := trueFreqs[key]
						if float64(freq) < thresholdError {
							t.Errorf("Returned key %d has frequency %d, which violates strict error bound %f", key, freq, thresholdError)
						}
					}
				})
			}
		})
	}
}

func TestTurnstileSparseRecovery(t *testing.T) {
	// SparseRecovery is designed specifically for turnstile recovery of strictly k-sparse vectors.
	k := 30
	srHash1 := carterwegman.New2UniP2(mwc.New(777))
	srHash2 := carterwegman.New2UniP2(mwc.New(888))
	sr, _ := sparserecovery.New(srHash1, srHash2, k)

	// Generate a strict turnstile stream for at most k items
	rng := rand.New(rand.NewSource(1234))
	trueFreqs := make(map[int64]int64)

	// Stream updates for exactly k elements
	for i := 1; i <= k; i++ {
		key := int64(i * 10)
		// Perform multiple additions/deletions ensuring strict turnstile
		add1 := rng.Int63n(100) + 10
		sr.Update(key, add1)
		trueFreqs[key] += add1

		sub := rng.Int63n(add1 - 5) // ensure > 0
		sr.Update(key, -sub)
		trueFreqs[key] -= sub
	}

	var totalL1 int64 = 0
	for _, freq := range trueFreqs {
		totalL1 += freq
	}

	if sr.L1() != uint64(totalL1) {
		t.Errorf("expected L1 of %d, got %v", totalL1, sr.L1())
	}

	// Query recovery
	results := sr.Query()
	returnedKeys := make(map[int64]bool)
	for _, res := range results {
		returnedKeys[res] = true
	}

	// Verify all k sparse items are recovered perfectly (100% recall)
	for key := range trueFreqs {
		if !returnedKeys[key] {
			t.Errorf("SparseRecovery failed to recover item %d", key)
		}
	}
}
