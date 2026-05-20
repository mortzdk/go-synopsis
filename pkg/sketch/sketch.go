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

// Package sketch provides interfaces for sketches
package sketch

import "github.com/mortzdk/go-synopsis/pkg/uhash"

// Sketch is the common interface implemented by all sketches
type Sketch interface {
	// Init initializes a sketch according error guaranteeing parameters
	Init(uhash.Uhash, float64, float64, float64) error

	// InitFixed initializes a sketch according to the width and depth
	InitFixed(uhash.Uhash, float64, int64, int64) error

	// Update updates a sketch for a given index with the given value
	Update(int64, int64)

	// Point performs a point query into the sketch and returns an
	// approximation of the value assigned to a given index
	Point(int64) int64

	// RangeSum performs a naive range sum query on the sketch and returns
	// an approximation of the range sum of the sketch
	RangeSum(int64, int64) int64

	// Resets the sketch to its original state
	Reset()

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

	// The space in bytes used internally in the sketch
	Space() uint64
}

// Factory defines a function that returns a Sketch implementation
type Factory func() Sketch
