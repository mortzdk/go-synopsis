package constant

import (
	"errors"
	"math"
	"sync"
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
//
// Concurrency: same as pkg/heavyhitter/hierarchical - Query and
// QueryHierarchical may now be called concurrently with each other and with
// themselves on one instance; Update is NOT safe for concurrent calls, with
// itself or with a concurrent Query/QueryHierarchical, and making it so is
// deferred future work (see tasks/lessons.md), not done in this release.
type HierarchicalConstant struct {
	branching   uint64
	top         []int64
	tree        []frequency.Sketch
	sketch      frequency.Sketch
	resultPool  sync.Pool // pools collection.FIFO[int64] scratch queues, used only by Query
	queuePool   sync.Pool // pools collection.FIFO[*Query] scratch queues, used by Query and QueryHierarchical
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
	arenaPool   sync.Pool // pools *queryArena: one Get/Put per Query()/QueryHierarchical() call (not per BFS node - that scaled sync.Pool traffic with traversal size and measurably regressed Query() latency; see tasks/lessons.md)
	offsets     []int64
	cutoffs     []uint8
}

// queryArena is a per-call bump allocator for *Query nodes. A single arena is
// pooled per Query()/QueryHierarchical() call (via arenaPool), and get hands
// out *Query values from its backing slice by index instead of each BFS node
// individually round-tripping through sync.Pool - the backing slice grows at
// most a handful of times across a sampler's lifetime before its capacity
// settles at the traversal's steady-state node count, since reset() (called
// once per call, right after Get) only rewinds the index and never shrinks
// the slice.
type queryArena struct {
	buf []Query
	n   int
}

func (a *queryArena) get(key int64, level uint8) *Query {
	if a.n == len(a.buf) {
		a.buf = append(a.buf, Query{})
	}
	q := &a.buf[a.n]
	q.key = key
	q.level = level
	a.n++
	return q
}

func (a *queryArena) reset() {
	a.n = 0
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

	// Theorem 10 (Hovmand & Nygaard, 2016) is Count-Median-specific and
	// already sizes natively at O(1/eps) with no scaling needed. By
	// analogy, detect if we are using a Count-Sketch instead and scale
	// epsilon to sqrt(eps) to achieve a comparable L1 guarantee.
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
	h.resultPool.New = func() any { return fifoFactoryInt64(res) }
	h.queuePool.New = func() any { return fifoFactoryQuery(queries) }
	h.arenaPool.New = func() any { return new(queryArena) }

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

	queue := h.queuePool.Get().(collection.FIFO[*Query])
	defer h.queuePool.Put(queue)

	result := h.resultPool.Get().(collection.FIFO[int64])
	defer h.resultPool.Put(result)

	arena := h.arenaPool.Get().(*queryArena)
	arena.reset()
	defer h.arenaPool.Put(arena)

	queue.PushBack(arena.get(0, 0))

	for queue.Len() > 0 {
		q = queue.Pop()

		// q.level is the level of q.key.
		// Its children x are at level q.level + 1.
		childLevel := q.level + 1

		for i := uint64(0); i < h.branching; i++ {
			x = (q.key << h.granularity) + int64(i)

			if childLevel < h.levels {
				// Exact level check
				if h.top[x+h.offsets[childLevel]] >= int64(threshold) {
					if childLevel == h.logm {
						result.PushBack(x)
					} else {
						queue.PushBack(arena.get(x, childLevel))
					}
				}
			} else if childLevel < h.logm {
				// Approximate level check for internal levels
				approxIdx := childLevel - h.levels
				if h.tree[approxIdx].Point(x) >= int64(threshold) {
					queue.PushBack(arena.get(x, childLevel))
				}
			} else {
				// Final leaf verification using the sketch
				if h.sketch.Point(x) >= int64(threshold) {
					result.PushBack(x)
				}
			}
		}
	}

	res := make([]int64, result.Len())
	for i := 0; result.Len() > 0; i++ {
		res[i] = result.Pop()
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

	queue := h.queuePool.Get().(collection.FIFO[*Query])
	defer h.queuePool.Put(queue)

	arena := h.arenaPool.Get().(*queryArena)
	arena.reset()
	defer h.arenaPool.Put(arena)

	queue.PushBack(arena.get(0, 0))

	for queue.Len() > 0 {
		q = queue.Pop()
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
					queue.PushBack(arena.get(x, childLevel))
				}
			}
		}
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
	// queue/result are now pooled, call-scoped scratch state (never held
	// as persistent fields between calls) rather than persistent fields,
	// so there is nothing left in them for Reset to drain.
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

	// resultPool/queuePool/arenaPool hold pooled, GC-reclaimable scratch
	// state shared across calls (and, now, safe for concurrent calls) via
	// sync.Pool rather than fields with a fixed, always-resident size, so
	// there is nothing deterministic to add here for them.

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

// Logm returns the tree height: the number of levels below the root. Level 0
// is the root itself (the whole universe); level Logm() is the leaf level
// (a fully-specified item, e.g. a single IP address at full width).
func (h *HierarchicalConstant) Logm() uint8 {
	return h.logm
}

// PointQuery returns the estimated frequency for a specific hierarchical key
// at the given level (e.g. a specific subnet prefix), without requiring it
// to first be auto-discovered by Query or QueryHierarchical. Use
// heavyhitter.PrefixKey to derive key from a raw item and a desired prefix
// length.
//
// level must be in [0, Logm()]; key must be in [0, BranchingFactor()^level).
// level 0 (key must be 0) returns the total stream count (L1()).
//
// Unlike Standard HHH, where every approximate level shares the same tight
// union-bound delta, this structure's error bound is NOT uniform across
// levels: exact levels (below the exact/approximate crossover) carry no
// error at all, the final leaf level (Logm()) is backed by a separately,
// tightly-sized verification sketch (deltaVerification, see this package's
// README), but every INTERNAL approximate level in between is backed by a
// sketch sized with the much looser, constant per-level delta = 0.5/k. That
// looser delta is sufficient for QueryHierarchical's own bottom-up
// discounting search (which only needs internal levels as a coarse
// candidate pre-filter, verified again at the leaf), but a PointQuery
// against an internal, non-leaf, non-exact level in isolation carries that
// same looser guarantee, not the tight one - treat an internal-level result
// as a rougher estimate than a leaf-level or exact-level one.
func (h *HierarchicalConstant) PointQuery(key int64, level uint8) (int64, error) {
	if level > h.logm {
		return 0, errors.New("level out of range")
	}
	if level == 0 {
		if key != 0 {
			return 0, errors.New("key out of range")
		}
		return int64(h.l1), nil
	}
	if maxKey := int64(1) << (uint64(level) * uint64(h.granularity)); key < 0 || key >= maxKey {
		return 0, errors.New("key out of range")
	}
	if level < h.levels {
		return h.top[key+h.offsets[level]], nil
	}
	if level < h.logm {
		return h.tree[level-h.levels].Point(key), nil
	}
	return h.sketch.Point(key), nil
}
