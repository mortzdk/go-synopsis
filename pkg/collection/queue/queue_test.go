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
	"unsafe"
)

func TestQueueNextPowerOf2(t *testing.T) {
	if nextPowerOf2(0) != 1 {
		t.Errorf("nextPowerOf2(0): expected 1, got %d", nextPowerOf2(0))
	}
	if nextPowerOf2(1) != 1 {
		t.Errorf("nextPowerOf2(1): expected 1, got %d", nextPowerOf2(1))
	}
}

func TestQueueFIFONew(t *testing.T) {
	q := NewFIFO[int](7)

	if q.Cap() != 8 {
		t.Error(
			"Queue",
			"expected capacity of",
			8,
			"got",
			q.Cap(),
		)
	}

	q = NewFIFO[int](9)

	if q.Cap() != 16 {
		t.Error(
			"Queue",
			"expected capacity of",
			16,
			"got",
			q.Cap(),
		)
	}

	q = NewFIFO[int](2049)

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
	q := NewFIFO[int](7)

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
	q := NewFIFO[int](7)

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
	q := NewFIFO[int](7)
	q.PushBack(1)
	q.PushBack(2)
	q.PushBack(3)
	q.PushBack(4)
	q.PushBack(5)
	q.PushBack(6)
	q.PushBack(7)

	// Capacity is 8
	expected := uint64(unsafe.Sizeof(Queue[int]{})) + 8*8
	if q.Space() != expected {
		t.Error(
			"Queue",
			"expected space usage of",
			expected,
			"got",
			q.Space(),
		)
	}
}

func BenchmarkQueueFIFOPushBack(b *testing.B) {
	q := NewFIFO[int](1024)
	for i := 0; b.Loop(); i++ {
		q.PushBack(i)
	}
}

func BenchmarkQueueFIFOPushBackPop(b *testing.B) {
	q := NewFIFO[int](1024)

	for b.Loop() {
		q.PushBack(1)
		q.Pop()
	}
}

func TestQueueLIFONew(t *testing.T) {
	q := NewLIFO[int](7)

	if q.Cap() != 8 {
		t.Error(
			"Queue",
			"expected capacity of",
			8,
			"got",
			q.Cap(),
		)
	}

	q = NewLIFO[int](9)

	if q.Cap() != 16 {
		t.Error(
			"Queue",
			"expected capacity of",
			16,
			"got",
			q.Cap(),
		)
	}

	q = NewLIFO[int](2049)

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
	q := NewLIFO[int](7)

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
	q := NewLIFO[int](7)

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
	q := NewLIFO[int](7)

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
	q := NewLIFO[int](7)
	q.PushFront(1)
	q.PushFront(2)
	q.PushFront(3)
	q.PushFront(4)
	q.PushFront(5)
	q.PushFront(6)
	q.PushFront(7)

	// Capacity is 8
	expected := uint64(unsafe.Sizeof(Queue[int]{})) + 8*8
	if q.Space() != expected {
		t.Error(
			"Queue",
			"expected space usage of",
			expected,
			"got",
			q.Space(),
		)
	}
}

func TestQueueExtra(t *testing.T) {
	q := NewFIFO[int](2).(*Queue[int])

	if q.Len() != 0 {
		t.Errorf("Len: expected 0, got %d", q.Len())
	}
	if q.Cap() != 2 {
		t.Errorf("Cap: expected 2, got %d", q.Cap())
	}

	// Pop empty
	if q.Pop() != 0 {
		t.Error("Pop: expected 0 for empty queue")
	}

	// Trigger resize up
	q.PushBack(1)
	q.PushBack(2)
	q.PushBack(3) // Should resize to 4
	if q.Cap() != 4 {
		t.Errorf("Cap: expected 4 after resize, got %d", q.Cap())
	}

	// PushFront and resize
	q2 := NewLIFO[int](2).(*Queue[int])
	q2.PushFront(1)
	q2.PushFront(2)
	q2.PushFront(3) // Should resize
	if q2.Cap() != 4 {
		t.Errorf("Cap: expected 4 after resize, got %d", q2.Cap())
	}

	// Trigger resize down
	q3 := NewFIFO[int](32).(*Queue[int])
	for i := 0; i < 9; i++ {
		q3.PushBack(i)
	}
	// Capacity is 32. 9 items.
	// Pop until length < capacity/4 (i.e. length < 8)
	q3.Pop() // 8 items. No resize yet.
	q3.Pop() // 7 items. Should resize down to 16.
	if q3.Cap() != 16 {
		t.Errorf("Cap: expected 16 after resize down, got %d", q3.Cap())
	}

	if q3.Space() == 0 {
		t.Error("Space: expected non-zero")
	}
}

func BenchmarkQueueLIFOPushFront(b *testing.B) {
	q := NewLIFO[int](1024)
	for i := 0; b.Loop(); i++ {
		q.PushFront(i)
	}
}

func BenchmarkQueueLIFOPushFrontPop(b *testing.B) {
	q := NewLIFO[int](1024)

	for b.Loop() {
		q.PushFront(1)
		q.Pop()
	}
}
