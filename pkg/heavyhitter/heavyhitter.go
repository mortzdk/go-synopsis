//
// heavyhitter.go
// Copyright (C) 2017 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package heavyhitter provides interfaces and types for approximate heavyhitter
// implementations, supporting both hierarchical range tracking and
// deterministic stream Top-K.
package heavyhitter

import (
	"encoding/binary"
	"errors"
	"net"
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
	Dyadic
	QueryHierarchical() []PrefixResult

	// PointQuery returns the estimated frequency for a specific hierarchical
	// key at a given level (e.g. a specific subnet prefix), without
	// requiring it to have first been auto-discovered by Query or
	// QueryHierarchical. level must be in [0, Logm()]; key must be in
	// [0, BranchingFactor()^level). Use PrefixKey to derive key and level
	// from a raw item and a desired prefix length. See each implementation's
	// own doc comment for its specific error-bound guarantees per level.
	PointQuery(key int64, level uint8) (int64, error)

	// Logm returns the tree height: the number of levels below the root.
	// Level 0 is the root (the whole universe); level Logm() is the leaf
	// level (a fully-specified item).
	Logm() uint8
}

// PrefixKey derives the hierarchical key for a raw item's ancestor prefix at
// the given level, for use with HierarchicalInteger.PointQuery. logm and
// granularity must come from the same tracker instance being queried (its
// Logm() and Granularity()); level must be in [0, logm].
//
// For example, to look up a specific /24 IPv4 subnet in a tracker built with
// granularity=1 (a binary trie) over a 32-bit universe (so Logm()==32), call
// PrefixKey(ipAsInt64, 24, h.Logm(), h.Granularity()).
func PrefixKey(item int64, level uint8, logm uint8, granularity uint8) int64 {
	return item >> ((logm - level) * granularity)
}

// IPv4ToInt converts an IPv4 address into the int64 item representation used
// by the hierarchical heavy hitter trackers (HierarchicalInteger.Update,
// PrefixKey). It returns an error if ip does not hold a valid IPv4 address.
//
// Note this has no IPv6 equivalent: IPv6 addresses are 128 bits wide and
// cannot be represented in an int64.
func IPv4ToInt(ip net.IP) (int64, error) {
	v4 := ip.To4()
	if v4 == nil {
		return 0, errors.New("not an IPv4 address")
	}
	return int64(binary.BigEndian.Uint32(v4)), nil
}

// IntToIPv4 converts an int64 item (as produced by IPv4ToInt, or returned by
// HierarchicalInteger.Query) back into its IPv4 address. item must be in
// [0, 2^32).
func IntToIPv4(item int64) (net.IP, error) {
	if item < 0 || item >= int64(1)<<32 {
		return nil, errors.New("item out of range for an IPv4 address")
	}
	ip := make(net.IP, 4)
	binary.BigEndian.PutUint32(ip, uint32(item))
	return ip, nil
}
