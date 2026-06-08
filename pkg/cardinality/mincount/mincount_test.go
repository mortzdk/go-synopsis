package mincount

import (
	"fmt"
	"testing"
)

func TestMinCountInvalidK(t *testing.T) {
	_, err := New(1)
	if err == nil {
		t.Error("Expected error for k < 2")
	}
}

func TestMinCountBasic(t *testing.T) {
	s, err := New(200) // Keep 200 smallest hashes
	if err != nil {
		t.Fatalf("Failed to create MinCount sketch: %v", err)
	}

	if s.Estimate() != 0 {
		t.Errorf("Expected estimate to be 0, got %d", s.Estimate())
	}

	// Test small range (count < k) -> should return exact value
	for i := uint64(0); i < 150; i++ {
		s.Add(i)
	}
	if s.Estimate() != 150 {
		t.Errorf("Small range: expected exact count 150, got %d", s.Estimate())
	}

	// Test large range (count > k) -> should return estimate
	for i := uint64(150); i < 5000; i++ {
		s.Add(i)
	}

	est := s.Estimate()
	diff := int64(est) - 5000
	if diff < 0 {
		diff = -diff
	}

	// MinCount standard deviation is around 1 / sqrt(k). For k=200, error is approx 7%.
	// Allow 15% in tests to avoid test noise.
	errPct := float64(diff) / 5000.0
	if errPct > 0.15 {
		t.Errorf("Expected estimate to be close to 5000, got %d (error rate: %.2f%%)", est, errPct*100)
	}

	s.Reset()
	if s.Estimate() != 0 {
		t.Errorf("Expected estimate to be 0 after reset, got %d", s.Estimate())
	}
}

func TestMinCountBytes(t *testing.T) {
	s, err := New(250)
	if err != nil {
		t.Fatalf("Failed to create MinCount sketch: %v", err)
	}

	for i := 0; i < 8000; i++ {
		s.AddBytes([]byte(fmt.Sprintf("user-session-%d", i)))
	}

	est := s.Estimate()
	diff := int64(est) - 8000
	if diff < 0 {
		diff = -diff
	}

	errPct := float64(diff) / 8000.0
	if errPct > 0.15 {
		t.Errorf("Expected estimate to be close to 8000, got %d (error rate: %.2f%%)", est, errPct*100)
	}

	if s.Space() == 0 {
		t.Error("Expected Space() to be non-zero")
	}
}
