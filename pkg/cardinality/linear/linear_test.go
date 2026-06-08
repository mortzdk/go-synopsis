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
