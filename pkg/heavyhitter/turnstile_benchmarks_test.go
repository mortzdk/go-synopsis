package heavyhitter_test

import (
	"fmt"
	"math"
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/collection/queue"
	"github.com/mortzdk/go-synopsis/pkg/frequencyestimation"
	"github.com/mortzdk/go-synopsis/pkg/frequencyestimation/countmedian"
	"github.com/mortzdk/go-synopsis/pkg/frequencyestimation/countmin"
	"github.com/mortzdk/go-synopsis/pkg/frequencyestimation/countsketch"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/grouptesting"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical"
	constant "github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical-constant"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/sparserecovery"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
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
		factory frequencyestimation.SketchFactory
	}{
		{"sketch_countmin", countmin.New},
		{"sketch_countsketch", countsketch.New},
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
					hashStd := carterwegman.New2UniP2(mwc.New(42))
					stdHHH, err := hierarchical.New(sk.factory, hashStd, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, math.E, universe, gran)
					if err == nil {
						space := stdHHH.Space()

						b.Run(fmt.Sprintf("HierarchicalUpdate_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d", sk.name, setup.phiStr, setup.epsStr, setup.delStr, universe, gran), func(b *testing.B) {
							b.ResetTimer()
							for i := 0; b.Loop(); i++ {
								stdHHH.Update(zipfInts[i%streamSize]%universe, 1)
							}
							b.ReportMetric(float64(space), "Space")
							reportAccuracyTurnstile(b, stdHHH, zipfInts, streamSize, setup.phi, setup.eps)
						})

						b.Run(fmt.Sprintf("HierarchicalQuery_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d", sk.name, setup.phiStr, setup.epsStr, setup.delStr, universe, gran), func(b *testing.B) {
							// Pre-populate stdHHH for Query inside b.Run
							stdHHHPop, _ := hierarchical.New(sk.factory, carterwegman.New2UniP2(mwc.New(42)), queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, math.E, universe, gran)
							for i := 0; i < streamSize; i++ {
								stdHHHPop.Update(zipfInts[i]%universe, 1)
							}
							b.ResetTimer()
							for i := 0; b.Loop(); i++ {
								_ = stdHHHPop.Query()
							}
							b.ReportMetric(float64(stdHHHPop.Space()), "Space")
						})
					}

					// ----------------------------------------
					// 2. Constant HHH (Update & Query)
					// ----------------------------------------
					hashConst := carterwegman.New2UniP2(mwc.New(42))
					constHHH, err := constant.New(sk.factory, hashConst, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, math.E, universe, gran)
					if err == nil {
						space := constHHH.Space()

						b.Run(fmt.Sprintf("HierarchicalConstantUpdate_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d", sk.name, setup.phiStr, setup.epsStr, setup.delStr, universe, gran), func(b *testing.B) {
							b.ResetTimer()
							for i := 0; b.Loop(); i++ {
								constHHH.Update(zipfInts[i%streamSize]%universe, 1)
							}
							b.ReportMetric(float64(space), "Space")
							reportAccuracyTurnstile(b, constHHH, zipfInts, streamSize, setup.phi, setup.eps)
						})

						b.Run(fmt.Sprintf("HierarchicalConstantQuery_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d", sk.name, setup.phiStr, setup.epsStr, setup.delStr, universe, gran), func(b *testing.B) {
							// Pre-populate constHHH for Query inside b.Run
							constHHHPop, _ := constant.New(sk.factory, carterwegman.New2UniP2(mwc.New(42)), queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, math.E, universe, gran)
							for i := 0; i < streamSize; i++ {
								constHHHPop.Update(zipfInts[i]%universe, 1)
							}
							b.ResetTimer()
							for i := 0; b.Loop(); i++ {
								_ = constHHHPop.Query()
							}
							b.ReportMetric(float64(constHHHPop.Space()), "Space")
						})
					}

					// ----------------------------------------
					// 3. Group Testing (Update & Query)
					// ----------------------------------------
					hashGT := carterwegman.New2UniP2(mwc.New(42))
					gt, err := grouptesting.New(hashGT, setup.phi, setup.eps, setup.del)
					if err == nil {
						space := gt.Space()

						b.Run(fmt.Sprintf("HierarchicalGroupTestingUpdate_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d", "GroupTesting", setup.phiStr, setup.epsStr, setup.delStr, universe, gran), func(b *testing.B) {
							b.ResetTimer()
							for i := 0; b.Loop(); i++ {
								gt.Update(zipfInts[i%streamSize]%universe, 1)
							}
							b.ReportMetric(float64(space), "Space")
							reportAccuracyTurnstile(b, gt, zipfInts, streamSize, setup.phi, setup.eps)
						})

						b.Run(fmt.Sprintf("HierarchicalGroupTestingQuery_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d", "GroupTesting", setup.phiStr, setup.epsStr, setup.delStr, universe, gran), func(b *testing.B) {
							// Pre-populate gt for Query inside b.Run
							gtPop, _ := grouptesting.New(carterwegman.New2UniP2(mwc.New(42)), setup.phi, setup.eps, setup.del)
							for i := 0; i < streamSize; i++ {
								gtPop.Update(zipfInts[i]%universe, 1)
							}
							b.ResetTimer()
							for i := 0; b.Loop(); i++ {
								_ = gtPop.Query()
							}
							b.ReportMetric(float64(gtPop.Space()), "Space")
						})
					}

					// ----------------------------------------
					// 4. Sparse Recovery (Update & Query)
					// ----------------------------------------
					hashSR := carterwegman.New2UniP2(mwc.New(42))
					hashFinger := carterwegman.New2UniP2(mwc.New(1337))
					k := streamSize
					sr, err := sparserecovery.New(hashSR, hashFinger, k)
					if err == nil {
						space := sr.Space()

						b.Run(fmt.Sprintf("HierarchicalSparseRecoveryUpdate_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d", "SparseRecovery", setup.phiStr, setup.epsStr, setup.delStr, universe, gran), func(b *testing.B) {
							b.ResetTimer()
							for i := 0; b.Loop(); i++ {
								sr.Update(zipfInts[i%streamSize]%universe, 1)
							}
							b.ReportMetric(float64(space), "Space")
							reportAccuracyTurnstile(b, sr, zipfInts, streamSize, setup.phi, setup.eps)
						})

						b.Run(fmt.Sprintf("HierarchicalSparseRecoveryQuery_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d", "SparseRecovery", setup.phiStr, setup.epsStr, setup.delStr, universe, gran), func(b *testing.B) {
							// Pre-populate sr for Query inside b.Run
							srPop, _ := sparserecovery.New(carterwegman.New2UniP2(mwc.New(42)), carterwegman.New2UniP2(mwc.New(1337)), k)
							for i := 0; i < streamSize; i++ {
								srPop.Update(zipfInts[i]%universe, 1)
							}
							b.ResetTimer()
							for i := 0; b.Loop(); i++ {
								_ = srPop.Query()
							}
							b.ReportMetric(float64(srPop.Space()), "Space")
						})
					}
				}
			}
		}
	}
}

