//go:build amd64 && !nosasm

package rdrand

import (
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
	"golang.org/x/sys/cpu"
)

var hasRDRAND = cpu.X86.HasRDRAND

// Hardware is an RDRAND-based random number generator.
type Hardware struct {
	fallback *mwc.MWC
}

// New creates a new RDRAND-based hardware random number generator.
func New(seed uint64) *Hardware {
	return &Hardware{
		fallback: mwc.New(seed),
	}
}

// Seed initializes the fallback generator with a given seed.
func (h *Hardware) Seed(seed uint64) {
	h.fallback.Seed(seed)
}

// Uint64 returns a random 64-bit unsigned integer using RDRAND instruction.
func (h *Hardware) Uint64() uint64 {
	if hasRDRAND {
		if val, ok := rdrand64(); ok {
			return val
		}
	}
	return h.fallbackUint64()
}

// fallbackUint64 is the cold path taken when RDRAND is unavailable or fails.
// It is kept out of line (and marked noinline) so the inliner's cost
// accounting for (*Hardware).Uint64 doesn't fold in the cost of inlining
// the fallback generator's own Uint64 body.
//
//go:noinline
func (h *Hardware) fallbackUint64() uint64 {
	return h.fallback.Uint64()
}

// Float64 returns a random float64 in the range [0, 1).
func (h *Hardware) Float64() float64 {
	return float64(h.Uint64()>>11) * (1.0 / (1 << 53))
}

// rdrand64 is implemented in rdrand_amd64.s
func rdrand64() (val uint64, ok bool)
