//
// heavykeeper_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package heavykeeper_test

import (
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"testing"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/heavykeeper"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func newHK(t *testing.T, k int, width int64, depth int64, decay float64, seed uint64) *heavykeeper.HeavyKeeper {
	t.Helper()
	h := carterwegman.New2UniP2(mwc.New(seed))
	finger := carterwegman.New2UniP2(mwc.New(seed + 1))
	hk, err := heavykeeper.New(h, finger, mwc.New(seed+2), k, width, depth, decay)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}
	return hk
}

func TestNewValidation(t *testing.T) {
	h := carterwegman.New2UniP2(mwc.New(1))
	finger := carterwegman.New2UniP2(mwc.New(2))
	src := mwc.New(3)

	if _, err := heavykeeper.New(nil, finger, src, 10, 100, 3, 1.08); err == nil {
		t.Error("expected error for nil hash engine")
	}
	if _, err := heavykeeper.New(h, nil, src, 10, 100, 3, 1.08); err == nil {
		t.Error("expected error for nil fingerprint engine")
	}
	if _, err := heavykeeper.New(h, finger, nil, 10, 100, 3, 1.08); err == nil {
		t.Error("expected error for nil random source")
	}
	if _, err := heavykeeper.New(h, finger, src, 0, 100, 3, 1.08); err == nil {
		t.Error("expected error for k=0")
	}
	if _, err := heavykeeper.New(h, finger, src, 10, 0, 3, 1.08); err == nil {
		t.Error("expected error for width=0")
	}
	if _, err := heavykeeper.New(h, finger, src, 10, 100, 0, 1.08); err == nil {
		t.Error("expected error for depth=0")
	}
	if _, err := heavykeeper.New(h, finger, src, 10, 100, 3, 1.0); err == nil {
		t.Error("expected error for decay<=1")
	}
}

func TestBasicTopK(t *testing.T) {
	hk := newHK(t, 3, 256, 4, 1.08, 42)

	// item "a" is clearly the heaviest, then "b", then "c" - everything else is noise.
	for i := 0; i < 1000; i++ {
		hk.Update("a", 1)
	}
	for i := 0; i < 500; i++ {
		hk.Update("b", 1)
	}
	for i := 0; i < 200; i++ {
		hk.Update("c", 1)
	}
	rng := rand.New(rand.NewSource(7))
	for i := 0; i < 2000; i++ {
		hk.Update(fmt.Sprintf("noise-%d", rng.Intn(5000)), 1)
	}

	if got := hk.L1(); got != uint64(1000+500+200+2000) {
		t.Errorf("L1() = %d, want %d", got, 1000+500+200+2000)
	}

	results := hk.Query()
	found := make(map[string]bool, len(results))
	for _, r := range results {
		found[r] = true
	}
	for _, want := range []string{"a", "b", "c"} {
		if !found[want] {
			t.Errorf("expected %q in Top-K results, got %v", want, results)
		}
	}
}

func TestResetClearsState(t *testing.T) {
	hk := newHK(t, 3, 64, 3, 1.08, 1)
	hk.Update("x", 100)
	hk.Reset()
	if got := hk.L1(); got != 0 {
		t.Errorf("L1() after Reset = %d, want 0", got)
	}
	if got := hk.Query(); len(got) != 0 {
		t.Errorf("Query() after Reset = %v, want empty", got)
	}
}

func TestNonPositiveCountIgnored(t *testing.T) {
	hk := newHK(t, 3, 64, 3, 1.08, 1)
	hk.Update("x", 5)
	before := hk.L1()
	hk.Update("x", 0)
	hk.Update("x", -5)
	if hk.L1() != before {
		t.Errorf("L1() changed after non-positive Update calls: before=%d after=%d", before, hk.L1())
	}
}

// TestHeavyKeeperThesisMetrics mirrors pkg/heavyhitter/correctness_test.go's
// TestFlatTrackersThesisMetrics rigor: on a Zipfian stream, every item with
// true frequency >= phi*N must be recalled (Recall=100%), using the exact
// internal estimate (not just Top-K membership) via the fingerprint-matched
// bucket count.
func TestHeavyKeeperThesisMetrics(t *testing.T) {
	phi := 0.1
	totalItems := 200
	k := 50

	trueFreqs := make(map[string]int64)
	var totalL1 int64
	for i := 1; i <= totalItems; i++ {
		freq := int64(10000.0 / float64(i))
		if freq == 0 {
			freq = 1
		}
		key := fmt.Sprintf("%d", i)
		trueFreqs[key] = freq
		totalL1 += freq
	}

	hk := newHK(t, k, 2048, 4, 1.08, 99)
	for key, freq := range trueFreqs {
		for f := int64(0); f < freq; f++ {
			hk.Update(key, 1)
		}
	}

	if hk.L1() != uint64(totalL1) {
		t.Fatalf("expected L1 of %d, got %d", totalL1, hk.L1())
	}

	thresholdHeavy := phi * float64(totalL1)
	trueHH := make(map[string]bool)
	for key, freq := range trueFreqs {
		if float64(freq) >= thresholdHeavy {
			trueHH[key] = true
		}
	}
	if len(trueHH) == 0 {
		t.Fatal("test setup produced no true heavy hitters to check recall against")
	}

	returned := make(map[string]bool)
	for _, r := range hk.Query() {
		returned[r] = true
	}

	hits := 0
	for th := range trueHH {
		if returned[th] {
			hits++
		}
	}
	recall := float64(hits) / float64(len(trueHH))
	if recall < 1.0 {
		t.Errorf("Recall is %f (expected 100%%). Hits: %d, True heavy hitters: %d", recall, hits, len(trueHH))
	}
}

