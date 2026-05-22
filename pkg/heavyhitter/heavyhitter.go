//
// heavyhitter.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.dk>
//
// Distributed under terms of the MIT license.
//

// Package heavyhitter provides interfaces and types for approximate heavyhitter
// implementations, supporting both hierarchical range tracking and flat stream Top-K.
package heavyhitter

import (
	"strconv"
	"unsafe"
)

// HeavyHitter tracks the most frequent elements in a flat stream of arbitrary strings.
type HeavyHitter interface {
	// Update registers the arrival of an item with a given frequency count.
	Update(item string, count int64)

	// Query returns the current list of candidate heavy hitters.
	Query() []string

	// L1 return the L1 norm of the data
	L1() uint64

	// Reset clears all tracking state.
	Reset()

	// Space returns the memory footprint in bytes.
	Space() uint64
}

// HeavyHitterInteger tracks the most frequent integers in a flat stream of arbitrary integers.
type HeavyHitterInteger interface {
	// Update registers the arrival of an item with a given frequency count.
	Update(item int64, count int64)

	// Query returns the current list of candidate heavy hitters.
	Query() []int64

	// L1 return the L1 norm of the data
	L1() uint64

	// Reset clears all tracking state.
	Reset()

	// Space returns the memory footprint in bytes.
	Space() uint64
}

// Candidate represents a tracked flat heavy hitter item.
type Candidate struct {
	Item     string
	Count    int64 // Estimated frequency
	MaxError int64 // Maximum possible over-estimation error
}

// Dyadic is a marker interface for implementations that support dyadic range tracking.
type Dyadic interface {
	Granularity() uint8
	BranchingFactor() uint64
}

// ApproximateHeavyHitter is a marker interface for implementations that support approximate
// error bounds.
type ApproximateHeavyHitter interface {
	Phi() float64
	Delta() float64
	Epsilon() float64
	Universe() int64
	Base() int64
}

// Factory defines a function that returns a HeavyHitter implementation.
type Factory func() HeavyHitter

type flatHeavyHitterInteger struct {
	flat HeavyHitter
}

// NewFlatIntTopK creates a new IntTopK adapter wrapping the given TopK instance.
func NewFlatHeavyHitterInteger(flat HeavyHitter) HeavyHitterInteger {
	if flat == nil {
		return nil
	}
	return &flatHeavyHitterInteger{flat: flat}
}

// Update converts the int64 item to string and registers it in the TopK tracker.
func (a *flatHeavyHitterInteger) Update(item int64, count int64) {
	str := strconv.FormatInt(item, 10)
	a.flat.Update(str, count)
}

// Query retrieves candidates and parses the string items back into int64.
func (a *flatHeavyHitterInteger) Query() []int64 {
	candidates := a.flat.Query()
	items := make([]int64, len(candidates))
	for i, c := range candidates {
		val, _ := strconv.ParseInt(c, 10, 64)
		items[i] = val
	}
	return items
}

// Reset clears all tracking state in the underlying tracker.
func (a *flatHeavyHitterInteger) Reset() {
	a.flat.Reset()
}

// Space returns the memory footprint of the adapter and the underlying tracker.
func (a *flatHeavyHitterInteger) Space() uint64 {
	return uint64(unsafe.Sizeof(*a)) + a.flat.Space()
}

func (a *flatHeavyHitterInteger) L1() uint64 {
	return a.flat.L1()
}
