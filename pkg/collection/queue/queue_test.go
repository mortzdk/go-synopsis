//
// queue_test.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package collection provides utility functions and structures
package queue

import (
	"testing"
)

func TestQueueFIFONew(t *testing.T) {
	q := NewFIFO(7)

	if q.Cap() != 8 {
		t.Error(
			"Queue",
			"expected capacity of",
			8,
			"got",
			q.Cap(),
		)
	}

	q = NewFIFO(9)

	if q.Cap() != 16 {
		t.Error(
			"Queue",
			"expected capacity of",
			16,
			"got",
			q.Cap(),
		)
	}

	q = NewFIFO(2049)

	if q.Cap() != 4096 {
		t.Error(
			"Queue",
			"expected capacity of",
			4096,
			"got",
			q.Cap(),
		)
	}
}

func TestQueueFIFOExpand(t *testing.T) {
	q := NewFIFO(7)

	if q.Cap() != 8 {
		t.Error(
			"Queue",
			"expected capacity of",
			8,
			"got",
			q.Cap(),
		)
	}

	q.PushBack(1)
	q.PushBack(2)
	q.PushBack(3)
	q.PushBack(4)
	q.PushBack(5)
	q.PushBack(6)
	q.PushBack(7)
	q.PushBack(8)
	q.PushBack(9)

	if q.Cap() != 16 {
		t.Error(
			"Queue",
			"expected capacity of",
			16,
			"got",
			q.Cap(),
		)
	}

	q.PushBack(1)
	q.PushBack(2)
	q.PushBack(3)
	q.PushBack(4)
	q.PushBack(5)
	q.PushBack(6)
	q.PushBack(7)
	q.PushBack(8)
	q.PushBack(9)

	if q.Cap() != 32 {
		t.Error(
			"Queue",
			"expected capacity of",
			32,
			"got",
			q.Cap(),
		)
	}
}

func TestQueueFIFOShrink(t *testing.T) {
	q := NewFIFO(7)

	if q.Cap() != 8 {
		t.Error(
			"Queue",
			"expected capacity of",
			8,
			"got",
			q.Cap(),
		)
	}

	q.PushBack(1)
	q.PushBack(2)
	q.PushBack(3)
	q.PushBack(4)
	q.PushBack(5)
	q.PushBack(6)
	q.PushBack(7)
	q.PushBack(8)
	q.PushBack(9)
	q.PushBack(1)
	q.PushBack(2)
	q.PushBack(3)
	q.PushBack(4)
	q.PushBack(5)
	q.PushBack(6)
	q.PushBack(7)
	q.PushBack(8)
	q.PushBack(9)

	if q.Cap() != 32 {
		t.Error(
			"Queue",
			"expected capacity of",
			32,
			"got",
			q.Cap(),
		)
	}

	q.Pop()
	q.Pop()
	q.Pop()
	q.Pop()
	q.Pop()
	q.Pop()
	q.Pop()
	q.Pop()
	q.Pop()
	q.Pop()
	q.Pop()

	if q.Cap() != 16 {
		t.Error(
			"Queue",
			"expected capacity of",
			16,
			"got",
			q.Cap(),
		)
	}
}

func TestQueueFIFOSpace(t *testing.T) {
	q := NewFIFO(7)
	q.PushBack(1)
	q.PushBack(2)
	q.PushBack(3)
	q.PushBack(4)
	q.PushBack(5)
	q.PushBack(6)
	q.PushBack(7)

	// Capacity is 8
	if q.Space() != (8*16)+56 {
		t.Error(
			"Queue",
			"expected space usage of",
			(8*16)+56,
			"got",
			q.Space(),
		)
	}
}

func BenchmarkQueueFIFOPushBack(b *testing.B) {
	q := NewFIFO(1024)
	for i := 0; b.Loop(); i++ {
		q.PushBack(i)
	}
}

func BenchmarkQueueFIFOPushBackPop(b *testing.B) {
	q := NewFIFO(1024)

	for b.Loop() {
		q.PushBack(1)
		q.Pop()
	}
}

func TestQueueLIFONew(t *testing.T) {
	q := NewLIFO(7)

	if q.Cap() != 8 {
		t.Error(
			"Queue",
			"expected capacity of",
			8,
			"got",
			q.Cap(),
		)
	}

	q = NewLIFO(9)

	if q.Cap() != 16 {
		t.Error(
			"Queue",
			"expected capacity of",
			16,
			"got",
			q.Cap(),
		)
	}

	q = NewLIFO(2049)

	if q.Cap() != 4096 {
		t.Error(
			"Queue",
			"expected capacity of",
			4096,
			"got",
			q.Cap(),
		)
	}
}

