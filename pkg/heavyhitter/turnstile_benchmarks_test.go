package heavyhitter_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/collection/queue"
	"github.com/mortzdk/go-synopsis/pkg/frequency"
	"github.com/mortzdk/go-synopsis/pkg/frequency/countmedian"
	"github.com/mortzdk/go-synopsis/pkg/frequency/countmin"
	"github.com/mortzdk/go-synopsis/pkg/frequency/countsketch"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/grouptesting"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical"
	constant "github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical-constant"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/sparserecovery"
	"github.com/mortzdk/go-synopsis/pkg/pmu"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func BenchmarkTurnstileHH(b *testing.B) {
	distributions := []distType{distUniform, distSkewed, distSparse}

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
		factory frequency.SketchFactory
	}{
		{"sketch_countmin", countmin.New},
		{"sketch_countsketch", countsketch.New},
		{"sketch_countmedian", countmedian.New},
	}

	universes := []int64{1048576, 4194304, 16777216, 67108864}
	granularities := []uint8{1, 2, 3}

	for _, dtype := range distributions {
		for _, setup := range setups {
			for _, sk := range sketches {
				for _, universe := range universes {
					updates, _ := generateStrictTurnstileStream(dtype, streamSize, universe, 42)

					for _, gran := range granularities {
						// 1. Standard HHH (Update & Query)
						hashStd := carterwegman.New2UniP2(mwc.New(42))
						stdHHH, err := hierarchical.New(sk.factory, hashStd, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, math.E, universe, gran)
						if err == nil {
							space := stdHHH.Space()

							b.Run(fmt.Sprintf("HierarchicalUpdate_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d_distribution_%s", sk.name, setup.phiStr, setup.epsStr, setup.delStr, universe, gran, string(dtype)), func(b *testing.B) {
								p := pmu.Start()
								b.ResetTimer()
								for i := 0; b.Loop(); i++ {
									stdHHH.Update(updates[i%streamSize].item, updates[i%streamSize].delta)
								}
								p.Stop(b)
								b.ReportMetric(float64(space), "Space")
								reportAccuracyTurnstile(b, stdHHH, updates, streamSize, setup.phi, setup.eps)
							})

							b.Run(fmt.Sprintf("HierarchicalQuery_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d_distribution_%s", sk.name, setup.phiStr, setup.epsStr, setup.delStr, universe, gran, string(dtype)), func(b *testing.B) {
								stdHHHPop, _ := hierarchical.New(sk.factory, carterwegman.New2UniP2(mwc.New(42)), queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, math.E, universe, gran)
								for i := 0; i < streamSize; i++ {
									stdHHHPop.Update(updates[i].item, updates[i].delta)
								}
								p := pmu.Start()
								b.ResetTimer()
								for i := 0; b.Loop(); i++ {
									_ = stdHHHPop.Query()
								}
								p.Stop(b)
								b.ReportMetric(float64(stdHHHPop.Space()), "Space")
							})
						}

						// 2. Constant HHH (Update & Query)
						hashConst := carterwegman.New2UniP2(mwc.New(42))
						constHHH, err := constant.New(sk.factory, hashConst, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, math.E, universe, gran)
						if err == nil {
							space := constHHH.Space()

							b.Run(fmt.Sprintf("HierarchicalConstantUpdate_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d_distribution_%s", sk.name, setup.phiStr, setup.epsStr, setup.delStr, universe, gran, string(dtype)), func(b *testing.B) {
								p := pmu.Start()
								b.ResetTimer()
								for i := 0; b.Loop(); i++ {
									constHHH.Update(updates[i%streamSize].item, updates[i%streamSize].delta)
								}
								p.Stop(b)
								b.ReportMetric(float64(space), "Space")
								reportAccuracyTurnstile(b, constHHH, updates, streamSize, setup.phi, setup.eps)
							})

							b.Run(fmt.Sprintf("HierarchicalConstantQuery_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d_distribution_%s", sk.name, setup.phiStr, setup.epsStr, setup.delStr, universe, gran, string(dtype)), func(b *testing.B) {
								constHHHPop, _ := constant.New(sk.factory, carterwegman.New2UniP2(mwc.New(42)), queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, math.E, universe, gran)
								for i := 0; i < streamSize; i++ {
									constHHHPop.Update(updates[i].item, updates[i].delta)
								}
								p := pmu.Start()
								b.ResetTimer()
								for i := 0; b.Loop(); i++ {
									_ = constHHHPop.Query()
								}
								p.Stop(b)
								b.ReportMetric(float64(constHHHPop.Space()), "Space")
							})
						}

						// 3. Group Testing (Update & Query)
						hashGT := carterwegman.New2UniP2(mwc.New(42))
						gt, err := grouptesting.New(hashGT, setup.phi, setup.eps, setup.del)
						if err == nil {
							space := gt.Space()

							b.Run(fmt.Sprintf("HierarchicalGroupTestingUpdate_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d_distribution_%s", "GroupTesting", setup.phiStr, setup.epsStr, setup.delStr, universe, gran, string(dtype)), func(b *testing.B) {
								p := pmu.Start()
								b.ResetTimer()
								for i := 0; b.Loop(); i++ {
									gt.Update(updates[i%streamSize].item, updates[i%streamSize].delta)
								}
								p.Stop(b)
								b.ReportMetric(float64(space), "Space")
								reportAccuracyTurnstile(b, gt, updates, streamSize, setup.phi, setup.eps)
							})

							b.Run(fmt.Sprintf("HierarchicalGroupTestingQuery_%s_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d_distribution_%s", "GroupTesting", setup.phiStr, setup.epsStr, setup.delStr, universe, gran, string(dtype)), func(b *testing.B) {
								gtPop, _ := grouptesting.New(carterwegman.New2UniP2(mwc.New(42)), setup.phi, setup.eps, setup.del)
								for i := 0; i < streamSize; i++ {
									gtPop.Update(updates[i].item, updates[i].delta)
								}
								p := pmu.Start()
								b.ResetTimer()
								for i := 0; b.Loop(); i++ {
									_ = gtPop.Query()
								}
								p.Stop(b)
								b.ReportMetric(float64(gtPop.Space()), "Space")
							})
						}

						// 4. Sparse Recovery (Update & Query)
						//
						// k is sized to 1/phi, the same "number of possible phi-heavy
						// items" target the other three algorithms are tuned to via
						// phi/eps/delta, rather than streamSize: a stream that is
						// actually k-sparse by this definition lets SparseRecovery
						// hit the same heavy-hitter recall guarantee as the other
						// algorithms (see TestSparseRecoveryPhiTargetGuarantee).
						// Sizing it to streamSize instead would make it trivially
						// always succeed at k times the space, which is neither a
						// fair space comparison nor a meaningful accuracy one.
						hashSR := carterwegman.New2UniP2(mwc.New(42))
						hashFinger := carterwegman.New2UniP2(mwc.New(1337))
						k := int(math.Ceil(1 / setup.phi))
						sr, err := sparserecovery.New(hashSR, hashFinger, k)
						if err == nil {
							space := sr.Space()

							b.Run(fmt.Sprintf("HierarchicalSparseRecoveryUpdate_%s_k_%d_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d_distribution_%s", "SparseRecovery", k, setup.phiStr, setup.epsStr, setup.delStr, universe, gran, string(dtype)), func(b *testing.B) {
								p := pmu.Start()
								b.ResetTimer()
								for i := 0; b.Loop(); i++ {
									sr.Update(updates[i%streamSize].item, updates[i%streamSize].delta)
								}
								p.Stop(b)
								b.ReportMetric(float64(space), "Space")
								reportAccuracyTurnstile(b, sr, updates, streamSize, setup.phi, setup.eps)
							})

							b.Run(fmt.Sprintf("HierarchicalSparseRecoveryQuery_%s_k_%d_phi_%s_eps_%s_del_%s_base_e_uni_%d_gran_%d_distribution_%s", "SparseRecovery", k, setup.phiStr, setup.epsStr, setup.delStr, universe, gran, string(dtype)), func(b *testing.B) {
								srPop, _ := sparserecovery.New(carterwegman.New2UniP2(mwc.New(42)), carterwegman.New2UniP2(mwc.New(1337)), k)
								for i := 0; i < streamSize; i++ {
									srPop.Update(updates[i].item, updates[i].delta)
								}
								p := pmu.Start()
								b.ResetTimer()
								for i := 0; b.Loop(); i++ {
									_ = srPop.Query()
								}
								p.Stop(b)
								b.ReportMetric(float64(srPop.Space()), "Space")
							})
						}
					}
				}
			}
		}
	}
}

func reportAccuracyTurnstile(b *testing.B, tracker heavyhitter.Integer, updates []update, streamSize int, phi float64, eps float64) {
	b.StopTimer()
	defer b.StartTimer()

	trueFreqs := make(map[int64]int64)
	passes := b.N / streamSize
	rem := b.N % streamSize

	if passes > 0 {
		passFreqs := make(map[int64]int64)
		for i := 0; i < streamSize; i++ {
			passFreqs[updates[i].item] += updates[i].delta
		}
		for k, v := range passFreqs {
			trueFreqs[k] = v * int64(passes)
		}
	}

	for i := 0; i < rem; i++ {
		trueFreqs[updates[i].item] += updates[i].delta
	}

	var totalL1 int64
	for _, v := range trueFreqs {
		if v > 0 {
			totalL1 += v
		}
	}

	thresholdHeavy := phi * float64(totalL1)
	thresholdError := (phi - eps) * float64(totalL1)
	trueHH := make(map[int64]bool)
	trueCandidates := make(map[int64]bool)
	for k, v := range trueFreqs {
		if v > 0 {
			if float64(v) >= thresholdHeavy {
				trueHH[k] = true
			}
			if float64(v) >= thresholdError {
				trueCandidates[k] = true
			}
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
