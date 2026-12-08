package hierarchical

import (
	"errors"
	"math"
	"sync"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/collection"
	"github.com/mortzdk/go-synopsis/pkg/frequency"
	"github.com/mortzdk/go-synopsis/pkg/frequency/countsketch"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

// Hierarchical implements the Hierarchical Heavy Hitters (HHH) search
// algorithm over turnstile (insert/delete) streams.
//
// Grounded in: "Finding Hierarchical Heavy Hitters in Data Streams"
// (Cormode, Korn, Muthukrishnan & Srivastava, VLDB 2003), Section 4.1
// "Search Algorithm": QueryHierarchical performs the paper's top-down
// recursive search (compute a node's raw weight w, recursively find W -
// the sum of the weights of already-reported HHH descendants - and report
// the node, propagating w upward, once w-W still clears the threshold;
// otherwise propagate W unchanged) over a tree of per-level frequency
// sketches. The shallowest levels (small enough universe) are stored
// exactly rather than approximately, a pure space/accuracy optimization
// the paper's oracle model is agnostic to. threshold = (phi-epsilon)*L1
// matches Section 2.1's general approximate-HH definition (report items
// with true proportion in (phi-epsilon, phi)), since Figure 8/Section 4.1's
// literal floor(phi*N) assumes an idealized exact-range-sum oracle. Any
// frequency.Sketch may back a level (Section 4.1 presents its own "Random
// Subset Sums" construction as one such oracle realization, not a
// requirement); delta is explicitly split across levels via a union bound,
// a stricter allocation than Proposition 7's single shared delta, to
// account for the many per-node sketch queries the search issues.
//
// Concurrency: Query and QueryHierarchical may now be called concurrently
// with each other and with themselves on one instance - they no longer share
// unsynchronized scratch state (see resultPool/queuePool/arenaPool below).
// Update is NOT safe for concurrent calls, with itself or with a concurrent
// Query/QueryHierarchical: it writes directly into top and the tree
// sketches with no synchronization, and nothing here detects or prevents
// that. Making Update itself concurrency-safe is deferred future work (see
// tasks/lessons.md), not done in this release, since a lock around it would
// cost every single stream update - this structure's hot path - not just the
// comparatively rare Query call.
type Hierarchical struct {
	branching   uint64
	top         []int64
	tree        []frequency.Sketch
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

// New creates a new Hierarchical instance according to error guaranteeing parameters.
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
) (*Hierarchical, error) {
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

	h := &Hierarchical{
		branching:   branching,
		tree:        make([]frequency.Sketch, logm-levels+1),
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

	// Scale delta across levels according to theory
	deltaLevel := (delta * phi) / (float64(branching) * float64(logm))

	// Theorem 10 (Hovmand & Nygaard, 2016) is Count-Median-specific and
	// already sizes natively at O(1/eps) with no scaling needed. By
	// analogy, detect if we are using a Count-Sketch instead and scale
	// epsilon to sqrt(eps) to achieve a comparable L1 guarantee.
	initEps := epsilon
	s0 := sketchFactory()
	if _, ok := s0.(*countsketch.Sketch); ok {
		initEps = math.Sqrt(epsilon)
	}

	for i := uint8(0); i <= logm-levels; i++ {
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

	size := (uint64(1<<(levels*granularity)) - 1) / (branching - 1)
	res := uint64(math.Ceil((float64(branching) * 2.0) / phi))
	queries := uint64(math.Ceil(float64(branching) / phi))

	h.top = make([]int64, size)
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

// Update updates the tree with a given value
func (h *Hierarchical) Update(item int64, c int64) {
	for i := uint8(0); i < h.levels; i++ {
		x := item >> h.cutoffs[i]
		h.top[x+h.offsets[i]] += c
	}

	for i := h.levels; i <= h.logm; i++ {
		x := item >> h.cutoffs[i]
		h.tree[i-h.levels].Update(x, c)
	}

	h.l1 += uint64(c)
}

type Query struct {
	key   int64
	level uint8
}

// Query performs a heavyhitter Query into the data structure and returns
// a set of heavyhitters
func (h *Hierarchical) Query() []int64 {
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

		childLevel := q.level + 1

		for i := uint64(0); i < h.branching; i++ {
			x = (q.key << h.granularity) + int64(i)

			if childLevel < h.levels {
				if h.top[x+h.offsets[childLevel]] >= int64(threshold) {
					if childLevel == h.logm {
						result.PushBack(x)
					} else {
						queue.PushBack(arena.get(x, childLevel))
					}
				}
			} else {
				if h.tree[childLevel-h.levels].Point(x) >= int64(threshold) {
					if childLevel == h.logm {
						result.PushBack(x)
					} else {
						queue.PushBack(arena.get(x, childLevel))
					}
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

// PrefixResult represents a hierarchical heavy hitter prefix and the level it resides at.
type PrefixResult struct {
	Prefix int64
	Level  uint8
}

// QueryHierarchical finds all hierarchical heavy hitter prefix paths and their levels.
func (h *Hierarchical) QueryHierarchical() []PrefixResult {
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
			} else {
				estimate = h.tree[childLevel-h.levels].Point(x)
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
	var hhhList []PrefixResult
	for lvl := h.logm; lvl >= 1; lvl-- {
		for k, node := range candidates {
			if k.level != lvl {
				continue
			}
			if node.conditioned >= int64(threshold) {
				node.isHHH = true
				hhhList = append(hhhList, PrefixResult{Prefix: node.key, Level: node.level})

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

// Reset clears the data structure
func (h *Hierarchical) Reset() {
	for i := range h.top {
		h.top[i] = 0
	}

	for _, s := range h.tree {
		s.Reset()
	}

	// queue/result are now pooled, call-scoped scratch state (never held
	// as persistent fields between calls) rather than persistent fields,
	// so there is nothing left in them for Reset to drain.
	h.l1 = 0
}

// Phi returns the threshold parameter
func (h *Hierarchical) Phi() float64 {
	return h.phi
}

// Epsilon returns the error parameter
func (h *Hierarchical) Epsilon() float64 {
	return h.epsilon
}

// Delta returns the error parameter
func (h *Hierarchical) Delta() float64 {
	return h.delta
}

// Universe returns the universe size
func (h *Hierarchical) Universe() int64 {
	return h.m
}

// L1 returns the L1 norm of the data structure
func (h *Hierarchical) L1() uint64 {
	return h.l1
}

// Space returns the amount of bytes used by the structure
func (h *Hierarchical) Space() uint64 {
	var space uint64
	space += uint64(unsafe.Sizeof(*h))
	space += uint64(len(h.top)) * 8

	for _, s := range h.tree {
		space += s.Space()
	}

	// resultPool/queuePool/arenaPool hold pooled, GC-reclaimable scratch
	// state shared across calls (and, now, safe for concurrent calls) via
	// sync.Pool rather than fields with a fixed, always-resident size, so
	// there is nothing deterministic to add here for them.

	// Size of offsets slice
	space += uint64(cap(h.offsets)) * 8

	return space
}

// Granularity returns the granularity of the underlying tree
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

// Logm returns the tree height: the number of levels below the root. Level 0
// is the root itself (the whole universe); level Logm() is the leaf level
// (a fully-specified item, e.g. a single IP address at full width).
func (h *Hierarchical) Logm() uint8 {
	return h.logm
}

// PointQuery returns the estimated frequency for a specific hierarchical key
// at the given level (e.g. a specific subnet prefix), without requiring it
// to first be auto-discovered by Query or QueryHierarchical. Use
// heavyhitter.PrefixKey to derive key from a raw item and a desired prefix
// length.
//
// level must be in [0, Logm()]; key must be in [0, BranchingFactor()^level).
// level 0 (key must be 0) returns the total stream count (L1()). Levels
// below the exact/approximate crossover are read from the exact top array
// and carry no estimation error at all; levels at or past the crossover are
// read from this structure's per-level frequency.Sketch, inheriting that
// sketch's own proven error bound - the same bound QueryHierarchical's
// auto-discovery relies on for every level uniformly, since Standard HHH
// scales every level's sketch to the same union-bound delta (unlike
// Constant-Space HHH, whose internal levels use a looser constant delta -
// see that package's own PointQuery doc for the difference).
func (h *Hierarchical) PointQuery(key int64, level uint8) (int64, error) {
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
	return h.tree[level-h.levels].Point(key), nil
}
