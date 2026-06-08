//
// reservoir.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package reservoir provides algorithms for streaming and offline reservoir sampling.
package reservoir

// OnlineSampler is an interface for online/streaming reservoir sampling.
type OnlineSampler[T any] interface {
	// Update adds an item to the reservoir.
	Update(item T)
	// Draw returns the current reservoir.
	Draw() []T
	// Reset clears the reservoir.
	Reset()
}

// OnlineWeightedSampler is an interface for online/streaming weighted reservoir sampling.
type OnlineWeightedSampler[T any] interface {
	// Update adds an item to the reservoir with a given weight.
	Update(item T, weight float64)
	// Draw returns the current reservoir.
	Draw() []T
	// Reset clears the reservoir.
	Reset()
}

// OfflineSampler is an interface for offline (non-streaming) reservoir sampling.
type OfflineSampler interface {
	// Draw returns a sample of k unique indices.
	Draw() []uint64
	// Space returns the memory usage in bytes of the data structure.
	Space() uint64
}


