//
// count_min_sketch_extra_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package countmin

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/uhash/multiplyshift"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

func TestCountMinSketchErrors(t *testing.T) {
	cms := New().(*Sketch)
	h := multiplyshift.New1Uni(xorshift.New(0))

	// Init errors
	if err := cms.Init(h, 1.5, 0.1, 0.1); err == nil {
		t.Error("Init: expected error for base < 2")
	}
	if err := cms.Init(h, 2.0, 0.6, 0.1); err == nil {
		t.Error("Init: expected error for epsilon > 0.5")
	}
	if err := cms.Init(h, 2.0, 0.1, 0.6); err == nil {
		t.Error("Init: expected error for delta > 0.5")
	}

	// InitFixed errors
	if err := cms.InitFixed(h, 2.0, 0, 10); err == nil {
		t.Error("InitFixed: expected error for width <= 0")
	}
	if err := cms.InitFixed(h, 2.0, 10, 0); err == nil {
		t.Error("InitFixed: expected error for depth <= 0")
	}

	if err := cms.InitFixed(h, 2.0, 2, 1); err == nil {
		t.Error("InitFixed: expected error for delta > 0.5")
	}
	if err := cms.InitFixed(h, 10.0, 4, 10); err == nil {
		t.Error("InitFixed: expected error for epsilon > 0.5")
	}
	if err := cms.InitFixed(h, 1.5, 10, 10); err == nil {
		t.Error("InitFixed: expected error for base < 2")
	}
}

func TestCountMinSketchMethods(t *testing.T) {
	cms := New().(*Sketch)
	h := multiplyshift.New1Uni(xorshift.New(0))
	cms.Init(h, 2.0, 0.1, 0.1)

	if cms.Depth() <= 0 {
		t.Error("Depth: expected > 0")
	}
	if cms.Width() <= 0 {
		t.Error("Width: expected > 0")
	}
	if cms.Epsilon() != 0.1 {
		t.Errorf("Epsilon: expected 0.1, got %f", cms.Epsilon())
	}
	if cms.Delta() != 0.1 {
		t.Errorf("Delta: expected 0.1, got %f", cms.Delta())
	}
	if cms.Base() != 2.0 {
		t.Errorf("Base: expected 2.0, got %f", cms.Base())
	}
	if cms.Space() == 0 {
		t.Error("Space: expected > 0")
	}

	cms.Update(1, 100)
	if !cms.AboveThreshold(1, 50) {
		t.Error("AboveThreshold: expected true")
	}
	if cms.AboveThreshold(1, 150) {
		t.Error("AboveThreshold: expected false")
	}
}
