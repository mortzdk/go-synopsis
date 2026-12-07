package fm

import (
	"fmt"
	"testing"
)

func TestFMInvalidPrecision(t *testing.T) {
	_, err := New(3)
	if err == nil {
		t.Error("Expected error for precision p=3")
	}

	_, err = New(17)
	if err == nil {
		t.Error("Expected error for precision p=17")
	}
}

func TestFMBasic(t *testing.T) {
	s, err := New(10) // m = 1024 bitmaps
	if err != nil {
		t.Fatalf("Failed to create FM sketch: %v", err)
	}

	if s.Estimate() != 0 {
		t.Errorf("Expected estimate to be 0, got %d", s.Estimate())
	}

	for i := uint64(0); i < 10000; i++ {
		s.Add(i)
	}

	est := s.Estimate()
	diff := int64(est) - 10000
	if diff < 0 {
		diff = -diff
	}

	// PCSA error bound is around 0.78 / sqrt(m). For m=1024, error is approx 2.4%.
	// We'll allow 10% in tests to avoid test noise.
	errPct := float64(diff) / 10000.0
	if errPct > 0.10 {
		t.Errorf("Expected estimate to be close to 10000, got %d (error rate: %.2f%%)", est, errPct*100)
	}

	s.Reset()
	if s.Estimate() != 0 {
		t.Errorf("Expected estimate to be 0 after reset, got %d", s.Estimate())
	}
}

// TestFMNoSystematicBias averages many independent trials (each with its own
// fresh sketch and distinct input stream) to isolate a systematic bias from
// ordinary per-run variance, which a single fixed run cannot reliably
// distinguish.
func TestFMNoSystematicBias(t *testing.T) {
	const (
		precision = 10
		n         = 10000
		trials    = 50
	)
	var sumRelBias float64
	for trial := 0; trial < trials; trial++ {
		s, err := New(precision)
		if err != nil {
			t.Fatalf("Failed to create FM sketch: %v", err)
		}
		for i := uint64(0); i < uint64(n); i++ {
			s.Add(i*1000003 + uint64(trial)*7919 + 1)
		}
		sumRelBias += (float64(s.Estimate()) - float64(n)) / float64(n)
	}
	meanRelBias := sumRelBias / trials
	const tolerance = 0.04 // PCSA's own standard error is 0.78/sqrt(m) ~ 2.4% for m=1024
	if meanRelBias < -tolerance || meanRelBias > tolerance {
		t.Errorf("mean relative bias over %d trials = %.3f%%, want within +/-%.1f%%", trials, meanRelBias*100, tolerance*100)
	}
}

func TestFMBytes(t *testing.T) {
	s, err := New(12) // m = 4096
	if err != nil {
		t.Fatalf("Failed to create FM sketch: %v", err)
	}

	for i := 0; i < 20000; i++ {
		s.AddBytes([]byte(fmt.Sprintf("user-session-%d", i)))
	}

	est := s.Estimate()
	diff := int64(est) - 20000
	if diff < 0 {
		diff = -diff
	}

	errPct := float64(diff) / 20000.0
	if errPct > 0.10 {
		t.Errorf("Expected estimate to be close to 20000, got %d (error rate: %.2f%%)", est, errPct*100)
	}

	if s.Space() == 0 {
		t.Error("Expected Space() to be non-zero")
	}
}