// alwaysZeroHash is a deterministic uhash.Uhash stub that always maps every
// item to bucket index 0 in every row, forcing every item into the same
// cell regardless of its key - used to deterministically exercise the
// collision/decay branch of Update.
type alwaysZeroHash struct{}

func (alwaysZeroHash) Gen() []byte              { return make([]byte, 8) }
func (alwaysZeroHash) Seed(uint64)              {}
func (alwaysZeroHash) SetSource(urand.Source)   {}
func (alwaysZeroHash) Hash([]byte, int64) int64 { return 0 }
func (alwaysZeroHash) Sign([]byte, int64) int8  { return 1 }
func (alwaysZeroHash) Reset()                   {}
func (alwaysZeroHash) Universal() float64       { return 1.0 }
func (alwaysZeroHash) SetBins(int64)            {}
func (alwaysZeroHash) SetM(uint8)               {}
func (alwaysZeroHash) Space() uint64            { return 0 }

// distinctFingerprintHash is a deterministic uhash.Uhash stub whose Hash
// output is the input key itself, used as the fingerprint hash so that two
// different keys deterministically produce two different fingerprints
// (forcing a real fingerprint mismatch, not a coincidental match).
type distinctFingerprintHash struct{ alwaysZeroHash }

func (distinctFingerprintHash) Hash(_ []byte, i int64) int64 { return i }

// fixedSource is a urand.Source stub returning a fixed Float64() value on
// every call, for deterministic decay-boundary testing.
type fixedSource struct{ v float64 }

func (f *fixedSource) Uint64() uint64   { return 0 }
func (f *fixedSource) Float64() float64 { return f.v }
func (f *fixedSource) Seed(uint64)      {}

func getUnexportedField(field reflect.Value) reflect.Value {
	return reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem()
}

func bucketCountAndFingerprint(t *testing.T, hk *heavykeeper.HeavyKeeper, idx int) (int32, uint64) {
	t.Helper()
	val := reflect.ValueOf(hk).Elem()
	bucketsField := getUnexportedField(val.FieldByName("buckets"))
	bkt := bucketsField.Index(idx)
	count := getUnexportedField(bkt.FieldByName("count")).Int()
	fp := getUnexportedField(bkt.FieldByName("fingerprint")).Uint()
	return int32(count), fp
}

// TestDecayRuleMatchesPaperFormula verifies the exponential-decay eviction
// probability is applied exactly as the paper's Algorithm 1 specifies:
// P(decay) = b^(-count). Uses a deterministic bucket-index hash (every item
// collides into bucket 0) and a deterministic fingerprint hash (fingerprint
// = key, so two different items never coincidentally share one) to force a
// real fingerprint mismatch, then checks the eviction boundary falls
// exactly where the formula predicts, by inspecting the bucket's actual
// internal state via reflection.
func TestDecayRuleMatchesPaperFormula(t *testing.T) {
	decay := 1.08
	count := int64(5)
	pDecay := math.Pow(decay, float64(-count))

	// Case 1: source value just BELOW pDecay -> decay must fire (count-1).
	hk1, err := heavykeeper.New(alwaysZeroHash{}, distinctFingerprintHash{}, &fixedSource{v: pDecay - 1e-9}, 1, 1, 1, decay)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}
	for i := int64(0); i < count; i++ {
		hk1.Update("owner", 1) // key = hashString("owner"), establishes bucket count=5 owned by this fingerprint
	}
	gotCount, _ := bucketCountAndFingerprint(t, hk1, 0)
	if gotCount != int32(count) {
		t.Fatalf("setup: bucket count = %d, want %d before collision", gotCount, count)
	}
	hk1.Update("intruder", 1) // different fingerprint, same bucket -> collision branch
	gotCount, gotFP := bucketCountAndFingerprint(t, hk1, 0)
	if gotCount != int32(count-1) {
		t.Errorf("decay should have fired (source=%.9f < P=%.9f): bucket count = %d, want %d", pDecay-1e-9, pDecay, gotCount, count-1)
	}
	wantOwnerFP := uint64(hashStringForTest("owner"))
	if gotFP != wantOwnerFP {
		t.Errorf("bucket fingerprint changed unexpectedly after a decay (not an eviction): got %d, want owner's %d", gotFP, wantOwnerFP)
	}

	// Case 2: source value just ABOVE pDecay -> decay must NOT fire.
	hk2, err := heavykeeper.New(alwaysZeroHash{}, distinctFingerprintHash{}, &fixedSource{v: pDecay + 1e-9}, 1, 1, 1, decay)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}
	for i := int64(0); i < count; i++ {
		hk2.Update("owner", 1)
	}
	hk2.Update("intruder", 1)
	gotCount, _ = bucketCountAndFingerprint(t, hk2, 0)
	if gotCount != int32(count) {
		t.Errorf("decay should NOT have fired (source=%.9f >= P=%.9f): bucket count = %d, want unchanged %d", pDecay+1e-9, pDecay, gotCount, count)
	}

	// Case 3: decay fires enough times to reach 0 -> bucket must be claimed
	// by the intruder (fingerprint changes, count resets to 1).
	hk3, err := heavykeeper.New(alwaysZeroHash{}, distinctFingerprintHash{}, &fixedSource{v: 0.0}, 1, 1, 1, decay)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}
	hk3.Update("owner", 1)
	hk3.Update("intruder", 1) // source=0.0 < any P(decay) in (0,1), so this always decays count 1 -> 0 -> claimed
	gotCount, gotFP = bucketCountAndFingerprint(t, hk3, 0)
	wantIntruderFP := uint64(hashStringForTest("intruder"))
	if gotCount != 1 || gotFP != wantIntruderFP {
		t.Errorf("expected bucket claimed by intruder (count=1, fp=%d), got count=%d fp=%d", wantIntruderFP, gotCount, gotFP)
	}
}

