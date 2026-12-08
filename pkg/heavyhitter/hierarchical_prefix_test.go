package heavyhitter_test

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/collection/queue"
	"github.com/mortzdk/go-synopsis/pkg/frequency/countmin"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical"
	constant "github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical-constant"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

// Compile-time checks for the HierarchicalInteger interface.
var (
	_ heavyhitter.HierarchicalInteger = (*hierarchical.Hierarchical)(nil)
	_ heavyhitter.HierarchicalInteger = (*constant.HierarchicalConstant)(nil)
)

// runHHHScenario runs HHH test cases over the 3 core subnet scenarios.
// We use a universe size of 256 (8 bits) and granularity 2 (branching factor k=4).
// Height of the tree is log_4(256) = 4 levels.
// - Level 1: 2-bit prefix (shift right by 6)
// - Level 2: 4-bit prefix (shift right by 4)
// - Level 3: 6-bit prefix (shift right by 2)
// - Level 4: 8-bit leaf (shift right by 0)
func runHHHScenario(t *testing.T, tracker heavyhitter.HierarchicalInteger, scenario int) {
	// Scenario 1: Single Heavy Host (0xFD) generates 95% of traffic
	if scenario == 1 {
		heavyIP := int64(0xFD)
		lightIP := int64(0x01)

		for i := 0; i < 950; i++ {
			tracker.Update(heavyIP, 1)
		}
		for i := 0; i < 50; i++ {
			tracker.Update(lightIP, 1)
		}

		res := tracker.QueryHierarchical()

		foundLeaf := false
		for _, r := range res {
			if r.Level == 4 && r.Prefix == heavyIP {
				foundLeaf = true
			}
			// Verify no intermediate prefix of the heavy host is reported
			if r.Level < 4 {
				prefixVal := heavyIP >> ((4 - r.Level) * 2)
				if r.Prefix == prefixVal {
					t.Errorf("Scenario 1 failed: found parent prefix value %d at level %d, should be excluded", r.Prefix, r.Level)
				}
			}
		}
		if !foundLeaf {
			t.Errorf("Scenario 1 failed: did not find host 0xFD/level 4 in results")
		}
	}

	// Scenario 2: Distributed Heavy Subnet.
	// The target prefix is 0xFC >> 2 = 0x3F (level 3).
	// We send 100 updates each to 4 hosts in this subnet: 0xFC, 0xFD, 0xFE, 0xFF (400 total).
	// We send 1,600 updates to noise IP 0x01.
	// Total L1 = 2,000. Threshold is 15% (300 count).
	// No single host (100 < 300) is heavy, but subnet is heavy (400 > 300).
	if scenario == 2 {
		for host := int64(0xFC); host <= 0xFF; host++ {
			tracker.Update(host, 100)
		}
		// Noise
		noiseIP := int64(0x01)
		tracker.Update(noiseIP, 1600)

		res := tracker.QueryHierarchical()

		foundSubnet := false
		for _, r := range res {
			expectedPrefix := int64(0x3F)
			if r.Level == 3 && r.Prefix == expectedPrefix {
				foundSubnet = true
			}
			if r.Level == 4 && (r.Prefix >= 0xFC && r.Prefix <= 0xFF) {
				t.Errorf("Scenario 2 failed: found individual host from target subnet at level 4: %d", r.Prefix)
			}
		}
		if !foundSubnet {
			t.Errorf("Scenario 2 failed: did not find level 3 prefix 0x3F in results")
		}
	}

	// Scenario 3: Mixed Heavy Host and Heavy Subnet.
	// Send 1,000 updates from 0xFD (heavy host) and 100 updates each from 3 other hosts in the same level 3 subnet.
	// Total count in 0x3F prefix is 1,300.
	// Noise count is 2,700.
	// Total L1 = 4,000. Threshold is 10% (400 count).
	// - 0xFD is heavy (1,000 > 400).
	// - Subnet 0x3F is heavy even after subtracting 0xFD (1,300 - 1,000 = 300, wait! total is 1,300, threshold is 400.
	//   Let's make total subnet count 1,500, noise 3,500, threshold 10% (500 count).
	//   Host 0xFD has 1000 (>500). Other hosts in subnet have 500 combined.
	//   Conditioned count of subnet = 1500 - 1000 = 500 >= 500.
	//   Both should be reported!)
	if scenario == 3 {
		tracker.Update(int64(0xFD), 1000)
		tracker.Update(int64(0xFC), 170)
		tracker.Update(int64(0xFE), 170)
		tracker.Update(int64(0xFF), 160)
		tracker.Update(int64(0x01), 3500)

		res := tracker.QueryHierarchical()

		foundHost := false
		foundSubnet := false

		expectedHost := int64(0xFD)
		expectedSubnet := int64(0x3F)

		for _, r := range res {
			if r.Level == 4 && r.Prefix == expectedHost {
				foundHost = true
			}
			if r.Level == 3 && r.Prefix == expectedSubnet {
				foundSubnet = true
			}
		}

		if !foundHost {
			t.Errorf("Scenario 3 failed: did not find heavy host 0xFD at level 4")
		}
		if !foundSubnet {
			t.Errorf("Scenario 3 failed: did not find heavy subnet 0x3F at level 3")
		}
	}
}

