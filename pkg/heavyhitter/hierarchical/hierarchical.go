package hierarchical

import (
	"errors"
	"math"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/collection"
	"github.com/mortzdk/go-synopsis/pkg/sketch"
	"github.com/mortzdk/go-synopsis/pkg/sketch/countmedian"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

// Hierarchical datastructure holds data used to facilitate the Hierarchical
// HeavyHitter algorithm
type Hierarchical struct {
	branching   uint64
	top         []int64
	tree        []sketch.Sketch
	result      collection.FIFO
	queue       collection.FIFO
	levels      uint8
	granularity uint8
	l1          uint64
	phi         float64
	epsilon     float64
	delta       float64
	base        float64
	m           int64
	logm        uint8
	threshold   float64
}

// New creates a new Hierarchical instance according to error guaranteeing parameters.
func New(
	sketchFactory sketch.Factory,
	hash uhash.Uhash,
	fifoFactory collection.FIFOFactory,
	phi float64,
	epsilon float64,
	delta float64,
	base float64,
	m int64,
	granularity uint8,
) (*Hierarchical, error) {
	var (
		i         uint8
		size      uint64
		s         sketch.Sketch
		levels    uint8
		branching uint64  = uint64(1 << granularity)
		logm      uint8   = uint8(math.Floor(math.Log(float64(m))/math.Log(float64(branching)) + 1))
		del       float64 = (delta * phi) / (float64(branching) * float64(logm))
		queries   uint64  = uint64(math.Ceil(float64(branching) / phi))
		res       uint64  = uint64(math.Ceil(1.0 / phi))
	)

	if phi <= epsilon {
		return nil, errors.New("Phi must be greater than epsilon")
	}

	if delta < 0.0 {
		return nil, errors.New("Delta must be strictly larger than 0")
	}

	if delta > 0.5 {
		return nil, errors.New("Delta must be less than or equal to 0.5")
	}

	if epsilon < 0.0 {
		return nil, errors.New("Epsilon must be strictly larger than 0")
	}

	if epsilon > 0.5 {
		return nil, errors.New("Epsilon must be less than or equal to 0.5")
	}

	// Create initial sketch to get the size of the sketch
	s = sketchFactory()
	eps := epsilon
	if _, ok := s.(*countmedian.Sketch); ok {
		eps = math.Sqrt(epsilon)
	}
	if err := s.Init(hash, base, eps, del); err != nil {
		return nil, err
	}

	if phi-epsilon <= 0 {
		return nil, errors.New("L1 threshold must be greater than 0. The distance between phi and epsilon need to increase")
	}

	// Find next power of branching for which it is more space efficient to create
	// sketches compared to holding exact counts
	for i = 1; uint64(branching<<(i*granularity)) <= s.Space(); i++ {
		levels++
	}

	h := &Hierarchical{
		levels:      levels,
		phi:         phi,
		epsilon:     epsilon,
		delta:       delta,
		base:        base,
		logm:        logm,
		branching:   branching,
		m:           m,
		granularity: granularity,
		threshold:   phi - epsilon,
	}

	// Allocate top part of the tree as an array and the lower parts as sketches if necessary
	if levels >= logm {
		levels = logm
		h.levels = logm
		size = uint64(math.Floor((math.Pow(float64(branching), float64(levels))-1.0)/float64(branching-1.0))) - 1 + uint64(m)
	} else {
		size = uint64(math.Floor((math.Pow(float64(branching), float64(levels)+1.0)-1.0)/(float64(branching)-1.0))) - 1

		h.tree = make([]sketch.Sketch, logm-levels)
		for i = 0; i < logm-levels-1; i++ {
			h.tree[i] = sketchFactory()
			if err := h.tree[i].Init(hash, base, eps, del); err != nil {
				return nil, err
			}
		}
		h.tree[i] = s
	}

	h.top = make([]int64, size)
	h.result = fifoFactory(res)
	h.queue = fifoFactory(queries)

	return h, nil
}

// Update updates the tree with a given value
func (h *Hierarchical) Update(x int64, c int64) {
	// Use sketches to estimate count instead
	for i := int8(h.logm - h.levels - 1); i > -1; i-- {
		h.tree[i].Update(x, c)
		x >>= h.granularity
	}

	for i := int8(h.levels - 1); i > -1; i-- {
		h.top[x+(int64(h.branching<<(uint8(i)*h.granularity))-1)/int64(h.branching-1)-1] += c
		x >>= h.granularity
	}

	h.l1 += uint64(c)
}

type query struct {
	key   int64
	level uint8
}

// Query performs a heavyhitter query into the data structure and returns
// a set of heavyhitters
func (h *Hierarchical) Query() []int64 {
	if h.l1 == 0 {
		return nil
	}

	var (
		q         *query
		x         int64
		threshold float64 = h.threshold * float64(h.l1)
	)

	h.queue.PushBack(&query{
		key:   0,
		level: 0,
	})

	for h.queue.Len() > 0 {
		q = h.queue.Pop().(*query)

		for i := uint64(0); i < h.branching; i++ {
			x = q.key + int64(i)

			if q.level < h.levels {
				offset := (uint64(h.branching<<(q.level*h.granularity))-1)/(h.branching-1) - 1
				if h.top[x+int64(offset)] >= int64(threshold) {
					if q.level == h.logm-1 {
						h.result.PushBack(x)
					} else {
						h.queue.PushBack(&query{
							key:   x << h.granularity,
							level: q.level + 1,
						})
					}
				}
			} else {
				if h.tree[q.level-h.levels].Point(x) >= int64(threshold) {
					if q.level == h.logm-1 {
						h.result.PushBack(x)
					} else {
						h.queue.PushBack(&query{
							key:   x << h.granularity,
							level: q.level + 1,
						})
					}
				}
			}
		}
	}

	res := make([]int64, h.result.Len())
	for i := 0; h.result.Len() > 0; i++ {
		res[i] = h.result.Pop().(int64)
	}

	return res
}

// Reset resets the heavyhitter structure to its initial state
func (h *Hierarchical) Reset() {
	h.l1 = 0

	// Reset exact counters
	for i, length := 0, len(h.top); i < length; i++ {
		h.top[i] = 0
	}

	// Reset sketches
	for i := int8(h.logm - h.levels - 1); i > -1; i-- {
		h.tree[i].Reset()
	}

	// Empty result queue
	for h.result.Len() > 0 {
		h.result.Pop()
	}

	// Empty query queue
	for h.queue.Len() > 0 {
		h.queue.Pop()
	}
}

// Granularity return the granularity of the universe
func (h *Hierarchical) Granularity() uint8 {
	return h.granularity
}

// BranchingFactor returns the branching factor of the underlying tree
func (h *Hierarchical) BranchingFactor() uint64 {
	return h.branching
}

// Base returns the base of the logarithm in use
func (h *Hierarchical) Base() float64 {
	return h.base
}

// Phi returns the fraction frequency
func (h *Hierarchical) Phi() float64 {
	return h.phi
}

// Delta return the probability of failure in an underlying sketch
func (h *Hierarchical) Delta() float64 {
	return h.delta
}

// Epsilon return the approximation factor
func (h *Hierarchical) Epsilon() float64 {
	return h.epsilon
}

// Universe returns the size of the universe
func (h *Hierarchical) Universe() int64 {
	return h.m
}

// L1 return the L1 norm of the data given to the sketch
func (h *Hierarchical) L1() uint64 {
	return h.l1
}

// Space return the bytes used in structure
func (h *Hierarchical) Space() uint64 {
	// Size of hierarchical struct
	space := uint64(unsafe.Sizeof(*h))

	// Size of top level array
	space += uint64(cap(h.top) * 8)

	// Size of sketches in the tree
	if h.logm-h.levels > 0 {
		space += uint64(h.logm-h.levels) * h.tree[0].Space()
	}

	// Size of result queue
	space += h.result.Space()

	// Size of query queue
	space += h.queue.Space()

	return space
}