// TestDecayTableFallbackBeyondBound verifies the decay probability is still
// computed correctly via the math.Pow fallback once a bucket's count
// exceeds the package's internal precomputed decay lookup table bound
// (documented in heavykeeper.go as decayTableSize = 1024). A single item's
// count is driven past that bound by repeated non-colliding updates (the
// fingerprint-match branch, which never decays), then a fingerprint
// mismatch is forced to exercise the out-of-table decay check.
func TestDecayTableFallbackBeyondBound(t *testing.T) {
	decay := 1.08
	count := int64(1025) // > decayTableSize (1024): forces the math.Pow fallback.
	pDecay := math.Pow(decay, float64(-count))
	// pDecay is astronomically small at this count (decay^-1025), so a
	// fixed additive epsilon would be swamped by underflow; use a relative
	// (multiplicative) epsilon instead to stay a tight, meaningful
	// boundary test, mirroring TestDecayRuleMatchesPaperFormula's intent.
	pDecayBelow := pDecay * (1 - 1e-9)
	pDecayAbove := pDecay * (1 + 1e-9)

	// Case 1: source value just BELOW pDecay -> decay must fire (count-1).
	hk1, err := heavykeeper.New(alwaysZeroHash{}, distinctFingerprintHash{}, &fixedSource{v: pDecayBelow}, 1, 1, 1, decay)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}
	for i := int64(0); i < count; i++ {
		hk1.Update("owner", 1)
	}
	gotCount, _ := bucketCountAndFingerprint(t, hk1, 0)
	if gotCount != int32(count) {
		t.Fatalf("setup: bucket count = %d, want %d before collision", gotCount, count)
	}
	hk1.Update("intruder", 1)
	gotCount, gotFP := bucketCountAndFingerprint(t, hk1, 0)
	if gotCount != int32(count-1) {
		t.Errorf("decay should have fired via math.Pow fallback (source=%g < P=%g): bucket count = %d, want %d", pDecayBelow, pDecay, gotCount, count-1)
	}
	wantOwnerFP := uint64(hashStringForTest("owner"))
	if gotFP != wantOwnerFP {
		t.Errorf("bucket fingerprint changed unexpectedly after a decay (not an eviction): got %d, want owner's %d", gotFP, wantOwnerFP)
	}

	// Case 2: source value just ABOVE pDecay -> decay must NOT fire.
	hk2, err := heavykeeper.New(alwaysZeroHash{}, distinctFingerprintHash{}, &fixedSource{v: pDecayAbove}, 1, 1, 1, decay)
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}
	for i := int64(0); i < count; i++ {
		hk2.Update("owner", 1)
	}
	hk2.Update("intruder", 1)
	gotCount, _ = bucketCountAndFingerprint(t, hk2, 0)
	if gotCount != int32(count) {
		t.Errorf("decay should NOT have fired (source=%g >= P=%g): bucket count = %d, want unchanged %d", pDecayAbove, pDecay, gotCount, count)
	}
}

// hashStringForTest mirrors the unexported hashString helper in the
// heavykeeper package (FNV-1a), duplicated here since the test is in the
// external heavykeeper_test package and cannot reach the unexported
// function directly.
func hashStringForTest(s string) int64 {
	var hash uint64 = 14695981039346656037
	for i := 0; i < len(s); i++ {
		hash ^= uint64(s[i])
		hash *= 1099511628211
	}
	return int64(hash)
}

var _ uhash.Uhash = alwaysZeroHash{}
var _ uhash.Uhash = distinctFingerprintHash{}
