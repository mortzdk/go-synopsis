package uss_test

import (
	"testing"
	"github.com/mortzdk/go-synopsis/pkg/sampling/subset/uss"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func TestUSS(t *testing.T) {
	weights := []float64{0.1, 0.5, 0.9}
	src := mwc.New(42)
	s := uss.New(weights, src)

	if s == nil {
		t.Fatal("Failed to create USS sampler")
	}

	for i := 0; i < 100; i++ {
		samples := s.Draw()
		for _, val := range samples {
			if val >= uint64(len(weights)) {
				t.Errorf("Sampled value %d out of bounds", val)
			}
		}
	}

	if s.Space() == 0 {
		t.Error("Space returned 0")
	}
}

func TestUSSEmpty(t *testing.T) {
	src := mwc.New(42)
	if uss.New(nil, src) != nil {
		t.Error("New with empty weights should return nil")
	}
}
