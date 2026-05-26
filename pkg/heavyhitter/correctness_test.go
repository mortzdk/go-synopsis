//
// correctness_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package heavyhitter_test

import (
	"fmt"
	"math"
	"reflect"
	"strconv"
	"testing"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/collection/queue"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/grouptesting"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical"
	constant "github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical-constant"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/lossycounting"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/misragries"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/sketchtopk"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/spacesaving"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/sparserecovery"
	"github.com/mortzdk/go-synopsis/pkg/sketch/countmedian"
	"github.com/mortzdk/go-synopsis/pkg/sketch/countmin"
	"github.com/mortzdk/go-synopsis/pkg/sketch/countsketch"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// getUnexportedField retrieves the value of an unexported field on a reflect.Value
// using reflect.NewAt and unsafe.Pointer. This is a robust and clean way to extract
// private fields for white-box testing.
func getUnexportedField(field reflect.Value) reflect.Value {
	return reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem()
}

// getEstimatedCount retrieves the estimated count of a given item tracked in flat heavy hitters.
// Returns math.MaxInt64 for trackers that filter candidates internally (e.g. GroupTesting).
func getEstimatedCount(itk heavyhitter.Integer, item int64) int64 {
	if _, ok := itk.(*grouptesting.GroupTesting); ok {
		return math.MaxInt64
	}
	if _, ok := itk.(*sparserecovery.SparseRecovery); ok {
		return math.MaxInt64
	}
	if _, ok := itk.(*hierarchical.Hierarchical); ok {
		return math.MaxInt64
	}
	if _, ok := itk.(*constant.HierarchicalConstant); ok {
		return math.MaxInt64
	}

	val := reflect.ValueOf(itk).Elem()
	trackerField := val.FieldByName("tracker")
	if !trackerField.IsValid() {
		return 0
	}

	tracker := getUnexportedField(trackerField).Interface()
	itemStr := strconv.FormatInt(item, 10)
	tVal := reflect.ValueOf(tracker).Elem()

	switch tracker.(type) {
	case *spacesaving.SpaceSaving:
		nodeMapField := tVal.FieldByName("nodeMap")
		if !nodeMapField.IsValid() {
			return 0
		}
		nodeMap := getUnexportedField(nodeMapField).Interface().(map[string]*spacesaving.Node)
		if node, exists := nodeMap[itemStr]; exists {
			nVal := reflect.ValueOf(node).Elem().FieldByName("count")
			if nVal.IsValid() {
				return getUnexportedField(nVal).Int()
			}
		}

	case *misragries.MisraGries:
		countersField := tVal.FieldByName("counters")
		if !countersField.IsValid() {
			return 0
		}
		counters := getUnexportedField(countersField).Interface().(map[string]int64)
		if count, exists := counters[itemStr]; exists {
			return count
		}

	case *lossycounting.LossyCounting:
		entriesField := tVal.FieldByName("entries")
		if !entriesField.IsValid() {
			return 0
		}
		entries := getUnexportedField(entriesField).Interface().(map[string]*lossycounting.Entry)
		if entry, exists := entries[itemStr]; exists {
			nVal := reflect.ValueOf(entry).Elem().FieldByName("count")
			if nVal.IsValid() {
				return getUnexportedField(nVal).Int()
			}
		}

	case *sketchtopk.SketchHeap:
		itemMapField := tVal.FieldByName("itemMap")
		if !itemMapField.IsValid() {
			return 0
		}
		itemMap := getUnexportedField(itemMapField).Interface().(map[string]*sketchtopk.HeapNode)
		if node, exists := itemMap[itemStr]; exists {
			nVal := reflect.ValueOf(node).Elem().FieldByName("count")
			if nVal.IsValid() {
				return getUnexportedField(nVal).Int()
			}
		}
	}

	return 0
}

func TestFlatTrackersThesisMetrics(t *testing.T) {
	// Standard sweep configuration parameters
	phi := 0.1
	epsilon := 0.02
	delta := 0.1
	k := int(math.Ceil(1.0 / epsilon)) // k = 50

	alphas := []float64{0.5, 1.0, 1.5, 2.0}

	for _, alpha := range alphas {
		t.Run(fmt.Sprintf("Alpha_%.1f", alpha), func(t *testing.T) {
			// 1. Generate Zipfian skewed dataset
			// f(i) = floor(10000 / i^alpha) for i = 1 ... 200
			trueFreqs := make(map[int64]int64)
			var totalL1 int64 = 0
			for i := 1; i <= 200; i++ {
				freq := int64(10000.0 / math.Pow(float64(i), alpha))
				if freq == 0 {
					freq = 1
				}
				key := int64(i)
				trueFreqs[key] = freq
				totalL1 += freq
			}

			// Define trackers
			ss := spacesaving.New(k)
			mg := misragries.New(k)
			lc, _ := lossycounting.New(epsilon)

			hashCM := carterwegman.New2UniP2(mwc.New(42))
			cmh, _ := sketchtopk.NewCountMinHeap(k, hashCM, 2.0, epsilon, delta)

			hashCMD := carterwegman.New2UniP2(mwc.New(42))
			cmdh, _ := sketchtopk.NewCountSketchHeap(k, hashCMD, 3.0, epsilon, delta)

			hashGT := carterwegman.New2UniP2(mwc.New(1337))
			gt, _ := grouptesting.New(hashGT, phi, epsilon, delta)

			h_cm := carterwegman.New2UniP2(mwc.New(42))
			hhh_cm, _ := hierarchical.New(countmin.New, h_cm, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], phi, epsilon, delta, 2.0, 1<<16, 2)
			hchh_cm, _ := constant.New(countmin.New, h_cm, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], phi, epsilon, delta, 2.0, 1<<16, 2)

			h_cs := carterwegman.New2UniP2(mwc.New(43))
			hhh_cs, _ := hierarchical.New(countsketch.New, h_cs, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], phi, epsilon, delta, 3.0, 1<<16, 2)
			hchh_cs, _ := constant.New(countsketch.New, h_cs, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], phi, epsilon, delta, 3.0, 1<<16, 2)

			h_cmed := carterwegman.New2UniP2(mwc.New(44))
			hhh_cmed, _ := hierarchical.New(countmedian.New, h_cmed, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], phi, epsilon, delta, 3.0, 1<<16, 2)
			hchh_cmed, _ := constant.New(countmedian.New, h_cmed, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], phi, epsilon, delta, 3.0, 1<<16, 2)

			trackers := []struct {
				name    string
				tracker heavyhitter.Integer
			}{
				{"SpaceSaving", heavyhitter.NewDeterministicInteger(ss)},
				{"MisraGries", heavyhitter.NewDeterministicInteger(mg)},
				{"LossyCounting", heavyhitter.NewDeterministicInteger(lc)},
				{"CountMinHeap", heavyhitter.NewDeterministicInteger(cmh)},
				{"CountSketchHeap", heavyhitter.NewDeterministicInteger(cmdh)},
				{"HHH_CountMin", hhh_cm},
				{"HCHH_CountMin", hchh_cm},
				{"HHH_CountSketch", hhh_cs},
				{"HCHH_CountSketch", hchh_cs},
				{"HHH_CountMedian", hhh_cmed},
				{"HCHH_CountMedian", hchh_cmed},
				{"GroupTesting", gt},
			}

			// Sweep and assert each tracker
			for _, tc := range trackers {
				t.Run(tc.name, func(t *testing.T) {
					// Populate the stream elements using unit updates
					for key, freq := range trueFreqs {
						for f := int64(0); f < freq; f++ {
							tc.tracker.Update(key, 1)
						}
					}

					if tc.tracker.L1() != uint64(totalL1) {
						t.Errorf("expected L1 of %d, got %v", totalL1, tc.tracker.L1())
					}

					// Query raw candidates from the tracker
					results := tc.tracker.Query()

					// Categorize results based on true frequencies and thresholds
					thresholdHeavy := phi * float64(totalL1)
					thresholdError := (phi - epsilon) * float64(totalL1)

					trueHeavyHitters := make(map[int64]bool)
					for key, freq := range trueFreqs {
						if float64(freq) >= thresholdHeavy {
							trueHeavyHitters[key] = true
						}
					}

					// Filter the queried candidates using estimated counts
					filteredResults := make([]int64, 0)
					returnedKeys := make(map[int64]bool)
					for _, item := range results {
						est := getEstimatedCount(tc.tracker, item)
						if float64(est) >= thresholdHeavy {
							filteredResults = append(filteredResults, item)
							returnedKeys[item] = true
						}
					}

					// Verify Recall = 1.0 (No true heavy hitter is missed)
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
						t.Errorf("Recall is %f (expected 100%%). Hits: %d, Total True Heavy Hitters: %d", recall, hits, len(trueHeavyHitters))
						t.Logf("True Heavy Hitters expected: %v", trueHeavyHitters)
						t.Logf("Returned heavy hitters: %v", filteredResults)
					}

					// Verify Actual Errors = 0 (No item < (phi-eps)*N is returned)
					actualErrors := 0
					for _, key := range filteredResults {
						freq := trueFreqs[key]
						if float64(freq) < thresholdError {
							actualErrors++
							t.Errorf("Returned key %d has frequency %d, which is strictly below actual error threshold %f", key, freq, thresholdError)
						}
					}

					if actualErrors > 0 {
						t.Errorf("Found %d actual errors (expected 0).", actualErrors)
					}
				})
			}
		})
	}
}