func reportAccuracyTurnstile(b *testing.B, tracker heavyhitter.Integer, zipfInts []int64, streamSize int, phi float64, eps float64) {
	b.StopTimer()
	defer b.StartTimer()

	trueFreqs := make(map[int64]int64)
	passes := b.N / streamSize
	rem := b.N % streamSize

	streamFreqs := make(map[int64]int64)
	for i := 0; i < streamSize; i++ {
		streamFreqs[zipfInts[i]]++
	}

	for k, v := range streamFreqs {
		trueFreqs[k] = v * int64(passes)
	}
	for i := 0; i < rem; i++ {
		trueFreqs[zipfInts[i]]++
	}

	thresholdHeavy := phi * float64(b.N)
	thresholdError := (phi - eps) * float64(b.N)
	trueHH := make(map[int64]bool)
	trueCandidates := make(map[int64]bool)
	for k, v := range trueFreqs {
		if float64(v) >= thresholdHeavy {
			trueHH[k] = true
		}
		if float64(v) >= thresholdError {
			trueCandidates[k] = true
		}
	}

	returned := make(map[int64]bool)
	for _, res := range tracker.Query() {
		returned[res] = true
	}

	hits := 0
	for th := range trueHH {
		if returned[th] {
			hits++
		}
	}

	recall := 100.0
	if len(trueHH) > 0 {
		recall = float64(hits) * 100.0 / float64(len(trueHH))
	}

	falsePositives := 0
	actualErrors := 0
	for r := range returned {
		if !trueHH[r] {
			falsePositives++
			if !trueCandidates[r] {
				actualErrors++
			}
		}
	}

	b.ReportMetric(recall, "Recall_%")
	b.ReportMetric(float64(falsePositives), "FalsePos")
	b.ReportMetric(float64(actualErrors), "ActualErr")
}
