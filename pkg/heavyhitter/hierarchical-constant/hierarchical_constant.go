package constant

import (
	"errors"
	"math"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/collection"
	"github.com/mortzdk/go-synopsis/pkg/sketch"
	"github.com/mortzdk/go-synopsis/pkg/sketch/countmedian"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

// HierarchicalConstant holds the data structures used to facilitate the
// Hierarchical Heavy Hitter algorithm with a constant-sized sketch per level.
type HierarchicalConstant struct {
	branching   uint64
	top         []int64
	tree        []sketch.Sketch
	sketch      sketch.Sketch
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

// New creates a new HierarchicalConstant instance according to error guaranteeing parameters.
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
) (*HierarchicalConstant, error) {
	if granularity < 1 {
		return nil, errors.New("Granularity must be at least 1 (branching >= 2) for Hierarchical Constant HHH")
	}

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

	alpha := 0.5
	branching := uint64(1 << granularity)
	logm := uint8(math.Floor(math.Log(float64(m))/math.Log(float64(branching)))) + 1

	// Per-level failure probability from subcritical branching requirement:
	// branching * delta_level <= alpha  =>  delta_level = alpha / branching
	deltaLevel := alpha / float64(branching)

	// Create pilot approximate level sketch to determine width for crossover.
	pilot := sketchFactory()
	eps := epsilon
	if _, ok := pilot.(*countmedian.Sketch); ok {
		eps = math.Sqrt(epsilon)
	}
	if err := pilot.Init(hash, base, eps, deltaLevel); err != nil {
		return nil, err
	}

	if phi-epsilon <= 0 {
		return nil, errors.New("L1 threshold must be greater than 0. The distance between phi and epsilon need to increase")
	}

	w := pilot.Width()

	// Trie level transition point: largest integer L such that branching^L <= w.
	levels := uint8(math.Floor(math.Log(float64(w)) / math.Log(float64(branching))))
	if levels == 0 {
		levels = 1
	}

	if levels > logm {
		levels = logm
	}

	// Exact part allocation with zero gaps.
	var exactSize uint64
	if levels >= logm {
		levels = logm
		exactSize = uint64(math.Floor((math.Pow(float64(branching), float64(levels))-1.0)/float64(branching-1.0))) + uint64(m)
	} else {
		exactSize = uint64(math.Floor((math.Pow(float64(branching), float64(levels)) - 1.0) / float64(branching-1.0)))
	}

	h := &HierarchicalConstant{
		branching:   branching,
		levels:      levels,
		granularity: granularity,
		phi:         phi,
		epsilon:     epsilon,
		delta:       delta,
		base:        base,
		m:           m,
		logm:        logm,
		threshold:   phi - epsilon,
	}

	// Approximate levels allocation using Init for guaranteed bounds.
	var numApprox uint8
	if logm > levels {
		numApprox = logm - levels
	}
	h.tree = make([]sketch.Sketch, numApprox)
	if numApprox > 0 {
		for i := uint8(0); i < numApprox-1; i++ {
			h.tree[i] = sketchFactory()
			if err := h.tree[i].Init(hash, base, eps, deltaLevel); err != nil {
				return nil, err
			}
		}
		h.tree[numApprox-1] = pilot
	}

	// Final verification sketch allocation
	del := (math.Pow(delta, 2) * phi) / ((float64(branching) / alpha) * math.Pow(float64(branching), 2))
	s := sketchFactory()
	if err := s.Init(hash, base, eps, del); err != nil {
		return nil, err
	}

	res := uint64(math.Ceil((float64(branching) * alpha) / phi))
	queries := uint64(math.Ceil(float64(branching) / phi))

	h.top = make([]int64, exactSize)
	h.sketch = s
	h.result = fifoFactory(res)
	h.queue = fifoFactory(queries)

	return h, nil
}

// Update increments the count of a stream item
func (h *HierarchicalConstant) Update(idx int64, c int64) {
	// Update bottom sketch (Level logm-1)
	h.sketch.Update(idx, c)

	x := idx

	// Update exact counts if leaf level is exact
	if h.levels == h.logm {
		offset := (int64(1)<<(uint8(h.logm)*h.granularity) - 1) / int64(h.branching-1)
		h.top[x+offset] += c
	}

	x >>= h.granularity
	// Now x is Level logm-2

	// Update approximate levels (Levels levels to logm-2)
	for i := int8(len(h.tree) - 1); i > -1; i-- {
		h.tree[i].Update(x, c)
		x >>= h.granularity
	}

	// Update exact counts (Levels 0 to levels-1)
	limit := h.levels
	for i := int8(limit) - 1; i > -1; i-- {
		offset := ((int64(1) << (uint8(i) * h.granularity)) - 1) / int64(h.branching-1)
		h.top[x+offset] += c
		x >>= h.granularity
	}

	h.l1 += uint64(c)
}

type query struct {
	key   int64
	level uint8
}

// Query finds all hierarchical heavy hitters that exceed the threshold fraction
func (h *HierarchicalConstant) Query() []int64 {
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

		// q.level is the level of q.key.
		// Its children x are at level q.level + 1.
		childLevel := q.level + 1

		for i := uint64(0); i < h.branching; i++ {
			x = (q.key << h.granularity) + int64(i)

			if childLevel < h.levels {
				// Exact level check
				offset := ((uint64(1) << (childLevel * h.granularity)) - 1) / (h.branching - 1)
				if h.top[x+int64(offset)] >= int64(threshold) {
					if childLevel == h.logm {
						h.result.PushBack(x)
					} else {
						h.queue.PushBack(&query{
							key:   x,
							level: childLevel,
						})
					}
				}
			} else if childLevel < h.logm {
				// Approximate level check for internal levels
				approxIdx := childLevel - h.levels
				if h.tree[approxIdx].Point(x) >= int64(threshold) {
					h.queue.PushBack(&query{
						key:   x,
						level: childLevel,
					})
				}
			} else {
				// Final leaf verification using the sketch
				if h.sketch.Point(x) >= int64(threshold) {
					h.result.PushBack(x)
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

// Reset resets the state of the heavy hitter structure
func (h *HierarchicalConstant) Reset() {
	h.l1 = 0

	for i := range h.top {
		h.top[i] = 0
	}

	for i := range h.tree {
		h.tree[i].Reset()
	}

	h.sketch.Reset()

	for h.result.Len() > 0 {
		h.result.Pop()
	}

	for h.queue.Len() > 0 {
		h.queue.Pop()
	}
}

// Granularity returns the bit granularity per tree level
func (h *HierarchicalConstant) Granularity() uint8 {
	return h.granularity
}

// BranchingFactor returns the branching factor branching
func (h *HierarchicalConstant) BranchingFactor() uint64 {
	return h.branching
}

// Base returns the logarithmic base
func (h *HierarchicalConstant) Base() float64 {
	return h.base
}

// Phi returns the threshold fraction
func (h *HierarchicalConstant) Phi() float64 {
	return h.phi
}

// Delta returns the probability of failure
func (h *HierarchicalConstant) Delta() float64 {
	return h.delta
}

// Epsilon returns the approximation error factor
func (h *HierarchicalConstant) Epsilon() float64 {
	return h.epsilon
}

// Universe returns the universe size
func (h *HierarchicalConstant) Universe() int64 {
	return h.m
}

// L1 returns the total count of elements
func (h *HierarchicalConstant) L1() uint64 {
	return h.l1
}

// Space returns the memory space overhead in bytes
func (h *HierarchicalConstant) Space() uint64 {
	// Size of hierarchical struct
	space := uint64(unsafe.Sizeof(*h))

	space += uint64(cap(h.top)) * 8

	for i := range h.tree {
		space += h.tree[i].Space()
	}

	space += h.sketch.Space()

	// Size of result queue
	space += h.result.Space()

	// Size of query queue
	space += h.queue.Space()

	return space
}


