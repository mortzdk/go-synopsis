//
// count_median_sketch_extra_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package countmedian

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"math"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/uhash/multiplyshift"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

func TestCountMedianSketchErrors(t *testing.T) {
	cms := New().(*Sketch)
	h := multiplyshift.New1Uni(xorshift.New(0))

	// Init errors
	if err := cms.Init(h, 2.0, 0.1, 0.1); err == nil {
		t.Error("Init: expected error for k <= 2")
	}
	if err := cms.Init(h, 3.0, 0.6, 0.1); err == nil {
		t.Error("Init: expected error for epsilon > 0.5")
	}
	if err := cms.Init(h, 3.0, 0.1, 0.6); err == nil {
		t.Error("Init: expected error for delta > 0.5")
	}

	// InitFixed errors
	if err := cms.InitFixed(h, 3.0, 0, 10); err == nil {
		t.Error("InitFixed: expected error for width <= 0")
	}
	if err := cms.InitFixed(h, 3.0, 10, 0); err == nil {
		t.Error("InitFixed: expected error for depth <= 0")
	}
	if err := cms.InitFixed(h, 2.0, 10, 10); err == nil {
		t.Error("InitFixed: expected error for k <= 2")
	}

	if err := cms.InitFixed(h, 2.0, 2, 1); err == nil {
		t.Error("InitFixed: expected error for delta > 0.5")
	}
	if err := cms.InitFixed(h, 10.0, 4, 10); err == nil {
		t.Error("InitFixed: expected error for epsilon > 0.5")
	}
}

func TestCountMedianSketchMethods(t *testing.T) {
	cms := New().(*Sketch)
	h := multiplyshift.New1Uni(xorshift.New(0))
	cms.Init(h, 3.0, 0.1, 0.1)

	if cms.Depth() <= 0 {
		t.Error("Depth: expected > 0")
	}
	if cms.Width() <= 0 {
		t.Error("Width: expected > 0")
	}

	if cms.Base() != math.E {
		t.Errorf("Base: expected %f, got %f", math.E, cms.Base())
	}
	if cms.Epsilon() != 0.1 {
		t.Errorf("Epsilon: expected 0.1, got %f", cms.Epsilon())
	}
	if cms.Delta() != 0.1 {
		t.Errorf("Delta: expected 0.1, got %f", cms.Delta())
	}
	if cms.Space() == 0 {
		t.Error("Space: expected > 0")
	}
}

func TestCountMedianSketchInitErrorsAdditional(t *testing.T) {
	cms := New().(*Sketch)
	h := &MockUhash{U: 0.5}

	if err := cms.Init(h, 3.0, 0.1, 0.1); err == nil {
		t.Error("Init: expected error for c < 1")
	}

	h.U = 1.5
	if err := cms.InitFixed(h, 2.0, 10, 10); err == nil {
		t.Error("InitFixed: expected error for k <= 2")
	}

	if err := cms.InitFixed(h, 2.0, 2, 1); err == nil {
		t.Error("InitFixed: expected error for delta > 0.5")
	}
	if err := cms.InitFixed(h, 10.0, 4, 10); err == nil {
		t.Error("InitFixed: expected error for epsilon > 0.5")
	}
}

type MockUhash struct {
	U float64
}

func (m *MockUhash) Universal() float64       { return m.U }
func (m *MockUhash) SetBins(int64)            {}
func (m *MockUhash) SetM(uint8)               {}
func (m *MockUhash) Gen() []byte              { return make([]byte, 8) }
func (m *MockUhash) SetSource(urand.Source)   {}
func (m *MockUhash) Seed(uint64)              {}
func (m *MockUhash) Hash([]byte, int64) int64 { return 0 }
func (m *MockUhash) Sign([]byte, int64) int8  { return 1 }
func (m *MockUhash) Reset()                   {}
