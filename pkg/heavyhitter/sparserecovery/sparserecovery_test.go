//
// sparserecovery_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package sparserecovery_test

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/heavyhitter"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/sparserecovery"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func TestSparseRecoveryBasic(t *testing.T) {
	hMap := carterwegman.New2UniP2(mwc.New(42))
	hFinger := carterwegman.New2UniP2(mwc.New(1337))

	sr, err := sparserecovery.New(hMap, hFinger, 10)
	if err != nil {
		t.Fatalf("failed to initialize SparseRecovery: %v", err)
	}

	// 1. Enforce interface compliance
	var _ heavyhitter.Integer = sr

	// 2. Initial state: should be empty
	candidates := sr.Query()
	if len(candidates) != 0 {
		t.Errorf("expected empty candidates, got %v", candidates)
	}
	if sr.L1() != 0 {
		t.Errorf("expected L1 to be 0, got %d", sr.L1())
	}

	// 3. 1-sparse insertion: insert key 100 with frequency 5
	sr.Update(100, 5)
	if sr.L1() != 5 {
		t.Errorf("expected L1 of 5, got %d", sr.L1())
	}

	candidates = sr.Query()
	if len(candidates) != 1 || candidates[0] != 100 {
		t.Errorf("expected exactly key 100, got %v", candidates)
	}

	// 4. Turnstile deletion: delete key 100 with frequency -5
	sr.Update(100, -5)
	if sr.L1() != 0 {
		t.Errorf("expected L1 to be 0 after deletion, got %d", sr.L1())
	}

	candidates = sr.Query()
	if len(candidates) != 0 {
		t.Errorf("expected empty candidates after deletion, got %v", candidates)
	}
}

func TestSparseRecoveryPeeling(t *testing.T) {
	hMap := carterwegman.New2UniP2(mwc.New(100))
	hFinger := carterwegman.New2UniP2(mwc.New(200))

	// Tracker with k = 10 capacity (buckets per table b = 20)
	sr, err := sparserecovery.New(hMap, hFinger, 10)
	if err != nil {
		t.Fatalf("failed to initialize: %v", err)
	}

	// Insert 8 distinct items with positive and negative weights
	// (Under 10 capacity, this should recover perfectly)
	updates := map[int64]int64{
		5:   10,
		12:  -3,
		27:  15,
		42:  22,
		88:  -8,
		99:  4,
		123: 11,
		999: -17,
	}

	for k, v := range updates {
		sr.Update(k, v)
	}

	candidates := sr.Query()

	// Verify all 8 items are recovered exactly
	found := make(map[int64]bool)
	for _, c := range candidates {
		found[c] = true
	}

	if len(candidates) != len(updates) {
		t.Errorf("expected %d candidates, got %d (list: %v)", len(updates), len(candidates), candidates)
	}

	for k := range updates {
		if !found[k] {
			t.Errorf("item %d was not recovered", k)
		}
	}

	// Verify Space() and Reset()
	if sr.Space() == 0 {
		t.Error("expected non-zero Space()")
	}

	sr.Reset()
	if len(sr.Query()) != 0 {
		t.Error("expected empty candidates after Reset()")
	}
	if sr.L1() != 0 {
		t.Errorf("expected L1 of 0 after Reset, got %d", sr.L1())
	}
}

func TestSparseRecoveryDirty(t *testing.T) {
	hMap := carterwegman.New2UniP2(mwc.New(42))
	hFinger := carterwegman.New2UniP2(mwc.New(1337))

	// Very small capacity k=2 (buckets b=4)
	sr, err := sparserecovery.New(hMap, hFinger, 2)
	if err != nil {
		t.Fatalf("failed to initialize: %v", err)
	}

	// Insert 10 different items (way above capacity)
	// The peeling queue should gracefully terminate and not crash.
	for i := int64(1); i <= 10; i++ {
		sr.Update(i*100, 10)
	}

	// We don't assert complete recovery since it is over-capacity,
	// but we assert it doesn't panic and returns a safe slice.
	candidates := sr.Query()
	t.Logf("Over-capacity returned candidates: %v", candidates)
}

// TestSparseRecoveryConcurrentQuerySafe is a regression test: Query() used to
// reuse an unsynchronized scratch field (tablesCopy) directly as peeling
// state, so even concurrent *read-only* calls (no concurrent Update at all)
// raced and could corrupt each other's peeling. Fixed by pooling that scratch
// state via sync.Pool, which is itself safe for concurrent Get/Put. Run with
// -race to catch a regression.
func TestSparseRecoveryConcurrentQuerySafe(t *testing.T) {
	hMap := carterwegman.New2UniP2(mwc.New(42))
	hFinger := carterwegman.New2UniP2(mwc.New(1337))

	sr, err := sparserecovery.New(hMap, hFinger, 10)
	if err != nil {
		t.Fatalf("failed to initialize: %v", err)
	}

	for i := int64(0); i < 8; i++ {
		sr.Update(i, 10+i)
	}

	const goroutines = 8
	done := make(chan struct{}, goroutines)
	for g := 0; g < goroutines; g++ {
		go func() {
			defer func() { done <- struct{}{} }()
			for i := 0; i < 50; i++ {
				_ = sr.Query()
			}
		}()
	}

	for g := 0; g < goroutines; g++ {
		<-done
	}
}
