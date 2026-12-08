package loglog

import (
	"fmt"
	"testing"
)

func TestLogLogInvalidPrecision(t *testing.T) {
	_, err := New(3)
	if err == nil {
		t.Error("Expected error for precision p=3")
	}

	_, err = New(17)
	if err == nil {
		t.Error("Expected error for precision p=17")
	}
}

func TestLogLogBasic(t *testing.T) {
	s, err := New(10) // m = 1024 registers
	if err != nil {
		t.Fatalf("Failed to create LogLog sketch: %v", err)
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

	// LogLog standard error is 1.30 / sqrt(m) approx 4% for m=1024.
	// Allow 15% to prevent test flakiness.
	errPct := float64(diff) / 10000.0
	if errPct > 0.15 {
		t.Errorf("Expected estimate to be close to 10000, got %d (error rate: %.2f%%)", est, errPct*100)
	}

	s.Reset()
	if s.Estimate() != 0 {
		t.Errorf("Expected estimate to be 0 after reset, got %d", s.Estimate())
	}
}

// TestLogLogNoSystematicBias averages many independent trials (each with its
// own fresh sketch and distinct input stream) to isolate a systematic bias
// from ordinary per-run variance, which a single fixed run cannot reliably
// distinguish.
func TestLogLogNoSystematicBias(t *testing.T) {
	const (
		precision = 10
		n         = 10000
		trials    = 50
	)
	var sumRelBias float64
	for trial := 0; trial < trials; trial++ {
		s, err := New(precision)
		if err != nil {
			t.Fatalf("Failed to create LogLog sketch: %v", err)
		}
		for i := uint64(0); i < uint64(n); i++ {
			s.Add(i*1000003 + uint64(trial)*7919 + 1)
		}
		sumRelBias += (float64(s.Estimate()) - float64(n)) / float64(n)
	}
	meanRelBias := sumRelBias / trials
	const tolerance = 0.06 // LogLog's own standard error is 1.30/sqrt(m) ~ 4% for m=1024
	if meanRelBias < -tolerance || meanRelBias > tolerance {
		t.Errorf("mean relative bias over %d trials = %.3f%%, want within +/-%.1f%%", trials, meanRelBias*100, tolerance*100)
	}
}

func TestLogLogBytes(t *testing.T) {
	s, err := New(12) // m = 4096
	if err != nil {
		t.Fatalf("Failed to create LogLog sketch: %v", err)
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
	if errPct > 0.15 {
		t.Errorf("Expected estimate to be close to 20000, got %d (error rate: %.2f%%)", est, errPct*100)
	}

	if s.Space() == 0 {
		t.Error("Expected Space() to be non-zero")
	}
}

// TestLogLogZeroItemNoCollapse is a regression test for a real bug:
// addHash's run-length (lz) was computed as
// uint8(bits.LeadingZeros64(w))+1 with no cap, but w only has 64-p bits of
// real entropy (the low p bits are structural zero padding from the
// index-extracting shift). An all-zero (64-p)-bit suffix - guaranteed for
// item 0 before HashUint64 was hardened against its own degenerate x=0
// fixed point - produced lz=65, inflating that single register's
// contribution to Estimate's arithmetic-mean sum well beyond what the
// real entropy supports and biasing the whole estimate upward.
func TestLogLogZeroItemNoCollapse(t *testing.T) {
	const n = 50000
	s, err := New(12)
	if err != nil {
		t.Fatalf("Failed to create LogLog: %v", err)
	}
	for i := uint64(0); i < n; i++ {
		s.Add(i) // includes item 0
	}
	est := s.Estimate()
	diff := int64(est) - n
	if diff < 0 {
		diff = -diff
	}
	errPct := float64(diff) / float64(n)
	if errPct > 0.10 {
		t.Errorf("Expected estimate close to %d, got %d (error rate: %.2f%%)", n, est, errPct*100)
	}

	// Direct structural check, independent of how much the end-to-end
	// estimate happens to be distorted: no register may exceed 64-p+1,
	// the maximum value the real entropy in w supports.
	maxAllowed := uint8(64 - s.p + 1)
	for i, v := range s.registers {
		if v > maxAllowed {
			t.Errorf("register[%d] = %d exceeds the maximum valid run length %d", i, v, maxAllowed)
		}
	}
}
