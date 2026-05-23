//
// list.go
// Copyright (C) 2022 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// A (F|L)IFO queue implementation based on the container/list standard library
// implementation
//
// Distributed under terms of the MIT license.
//

// Package list implements a queue using the container/list standard library
// implementation
package list

import (
	l "container/list"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/collection"
)

// List datastructure holds data in order to provide a priority queue
type List[T any] struct {
	data *l.List
}

// NewFIFO creates a new List queue structure
func NewFIFO[T any](_ uint64) collection.FIFO[T] {
	return &List[T]{
		data: l.New(),
	}
}

// NewLIFO creates a new List queue structure
func NewLIFO[T any](_ uint64) collection.LIFO[T] {
	return &List[T]{
		data: l.New(),
	}
}

// PushBack pushes a new item to the back of the queue
func (q *List[T]) PushBack(item T) {
	q.data.PushBack(item)
}

// PushFront pushes a new item to the front of the queue
func (q *List[T]) PushFront(item T) {
	q.data.PushFront(item)
}

// Pop pops the first element in the queue
func (q *List[T]) Pop() T {
	elm := q.data.Front()
	if elm == nil {
		var zero T
		return zero
	}
	q.data.Remove(elm)
	return elm.Value.(T)
}

// Len returns the length of the queue
func (q *List[T]) Len() uint64 {
	return uint64(q.data.Len())
}

// Cap returns the capacity of the queue
func (q *List[T]) Cap() uint64 {
	return 0
}

// Space return the amount of bytes used by the structure
// The actual size of the items stored in the queue is included
func (q *List[T]) Space() uint64 {
	return uint64(unsafe.Sizeof(*q)) + uint64(q.data.Len())*uint64(unsafe.Sizeof(q.data.Front()))
}
