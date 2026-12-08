package constant

import (
	"errors"
	"math"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/collection"
	"github.com/mortzdk/go-synopsis/pkg/frequency"
	"github.com/mortzdk/go-synopsis/pkg/frequency/countsketch"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

// HierarchicalConstant holds the data structures used to facilitate the
// Hierarchical Heavy Hitter algorithm with a constant-sized sketch per level.
//
// Grounded in: "Heavy Hitters via Cluster-Preserving Clustering" (Larsen,
// Nelson, Nguyễn & Thorup, FOCS 2016), Appendix B (the "b-tree"/Hierarchical
// CountSketch analysis), as identified by Jonas Nicolai Hovmand & Morten
// Houmøller Nygaard's thesis (Aarhus University, 2016), §4.6 "Hierarchical
// Constant-Min Structure" (Theorem 5), which attributes this data structure
// directly to that paper. Theorem 5 itself is proven only for branching
// factor k=2 (delta=1/4); this package generalizes it to arbitrary k (see
// README.md's "Generalized Bound Analysis" for the derivation re-worked from
// the thesis's own proof steps). Internal (non-leaf) levels use a *constant*
// failure probability per level (deltaLevel = 0.5/branching, preserving the
// invariant k*delta=0.5 that the paper's k=2 case relies on for its
// geometric-series convergence - see AGENTS.md's "HHH-Constant Bound
// Rules"), trading worst-case per-query guarantees for expected-case query
// time; a separately, more precisely error-scaled sketch at the leaf level
// (the `sketch` field, deltaVerification = delta^2*phi/(8*branching), linear
// in k, derived via the same Markov-inequality-plus-union-bound argument as
// the internal levels) performs final verification to discard the
// false-positive paths the constant-probability internal levels let
// through. QueryHierarchical's top-down discounting search otherwise
// follows the same Section 4.1 Cormode-Korn-Muthukrishnan-Srivastava
// "Search Algorithm" as `pkg/heavyhitter/hierarchical` - see that
// package's doc comment for the full grounding and generalization notes,
// which apply here identically.
type HierarchicalConstant struct {
	branching   uint64
	top         []int64
	tree        []frequency.Sketch
	sketch      frequency.Sketch
	result      collection.FIFO[int64]
	queue       collection.FIFO[*Query]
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
	QueryPool   []*Query
	offsets     []int64
	cutoffs     []uint8
}

// New creates a new HierarchicalConstant instance according to error guaranteeing parameters.
func New(
	sketchFactory frequency.SketchFactory,
	hash uhash.Uhash,
	fifoFactoryInt64 collection.FIFOFactory[int64],
	fifoFactoryQuery collection.FIFOFactory[*Query],
	phi float64,
	epsilon float64,
	delta float64,
	base float64,
	m int64,
	granularity uint8,
) (*HierarchicalConstant, error) {
	if delta < 0 || delta > 0.5 {
		return nil, errors.New("delta must be in range [0, 0.5]")
	}

	if epsilon < 0 || epsilon > 0.5 {
		return nil, errors.New("epsilon must be in range [0, 0.5]")
	}

	if phi-epsilon <= 0 {
		return nil, errors.New("phi must be larger than epsilon")
	}

	if granularity == 0 {
		return nil, errors.New("granularity must be at least 1")
	}

	if granularity > 3 {
		return nil, errors.New("granularity too large")
	}

	if m <= 1 {
		return nil, errors.New("m must be greater than 1")
	}

	branching := uint64(1 << granularity)

	logm := uint8(math.Ceil(math.Log(float64(m)) / math.Log(float64(branching))))
	c := hash.Universal()

	w := uint64(math.Ceil(4 * c / epsilon))
	levels := uint8(math.Floor(math.Log(float64(w)) / math.Log(float64(branching))))

	if levels > logm {
		levels = logm
	}

	if levels == 0 {
		levels = 1
	}

	h := &HierarchicalConstant{
		branching:   branching,
		tree:        make([]frequency.Sketch, logm-levels),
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

	// Theorem 10 (Hovmand & Nygaard, 2016):
	// Detect if we are using a Count-Median sketch and scale epsilon to sqrt(eps)
	// to achieve an L1 guarantee with O(1/eps) width.
	initEps := epsilon
	s0 := sketchFactory()
	if _, ok := s0.(*countsketch.Sketch); ok {
		initEps = math.Sqrt(epsilon)
	}

	deltaLevel := 0.5 / float64(branching)

	for i := uint8(0); i < logm-levels; i++ {
		var s frequency.Sketch
		if i == 0 {
			s = s0
		} else {
			s = sketchFactory()
		}

		if err := s.Init(hash, base, initEps, deltaLevel); err != nil {
			return nil, err
		}
		h.tree[i] = s
	}

	// Pilot sketch initialization for error bounds
	s := sketchFactory()
	deltaVerification := (delta * delta * phi) / (8.0 * float64(branching))
	if err := s.Init(hash, base, initEps, deltaVerification); err != nil {
		return nil, err
	}

	exactSize := (uint64(1<<(levels*granularity)) - 1) / (branching - 1)

	alpha := math.Ceil(math.Log(float64(m)) / math.Log(float64(branching)))
	res := uint64(math.Ceil((float64(branching) * alpha) / phi))
	queries := uint64(math.Ceil(float64(branching) / phi))

	h.top = make([]int64, exactSize)
	h.sketch = s
	h.result = fifoFactoryInt64(res)
	h.queue = fifoFactoryQuery(queries)
	h.QueryPool = make([]*Query, 0)

	offsets := make([]int64, levels)
	for i := uint8(0); i < levels; i++ {
		offsets[i] = int64(((uint64(1) << (i * granularity)) - 1) / (branching - 1))
	}
	h.offsets = offsets

	cutoffs := make([]uint8, logm+1)
	for i := uint8(0); i <= logm; i++ {
		cutoffs[i] = ((logm - i) * granularity)
	}
	h.cutoffs = cutoffs

	return h, nil
}

// Update increments the count of a stream item
func (h *HierarchicalConstant) Update(item int64, c int64) {
	for i := uint8(0); i < h.levels; i++ {
		x := item >> h.cutoffs[i]
		h.top[x+h.offsets[i]] += c
	}

	for i := h.levels; i < h.logm; i++ {
		x := item >> h.cutoffs[i]
		h.tree[i-h.levels].Update(x, c)
	}

	// Also update the leaf sketch
	h.sketch.Update(item, c)

	h.l1 += uint64(c)
}

type Query struct {
	key   int64
	level uint8
}

// Query finds all hierarchical heavy hitters that exceed the threshold fraction
func (h *HierarchicalConstant) Query() []int64 {
	if h.l1 == 0 {
		return nil
	}

	var (
		q         *Query
		x         int64
		threshold float64 = h.threshold * float64(h.l1)
	)

	h.queue.PushBack(h.getQuery(0, 0))

	for h.queue.Len() > 0 {
		q = h.queue.Pop()

		// q.level is the level of q.key.
		// Its children x are at level q.level + 1.
		childLevel := q.level + 1

		for i := uint64(0); i < h.branching; i++ {
			x = (q.key << h.granularity) + int64(i)

			if childLevel < h.levels {
				// Exact level check
				if h.top[x+h.offsets[childLevel]] >= int64(threshold) {
					if childLevel == h.logm {
						h.result.PushBack(x)
					} else {
						h.queue.PushBack(h.getQuery(x, childLevel))
					}
				}
			} else if childLevel < h.logm {
				// Approximate level check for internal levels
				approxIdx := childLevel - h.levels
				if h.tree[approxIdx].Point(x) >= int64(threshold) {
					h.queue.PushBack(h.getQuery(x, childLevel))
				}
			} else {
				// Final leaf verification using the sketch
				if h.sketch.Point(x) >= int64(threshold) {
					h.result.PushBack(x)
				}
			}
		}

		h.putQuery(q)
	}

	res := make([]int64, h.result.Len())
	for i := 0; h.result.Len() > 0; i++ {
		res[i] = h.result.Pop()
	}

	return res
}

// QueryHierarchical finds all hierarchical heavy hitter prefix paths and their levels.
func (h *HierarchicalConstant) QueryHierarchical() []hierarchical.PrefixResult {
	if h.l1 == 0 {
		return nil
	}

	var (
		q         *Query
		x         int64
		threshold float64 = h.threshold * float64(h.l1)
	)

	type nodeKey struct {
		key   int64
		level uint8
	}
	type candNode struct {
		key         int64
		level       uint8
		estimate    int64
		conditioned int64
		isHHH       bool
	}

	candidates := make(map[nodeKey]*candNode)

	h.queue.PushBack(h.getQuery(0, 0))

	for h.queue.Len() > 0 {
		q = h.queue.Pop()
		childLevel := q.level + 1

		for i := uint64(0); i < h.branching; i++ {
			x = (q.key << h.granularity) + int64(i)
			var estimate int64

			if childLevel < h.levels {
				estimate = h.top[x+h.offsets[childLevel]]
			} else if childLevel < h.logm {
				estimate = h.tree[childLevel-h.levels].Point(x)
			} else {
				estimate = h.sketch.Point(x)
			}

			if estimate >= int64(threshold) {
				candidates[nodeKey{key: x, level: childLevel}] = &candNode{
					key:         x,
					level:       childLevel,
					estimate:    estimate,
					conditioned: estimate,
				}
				if childLevel < h.logm {
					h.queue.PushBack(h.getQuery(x, childLevel))
				}
			}
		}
		h.putQuery(q)
	}

	// Bottom-up sweep to compute conditioned frequencies
	var hhhList []hierarchical.PrefixResult
	for lvl := h.logm; lvl >= 1; lvl-- {
		for k, node := range candidates {
			if k.level != lvl {
				continue
			}
			if node.conditioned >= int64(threshold) {
				node.isHHH = true
				hhhList = append(hhhList, hierarchical.PrefixResult{Prefix: node.key, Level: node.level})

				// Subtract conditioned count from all ancestors
				for j := lvl - 1; j >= 1; j-- {
					ancKey := node.key >> ((lvl - j) * h.granularity)
					if ancestor, ok := candidates[nodeKey{key: ancKey, level: j}]; ok {
						ancestor.conditioned -= node.conditioned
					}
				}
			}
		}
	}

	return hhhList
}

// Reset clears all tracked state.
func (h *HierarchicalConstant) Reset() {
	for i := range h.top {
		h.top[i] = 0
	}
	for _, s := range h.tree {
		s.Reset()
	}
	h.sketch.Reset()
	for h.result.Len() > 0 {
		h.result.Pop()
	}
	for h.queue.Len() > 0 {
		h.putQuery(h.queue.Pop())
	}
	h.l1 = 0
}

// Phi returns the threshold parameter
func (h *HierarchicalConstant) Phi() float64 {
	return h.phi
}

// Epsilon returns the error parameter
func (h *HierarchicalConstant) Epsilon() float64 {
	return h.epsilon
}

// Delta returns the error parameter
func (h *HierarchicalConstant) Delta() float64 {
	return h.delta
}

// Universe returns the universe size
func (h *HierarchicalConstant) Universe() int64 {
	return h.m
}

// L1 returns the L1 norm of the data structure
func (h *HierarchicalConstant) L1() uint64 {
	return h.l1
}

// Space returns the amount of bytes used by the structure
func (h *HierarchicalConstant) Space() uint64 {
	var space uint64
	space += uint64(unsafe.Sizeof(*h))
	space += uint64(len(h.top)) * 8

	for _, s := range h.tree {
		space += s.Space()
	}

	space += h.sketch.Space()

	// Size of result queue
	space += h.result.Space()

	// Size of Query queue
	space += h.queue.Space()

	// Size of Query pool
	space += uint64(cap(h.QueryPool) * 8)
	space += uint64(len(h.QueryPool)) * uint64(unsafe.Sizeof(Query{}))

	// Size of offsets slice
	space += uint64(cap(h.offsets)) * 8

	return space
}

// Granularity returns the granularity of the underlying tree
func (h *HierarchicalConstant) Granularity() uint8 {
	return h.granularity
}

// BranchingFactor returns the branching factor of the underlying tree
func (h *HierarchicalConstant) BranchingFactor() uint64 {
	return h.branching
}

// Base returns the base of the logarithm in use
func (h *HierarchicalConstant) Base() float64 {
	return h.base
}

func (h *HierarchicalConstant) getQuery(key int64, level uint8) *Query {
	if len(h.QueryPool) > 0 {
		idx := len(h.QueryPool) - 1
		q := h.QueryPool[idx]
		h.QueryPool = h.QueryPool[:idx]
		q.key = key
		q.level = level
		return q
	}
	return &Query{key: key, level: level}
}

func (h *HierarchicalConstant) putQuery(q *Query) {
	h.QueryPool = append(h.QueryPool, q)
}
