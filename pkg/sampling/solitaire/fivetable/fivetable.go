//
// fivetable.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package fivetable

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"unsafe"
)

// FiveTable implementation of Marsaglia's 5-table method for discrete sampling.
// It uses 30-bit precision for probabilities.
//
// Grounded in: "Fast Generation of Discrete Random Variables" (Marsaglia, Tsang & Wang,
// 2004). Draw() is a verbatim match of the paper's own C code listing, including the
// 30-bit-probability/base-64-digit/five-table construction.
type FiveTable struct {
	aa  []uint32
	bb  []uint32
	cc  []uint32
	dd  []uint32
	ee  []uint32
	t1  uint32
	t2  uint32
	t3  uint32
	t4  uint32
	rng urand.Source
}

// dg gets kth digit of m (base 64) where m is a 30-bit integer.
func dg(m uint32, k int) uint32 {
	return (m >> (30 - 6*uint(k))) & 63
}

// New creates a new FiveTable sampler.
func New(weights []uint64, rng urand.Source) *FiveTable {
	n := len(weights)
	if n == 0 {
		return nil
	}

	var totalWeight uint64
	for _, w := range weights {
		totalWeight += w
	}
	if totalWeight == 0 {
		return nil
	}

	// Probabilities as 30-bit integers summing to 2^30
	p := make([]uint32, n)
	var sumP uint32
	for i, w := range weights {
		val := uint32((float64(w) / float64(totalWeight)) * 1073741824.0)
		p[i] = val
		sumP += val
	}
	// Adjust last element to make sum exactly 2^30
	if sumP < 1073741824 {
		p[n-1] += (1073741824 - sumP)
	} else if sumP > 1073741824 {
		p[n-1] -= (sumP - 1073741824)
	}

	var na, nb, nc, nd, ne int
	for _, m := range p {
		na += int(dg(m, 1))
		nb += int(dg(m, 2))
		nc += int(dg(m, 3))
		nd += int(dg(m, 4))
		ne += int(dg(m, 5))
	}

	aa := make([]uint32, na)
	bb := make([]uint32, nb)
	cc := make([]uint32, nc)
	dd := make([]uint32, nd)
	ee := make([]uint32, ne)

	currA, currB, currC, currD, currE := 0, 0, 0, 0, 0
	for i, m := range p {
		for j := 0; j < int(dg(m, 1)); j++ {
			aa[currA+j] = uint32(i)
		}
		currA += int(dg(m, 1))
		for j := 0; j < int(dg(m, 2)); j++ {
			bb[currB+j] = uint32(i)
		}
		currB += int(dg(m, 2))
		for j := 0; j < int(dg(m, 3)); j++ {
			cc[currC+j] = uint32(i)
		}
		currC += int(dg(m, 3))
		for j := 0; j < int(dg(m, 4)); j++ {
			dd[currD+j] = uint32(i)
		}
		currD += int(dg(m, 4))
		for j := 0; j < int(dg(m, 5)); j++ {
			ee[currE+j] = uint32(i)
		}
		currE += int(dg(m, 5))
	}

	t1 := uint32(na) << 24
	t2 := t1 + (uint32(nb) << 18)
	t3 := t2 + (uint32(nc) << 12)
	t4 := t3 + (uint32(nd) << 6)

	return &FiveTable{
		aa:  aa,
		bb:  bb,
		cc:  cc,
		dd:  dd,
		ee:  ee,
		t1:  t1,
		t2:  t2,
		t3:  t3,
		t4:  t4,
		rng: rng,
	}
}

// Draw returns a sample from the distribution.
func (ft *FiveTable) Draw() uint64 {
	j := uint32(ft.rng.Uint64() >> 34) // Get 30-bit random number
	if j < ft.t1 {
		return uint64(ft.aa[j>>24])
	}
	if j < ft.t2 {
		return uint64(ft.bb[(j-ft.t1)>>18])
	}
	if j < ft.t3 {
		return uint64(ft.cc[(j-ft.t2)>>12])
	}
	if j < ft.t4 {
		return uint64(ft.dd[(j-ft.t3)>>6])
	}
	return uint64(ft.ee[j-ft.t4])
}

// Space returns the memory usage in bytes of the data structure.
func (ft *FiveTable) Space() uint64 {
	return uint64(unsafe.Sizeof(*ft)) + uint64(cap(ft.aa)+cap(ft.bb)+cap(ft.cc)+cap(ft.dd)+cap(ft.ee))*4
}
