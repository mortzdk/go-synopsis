//
// select.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package bselect provides interfaces and factory functions for bit selection.
package bselect

import (
	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/binarysearch"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/clark"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/rrr"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/select9"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/sparse"
)

// Select defines an interface for data structures that support efficient
// selection of the i-th set bit in a bitvector.
type Select = bitvector.Select

// Factory is a function that creates a new Select index for a given bitvector.
type Factory func(bv bitvector.Bitvector) Select

// NewRRR returns a new RRR select index.
func NewRRR(bv bitvector.Bitvector) Select {
	return rrr.New(bv)
}

// NewClark returns a new Clark's select index.
func NewClark(bv bitvector.Bitvector) Select {
	return clark.New(bv)
}

// NewBinarySearch returns a new binary search based select index.
func NewBinarySearch(bv bitvector.Bitvector) Select {
	return binarysearch.New(bv)
}

// NewSelect9 returns a new Select9 (BMI2 accelerated) index.
func NewSelect9(bv bitvector.Bitvector) Select {
	return bselect9.New(bv)
}

// NewSparse returns a new sparse selection index.
func NewSparse(bv bitvector.Bitvector) Select {
	return sparse.New(bv)
}
