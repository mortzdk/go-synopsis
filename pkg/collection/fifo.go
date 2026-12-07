//
// fifo.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// An interface used to define methods FIFO queue implementation.
//
// Distributed under terms of the MIT license.
//

// Package collection provides implementations of different types of collections
package collection

// FIFO is the common interface implemented by all queues
type FIFO[T any] interface {
	// PushBack adds the element to the back of the queue
	PushBack(item T)

	// Pop pops the front element of the queue (First In)
	Pop() T

	// Len returns the length of the queue
	Len() uint64

	// Cap returns the capacity of the queue
	Cap() uint64

	// Space returns the space in bytes used internally in the queue
	Space() uint64
}

// FIFOFactory is a function that returns a new FIFO instance with a given capacity.
type FIFOFactory[T any] func(uint64) FIFO[T]
