//
// list_test.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package list implements a queue using the container/list standard library
// implementation
package list

import (
	"testing"
)

func TestListFIFOPush(t *testing.T) {
	q := NewFIFO[int](7)

	q.PushBack(1)
	q.PushBack(2)
	q.PushBack(3)
	q.PushBack(4)
	q.PushBack(5)
	q.PushBack(6)
	q.PushBack(7)

	item := q.Pop()
	if item != 1 {
		t.Error(
			"Queue",
			"expected front of queue to be",
			1,
			"got",
			item,
		)
	}

	for i := 2; i <= 7; i++ {
		item := q.Pop()
		if item != i {
			t.Error(
				"Queue",
				"expected front of queue to be",
				i,
				"got",
				item,
			)
		}
	}

	for i := 1; i < 100; i++ {
		q.PushBack(i)
	}

	for i := 1; i < 100; i++ {
		item := q.Pop()
		if item != i {
			t.Error(
				"Queue",
				"expected front of queue to be",
				i,
				"got",
				item,
			)
		}
	}
}

func BenchmarkListFIFOPushBack(b *testing.B) {
	q := NewFIFO[int](1024)
	for i := 0; b.Loop(); i++ {
		q.PushBack(i)
	}
}

func BenchmarkListFIFOPushBackPop(b *testing.B) {
	q := NewFIFO[int](1024)

	for b.Loop() {
		q.PushBack(1)
		q.Pop()
	}
}

func TestQueueLIFOPush(t *testing.T) {
	q := NewLIFO[int](7)

	q.PushFront(1)
	q.PushFront(2)
	q.PushFront(3)
	q.PushFront(4)
	q.PushFront(5)
	q.PushFront(6)
	q.PushFront(7)

	item := q.Pop()
	if item != 7 {
		t.Error(
			"Queue",
			"expected front of queue to be",
			7,
			"got",
			item,
		)
	}

	for i := 6; i >= 1; i-- {
		item := q.Pop()
		if item != i {
			t.Error(
				"Queue",
				"expected front of queue to be",
				i,
				"got",
				item,
			)
		}
	}

	for i := 1; i < 100; i++ {
		q.PushFront(i)
	}

	for i := 99; i > 0; i-- {
		item := q.Pop()
		if item != i {
			t.Error(
				"Queue",
				"expected front of queue to be",
				i,
				"got",
				item,
			)
		}
	}
}

func TestListMethods(t *testing.T) {
	q := NewFIFO[int](10)
	if q.Len() != 0 {
		t.Errorf("Len: expected 0, got %d", q.Len())
	}
	if q.Cap() != 0 {
		t.Errorf("Cap: expected 0, got %d", q.Cap())
	}
	if q.Space() == 0 {
		t.Error("Space: expected non-zero")
	}

	q.PushBack(1)
	if q.Len() != 1 {
		t.Errorf("Len: expected 1, got %d", q.Len())
	}

	// Pop empty
	q2 := NewFIFO[int](1)
	if q2.Pop() != 0 {
		t.Error("Pop: expected 0 for empty list")
	}
}

func BenchmarkListLIFOPushBack(b *testing.B) {
	q := NewLIFO[int](1024)
	for i := 0; b.Loop(); i++ {
		q.PushFront(i)
	}
}

func BenchmarkListLIFOPushFrontPop(b *testing.B) {
	q := NewLIFO[int](1024)

	for b.Loop() {
		q.PushFront(1)
		q.Pop()
	}
}
