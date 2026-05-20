//
// heavyhitter.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.dk>
//
// An interface used to define methods of approximate heavyhitter algorithms
// that can be used to find the most frequently appearing items in a data
// stream.
// https://en.wikipedia.org/wiki/Streaming_algorithm
//
// Distributed under terms of the MIT license.
//

// Package heavyhitter provides interfaces and types for approximate heavyhitter
// implementations
package heavyhitter

import (
	"github.com/mortzdk/go-synopsis/pkg/collection"
	"github.com/mortzdk/go-synopsis/pkg/sketch"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

// HeavyHitter is the common interface implemented by all sketches
type HeavyHitter interface {
	// Init initializes a heavyhitter with the given parameters
	Init(sketch.Factory, uhash.Uhash, collection.FIFOFactory, float64, float64, float64, float64, int64, uint8) error

	// Update updates a sketch for a given index with the given value
	Update(int64, int64)

	// Query performs a heavyhitter query into the data structure and returns
	// a set of heavyhitters
	Query() []int64

	// Resets the heavyhitter structure to its initial state
	Reset()

	// The granularity of the universe
	Granularity() uint8

	// The branching factor of the underlying tree
	BranchingFactor() uint64

	// The base of the logarithm in use
	Base() float64

	// The fraction frequency
	Phi() float64

	// The probability of failure in an underlying sketch
	Delta() float64

	// The approximation factor
	Epsilon() float64

	// The size of the universe
	Universe() int64

	// The L1 norm of the data
	L1() uint64

	// Bytes used in structure
	Space() uint64
}

// Factory defines a function that returns a HeavyHitter implementation
type Factory func() HeavyHitter
