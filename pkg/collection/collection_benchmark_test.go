//
// queue_test.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package collection provides utility functions and structures
package collection_test

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/collection/list"
	"github.com/mortzdk/go-synopsis/pkg/collection/queue"
	"github.com/mortzdk/go-synopsis/pkg/pmu"
)

func BenchmarkQueueFIFOPushBack(b *testing.B) {
	q := queue.NewFIFO[int](1024)
	b.ResetTimer()
	p := pmu.Start()
	for i := 0; b.Loop(); i++ {
		q.PushBack(i)
	}
	p.Stop(b)
	b.ReportMetric(float64(q.Space()), "Space")
}

func BenchmarkQueueFIFOPushBackPop(b *testing.B) {
	q := queue.NewFIFO[int](1024)
	b.ResetTimer()
	p := pmu.Start()
	for i := 0; b.Loop(); i++ {
		q.PushBack(1)
		q.Pop()
	}
	p.Stop(b)
	b.ReportMetric(float64(q.Space()), "Space")
}

func BenchmarkQueueLIFOPushFront(b *testing.B) {
	q := queue.NewLIFO[int](1024)
	b.ResetTimer()
	p := pmu.Start()
	for i := 0; b.Loop(); i++ {
		q.PushFront(i)
	}
	p.Stop(b)
	b.ReportMetric(float64(q.Space()), "Space")
}

func BenchmarkQueueLIFOPushFrontPop(b *testing.B) {
	q := queue.NewLIFO[int](1024)
	b.ResetTimer()
	p := pmu.Start()
	for i := 0; b.Loop(); i++ {
		q.PushFront(1)
		q.Pop()
	}
	p.Stop(b)
	b.ReportMetric(float64(q.Space()), "Space")
}

func BenchmarkListFIFOPushBack(b *testing.B) {
	q := list.NewFIFO[int](1024)
	b.ResetTimer()
	p := pmu.Start()
	for i := 0; b.Loop(); i++ {
		q.PushBack(i)
	}
	p.Stop(b)
	b.ReportMetric(float64(q.Space()), "Space")
}

func BenchmarkListFIFOPushBackPop(b *testing.B) {
	q := list.NewFIFO[int](1024)
	b.ResetTimer()
	p := pmu.Start()
	for i := 0; b.Loop(); i++ {
		q.PushBack(1)
		q.Pop()
	}
	p.Stop(b)
	b.ReportMetric(float64(q.Space()), "Space")
}

func BenchmarkListLIFOPushFront(b *testing.B) {
	q := list.NewLIFO[int](1024)
	b.ResetTimer()
	p := pmu.Start()
	for i := 0; b.Loop(); i++ {
		q.PushFront(i)
	}
	p.Stop(b)
	b.ReportMetric(float64(q.Space()), "Space")
}

func BenchmarkListLIFOPushFrontPop(b *testing.B) {
	q := list.NewLIFO[int](1024)
	b.ResetTimer()
	p := pmu.Start()
	for i := 0; b.Loop(); i++ {
		q.PushFront(1)
		q.Pop()
	}
	p.Stop(b)
	b.ReportMetric(float64(q.Space()), "Space")
}
