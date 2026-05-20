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
type Queue struct {
	data     []interface{}
	head     uint64
	tail     uint64
	length   uint64
	capacity uint64
}

func nextPowerOf2(v uint64) uint64 {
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
func NewFIFO(size uint64) collection.FIFO {
	size = nextPowerOf2(size)
	return &Queue{
		data:     make([]interface{}, 0, size),
		tail:     0,
		head:     0,
		length:   0,
		capacity: size,
	}
}

// NewLIFO creates a new queue structure
func NewLIFO(size uint64) collection.LIFO {
	size = nextPowerOf2(size)
	return &Queue{
		data:     make([]interface{}, 0, size),
		tail:     0,
		head:     0,
		length:   0,
		capacity: size,
	}
}

// PushBack pushes a new item to the back of the queue
func (q *Queue) PushBack(item interface{}) {
	if q.head == q.tail && q.length > 0 {
		tmp := make([]interface{}, q.length, q.length*2)
		copy(tmp, q.data[q.head:])
		copy(tmp[q.length-q.head:], q.data[:q.head])
		q.head = 0
		q.tail = q.length
		q.capacity = q.length * 2
		q.data = tmp
	}

	if len(q.data) < cap(q.data) {
		q.data = append(q.data, item)
	} else {
		q.data[q.tail] = item
	}

	q.tail = (q.tail + 1) & (q.capacity - 1)
	q.length++
}

// PushFront pushes a new item to the front of the queue
func (q *Queue) PushFront(item interface{}) {
	if q.head == q.tail && q.length > 0 {
		tmp := make([]interface{}, q.length, q.length*2)
		copy(tmp, q.data[q.head:])
		copy(tmp[q.length-q.head:], q.data[:q.head])
		q.head = 0
		q.tail = q.length
		q.capacity = q.length * 2
		q.data = tmp
	}

	if len(q.data) < cap(q.data) {
		q.data = q.data[:cap(q.data)]
	}

	if q.head == 0 {
		q.head = q.capacity - 1
	} else {
		q.head--
	}

	q.data[q.head] = item
	q.length++
}

// Pop pops the front element of the queue
func (q *Queue) Pop() interface{} {
	if q.length == 0 {
		return nil
	}

	item := q.data[q.head]
	q.data[q.head] = nil
	q.head = (q.head + 1) & (q.capacity - 1)
	q.length--

	if q.length < q.capacity/4 {
		tmp := make([]interface{}, q.length, q.capacity/2)

		if q.head < q.tail {
			copy(tmp, q.data[q.head:q.tail])
		} else if q.length > 0 {
			copy(tmp, q.data[q.head:])
			copy(tmp[q.capacity-q.head:], q.data[:q.tail])
		}
		q.head = 0
		q.tail = q.length
		q.capacity = q.capacity / 2
		q.data = tmp
	}

	return item
}

// Len returns the length of the queue
func (q *Queue) Len() uint64 {
	return q.length
}

// Cap returns the capacity of the queue
func (q *Queue) Cap() uint64 {
	return q.capacity
}

// Space return the amount of bytes used by the structure. The size of the items
// stored in the queue is not included
func (q *Queue) Space() uint64 {
	return uint64(unsafe.Sizeof(*q)) + q.capacity*uint64(unsafe.Sizeof(q.data[0]))
}
