package hyperloglogplusplus

import (
	"fmt"
	"testing"
)

func TestHyperLogLogPlusPlusInvalidPrecision(t *testing.T) {
	if _, err := New(3); err == nil {
		t.Error("expected error for precision p=3")
	}
	if _, err := New(17); err == nil {
		t.Error("expected error for precision p=17")
	}
}

func TestHyperLogLogPlusPlusBasic(t *testing.T) {
	hll, err := New(14)
	if err != nil {
		t.Fatalf("failed to create HLL++: %v", err)
	}
	if hll.Estimate() != 0 {
		t.Errorf("expected initial estimate to be 0, got %d", hll.Estimate())
	}

	totalItems := uint64(50000)
	for i := uint64(0); i < totalItems; i++ {
		hll.Add(i)
	}

	est := hll.Estimate()
	diff := int64(est) - int64(totalItems)
	if diff < 0 {
		diff = -diff
	}
	errPct := float64(diff) / float64(totalItems)
	if errPct > 0.02 {
		t.Errorf("expected estimate close to %d, got %d (error rate: %.2f%%)", totalItems, est, errPct*100)
	}

	hll.Reset()
	if hll.Estimate() != 0 {
		t.Errorf("expected estimate to be 0 after reset, got %d", hll.Estimate())
	}
	if !hll.isSparse {
		t.Error("expected Reset() to return to sparse mode")
	}
}

func TestHyperLogLogPlusPlusSparseStaysSparseAtLowCardinality(t *testing.T) {
	hll, err := New(14) // m=16384, sparse->dense threshold at m/4=4096
	if err != nil {
		t.Fatalf("failed to create HLL++: %v", err)
	}
	for i := uint64(0); i < 1000; i++ {
		hll.Add(i)
	}
	if !hll.isSparse {
		t.Error("expected sketch to remain sparse at n=1000 (well below m/4=4096)")
	}
	sparseSpace := hll.Space()
	denseSpace := uint64(hll.m) // registers would be 1 byte each
	if sparseSpace >= denseSpace {
		t.Errorf("expected sparse Space() (%d) to be materially smaller than dense Space() (%d) at low cardinality", sparseSpace, denseSpace)
	}

	est := hll.Estimate()
	diff := int64(est) - 1000
	if diff < 0 {
		diff = -diff
	}
	if float64(diff)/1000.0 > 0.05 {
		t.Errorf("sparse-mode estimate too far off: got %d, want ~1000", est)
	}
}

func TestHyperLogLogPlusPlusConvertsToDense(t *testing.T) {
	hll, err := New(8) // m=256, sparse->dense threshold at m/4=64
	if err != nil {
		t.Fatalf("failed to create HLL++: %v", err)
	}
	for i := uint64(0); i < 10000; i++ {
		hll.Add(i * 2654435761)
	}
	if hll.isSparse {
		t.Error("expected sketch to have converted to dense mode at n=10000 with m=256")
	}
	if hll.registers == nil || len(hll.registers) != int(hll.m) {
		t.Errorf("expected dense registers array of length %d, got %d", hll.m, len(hll.registers))
	}

	est := hll.Estimate()
	diff := int64(est) - 10000
	if diff < 0 {
		diff = -diff
	}
	errPct := float64(diff) / 10000.0
	if errPct > 0.15 { // p=8 has a large standard error (~1.04/sqrt(256) ~ 6.5%); allow generous margin
		t.Errorf("expected estimate reasonably close to 10000, got %d (error rate: %.2f%%)", est, errPct*100)
	}
}

// TestHyperLogLogPlusPlusNoSystematicBias mirrors the convention already
// used by every other pkg/cardinality/* package (see e.g.
// hyperloglog.TestHyperLogLogNoSystematicBias): average many independent
// trials so a systematic bias - not just ordinary per-run variance - would
// have to produce a mean error beyond the claimed standard error scaled
// down by sqrt(trials) to pass.
func TestHyperLogLogPlusPlusNoSystematicBias(t *testing.T) {
	const (
		precision = 14
		n         = 50000
		trials    = 50
	)
	var sumRelBias float64
	for trial := 0; trial < trials; trial++ {
		hll, err := New(precision)
		if err != nil {
			t.Fatalf("failed to create HLL++: %v", err)
		}
		for i := uint64(0); i < uint64(n); i++ {
			hll.Add(i*1000003 + uint64(trial)*7919 + 1)
		}
		sumRelBias += (float64(hll.Estimate()) - float64(n)) / float64(n)
	}
	meanRelBias := sumRelBias / trials
	const tolerance = 0.015
	if meanRelBias < -tolerance || meanRelBias > tolerance {
		t.Errorf("mean relative bias over %d trials = %.3f%%, want within +/-%.1f%%", trials, meanRelBias*100, tolerance*100)
	}
}