func TestHierarchicalHHHPrefixes(t *testing.T) {
	for _, scenario := range []int{1, 2, 3} {
		hash := carterwegman.New2UniP2(xorshift.New(42))
		h, err := hierarchical.New(
			countmin.New,
			hash,
			queue.NewFIFO[int64],
			queue.NewFIFO[*hierarchical.Query],
			0.1,
			0.02,
			0.05,
			2.0,
			256,
			2,
		)
		if err != nil {
			t.Fatalf("Failed to initialize standard HHH: %v", err)
		}

		runHHHScenario(t, h, scenario)
	}
}

func TestHierarchicalConstantPrefixes(t *testing.T) {
	for _, scenario := range []int{1, 2, 3} {
		hash := carterwegman.New2UniP2(xorshift.New(42))
		h, err := constant.New(
			countmin.New,
			hash,
			queue.NewFIFO[int64],
			queue.NewFIFO[*constant.Query],
			0.1,
			0.02,
			0.05,
			2.0,
			256,
			2,
		)
		if err != nil {
			t.Fatalf("Failed to initialize constant HHH: %v", err)
		}

		runHHHScenario(t, h, scenario)
	}
}

// runPointQueryScenario mirrors Scenario 2's "distributed heavy subnet"
// setup from runHHHScenario above: universe 256 (8 bits), granularity 2
// (branching k=4), so Logm()==4 and each level is a 2-bit prefix.
//   - Level 1: 2-bit prefix (shift right by 6)
//   - Level 2: 4-bit prefix (shift right by 4)
//   - Level 3: 6-bit prefix (shift right by 2) - the exact/approximate
//     crossover for these parameters falls here or below, exercised alongside
//     the exact root/level-0 case and the leaf (level 4) case.
func runPointQueryScenario(t *testing.T, tracker heavyhitter.HierarchicalInteger) {
	t.Helper()

	if got := tracker.Logm(); got != 4 {
		t.Fatalf("expected Logm()==4 for universe 256/granularity 2, got %d", got)
	}
	if got := tracker.Granularity(); got != 2 {
		t.Fatalf("expected Granularity()==2, got %d", got)
	}

	for host := int64(0xFC); host <= 0xFF; host++ {
		tracker.Update(host, 100)
	}
	tracker.Update(int64(0x01), 1600)

	// level 0 (root) must always return the total L1 count, regardless of key.
	total, err := tracker.PointQuery(0, 0)
	if err != nil {
		t.Fatalf("PointQuery(0, 0) returned error: %v", err)
	}
	if total != 2000 {
		t.Errorf("PointQuery(0, 0) = %d, want 2000 (total L1)", total)
	}

	// level 3 prefix 0x3F (0xFC>>2 .. 0xFF>>2) should report the full 400
	// from the 4 hosts in that subnet - derived via PrefixKey from a raw
	// member IP, not hardcoded, to exercise the conversion helper itself.
	key := heavyhitter.PrefixKey(int64(0xFC), 3, tracker.Logm(), tracker.Granularity())
	if key != 0x3F {
		t.Fatalf("PrefixKey(0xFC, level 3, logm 4, granularity 2) = %#x, want 0x3F", key)
	}
	subnetCount, err := tracker.PointQuery(key, 3)
	if err != nil {
		t.Fatalf("PointQuery(0x3F, 3) returned error: %v", err)
	}
	if subnetCount != 400 {
		t.Errorf("PointQuery(0x3F, 3) = %d, want 400", subnetCount)
	}

	// leaf level (4): a specific host's exact update count.
	leafKey := heavyhitter.PrefixKey(int64(0xFD), 4, tracker.Logm(), tracker.Granularity())
	if leafKey != 0xFD {
		t.Fatalf("PrefixKey at the leaf level should be the identity, got %#x", leafKey)
	}
	hostCount, err := tracker.PointQuery(leafKey, 4)
	if err != nil {
		t.Fatalf("PointQuery(0xFD, 4) returned error: %v", err)
	}
	if hostCount != 100 {
		t.Errorf("PointQuery(0xFD, 4) = %d, want 100", hostCount)
	}

	// Out-of-range level and key must error, not panic or silently clamp.
	if _, err := tracker.PointQuery(0, tracker.Logm()+1); err == nil {
		t.Error("PointQuery with level beyond Logm() should return an error")
	}
	if _, err := tracker.PointQuery(1<<16, 2); err == nil {
		t.Error("PointQuery with a key out of range for its level should return an error")
	}
	if _, err := tracker.PointQuery(1, 0); err == nil {
		t.Error("PointQuery(nonzero key, level 0) should return an error")
	}
}

func TestHierarchicalPointQuery(t *testing.T) {
	hash := carterwegman.New2UniP2(xorshift.New(42))
	h, err := hierarchical.New(
		countmin.New, hash, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query],
		0.1, 0.02, 0.05, 2.0, 256, 2,
	)
	if err != nil {
		t.Fatalf("Failed to initialize standard HHH: %v", err)
	}
	runPointQueryScenario(t, h)
}

func TestHierarchicalConstantPointQuery(t *testing.T) {
	hash := carterwegman.New2UniP2(xorshift.New(42))
	h, err := constant.New(
		countmin.New, hash, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query],
		0.1, 0.02, 0.05, 2.0, 256, 2,
	)
	if err != nil {
		t.Fatalf("Failed to initialize constant HHH: %v", err)
	}
	runPointQueryScenario(t, h)
}
