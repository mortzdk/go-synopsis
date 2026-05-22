//
// fifo.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.dk>
//
// An interface used to define methods LIFO queue implementation.
//
// Distributed under terms of the MIT license.
//

// Package collection provides implementations of different types of collections
package collection

// LIFO is the common interface implemented by all queues
type LIFO interface {
	// PushBack adds the element to the back of the queue
	PushFront(item interface{})

	// PopFront pops the front element of the queue (First In)
	Pop() interface{}

	// Len returns the length of the queue
	Len() uint64

	// Cap returns the capacity of the queue
	Cap() uint64

	// Space returns the space in bytes used internally in the queue
	Space() uint64
}

// LIFOFactory is a function that creates a new LIFO implementation.
type LIFOFactory func() LIFO
