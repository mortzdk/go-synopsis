package constant

import (
	"errors"
	"math"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/collection"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter"
	"github.com/mortzdk/go-synopsis/pkg/sketch"
	"github.com/mortzdk/go-synopsis/pkg/sketch/countmedian"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

// HierarchicalConstant holds the data structures used to facilitate the
// Hierarchical Heavy Hitter algorithm with a constant-sized sketch per level.
type HierarchicalConstant struct {
	k           uint64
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

// New creates a new HierarchicalConstant HeavyHitter instance
// Seed gives a reproducible generator state.
func New() heavyhitter.HeavyHitter {
	return &HierarchicalConstant{}
}

// Init initializes the HierarchicalConstant instance
func (h *HierarchicalConstant) Init(
	sketchFactory sketch.Factory,
	hash uhash.Uhash,
	fifoFactory collection.FIFOFactory,
	phi float64,
	epsilon float64,
	delta float64,
	base float64,
	m int64,
	granularity uint8,
) (err error) {
	if granularity < 1 {
		err = errors.New("Granularity must be at least 1 (k >= 2) for Hierarchical Constant HHH")
		return
	}

	if phi <= epsilon {
		err = errors.New("Phi must be greater than epsilon")
		return
	}

	if delta < 0.0 {
		err = errors.New("Delta must be strictly larger than 0")
		return
	}

	if delta > 0.5 {
		err = errors.New("Delta must be less than or equal to 0.5")
		return
	}

	if epsilon < 0.0 {
		err = errors.New("Epsilon must be strictly larger than 0")
		return
	}

	if epsilon > 0.5 {
		err = errors.New("Epsilon must be less than or equal to 0.5")
		return
	}

	alpha := 0.5
	k := uint64(1 << granularity)
	logm := uint8(math.Floor(math.Log(float64(m))/math.Log(float64(k)))) + 1

	// Per-level failure probability from subcritical branching requirement:
	// k * delta_level <= alpha  =>  delta_level = alpha / k
	deltaLevel := alpha / float64(k)

	// Create pilot approximate level sketch to determine width for crossover.
	// All sketches share the same epsilon and base, so they compute the same
	// width. This means the shared hash instance's Bins/M configuration is
	// consistent across all sketches, eliminating hash state conflicts.
	pilot := sketchFactory()
	eps := epsilon
	if _, ok := pilot.(*countmedian.Sketch); ok {
		eps = math.Sqrt(epsilon)
	}
	if err = pilot.Init(hash, base, eps, deltaLevel); err != nil {
		return
	}

	if phi-epsilon <= 0 {
		err = errors.New("L1 threshold must be greater than 0. The distance between phi and epsilon need to increase")
		return
	}

	w := pilot.Width()

	// Trie level transition point: largest integer L such that k^L <= w.
	// This ensures that early levels with <= w nodes are stored exactly.
	// We force levels >= 1 to ensure the root (level 0) is always exact (h.l1).
	levels := uint8(math.Floor(math.Log(float64(w)) / math.Log(float64(k))))
	if levels == 0 {
		levels = 1
	}

	if levels > logm {
		levels = logm
	}

	// Exact part allocation with zero gaps.
	// For level i, the offset in the flat array is the sum of nodes in previous levels:
	// sum_{j=0}^{i-1} k^j = (k^i - 1)/(k-1).
	var exactSize uint64
	if levels >= logm {
		levels = logm
		// Levels 0 to logm-1 are stored exactly, plus the leaf level (level logm) which has m elements.
		exactSize = uint64(math.Floor((math.Pow(float64(k), float64(levels))-1.0)/float64(k-1.0))) + uint64(m)
	} else {
		// Levels 0 to levels-1 are stored exactly.
		exactSize = uint64(math.Floor((math.Pow(float64(k), float64(levels)) - 1.0) / float64(k-1.0)))
	}

	// Approximate levels allocation using Init for guaranteed bounds.
	// Each level sketch has delta_level = alpha/k ensuring subcritical branching.
	// We allocate constant-sized sketches for internal levels.
	var numApprox uint8
	if logm > levels {
		numApprox = logm - levels
	}
	h.tree = make([]sketch.Sketch, numApprox)
	if numApprox > 0 {
		for i := uint8(0); i < numApprox-1; i++ {
			h.tree[i] = sketchFactory()
			if err = h.tree[i].Init(hash, base, eps, deltaLevel); err != nil {
				return
			}
		}
		h.tree[numApprox-1] = pilot
	}

	// Final verification sketch allocation
	// Failure probability of the final sketch: delta' = (delta^2 * phi) / ((k / alpha) * k^2)
	del := (math.Pow(delta, 2) * phi) / ((float64(k) / alpha) * math.Pow(float64(k), 2))
	s := sketchFactory()
	if err = s.Init(hash, base, eps, del); err != nil {
		return
	}

	res := uint64(math.Ceil((float64(k) * alpha) / phi))
	queries := uint64(math.Ceil(float64(k) / phi))

	h.k = k
	h.top = make([]int64, exactSize)
	h.sketch = s
	h.result = fifoFactory(res)
	h.queue = fifoFactory(queries)
	h.levels = levels
	h.granularity = granularity
	h.phi = phi
	h.epsilon = epsilon
	h.delta = delta
	h.base = base
	h.m = m
	h.logm = logm
	h.threshold = phi - epsilon

	return
}

// Update increments the count of a stream item
func (h *HierarchicalConstant) Update(idx int64, c int64) {
	// Update bottom sketch (Level logm-1)
	h.sketch.Update(idx, c)

	x := idx

	// Update exact counts if leaf level is exact
	if h.levels == h.logm {
		offset := (int64(1)<<(uint8(h.logm)*h.granularity) - 1) / int64(h.k-1)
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
		offset := ((int64(1) << (uint8(i) * h.granularity)) - 1) / int64(h.k-1)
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

		for i := uint64(0); i < h.k; i++ {
			x = (q.key << h.granularity) + int64(i)

			if childLevel < h.levels {
				// Exact level check
				offset := ((uint64(1) << (childLevel * h.granularity)) - 1) / (h.k - 1)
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

// BranchingFactor returns the branching factor k
func (h *HierarchicalConstant) BranchingFactor() uint64 {
	return h.k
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
