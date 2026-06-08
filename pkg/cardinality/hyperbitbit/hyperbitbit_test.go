package hyperbitbit

import (
	"fmt"
	"testing"
)

func TestHyperBitBitBasic(t *testing.T) {
	s := New()

	if s.Estimate() != 0 {
		t.Errorf("Expected estimate to be 0, got %d", s.Estimate())
	}

	// Add 5000 items
	for i := uint64(0); i < 5000; i++ {
		s.Add(i)
	}

	est := s.Estimate()
	diff := int64(est) - 5000
	if diff < 0 {
		diff = -diff
	}

	// HyperBitBit standard deviation is higher (typically ~10-15%), so we allow 25% for tests.
	errPct := float64(diff) / 5000.0
	if errPct > 0.25 {
		t.Errorf("Expected estimate to be close to 5000, got %d (error rate: %.2f%%)", est, errPct*100)
	}

	s.Reset()
	if s.Estimate() != 0 {
		t.Errorf("Expected estimate to be 0 after reset, got %d", s.Estimate())
	}
}

func TestHyperBitBitBytes(t *testing.T) {
	s := New()

	for i := 0; i < 2000; i++ {
		s.AddBytes([]byte(fmt.Sprintf("item-%d", i)))
	}

	est := s.Estimate()
	diff := int64(est) - 2000
	if diff < 0 {
		diff = -diff
	}

	errPct := float64(diff) / 2000.0
	if errPct > 0.25 {
		t.Errorf("Expected estimate to be close to 2000, got %d (error rate: %.2f%%)", est, errPct*100)
	}

	if s.Space() == 0 {
		t.Error("Expected Space() to be non-zero")
	}
}
