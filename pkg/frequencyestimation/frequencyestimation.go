//
// sketch.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.dk>
//
// An interface used to define methods of sketches that is usually used in
// streaming algorithms.
// https://en.wikipedia.org/wiki/Streaming_algorithm
//
// Distributed under terms of the MIT license.
//

// Package frequencyestimation provides interfaces for frequency estimation sketches
package frequencyestimation

import "github.com/mortzdk/go-synopsis/pkg/uhash"

// Query is the common interface for all frequency estimation queries (Update, Point, RangeSum, Reset, Space)

type Query interface {
	// Update updates a sketch/filter for a given index with the given value
	Update(item int64, count int64)

	// Point performs a point query and returns an approximation of the frequency assigned to a given index
	Point(item int64) int64

	// RangeSum performs a naive range sum query on the sketch/filter
	RangeSum(low int64, high int64) int64

	// Reset resets the sketch/filter to its original state
	Reset()

	// Space returns the memory footprint of the sketch/filter in bytes
	Space() uint64
}

// Sketch is the common interface implemented by all sketches that support error bounds and multi-phase initialization
type Sketch interface {
	Query

	// Init initializes a sketch according error guaranteeing parameters
	Init(h uhash.Uhash, base float64, epsilon float64, delta float64) error

	// InitFixed initializes a sketch according to the width and depth
	InitFixed(h uhash.Uhash, base float64, width int64, depth int64) error

	// The depth of the sketch
	Depth() int64

	// The width of the sketch
	Width() int64

	// The approximation factor guaranteed by the sketch
	Epsilon() float64

	// The error factor guaranteed by the sketch
	Delta() float64

	// The base of the logarithm used
	Base() float64
}

// SketchFactory defines a function that returns a Sketch implementation
type SketchFactory func() Sketch
