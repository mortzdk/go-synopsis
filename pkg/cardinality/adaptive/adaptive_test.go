package adaptive

import (
	"fmt"
	"testing"
)

func TestAdaptiveInvalidPrecision(t *testing.T) {
	_, err := New(3)
	if err == nil {
		t.Error("Expected error for precision p=3")
	}

	_, err = New(17)
	if err == nil {
		t.Error("Expected error for precision p=17")
	}
}

func TestAdaptiveBasic(t *testing.T) {
	s, err := New(10) // m = 1024 registers
	if err != nil {
		t.Fatalf("Failed to create Adaptive sketch: %v", err)
	}

	if s.Estimate() != 0 {
		t.Errorf("Expected estimate to be 0, got %d", s.Estimate())
	}

	// Test in Linear Counting range (small cardinality: 500 items, fill ratio beta > 0.051)
	for i := uint64(0); i < 500; i++ {
		s.Add(i)
	}
	estSmall := s.Estimate()
	diffSmall := int64(estSmall) - 500
	if diffSmall < 0 {
		diffSmall = -diffSmall
	}
	// Linear Counting is highly accurate for small sizes: allow 5%
	errPctSmall := float64(diffSmall) / 500.0
	if errPctSmall > 0.05 {
		t.Errorf("Small range: expected estimate close to 500, got %d (error: %.2f%%)", estSmall, errPctSmall*100)
	}

	// Test in LogLog range (high cardinality: 10000 items, fill ratio beta < 0.051)
	for i := uint64(500); i < 10000; i++ {
		s.Add(i)
	}
	estLarge := s.Estimate()
	diffLarge := int64(estLarge) - 10000
	if diffLarge < 0 {
		diffLarge = -diffLarge
	}
	// LogLog standard error is around 4%: allow 10%
	errPctLarge := float64(diffLarge) / 10000.0
	if errPctLarge > 0.10 {
		t.Errorf("Large range: expected estimate close to 10000, got %d (error: %.2f%%)", estLarge, errPctLarge*100)
	}

	s.Reset()
	if s.Estimate() != 0 {
		t.Errorf("Expected estimate to be 0 after reset, got %d", s.Estimate())
	}
}

// TestAdaptiveNoSystematicBias averages many independent trials (each with
// its own fresh sketch and distinct input stream) across both the Linear
// Counting branch (small cardinality) and the LogLog branch (large
// cardinality), so a systematic bias in either branch's estimator - not
// just ordinary per-run variance - would show up in the trial-averaged mean.
func TestAdaptiveNoSystematicBias(t *testing.T) {
	const (
		precision = 10
		trials    = 50
	)

	t.Run("LinearCountingRange", func(t *testing.T) {
		const n = 500
		var sumRelBias float64
		for trial := 0; trial < trials; trial++ {
			s, err := New(precision)
			if err != nil {
				t.Fatalf("Failed to create Adaptive sketch: %v", err)
			}
			for i := uint64(0); i < uint64(n); i++ {
				s.Add(i*1000003 + uint64(trial)*7919 + 1)
			}
			sumRelBias += (float64(s.Estimate()) - float64(n)) / float64(n)
		}
		meanRelBias := sumRelBias / trials
		const tolerance = 0.03
		if meanRelBias < -tolerance || meanRelBias > tolerance {
			t.Errorf("mean relative bias over %d trials = %.3f%%, want within +/-%.1f%%", trials, meanRelBias*100, tolerance*100)
		}
	})

	t.Run("LogLogRange", func(t *testing.T) {
		const n = 10000
		var sumRelBias float64
		for trial := 0; trial < trials; trial++ {
			s, err := New(precision)
			if err != nil {
				t.Fatalf("Failed to create Adaptive sketch: %v", err)
			}
			for i := uint64(0); i < uint64(n); i++ {
				s.Add(i*1000003 + uint64(trial)*7919 + 1)
			}
			sumRelBias += (float64(s.Estimate()) - float64(n)) / float64(n)
		}
		meanRelBias := sumRelBias / trials
		const tolerance = 0.05 // LogLog's own standard error is ~4% for m=1024
		if meanRelBias < -tolerance || meanRelBias > tolerance {
			t.Errorf("mean relative bias over %d trials = %.3f%%, want within +/-%.1f%%", trials, meanRelBias*100, tolerance*100)
		}
	})
}

func TestAdaptiveBytes(t *testing.T) {
	s, err := New(12) // m = 4096
	if err != nil {
		t.Fatalf("Failed to create Adaptive sketch: %v", err)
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
