//
// spacesaving.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Grounded in: "Efficient Computation of Frequent and Top-k Elements in Data Streams" (Metwally, Agrawal & El Abbadi, ICDT 2005)
//
// Distributed under terms of the MIT license.
//

package spacesaving

import (
	"errors"
	"unsafe"
)

// Node represents a tracked item in the StreamSummary.
type Node struct {
	item     string
	count    int64
	maxError int64
	bucket   *Bucket
	prev     *Node
	next     *Node
}

// Bucket represents a frequency level containing a list of Nodes.
type Bucket struct {
	value int64
	prev  *Bucket
	next  *Bucket
	head  *Node
	tail  *Node
}

// SpaceSaving implements the heavyhitter.String interface using the Space Saving algorithm.
type SpaceSaving struct {
	k           int
	nodeMap     map[string]*Node
	bucketHead  *Bucket // Pointer to the minimum frequency bucket
	bucketTail  *Bucket // Pointer to the maximum frequency bucket
	l1          uint64
	freeBuckets *Bucket // Pool of recycled empty buckets
	nodePool    []Node  // Contiguous slice of pre-allocated nodes
	freeNodes   *Node   // Free list of nodes
}

// New creates a new SpaceSaving Top-K tracker with capacity k.
func New(k int) (*SpaceSaving, error) {
	if k <= 0 {
		return nil, errors.New("k must be positive")
	}
	s := &SpaceSaving{
		k:        k,
		nodeMap:  make(map[string]*Node, k),
		nodePool: make([]Node, k),
	}
	// Chain nodes in free list using next pointers
	for i := 0; i < k-1; i++ {
		s.nodePool[i].next = &s.nodePool[i+1]
	}
	s.freeNodes = &s.nodePool[0]
	return s, nil
}

// Update registers the arrival of an item with a given frequency count.
func (s *SpaceSaving) Update(item string, count int64) {
	if count <= 0 {
		return
	}
	s.l1 += uint64(count)

	// Case 1: Item is already monitored
	if node, exists := s.nodeMap[item]; exists {
		s.incrementNode(node, count)
		return
	}

	// Case 2: Summary has free capacity
	if len(s.nodeMap) < s.k {
		node := s.freeNodes
		s.freeNodes = node.next
		node.next = nil
		node.prev = nil
		node.item = item
		node.count = count
		node.maxError = 0
		s.nodeMap[item] = node
		s.insertNodeIntoBucket(node, count, nil)
		return
	}

	// Case 3: Summary is full. Replace the minimum monitored item.
	minBucket := s.bucketHead
	if minBucket == nil || minBucket.head == nil {
		return // Should not happen if capacity is full
	}

	// Retrieve the victim node (minimum frequency element)
	victim := minBucket.head
	delete(s.nodeMap, victim.item)

	// Update victim node with new item metadata
	victim.item = item
	victim.maxError = victim.count
	s.nodeMap[item] = victim

	// Increment node count and reposition
	s.incrementNode(victim, count)
}

// Query returns the current heavy hitters candidate list.
func (s *SpaceSaving) Query() []string {
	candidates := make([]string, 0, len(s.nodeMap))

	// Traverse buckets from highest frequency to lowest
	currBucket := s.bucketTail
	if currBucket == nil {
		return candidates
	}

	// Traverse backwards to collect candidates
	for currBucket != nil {
		node := currBucket.head
		for node != nil {
			candidates = append(candidates, node.item)
			node = node.next
		}
		currBucket = currBucket.prev
	}

	return candidates
}

// Reset clears all tracked items and buckets.
func (s *SpaceSaving) Reset() {
	clear(s.nodeMap)
	s.l1 = 0
	// Recycle all buckets
	curr := s.bucketHead
	if curr != nil {
		tail := curr
		for tail.next != nil {
			tail = tail.next
		}
		tail.next = s.freeBuckets
		s.freeBuckets = curr
		s.bucketHead = nil
		s.bucketTail = nil
	}
	// Re-chain all nodes in free list and zero them out
	for i := 0; i < s.k; i++ {
		s.nodePool[i] = Node{}
	}
	for i := 0; i < s.k-1; i++ {
		s.nodePool[i].next = &s.nodePool[i+1]
	}
	s.freeNodes = &s.nodePool[0]
}

// L1 returns the L1 norm of the data.
func (s *SpaceSaving) L1() uint64 {
	return s.l1
}