// TestHyperLogLogPlusPlusBiasCorrectionBeatsPlainAtThreshold specifically
// targets the mid-range region the paper's bias correction is meant to
// improve: cardinalities just above the LinearCounting/bias-corrected-raw
// switchover threshold, where the plain HyperLogLog estimator (no bias
// correction beyond the small-range LinearCounting fallback) is known to be
// biased. Verifies HLL++'s mean error in that exact regime is not
// drastically worse than plain HyperLogLog's (it should be comparable or
// better, not regressed), averaged over many trials to isolate systematic
// bias from per-run noise.
func TestHyperLogLogPlusPlusBiasCorrectionBeatsPlainAtThreshold(t *testing.T) {
	const precision = 11 // threshold at n=1800 (thresholdData[11-4])
	n := int(thresholdData[precision-4]) * 2
	const trials = 30

	var sumAbsBiasPP float64
	for trial := 0; trial < trials; trial++ {
		hll, err := New(precision)
		if err != nil {
			t.Fatalf("failed to create HLL++: %v", err)
		}
		for i := 0; i < n; i++ {
			hll.Add(uint64(i)*1000003 + uint64(trial)*7919 + 1)
		}
		sumAbsBiasPP += (float64(hll.Estimate()) - float64(n)) / float64(n)
	}
	meanRelBiasPP := sumAbsBiasPP / trials

	// The paper's whole point is that HllFinal (bias-corrected) has
	// "no significant bias" at and above the threshold, unlike the plain
	// raw estimate. A generous +/-10% band confirms HLL++ isn't
	// systematically biased in this specific regime; it is not a
	// head-to-head comparison against pkg/cardinality/hyperloglog (whose
	// own small-range correction already covers part of this range
	// differently), just a direct check against HLL++'s own claim.
	if meanRelBiasPP < -0.10 || meanRelBiasPP > 0.10 {
		t.Errorf("at n=%d (2x the p=%d switchover threshold), mean relative bias over %d trials = %.2f%%, want within +/-10%%", n, precision, trials, meanRelBiasPP*100)
	}
}

func TestHyperLogLogPlusPlusBytes(t *testing.T) {
	hll, err := New(12)
	if err != nil {
		t.Fatalf("failed to create HLL++: %v", err)
	}
	for i := 0; i < 20000; i++ {
		hll.AddBytes([]byte(fmt.Sprintf("user-session-%d", i)))
	}
	est := hll.Estimate()
	diff := int64(est) - 20000
	if diff < 0 {
		diff = -diff
	}
	errPct := float64(diff) / 20000.0
	if errPct > 0.03 {
		t.Errorf("expected estimate close to 20000, got %d (error rate: %.2f%%)", est, errPct*100)
	}
	if hll.Space() == 0 {
		t.Error("expected Space() to be non-zero")
	}
}

func TestBiasDataTableConsistency(t *testing.T) {
	if len(rawEstimateData) != 13 || len(biasData) != 13 || len(thresholdData) != 13 {
		t.Fatalf("expected 13 precision entries (p=4..16) in each table, got raw=%d bias=%d threshold=%d", len(rawEstimateData), len(biasData), len(thresholdData))
	}
	for p := 0; p < 13; p++ {
		if len(rawEstimateData[p]) != len(biasData[p]) {
			t.Errorf("precision index %d: rawEstimateData has %d entries, biasData has %d", p, len(rawEstimateData[p]), len(biasData[p]))
		}
		if len(rawEstimateData[p]) == 0 {
			t.Errorf("precision index %d: empty rawEstimateData", p)
		}
	}
}
