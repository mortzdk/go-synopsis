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

// TestMinCountNoSystematicBias averages many independent trials (each with
// its own fresh sketch and distinct input stream) to isolate a systematic
// bias in the "inverse family" estimator (k-1)/U_(k) from ordinary per-run
// variance, which a single fixed run cannot reliably distinguish.
func TestMinCountNoSystematicBias(t *testing.T) {
	const (
		k      = 200
		n      = 5000
		trials = 50
	)
	var sumRelBias float64
	for trial := 0; trial < trials; trial++ {
		s, err := New(k)
		if err != nil {
			t.Fatalf("Failed to create MinCount sketch: %v", err)
		}
		for i := uint64(0); i < uint64(n); i++ {
			s.Add(i*1000003 + uint64(trial)*7919 + 1)
		}
		sumRelBias += (float64(s.Estimate()) - float64(n)) / float64(n)
	}
	meanRelBias := sumRelBias / trials
	const tolerance = 0.06 // MinCount's own standard error is ~1/sqrt(k) ~ 7% for k=200
	if meanRelBias < -tolerance || meanRelBias > tolerance {
		t.Errorf("mean relative bias over %d trials = %.3f%%, want within +/-%.1f%%", trials, meanRelBias*100, tolerance*100)
	}
}

// TestMinCountDuplicateAddIdempotent verifies that re-adding an item already
// present in the sketch's current top-k set does not inflate the estimate -
// the invariant the O(1) seen-map duplicate check (replacing the old O(k)
// linear scan) must preserve exactly.
func TestMinCountDuplicateAddIdempotent(t *testing.T) {
	s, err := New(50)
	if err != nil {
		t.Fatalf("Failed to create MinCount sketch: %v", err)
	}

	for i := uint64(0); i < 30; i++ {
		s.Add(i)
	}
	want := s.Estimate()

	// Re-add the exact same items, several times over, in reverse order.
	for rep := 0; rep < 5; rep++ {
		for i := 29; i >= 0; i-- {
			s.Add(uint64(i))
		}
	}

	if got := s.Estimate(); got != want {
		t.Errorf("re-adding existing items changed the estimate: want %d, got %d", want, got)
	}

	// Push past k with fresh items, then re-add an item already evicted from
	// the top-k (its hash is now >= the current k-th smallest): this must be
	// harmless regardless of the seen-map, since it fails the leading
	// u >= heap[0] check before the duplicate check is ever consulted.
	for i := uint64(30); i < 5000; i++ {
		s.Add(i)
	}
	est := s.Estimate()
	s.Add(0) // already long evicted from the top-k
	if got := s.Estimate(); got != est {
		t.Errorf("re-adding a long-evicted item changed the estimate: want %d, got %d", est, got)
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