// Space returns the memory footprint of the Space Saving tracker in bytes.
func (s *SpaceSaving) Space() uint64 {
	space := uint64(unsafe.Sizeof(*s))

	// Approximate memory of node map entry structures
	space += uint64(len(s.nodeMap)) * (uint64(unsafe.Sizeof(Node{})) + 32)

	// Bucket structures
	currBucket := s.bucketHead
	for currBucket != nil {
		space += uint64(unsafe.Sizeof(Bucket{}))
		currBucket = currBucket.next
	}

	// Recycled free buckets
	currFree := s.freeBuckets
	for currFree != nil {
		space += uint64(unsafe.Sizeof(Bucket{}))
		currFree = currFree.next
	}

	return space
}

func (s *SpaceSaving) getBucket(val int64) *Bucket {
	if s.freeBuckets != nil {
		b := s.freeBuckets
		s.freeBuckets = b.next
		b.value = val
		b.prev = nil
		b.next = nil
		b.head = nil
		b.tail = nil
		return b
	}
	return &Bucket{value: val}
}

func (s *SpaceSaving) putBucket(b *Bucket) {
	b.next = s.freeBuckets
	b.prev = nil
	b.head = nil
	b.tail = nil
	s.freeBuckets = b
}

// Helper: increments a node's count and shifts it to the correct bucket.
func (s *SpaceSaving) incrementNode(node *Node, increment int64) {
	oldBucket := node.bucket
	newVal := node.count + increment

	// Remove node from its old bucket
	s.removeNodeFromBucket(node)

	// Position node in its new bucket, starting search from oldBucket
	s.insertNodeIntoBucket(node, newVal, oldBucket)

	// Clean up old bucket if it became empty
	if oldBucket.head == nil {
		s.removeBucket(oldBucket)
	}
}

// Helper: removes a node from its current bucket's doubly-linked list.
func (s *SpaceSaving) removeNodeFromBucket(node *Node) {
	b := node.bucket
	if b == nil {
		return
	}

	if node.prev != nil {
		node.prev.next = node.next
	} else {
		b.head = node.next
	}

	if node.next != nil {
		node.next.prev = node.prev
	} else {
		b.tail = node.prev
	}

	node.prev = nil
	node.next = nil
	node.bucket = nil
}

// Helper: inserts a node into the bucket matching the new target count.
func (s *SpaceSaving) insertNodeIntoBucket(node *Node, val int64, startBucket *Bucket) {
	node.count = val

	// Find if a bucket with 'val' already exists.
	var targetBucket *Bucket

	if s.bucketHead == nil {
		// First bucket creation
		targetBucket = s.getBucket(val)
		s.bucketHead = targetBucket
		s.bucketTail = targetBucket
	} else {
		// Start search from startBucket if valid, otherwise head
		curr := startBucket
		if curr == nil || curr.value > val {
			curr = s.bucketHead
		}
		var lastLess *Bucket

		for curr != nil && curr.value <= val {
			if curr.value == val {
				targetBucket = curr
				break
			}
			lastLess = curr
			curr = curr.next
		}

		if targetBucket == nil {
			// Create a new bucket at the correct sorted location
			targetBucket = s.getBucket(val)
			if lastLess == nil {
				// Insert at head
				targetBucket.next = s.bucketHead
				s.bucketHead.prev = targetBucket
				s.bucketHead = targetBucket
			} else {
				// Insert after lastLess
				targetBucket.next = lastLess.next
				targetBucket.prev = lastLess
				if lastLess.next != nil {
					lastLess.next.prev = targetBucket
				} else {
					s.bucketTail = targetBucket
				}
				lastLess.next = targetBucket
			}
		}
	}

	// Append node to targetBucket's node list
	node.bucket = targetBucket
	if targetBucket.head == nil {
		targetBucket.head = node
		targetBucket.tail = node
	} else {
		targetBucket.tail.next = node
		node.prev = targetBucket.tail
		targetBucket.tail = node
	}
}

// Helper: removes an empty bucket from the bucket list.
func (s *SpaceSaving) removeBucket(b *Bucket) {
	if b.prev != nil {
		b.prev.next = b.next
	} else {
		s.bucketHead = b.next
	}

	if b.next != nil {
		b.next.prev = b.prev
	} else {
		s.bucketTail = b.prev
	}

	s.putBucket(b)
}