func TestQueueLIFOExpand(t *testing.T) {
	q := NewLIFO(7)

	if q.Cap() != 8 {
		t.Error(
			"Queue",
			"expected capacity of",
			8,
			"got",
			q.Cap(),
		)
	}

	q.PushFront(1)
	q.PushFront(2)
	q.PushFront(3)
	q.PushFront(4)
	q.PushFront(5)
	q.PushFront(6)
	q.PushFront(7)
	q.PushFront(8)
	q.PushFront(9)

	if q.Cap() != 16 {
		t.Error(
			"Queue",
			"expected capacity of",
			16,
			"got",
			q.Cap(),
		)
	}

	q.PushFront(1)
	q.PushFront(2)
	q.PushFront(3)
	q.PushFront(4)
	q.PushFront(5)
	q.PushFront(6)
	q.PushFront(7)
	q.PushFront(8)
	q.PushFront(9)

	if q.Cap() != 32 {
		t.Error(
			"Queue",
			"expected capacity of",
			32,
			"got",
			q.Cap(),
		)
	}
}

func TestQueueLIFOShrink(t *testing.T) {
	q := NewLIFO(7)

	if q.Cap() != 8 {
		t.Error(
			"Queue",
			"expected capacity of",
			8,
			"got",
			q.Cap(),
		)
	}

	q.PushFront(1)
	q.PushFront(2)
	q.PushFront(3)
	q.PushFront(4)
	q.PushFront(5)
	q.PushFront(6)
	q.PushFront(7)
	q.PushFront(8)
	q.PushFront(9)
	q.PushFront(1)
	q.PushFront(2)
	q.PushFront(3)
	q.PushFront(4)
	q.PushFront(5)
	q.PushFront(6)
	q.PushFront(7)
	q.PushFront(8)
	q.PushFront(9)

	if q.Cap() != 32 {
		t.Error(
			"Queue",
			"expected capacity of",
			32,
			"got",
			q.Cap(),
		)
	}

	q.Pop()
	q.Pop()
	q.Pop()
	q.Pop()
	q.Pop()
	q.Pop()
	q.Pop()
	q.Pop()
	q.Pop()
	q.Pop()
	q.Pop()

	if q.Cap() != 16 {
		t.Error(
			"Queue",
			"expected capacity of",
			16,
			"got",
			q.Cap(),
		)
	}
}

func TestQueueLIFOPushFront(t *testing.T) {
	q := NewLIFO(7)

	if q.Cap() != 8 {
		t.Error(
			"Queue",
			"expected capacity of",
			8,
			"got",
			q.Cap(),
		)
	}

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

func TestQueueLIFOSpace(t *testing.T) {
	q := NewLIFO(7)
	q.PushFront(1)
	q.PushFront(2)
	q.PushFront(3)
	q.PushFront(4)
	q.PushFront(5)
	q.PushFront(6)
	q.PushFront(7)

	// Capacity is 8
	if q.Space() != (8*16)+56 {
		t.Error(
			"Queue",
			"expected space usage of",
			(8*16)+56,
			"got",
			q.Space(),
		)
	}
}

func TestQueueExtra(t *testing.T) {
	q := NewFIFO(2).(*Queue)

	if q.Len() != 0 {
		t.Errorf("Len: expected 0, got %d", q.Len())
	}
	if q.Cap() != 2 {
		t.Errorf("Cap: expected 2, got %d", q.Cap())
	}

	// Pop empty
	if q.Pop() != nil {
		t.Error("Pop: expected nil for empty queue")
	}

	// Trigger resize up
	q.PushBack(1)
	q.PushBack(2)
	q.PushBack(3) // Should resize to 4
	if q.Cap() != 4 {
		t.Errorf("Cap: expected 4 after resize, got %d", q.Cap())
	}

	// PushFront and resize
	q2 := NewLIFO(2).(*Queue)
	q2.PushFront(1)
	q2.PushFront(2)
	q2.PushFront(3) // Should resize
	if q2.Cap() != 4 {
		t.Errorf("Cap: expected 4 after resize, got %d", q2.Cap())
	}

	// Trigger resize down
	q3 := NewFIFO(16).(*Queue)
	for i := 0; i < 5; i++ {
		q3.PushBack(i)
	}
	// Capacity is 16. 5 items.
	// Pop until length < capacity/4 (i.e. length < 4)
	q3.Pop() // 4 items
	q3.Pop() // 3 items. Should resize down to 8.
	if q3.Cap() != 8 {
		t.Errorf("Cap: expected 8 after resize down, got %d", q3.Cap())
	}

	if q3.Space() == 0 {
		t.Error("Space: expected non-zero")
	}
}

func BenchmarkQueueLIFOPushFront(b *testing.B) {
	q := NewLIFO(1024)
	for i := 0; b.Loop(); i++ {
		q.PushFront(i)
	}
}

func BenchmarkQueueLIFOPushFrontPop(b *testing.B) {
	q := NewLIFO(1024)

	for b.Loop() {
		q.PushFront(1)
		q.Pop()
	}
}
