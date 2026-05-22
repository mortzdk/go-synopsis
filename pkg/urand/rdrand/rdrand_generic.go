//go:build !amd64 || nosasm

package rdrand

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// Hardware is an RDRAND-based random number generator.
type Hardware struct {
	fallback *mwc.MWC
}

// New creates a new Hardware generator (falling back to MWC on non-amd64).
func New(seed uint64) *Hardware {
	return &Hardware{
		fallback: mwc.New(seed),
	}
}

// Seed initializes the generator with a given seed.
func (h *Hardware) Seed(seed uint64) {
	h.fallback.Seed(seed)
}

// Uint64 returns a random 64-bit unsigned integer.
func (h *Hardware) Uint64() uint64 {
	return h.fallback.Uint64()
}

// Float64 returns a random float64 in the range [0, 1).
func (h *Hardware) Float64() float64 {
	return float64(h.Uint64()) * urand.MaxUint64Inv
}
