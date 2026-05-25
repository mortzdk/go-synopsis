package ares_test

import (
	"testing"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/ares"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func TestARes(t *testing.T) {
	k := 10
	src := mwc.New(42)
	s := ares.New[int](k, src)

	if s == nil {
		t.Fatal("Failed to create A-Res sampler")
	}

	for i := 0; i < 100; i++ {
		s.Update(i, 1.0) // Uniform weights for basic test
	}

	sample := s.Sample()
	if len(sample) != k {
		t.Errorf("Expected sample size %d, got %d", k, len(sample))
	}

	for _, val := range sample {
		if val < 0 || val >= 100 {
			t.Errorf("Sampled value %d out of stream range [0, 100)", val)
		}
	}

	s.Reset()
	if len(s.Sample()) != 0 {
		t.Error("Reservoir not empty after reset")
	}
}

func TestAResEmpty(t *testing.T) {
	src := mwc.New(42)
	if ares.New[int](0, src) != nil {
		t.Error("New with k=0 should return nil")
	}
}
