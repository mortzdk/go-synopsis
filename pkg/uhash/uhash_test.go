//
// uhash_test.go
// Copyright (C) 2017 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package uhash_test

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/uhash/clhash"
	"github.com/mortzdk/go-synopsis/pkg/uhash/multiplyshift"
	"github.com/mortzdk/go-synopsis/pkg/uhash/pmplus"
	"github.com/mortzdk/go-synopsis/pkg/uhash/poly1305"
	"github.com/mortzdk/go-synopsis/pkg/uhash/tabulation"
	"github.com/mortzdk/go-synopsis/pkg/uhash/twistedtabulation"
	"github.com/mortzdk/go-synopsis/pkg/uhash/zobrist"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func TestUhash(t *testing.T) {
	rng := mwc.New(42)
	hashes := []struct {
		name string
		h    interface{}
	}{
		{"CarterWegman1Uni", carterwegman.New1Uni(rng)},
		{"CarterWegman2Uni", carterwegman.New2Uni(rng)},
		{"CarterWegman1UniP2", carterwegman.New1UniP2(rng)},
		{"CarterWegman2UniP2", carterwegman.New2UniP2(rng)},
		{"CLHASH", clhash.New(rng)},
		{"MultiplyShift1Uni", multiplyshift.New1Uni(rng)},
		{"MultiplyShift2Uni", multiplyshift.New2Uni(rng)},
		{"PMPlus", pmplus.New(rng)},
		{"Poly1305", poly1305.New(rng)},
		{"Tabulation", tabulation.New(rng)},
		{"TwistedTabulation", twistedtabulation.New(rng)},
		{"Zobrist", zobrist.New(rng)},
	}

	for _, h := range hashes {
		t.Run(h.name, func(t *testing.T) {
			// Basic sanity check
			_ = h.h
		})
	}
}
