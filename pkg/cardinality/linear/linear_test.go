package linear

import (
	"fmt"
	"testing"
)

func TestLinearCountingBasic(t *testing.T) {
	lc := New(65536)

	if lc.Estimate() != 0 {
		t.Errorf("Expected estimate to be 0, got %d", lc.Estimate())
	}

	// Add 10000 unique items
	for i := uint64(0); i < 10000; i++ {
		lc.Add(i)
	}

	est := lc.Estimate()
	diff := int64(est) - 10000
	if diff < 0 {
		diff = -diff
	}

	// For Linear Counting with m=65536, error at n=10000 should be well within 5%
	errPct := float64(diff) / 10000.0
	if errPct > 0.05 {
		t.Errorf("Expected estimate to be close to 10000, got %d (error rate: %.2f%%)", est, errPct*100)
	}

	// Test Reset
	lc.Reset()
	if lc.Estimate() != 0 {
		t.Errorf("Expected estimate to be 0 after reset, got %d", lc.Estimate())
	}
}

// TestLinearCountingNoSystematicBias averages many independent trials (each
// with its own fresh sketch and distinct input stream) to isolate a
// systematic estimator bias from ordinary per-run variance, which a single
// fixed run cannot reliably distinguish.
func TestLinearCountingNoSystematicBias(t *testing.T) {
	const (
		m      = 65536
		n      = 10000
		trials = 50
	)
	var sumRelBias float64
	for trial := 0; trial < trials; trial++ {
		lc := New(m)
		for i := uint64(0); i < uint64(n); i++ {
			lc.Add(i*1000003 + uint64(trial)*7919 + 1)
		}
		sumRelBias += (float64(lc.Estimate()) - float64(n)) / float64(n)
	}
	meanRelBias := sumRelBias / trials
	const tolerance = 0.02
	if meanRelBias < -tolerance || meanRelBias > tolerance {
		t.Errorf("mean relative bias over %d trials = %.3f%%, want within +/-%.1f%%", trials, meanRelBias*100, tolerance*100)
	}
}

func TestLinearCountingBytes(t *testing.T) {
	lc := New(65536)

	// Add unique bytes
	for i := 0; i < 5000; i++ {
		lc.AddBytes([]byte(fmt.Sprintf("item-%d", i)))
	}

	est := lc.Estimate()
	diff := int64(est) - 5000
	if diff < 0 {
		diff = -diff
	}

	errPct := float64(diff) / 5000.0
	if errPct > 0.05 {
		t.Errorf("Expected estimate to be close to 5000, got %d (error rate: %.2f%%)", est, errPct*100)
	}

	if lc.Space() == 0 {
		t.Error("Expected Space() to be non-zero")
	}
}