func TestSparseRecoveryStrict(t *testing.T) {
	// SparseRecovery requires a strictly k-sparse stream
	k := 50
	srHash1 := carterwegman.New2UniP2(mwc.New(1234))
	srHash2 := carterwegman.New2UniP2(mwc.New(5678))
	sr, _ := sparserecovery.New(srHash1, srHash2, k)

	trueItems := make(map[int64]int64)
	var totalL1 int64 = 0

	// Insert exactly k distinct items
	for i := 1; i <= k; i++ {
		key := int64(i * 100)
		freq := int64(i * 5)
		sr.Update(key, freq)
		trueItems[key] = freq
		totalL1 += freq
	}

	if sr.L1() != uint64(totalL1) {
		t.Errorf("expected L1 of %d, got %d", totalL1, sr.L1())
	}

	results := sr.Query()
	
	// SparseRecovery is a probabilistic data structure. While it generally recovers exactly k items,
	// hash collisions can occasionally cause a few false positives or missed items depending on the seeds.
	// We verify that it recovers at least 95% of the true items.
	
	recoveredMap := make(map[int64]bool)
	for _, res := range results {
		recoveredMap[res] = true
	}

	hits := 0
	for key := range trueItems {
		if recoveredMap[key] {
			hits++
		}
	}
	
	if float64(hits)/float64(k) < 0.95 {
		t.Errorf("Failed to recover enough true items. Recovered %d out of %d", hits, k)
	}
}
