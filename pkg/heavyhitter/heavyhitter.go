//
// heavyhitter.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package heavyhitter provides interfaces and types for approximate heavyhitter
// implementations, supporting both hierarchical range tracking and
// deterministic stream Top-K.
package heavyhitter

import (
	"strconv"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical"
)

// String tracks the most frequent elements in a deterministic stream of arbitrary strings.
type String interface {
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

// Integer tracks the most frequent integers in a deterministic stream of arbitrary integers.
type Integer interface {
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

// Dyadic is a marker interface for implementations that support dyadic range tracking.
type Dyadic interface {
	Granularity() uint8
	BranchingFactor() uint64
}

// Approximate is a marker interface for implementations that support approximate
// error bounds.
type Approximate interface {
	Phi() float64
	Delta() float64
	Epsilon() float64
	Universe() int64
	Base() int64
}

type deterministicInteger struct {
	tracker String
}

// NewDeterministicInteger creates a new Integer adapter wrapping the given deterministic String tracker.
func NewDeterministicInteger(tracker String) Integer {
	if tracker == nil {
		return nil
	}
	return &deterministicInteger{tracker: tracker}
}

// Update converts the int64 item to string and registers it in the String tracker.
func (a *deterministicInteger) Update(item int64, count int64) {
	str := strconv.FormatInt(item, 10)
	a.tracker.Update(str, count)
}

// Query retrieves candidates and parses the string items back into int64.
func (a *deterministicInteger) Query() []int64 {
	candidates := a.tracker.Query()
	items := make([]int64, len(candidates))
	for i, c := range candidates {
		items[i], _ = strconv.ParseInt(c, 10, 64)
	}
	return items
}

// Reset clears all tracking state in the underlying tracker.
func (a *deterministicInteger) Reset() {
	a.tracker.Reset()
}

// Space returns the memory footprint of the adapter and the underlying tracker.
func (a *deterministicInteger) Space() uint64 {
	return uint64(unsafe.Sizeof(*a)) + a.tracker.Space()
}

func (a *deterministicInteger) L1() uint64 {
	return a.tracker.L1()
}

// PrefixResult represents a hierarchical heavy hitter prefix and the level it resides at.
type PrefixResult = hierarchical.PrefixResult

// HierarchicalInteger extends the Integer interface to support full hierarchical path and subnet reporting.
type HierarchicalInteger interface {
	Integer
	QueryHierarchical() []PrefixResult
}

