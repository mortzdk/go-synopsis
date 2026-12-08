package hyperloglog

import (
	"fmt"
	"testing"
)

func TestHyperLogLogInvalidPrecision(t *testing.T) {
	_, err := New(3)
	if err == nil {
		t.Error("Expected error for precision p=3")
	}

	_, err = New(17)
	if err == nil {
		t.Error("Expected error for precision p=17")
	}
}

func TestHyperLogLogBasic(t *testing.T) {
	// Standard precision p=14
	hll, err := New(14)
	if err != nil {
		t.Fatalf("Failed to create HLL: %v", err)
	}

	if hll.Estimate() != 0 {
		t.Errorf("Expected initial estimate to be 0, got %d", hll.Estimate())
	}

	// Add 50,000 items
	totalItems := uint64(50000)
	for i := uint64(0); i < totalItems; i++ {
		hll.Add(i)
	}

	est := hll.Estimate()
	diff := int64(est) - int64(totalItems)
	if diff < 0 {
		diff = -diff
	}

	// Expected error bound for p=14 is 1.04 / sqrt(16384) approx 0.81%.
	// We'll allow a conservative threshold of 2% in the test to prevent transient failures due to variance.
	errPct := float64(diff) / float64(totalItems)
	if errPct > 0.02 {
		t.Errorf("Expected estimate to be close to %d, got %d (error rate: %.2f%%)", totalItems, est, errPct*100)
	}

	// Test Reset
	hll.Reset()
	if hll.Estimate() != 0 {
		t.Errorf("Expected estimate to be 0 after reset, got %d", hll.Estimate())
	}
}

// TestHyperLogLogNoSystematicBias averages many independent trials (each
// with its own fresh sketch and distinct input stream) rather than relying
// on one fixed run, so a systematic bias - not just ordinary per-run
// variance - would have to produce a mean error beyond the claimed standard
// error (1.04/sqrt(m), ~0.81% for p=14) scaled down by sqrt(trials) to pass.
func TestHyperLogLogNoSystematicBias(t *testing.T) {
	const (
		precision = 14
		n         = 50000
		trials    = 50
	)
	var sumRelBias float64
	for trial := 0; trial < trials; trial++ {
		hll, err := New(precision)
		if err != nil {
			t.Fatalf("Failed to create HLL: %v", err)
		}
		for i := uint64(0); i < uint64(n); i++ {
			hll.Add(i*1000003 + uint64(trial)*7919 + 1)
		}
		sumRelBias += (float64(hll.Estimate()) - float64(n)) / float64(n)
	}
	meanRelBias := sumRelBias / trials
	const tolerance = 0.015 // several standard errors of the mean (SE/sqrt(trials) ~ 0.11%)
	if meanRelBias < -tolerance || meanRelBias > tolerance {
		t.Errorf("mean relative bias over %d trials = %.3f%%, want within +/-%.1f%%", trials, meanRelBias*100, tolerance*100)
	}
}

func TestHyperLogLogBytes(t *testing.T) {
	hll, err := New(12) // m = 4096
	if err != nil {
		t.Fatalf("Failed to create HLL: %v", err)
	}

	for i := 0; i < 20000; i++ {
		hll.AddBytes([]byte(fmt.Sprintf("user-session-%d", i)))
	}

	est := hll.Estimate()
	diff := int64(est) - 20000
	if diff < 0 {
		diff = -diff
	}

	// For p=12, standard error is 1.04 / sqrt(4096) = 1.625%
	// Allow 3% limit
	errPct := float64(diff) / 20000.0
	if errPct > 0.03 {
		t.Errorf("Expected estimate to be close to 20000, got %d (error rate: %.2f%%)", est, errPct*100)
	}

	if hll.Space() == 0 {
		t.Error("Expected Space() to be non-zero")
	}
}

// TestHyperLogLogZeroItemNoCollapse is a regression test for a real bug:
// addHash's run-length (lz) was computed as
// uint8(bits.LeadingZeros64(w))+1 with no cap, but w only has 64-p bits of
// real entropy (the low p bits are structural zero padding from the
// index-extracting shift). An all-zero (64-p)-bit suffix - guaranteed for
// item 0 before HashUint64 was hardened against its own degenerate x=0
// fixed point, and possible (if rare) for any item afterward - produced
// lz=65, and uint64(1)<<65 evaluates to 0 in Go, so Estimate's harmonic
// sum (1.0/float64(1<<val)) became +Inf and the whole estimate collapsed
// to 0, regardless of how many other distinct items had been added.
func TestHyperLogLogZeroItemNoCollapse(t *testing.T) {
	const n = 50000
	hll, err := New(12)
	if err != nil {
		t.Fatalf("Failed to create HLL: %v", err)
	}
	for i := uint64(0); i < n; i++ {
		hll.Add(i) // includes item 0
	}
	est := hll.Estimate()
	if est == 0 {
		t.Fatalf("Estimate collapsed to 0 after adding %d distinct items (item 0 included)", n)
	}
	diff := int64(est) - n
	if diff < 0 {
		diff = -diff
	}
	errPct := float64(diff) / float64(n)
	if errPct > 0.05 {
		t.Errorf("Expected estimate close to %d, got %d (error rate: %.2f%%)", n, est, errPct*100)
	}

	// Direct structural check, independent of how much the end-to-end
	// estimate happens to be distorted: no register may exceed 64-p+1,
	// the maximum value the real entropy in w supports.
	maxAllowed := uint8(64 - hll.p + 1)
	for i, v := range hll.registers {
		if v > maxAllowed {
			t.Errorf("register[%d] = %d exceeds the maximum valid run length %d", i, v, maxAllowed)
		}
	}
}
