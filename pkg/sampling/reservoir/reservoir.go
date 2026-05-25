//
// reservoir.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package reservoir provides algorithms for sampling from a data stream.
package reservoir

// Sampler is an interface for reservoir sampling.
type Sampler[T any] interface {
	// Update adds an item to the reservoir.
	Update(item T)
	// Sample returns the current reservoir.
	Sample() []T
	// Reset clears the reservoir.
	Reset()
}

// WeightedSampler is an interface for weighted reservoir sampling.
type WeightedSampler[T any] interface {
	// Update adds an item to the reservoir with a given weight.
	Update(item T, weight float64)
	// Sample returns the current reservoir.
	Sample() []T
	// Reset clears the reservoir.
	Reset()
}
