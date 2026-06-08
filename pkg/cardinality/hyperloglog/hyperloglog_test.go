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
