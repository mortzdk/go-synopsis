//
// solitaire.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package solitaire provides high-performance discrete distribution sampling algorithms.
package solitaire

// Sampler is an interface for sampling from a discrete distribution.
type Sampler interface {
	// Draw returns a sample from the distribution.
	Draw() uint64
	// Space returns the memory usage in bytes of the data structure.
	Space() uint64
}
