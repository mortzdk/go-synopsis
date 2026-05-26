package frequencyestimation

import (
	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

type MockUhash struct {
	uhash.Uhash
	U float64
}

func (m *MockUhash) Universal() float64 {
	return m.U
}

func (m *MockUhash) SetBins(int64)          {}
func (m *MockUhash) SetM(uint8)             {}
func (m *MockUhash) Gen() []byte            { return make([]byte, 8) }
func (m *MockUhash) SetSource(urand.Source) {}
func (m *MockUhash) Seed(uint64)            {}
