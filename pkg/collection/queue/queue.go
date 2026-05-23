//
// queue.go
// Copyright (C) 2022 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// A (F|L)IFO queue implementation which dynamically allocates or deallocates the
// internal size of the queue based on the data
//
// Distributed under terms of the MIT license.
//

// Package queue provides an implementation of a (F|L)IFO queue using slice
package queue

import (
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/collection"
)

// Queue datastructure holds data in order to provide a priority queue
type Queue[T any] struct {
	data     []T
	head     uint64
	tail     uint64
	length   uint64
	capacity uint64
}

func nextPowerOf2(v uint64) uint64 {
	if v <= 1 {
		return 1
	}
	v--
	v |= v >> 1
	v |= v >> 2
	v |= v >> 4
	v |= v >> 8
	v |= v >> 16
	v |= v >> 32
	v++
	return v
}

// NewFIFO creates a new queue structure
func NewFIFO[T any](size uint64) collection.FIFO[T] {
	size = nextPowerOf2(size)
	return &Queue[T]{
		data:     make([]T, size),
		tail:     0,
		head:     0,
		length:   0,
		capacity: size,
	}
}

// NewLIFO creates a new queue structure
func NewLIFO[T any](size uint64) collection.LIFO[T] {
	size = nextPowerOf2(size)
	return &Queue[T]{
		data:     make([]T, size),
		tail:     0,
		head:     0,
		length:   0,
		capacity: size,
	}
}

// PushBack pushes a new item to the back of the queue
func (q *Queue[T]) PushBack(item T) {
	if q.length == q.capacity {
		q.resize(q.capacity * 2)
	}

	q.data[q.tail] = item
	q.tail = (q.tail + 1) & (q.capacity - 1)
	q.length++
}

// PushFront pushes a new item to the front of the queue
func (q *Queue[T]) PushFront(item T) {
	if q.length == q.capacity {
		q.resize(q.capacity * 2)
	}

	q.head = (q.head - 1) & (q.capacity - 1)
	q.data[q.head] = item
	q.length++
}

// Pop pops the front element of the queue
func (q *Queue[T]) Pop() T {
	if q.length == 0 {
		var zero T
		return zero
	}

	item := q.data[q.head]
	var zero T
	q.data[q.head] = zero
	q.head = (q.head + 1) & (q.capacity - 1)
	q.length--

	if q.capacity > 16 && q.length < q.capacity/4 {
		q.resize(q.capacity / 2)
	}

	return item
}

func (q *Queue[T]) resize(newCap uint64) {
	newData := make([]T, newCap)
	if q.length > 0 {
		if q.head < q.tail {
			copy(newData, q.data[q.head:q.tail])
		} else {
			copy(newData, q.data[q.head:])
			copy(newData[q.capacity-q.head:], q.data[:q.tail])
		}
	}
	q.head = 0
	q.tail = q.length
	q.capacity = newCap
	q.data = newData
}

// Len returns the length of the queue
func (q *Queue[T]) Len() uint64 {
	return q.length
}

// Cap returns the capacity of the queue
func (q *Queue[T]) Cap() uint64 {
	return q.capacity
}

// Space return the amount of bytes used by the structure. The size of the items
// stored in the queue is not included
func (q *Queue[T]) Space() uint64 {
	var zero T
	return uint64(unsafe.Sizeof(*q)) + q.capacity*uint64(unsafe.Sizeof(zero))
}
