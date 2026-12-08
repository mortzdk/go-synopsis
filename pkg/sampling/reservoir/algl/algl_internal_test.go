package algl

import (
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
	"testing"
)

// TestWNeverResets verifies that W decays strictly across replacements
// instead of being redrawn from scratch on every call, per Li (1994):
// W must be updated as W := W * exp(log(U)/k), since the whole point of
// Algorithm L is that W shrinks monotonically, producing ever-larger
// expected skip distances as the stream grows.
func TestWNeverResets(t *testing.T) {
	k := 5
	src := mwc.New(7)
	r := New[int](k, src)

	for i := range k {
		r.Update(i)
	}
	if r.w <= 0 || r.w >= 1 {
		t.Fatalf("W out of range after initial fill: %v", r.w)
	}

	prevW := r.w
	decreased := 0
	item := k
	for replacements := 0; replacements < 2000 && item < 2_000_000; item++ {
		before := r.next
		r.Update(item)
		if r.next != before {
			// A replacement just happened; W must have moved (strictly
			// decreased, since each factor exp(log(U)/k) in (0,1)).
			if r.w >= prevW {
				t.Fatalf("W did not decrease on replacement: prev=%v new=%v", prevW, r.w)
			}
			decreased++
			prevW = r.w
			replacements++
		}
	}
	if decreased == 0 {
		t.Fatal("no replacements observed; test is not exercising the update path")
	}
}
