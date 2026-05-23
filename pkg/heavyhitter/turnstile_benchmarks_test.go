package heavyhitter_test

import (
	"fmt"
	"math"
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/collection/queue"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/grouptesting"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical"
	constant "github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical-constant"
	"github.com/mortzdk/go-synopsis/pkg/sketch"
	"github.com/mortzdk/go-synopsis/pkg/sketch/countmedian"
	"github.com/mortzdk/go-synopsis/pkg/sketch/countmin"
	"github.com/mortzdk/go-synopsis/pkg/uhash/multiplyshift"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

func BenchmarkTurnstileHH(b *testing.B) {
	// 1. Pre-generate deterministic Zipfian skewed stream inputs
	r := rand.New(rand.NewSource(42))
	zipf := rand.NewZipf(r, 1.1, 1.0, 67108864-1) // Large enough to cover max universe size

	zipfInts := make([]int64, streamSize)
	for i := 0; i < streamSize; i++ {
		zipfInts[i] = int64(zipf.Uint64())
	}

	setups := []struct {
		phi    float64
		eps    float64
		del    float64
		phiStr string
		epsStr string
		delStr string
	}{
		{0.1, 0.02, 0.1, "0p1", "0p02", "0p1"},
		{0.05, 0.01, 0.05, "0p05", "0p01", "0p05"},
	}

	sketches := []struct {
		name    string
		factory sketch.Factory
	}{
		{"sketch_countmin", countmin.New},
		{"sketch_countmedian", countmedian.New},
	}

	universes := []int64{1048576, 4194304, 16777216, 67108864}
	granularities := []uint8{1, 2, 3}

	for _, setup := range setups {
		for _, sk := range sketches {
			for _, universe := range universes {
				for _, gran := range granularities {
					// ----------------------------------------
					// 1. Standard HHH (Update & Query)
					// ----------------------------------------
					hashStd := multiplyshift.New2Uni(xorshift.New(42))
					stdHHH, err := hierarchical.New(sk.factory, hashStd, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, math.E, universe, gran)
					if err == nil {
						space := stdHHH.Space()

						b.Run(fmt.Sprintf("HierarchicalUpdate_MultiplyShift_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d_space_%d", sk.name, setup.phiStr, setup.epsStr, setup.delStr, universe, gran, space), func(b *testing.B) {
							b.ResetTimer()
							for i := 0; i < b.N; i++ {
								stdHHH.Update(zipfInts[i%streamSize]%universe, 1)
							}
						})

						b.Run(fmt.Sprintf("HierarchicalQuery_MultiplyShift_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d_space_%d", sk.name, setup.phiStr, setup.epsStr, setup.delStr, universe, gran, space), func(b *testing.B) {
							// Pre-populate stdHHH for Query inside b.Run
							stdHHHPop, _ := hierarchical.New(sk.factory, multiplyshift.New2Uni(xorshift.New(42)), queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, math.E, universe, gran)
							for i := 0; i < streamSize; i++ {
								stdHHHPop.Update(zipfInts[i]%universe, 1)
							}
							b.ResetTimer()
							for i := 0; i < b.N; i++ {
								_ = stdHHHPop.Query()
							}
						})
					}

					// ----------------------------------------
					// 2. Constant HHH (Update & Query)
					// ----------------------------------------
					hashConst := multiplyshift.New2Uni(xorshift.New(42))
					constHHH, err := constant.New(sk.factory, hashConst, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, math.E, universe, gran)
					if err == nil {
						space := constHHH.Space()

						b.Run(fmt.Sprintf("HierarchicalConstantUpdate_MultiplyShift_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d_space_%d", sk.name, setup.phiStr, setup.epsStr, setup.delStr, universe, gran, space), func(b *testing.B) {
							b.ResetTimer()
							for i := 0; i < b.N; i++ {
								constHHH.Update(zipfInts[i%streamSize]%universe, 1)
							}
						})

						b.Run(fmt.Sprintf("HierarchicalConstantQuery_MultiplyShift_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d_space_%d", sk.name, setup.phiStr, setup.epsStr, setup.delStr, universe, gran, space), func(b *testing.B) {
							// Pre-populate constHHH for Query inside b.Run
							constHHHPop, _ := constant.New(sk.factory, multiplyshift.New2Uni(xorshift.New(42)), queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, math.E, universe, gran)
							for i := 0; i < streamSize; i++ {
								constHHHPop.Update(zipfInts[i]%universe, 1)
							}
							b.ResetTimer()
							for i := 0; i < b.N; i++ {
								_ = constHHHPop.Query()
							}
						})
					}

					// ----------------------------------------
					// 3. Group Testing (Update & Query)
					// ----------------------------------------
					hashGT := multiplyshift.New2Uni(xorshift.New(42))
					gt, err := grouptesting.New(hashGT, setup.phi, setup.eps, setup.del)
					if err == nil {
						space := gt.Space()

						b.Run(fmt.Sprintf("HierarchicalGroupTestingUpdate_MultiplyShift_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d_space_%d", sk.name, setup.phiStr, setup.epsStr, setup.delStr, universe, gran, space), func(b *testing.B) {
							b.ResetTimer()
							for i := 0; i < b.N; i++ {
								gt.Update(zipfInts[i%streamSize]%universe, 1)
							}
						})

						b.Run(fmt.Sprintf("HierarchicalGroupTestingQuery_MultiplyShift_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d_space_%d", sk.name, setup.phiStr, setup.epsStr, setup.delStr, universe, gran, space), func(b *testing.B) {
							// Pre-populate gt for Query inside b.Run
							gtPop, _ := grouptesting.New(multiplyshift.New2Uni(xorshift.New(42)), setup.phi, setup.eps, setup.del)
							for i := 0; i < streamSize; i++ {
								gtPop.Update(zipfInts[i]%universe, 1)
							}
							b.ResetTimer()
							for i := 0; i < b.N; i++ {
								_ = gtPop.Query()
							}
						})
					}
				}
			}
		}
	}
}
