//
// subset.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package subset provides algorithms for sampling subsets of elements.
package subset

// Sampler is an interface for sampling subsets.
type Sampler interface {
	// Draw returns a slice of sampled indices.
	Draw() []uint64
	// Space returns the memory usage in bytes.
	Space() uint64
}
