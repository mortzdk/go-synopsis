//
// comparable_benchmarks_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package heavyhitter_test

import (
	"fmt"
	"math/rand"
	"strconv"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/collection/queue"
	"github.com/mortzdk/go-synopsis/pkg/frequency/countmedian"
	"github.com/mortzdk/go-synopsis/pkg/frequency/countmin"
	"github.com/mortzdk/go-synopsis/pkg/frequency/countsketch"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/grouptesting"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/heavykeeper"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical"
	constant "github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical-constant"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/lossycounting"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/misragries"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/sketchtopk"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/spacesaving"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/sparserecovery"
	"github.com/mortzdk/go-synopsis/pkg/pmu"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// Pre-allocated workload size to isolate update throughput from GC/string parsing overheads
const streamSize = 100000

func BenchmarkComparableHH_Update(b *testing.B) {
	distributions := []distType{distUniform, distSkewed, distSparse}
	type dataset struct {
		ints    []int64
		strings []string
	}
	datasets := make(map[distType]dataset)
	for _, dtype := range distributions {
		rng := rand.New(rand.NewSource(42))
		ints := make([]int64, streamSize)
		strings := make([]string, streamSize)
		switch dtype {
		case distUniform:
			for i := 0; i < streamSize; i++ {
				val := rng.Int63n(1<<20) + 1
				ints[i] = val
				strings[i] = strconv.FormatInt(val, 10)
			}
		case distSkewed:
			zipf := rand.NewZipf(rng, 1.1, 1.0, (1<<20)-1)
			for i := 0; i < streamSize; i++ {
				val := int64(zipf.Uint64()) + 1
				ints[i] = val
				strings[i] = strconv.FormatInt(val, 10)
			}
		case distSparse:
			for i := 0; i < streamSize; i++ {
				var val int64
				if rng.Float64() < 0.95 {
					val = rng.Int63n(5) + 1
				} else {
					val = rng.Int63n(1<<20) + 1
				}
				ints[i] = val
				strings[i] = strconv.FormatInt(val, 10)
			}
		}
		datasets[dtype] = dataset{ints: ints, strings: strings}
	}

	// 2. Define the setups for Coarse and Fine sweeps
	setups := []struct {
		name     string
		k        int
		phi      float64
		eps      float64
		del      float64
		phiStr   string
		epsStr   string
		delStr   string
		universe int64
		gran     uint8
	}{
		{
			name:     "SetupA",
			k:        100,
			phi:      0.01,
			eps:      0.002, // HHH eps must be strictly < phi (phi-eps > 0). For flat CM/Median sketches we use eps=0.01
			del:      0.05,
			phiStr:   "0p01",
			epsStr:   "0p002",
			delStr:   "0p05",
			universe: 1 << 20,
			gran:     2,
		},
		{
			name:     "SetupB",
			k:        1000,
			phi:      0.001,
			eps:      0.0002, // HHH eps must be strictly < phi. For flat sketches we use eps=0.001
			del:      0.05,
			phiStr:   "0p001",
			epsStr:   "0p0002",
			delStr:   "0p05",
			universe: 1 << 20,
			gran:     2,
		},
	}

	for _, dtype := range distributions {
		ds := datasets[dtype]
		zipfInts := ds.ints
		zipfStrings := ds.strings
		for _, setup := range setups {
			// ============================================
			// Category 1: Flat String Trackers (String Mode)
			// ============================================

			// Flat Space Saving (String)
			ssString, _ := spacesaving.New(setup.k)
			b.Run(fmt.Sprintf("Update_SpaceSaving_String_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
				p := pmu.Start()
				b.ResetTimer()
				for i := 0; b.Loop(); i++ {
					ssString.Update(zipfStrings[i%streamSize], 1)
				}
				p.Stop(b)
				b.ReportMetric(float64(ssString.Space()), "Space")
				reportAccuracy(b, ssString, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
			})

			// Flat Misra-Gries (String)
			mgString, _ := misragries.New(setup.k)
			b.Run(fmt.Sprintf("Update_MisraGries_String_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
				p := pmu.Start()
				b.ResetTimer()
				for i := 0; b.Loop(); i++ {
					mgString.Update(zipfStrings[i%streamSize], 1)
				}
				p.Stop(b)
				b.ReportMetric(float64(mgString.Space()), "Space")
				reportAccuracy(b, mgString, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
			})

			// Flat Lossy Counting (String)
			lcString, err := lossycounting.New(1.0 / float64(setup.k))
			if err == nil {
				b.Run(fmt.Sprintf("Update_LossyCounting_String_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						lcString.Update(zipfStrings[i%streamSize], 1)
					}
					p.Stop(b)
					b.ReportMetric(float64(lcString.Space()), "Space")
					reportAccuracy(b, lcString, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
				})
			}

			// Flat HeavyKeeper (String)
			hkStringHash := carterwegman.New2UniP2(mwc.New(42))
			hkStringFinger := carterwegman.New2UniP2(mwc.New(43))
			hkString, err := heavykeeper.New(hkStringHash, hkStringFinger, mwc.New(44), setup.k, int64(8*setup.k), 4, 1.08)
			if err == nil {
				b.Run(fmt.Sprintf("Update_HeavyKeeper_String_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						hkString.Update(zipfStrings[i%streamSize], 1)
					}
					p.Stop(b)
					b.ReportMetric(float64(hkString.Space()), "Space")
					reportAccuracy(b, hkString, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
				})
			}

			// Flat Count-Min Heap (String)
			// Flat CM sketch error parameters: eps = 1/k
			cmhHash := carterwegman.New2UniP2(mwc.New(42))
			cmhString, err := sketchtopk.NewCountMinHeap(setup.k, cmhHash, 2.0, 1.0/float64(setup.k), setup.del)
			if err == nil {
				b.Run(fmt.Sprintf("Update_CountMinHeap_String_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						cmhString.Update(zipfStrings[i%streamSize], 1)
					}
					p.Stop(b)
					b.ReportMetric(float64(cmhString.Space()), "Space")
					reportAccuracy(b, cmhString, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
				})
			}

			// Flat Count-Sketch Heap (String)
			cshHash := carterwegman.New2UniP2(mwc.New(42))
			cshString, err := sketchtopk.NewCountSketchHeap(setup.k, cshHash, 3.0, 1.0/float64(setup.k), setup.del)
			if err == nil {
				b.Run(fmt.Sprintf("Update_CountSketchHeap_String_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						cshString.Update(zipfStrings[i%streamSize], 1)
					}
					p.Stop(b)
					b.ReportMetric(float64(cshString.Space()), "Space")
				})
			}

			// Flat Count-Median Heap (String)
			cmdhHash := carterwegman.New2UniP2(mwc.New(42))
			cmdhString, err := sketchtopk.NewCountMedianHeap(setup.k, cmdhHash, 3.0, 1.0/float64(setup.k), setup.del)
			if err == nil {
				b.Run(fmt.Sprintf("Update_CountMedianHeap_String_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						cmdhString.Update(zipfStrings[i%streamSize], 1)
					}
					p.Stop(b)
					b.ReportMetric(float64(cmdhString.Space()), "Space")
					reportAccuracy(b, cmdhString, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
				})
			}

			// ============================================
			// Category 2: Adapted Integer Trackers (Integer Mode)
			// ============================================

			// Adapted Space Saving (Integer)
			ssIntTracker, _ := spacesaving.New(setup.k)
			ssInt := heavyhitter.NewDeterministicInteger(ssIntTracker)
			b.Run(fmt.Sprintf("Update_SpaceSaving_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
				p := pmu.Start()
				b.ResetTimer()
				for i := 0; b.Loop(); i++ {
					ssInt.Update(zipfInts[i%streamSize], 1)
				}
				p.Stop(b)
				b.ReportMetric(float64(ssInt.Space()), "Space")
				reportAccuracy(b, ssInt, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
			})

			// Adapted Misra-Gries (Integer)
			mgIntTracker, _ := misragries.New(setup.k)
			mgInt := heavyhitter.NewDeterministicInteger(mgIntTracker)
			b.Run(fmt.Sprintf("Update_MisraGries_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
				p := pmu.Start()
				b.ResetTimer()
				for i := 0; b.Loop(); i++ {
					mgInt.Update(zipfInts[i%streamSize], 1)
				}
				p.Stop(b)
				b.ReportMetric(float64(mgInt.Space()), "Space")
				reportAccuracy(b, mgInt, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
			})

			// Adapted Lossy Counting (Integer)
			lcIntTracker, err := lossycounting.New(1.0 / float64(setup.k))
			if err == nil {
				lcInt := heavyhitter.NewDeterministicInteger(lcIntTracker)
				b.Run(fmt.Sprintf("Update_LossyCounting_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						lcInt.Update(zipfInts[i%streamSize], 1)
					}
					p.Stop(b)
					b.ReportMetric(float64(lcInt.Space()), "Space")
					reportAccuracy(b, lcInt, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
				})
			}

			// Adapted HeavyKeeper (Integer)
			hkIntHash := carterwegman.New2UniP2(mwc.New(42))
			hkIntFinger := carterwegman.New2UniP2(mwc.New(43))
			hkIntTracker, err := heavykeeper.New(hkIntHash, hkIntFinger, mwc.New(44), setup.k, int64(8*setup.k), 4, 1.08)
			if err == nil {
				hkInt := heavyhitter.NewDeterministicInteger(hkIntTracker)
				b.Run(fmt.Sprintf("Update_HeavyKeeper_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						hkInt.Update(zipfInts[i%streamSize], 1)
					}
					p.Stop(b)
					b.ReportMetric(float64(hkInt.Space()), "Space")
					reportAccuracy(b, hkInt, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
				})
			}

			// Adapted Count-Min Heap (Integer)
			cmhIntHash := carterwegman.New2UniP2(mwc.New(42))
			cmhIntTracker, err := sketchtopk.NewCountMinHeap(setup.k, cmhIntHash, 2.0, 1.0/float64(setup.k), setup.del)
			if err == nil {
				cmhInt := heavyhitter.NewDeterministicInteger(cmhIntTracker)
				b.Run(fmt.Sprintf("Update_CountMinHeap_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						cmhInt.Update(zipfInts[i%streamSize], 1)
					}
					p.Stop(b)
					b.ReportMetric(float64(cmhInt.Space()), "Space")
					reportAccuracy(b, cmhInt, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
				})
			}

			// Adapted Count-Sketch Heap (Integer)
			cshIntHash := carterwegman.New2UniP2(mwc.New(42))
			cshIntTracker, err := sketchtopk.NewCountSketchHeap(setup.k, cshIntHash, 3.0, 1.0/float64(setup.k), setup.del)
			if err == nil {
				cshInt := heavyhitter.NewDeterministicInteger(cshIntTracker)
				b.Run(fmt.Sprintf("Update_CountSketchHeap_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						cshInt.Update(zipfInts[i%streamSize], 1)
					}
					p.Stop(b)
					b.ReportMetric(float64(cshInt.Space()), "Space")
				})
			}

			// Adapted Count-Median Heap (Integer)
			cmdhIntHash := carterwegman.New2UniP2(mwc.New(42))
			cmdhIntTracker, err := sketchtopk.NewCountMedianHeap(setup.k, cmdhIntHash, 3.0, 1.0/float64(setup.k), setup.del)
			if err == nil {
				cmhInt := heavyhitter.NewDeterministicInteger(cmdhIntTracker)
				b.Run(fmt.Sprintf("Update_CountMedianHeap_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						cmhInt.Update(zipfInts[i%streamSize], 1)
					}
					p.Stop(b)
					b.ReportMetric(float64(cmhInt.Space()), "Space")
					reportAccuracy(b, cmhInt, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
				})
			}

			// Randomized Group Testing (Integer)
			gtIntHash := carterwegman.New2UniP2(mwc.New(42))
			gtInt, err := grouptesting.New(gtIntHash, 1.0/float64(setup.k), 1.0/(2.0*float64(setup.k)), setup.del)
			if err == nil {
				b.Run(fmt.Sprintf("Update_GroupTesting_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						gtInt.Update(zipfInts[i%streamSize], 1)
					}
					p.Stop(b)
					b.ReportMetric(float64(gtInt.Space()), "Space")
					reportAccuracy(b, gtInt, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
				})
			}

			// Sparse Recovery (Integer)
			//
			// k is sized identically to every sibling tracker above (setup.k),
			// matching their "find the heaviest out of an unbounded universe"
			// semantics. But Sparse Recovery's own correctness guarantee needs
			// something different: its IBLT has b=2k buckets and needs roughly
			// k *total distinct nonzero items in the whole stream* to decode
			// cleanly - not just k heavy ones (see
			// TestSparseRecoveryPhiTargetGuarantee in turnstile_correctness_test.go,
			// which deliberately uses a stream with exactly k distinct items).
			// The Uniform/Skewed/Sparse streams here have many thousands of
			// distinct items, far beyond k, so the Recall_%/ActualErr/FalsePos
			// numbers below are not a fair recall comparison against its
			// neighbors - they reflect this benchmark's stream shape exceeding
			// what Sparse Recovery is designed for, not a defect in the
			// algorithm. turnstile_benchmarks_test.go's
			// HierarchicalSparseRecoveryUpdate/Query size k = ceil(1/phi)
			// against a stream Sparse Recovery is actually built for, and is
			// the fair comparison point for its accuracy.
			srIntHash := carterwegman.New2UniP2(mwc.New(42))
			srIntFinger := carterwegman.New2UniP2(mwc.New(1337))
			srInt, err := sparserecovery.New(srIntHash, srIntFinger, setup.k)
			if err == nil {
				b.Run(fmt.Sprintf("Update_SparseRecovery_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						srInt.Update(zipfInts[i%streamSize], 1)
					}
					p.Stop(b)
					b.ReportMetric(float64(srInt.Space()), "Space")
					reportAccuracy(b, srInt, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
				})
			}

			// ============================================
			// Category 3: Hierarchical Range Trackers (Integer Mode)
			// ============================================

			// Standard HHH (Count-Min)
			stdCMHash := carterwegman.New2UniP2(mwc.New(42))
			stdHHHCM, err := hierarchical.New(countmin.New, stdCMHash, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
			if err == nil {
				b.Run(fmt.Sprintf("Update_HierarchicalStandardCM_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						stdHHHCM.Update(zipfInts[i%streamSize], 1)
					}
					p.Stop(b)
					b.ReportMetric(float64(stdHHHCM.Space()), "Space")
					reportAccuracy(b, stdHHHCM, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
				})
			}

			// Standard HHH (Count-Sketch)
			stdCSHash := carterwegman.New2UniP2(mwc.New(42))
			stdHHHCS, err := hierarchical.New(countsketch.New, stdCSHash, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
			if err == nil {
				b.Run(fmt.Sprintf("Update_HierarchicalStandardCS_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						stdHHHCS.Update(zipfInts[i%streamSize], 1)
					}
					p.Stop(b)
					b.ReportMetric(float64(stdHHHCS.Space()), "Space")
					reportAccuracy(b, stdHHHCS, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
				})
			}

			// Standard HHH (Count-Median)
			stdCDHash := carterwegman.New2UniP2(mwc.New(42))
			stdHHHCD, err := hierarchical.New(countmedian.New, stdCDHash, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
			if err == nil {
				b.Run(fmt.Sprintf("Update_HierarchicalStandardCD_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						stdHHHCD.Update(zipfInts[i%streamSize], 1)
					}
					p.Stop(b)
					b.ReportMetric(float64(stdHHHCD.Space()), "Space")
					reportAccuracy(b, stdHHHCD, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
				})
			}

			// Constant HHH (Count-Min)
			constCMHash := carterwegman.New2UniP2(mwc.New(42))
			constHHHCM, err := constant.New(countmin.New, constCMHash, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
			if err == nil {
				b.Run(fmt.Sprintf("Update_HierarchicalConstantCM_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						constHHHCM.Update(zipfInts[i%streamSize], 1)
					}
					p.Stop(b)
					b.ReportMetric(float64(constHHHCM.Space()), "Space")
					reportAccuracy(b, constHHHCM, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
				})
			}

			// Constant HHH (Count-Sketch)
			constCSHash := carterwegman.New2UniP2(mwc.New(42))
			constHHHCS, err := constant.New(countsketch.New, constCSHash, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
			if err == nil {
				b.Run(fmt.Sprintf("Update_HierarchicalConstantCS_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						constHHHCS.Update(zipfInts[i%streamSize], 1)
					}
					p.Stop(b)
					b.ReportMetric(float64(constHHHCS.Space()), "Space")
					reportAccuracy(b, constHHHCS, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
				})
			}

			// Constant HHH (Count-Median)
			constCDHash := carterwegman.New2UniP2(mwc.New(42))
			constHHHCD, err := constant.New(countmedian.New, constCDHash, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
			if err == nil {
				b.Run(fmt.Sprintf("Update_HierarchicalConstantCD_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						constHHHCD.Update(zipfInts[i%streamSize], 1)
					}
					p.Stop(b)
					b.ReportMetric(float64(constHHHCD.Space()), "Space")
					reportAccuracy(b, constHHHCD, zipfInts, zipfStrings, streamSize, setup.phi, setup.eps)
				})
			}
		}
	}
}

func BenchmarkComparableHH_Query(b *testing.B) {
	distributions := []distType{distUniform, distSkewed, distSparse}
	type dataset struct {
		ints    []int64
		strings []string
	}
	datasets := make(map[distType]dataset)
	for _, dtype := range distributions {
		rng := rand.New(rand.NewSource(42))
		ints := make([]int64, streamSize)
		strings := make([]string, streamSize)
		switch dtype {
		case distUniform:
			for i := 0; i < streamSize; i++ {
				val := rng.Int63n(1<<20) + 1
				ints[i] = val
				strings[i] = strconv.FormatInt(val, 10)
			}
		case distSkewed:
			zipf := rand.NewZipf(rng, 1.1, 1.0, (1<<20)-1)
			for i := 0; i < streamSize; i++ {
				val := int64(zipf.Uint64()) + 1
				ints[i] = val
				strings[i] = strconv.FormatInt(val, 10)
			}
		case distSparse:
			for i := 0; i < streamSize; i++ {
				var val int64
				if rng.Float64() < 0.95 {
					val = rng.Int63n(5) + 1
				} else {
					val = rng.Int63n(1<<20) + 1
				}
				ints[i] = val
				strings[i] = strconv.FormatInt(val, 10)
			}
		}
		datasets[dtype] = dataset{ints: ints, strings: strings}
	}

	// 2. Define the setups for Coarse and Fine sweeps
	setups := []struct {
		name     string
		k        int
		phi      float64
		eps      float64
		del      float64
		phiStr   string
		epsStr   string
		delStr   string
		universe int64
		gran     uint8
	}{
		{
			name:     "SetupA",
			k:        100,
			phi:      0.01,
			eps:      0.002,
			del:      0.05,
			phiStr:   "0p01",
			epsStr:   "0p002",
			delStr:   "0p05",
			universe: 1 << 20,
			gran:     2,
		},
		{
			name:     "SetupB",
			k:        1000,
			phi:      0.001,
			eps:      0.0002,
			del:      0.05,
			phiStr:   "0p001",
			epsStr:   "0p0002",
			delStr:   "0p05",
			universe: 1 << 20,
			gran:     2,
		},
	}

	for _, dtype := range distributions {
		ds := datasets[dtype]
		zipfInts := ds.ints
		zipfStrings := ds.strings
		for _, setup := range setups {
			// SpaceSaving String
			ssString, _ := spacesaving.New(setup.k)
			for i := 0; i < streamSize; i++ {
				ssString.Update(zipfStrings[i], 1)
			}
			b.Run(fmt.Sprintf("Query_SpaceSaving_String_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
				p := pmu.Start()
				b.ResetTimer()
				for i := 0; b.Loop(); i++ {
					_ = ssString.Query()
				}
				p.Stop(b)
				b.ReportMetric(float64(ssString.Space()), "Space")
			})
			// MisraGries String
			mgString, _ := misragries.New(setup.k)
			for i := 0; i < streamSize; i++ {
				mgString.Update(zipfStrings[i], 1)
			}
			b.Run(fmt.Sprintf("Query_MisraGries_String_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
				p := pmu.Start()
				b.ResetTimer()
				for i := 0; b.Loop(); i++ {
					_ = mgString.Query()
				}
				p.Stop(b)
				b.ReportMetric(float64(mgString.Space()), "Space")
			})

			// LossyCounting String
			lcString, err := lossycounting.New(1.0 / float64(setup.k))
			if err == nil {
				for i := 0; i < streamSize; i++ {
					lcString.Update(zipfStrings[i], 1)
				}
				b.Run(fmt.Sprintf("Query_LossyCounting_String_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						_ = lcString.Query()
					}
					p.Stop(b)
					b.ReportMetric(float64(lcString.Space()), "Space")
				})
			}

			// HeavyKeeper String
			hkQStringHash := carterwegman.New2UniP2(mwc.New(42))
			hkQStringFinger := carterwegman.New2UniP2(mwc.New(43))
			hkQString, err := heavykeeper.New(hkQStringHash, hkQStringFinger, mwc.New(44), setup.k, int64(8*setup.k), 4, 1.08)
			if err == nil {
				for i := 0; i < streamSize; i++ {
					hkQString.Update(zipfStrings[i], 1)
				}
				b.Run(fmt.Sprintf("Query_HeavyKeeper_String_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						_ = hkQString.Query()
					}
					p.Stop(b)
					b.ReportMetric(float64(hkQString.Space()), "Space")
				})
			}

			// CountMinHeap String
			cmhHash := carterwegman.New2UniP2(mwc.New(42))
			cmhString, err := sketchtopk.NewCountMinHeap(setup.k, cmhHash, 2.0, 1.0/float64(setup.k), setup.del)
			if err == nil {
				for i := 0; i < streamSize; i++ {
					cmhString.Update(zipfStrings[i], 1)
				}
				b.Run(fmt.Sprintf("Query_CountMinHeap_String_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						_ = cmhString.Query()
					}
					p.Stop(b)
					b.ReportMetric(float64(cmhString.Space()), "Space")
				})
			}
			// CountSketchHeap String
			cshHash := carterwegman.New2UniP2(mwc.New(42))
			cshString, err := sketchtopk.NewCountSketchHeap(setup.k, cshHash, 3.0, 1.0/float64(setup.k), setup.del)
			if err == nil {
				for i := 0; i < streamSize; i++ {
					cshString.Update(zipfStrings[i], 1)
				}
				b.Run(fmt.Sprintf("Query_CountSketchHeap_String_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						_ = cshString.Query()
					}
					p.Stop(b)
					b.ReportMetric(float64(cshString.Space()), "Space")
				})
			}

			// CountMedianHeap String
			cmdhHash := carterwegman.New2UniP2(mwc.New(42))
			cmdhString, err := sketchtopk.NewCountMedianHeap(setup.k, cmdhHash, 3.0, 1.0/float64(setup.k), setup.del)
			if err == nil {
				for i := 0; i < streamSize; i++ {
					cmdhString.Update(zipfStrings[i], 1)
				}
				b.Run(fmt.Sprintf("Query_CountMedianHeap_String_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						_ = cmdhString.Query()
					}
					p.Stop(b)
					b.ReportMetric(float64(cmdhString.Space()), "Space")
				})
			}

			// SpaceSaving Integer
			ssIntTracker, _ := spacesaving.New(setup.k)
			ssInt := heavyhitter.NewDeterministicInteger(ssIntTracker)
			for i := 0; i < streamSize; i++ {
				ssInt.Update(zipfInts[i], 1)
			}
			b.Run(fmt.Sprintf("Query_SpaceSaving_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
				p := pmu.Start()
				b.ResetTimer()
				for i := 0; b.Loop(); i++ {
					_ = ssInt.Query()
				}
				p.Stop(b)
				b.ReportMetric(float64(ssInt.Space()), "Space")
			})

			// MisraGries Integer
			mgIntTracker, _ := misragries.New(setup.k)
			mgInt := heavyhitter.NewDeterministicInteger(mgIntTracker)
			for i := 0; i < streamSize; i++ {
				mgInt.Update(zipfInts[i], 1)
			}
			b.Run(fmt.Sprintf("Query_MisraGries_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
				p := pmu.Start()
				b.ResetTimer()
				for i := 0; b.Loop(); i++ {
					_ = mgInt.Query()
				}
				p.Stop(b)
				b.ReportMetric(float64(mgInt.Space()), "Space")
			})

			// LossyCounting Integer
			lcIntTracker, err := lossycounting.New(1.0 / float64(setup.k))
			if err == nil {
				lcInt := heavyhitter.NewDeterministicInteger(lcIntTracker)
				for i := 0; i < streamSize; i++ {
					lcInt.Update(zipfInts[i], 1)
				}
				b.Run(fmt.Sprintf("Query_LossyCounting_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						_ = lcInt.Query()
					}
					p.Stop(b)
					b.ReportMetric(float64(lcInt.Space()), "Space")
				})
			}

			// HeavyKeeper Integer
			hkQIntHash := carterwegman.New2UniP2(mwc.New(42))
			hkQIntFinger := carterwegman.New2UniP2(mwc.New(43))
			hkQIntTracker, err := heavykeeper.New(hkQIntHash, hkQIntFinger, mwc.New(44), setup.k, int64(8*setup.k), 4, 1.08)
			if err == nil {
				hkQInt := heavyhitter.NewDeterministicInteger(hkQIntTracker)
				for i := 0; i < streamSize; i++ {
					hkQInt.Update(zipfInts[i], 1)
				}
				b.Run(fmt.Sprintf("Query_HeavyKeeper_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						_ = hkQInt.Query()
					}
					p.Stop(b)
					b.ReportMetric(float64(hkQInt.Space()), "Space")
				})
			}

			// CountMinHeap Integer
			cmhIntHash := carterwegman.New2UniP2(mwc.New(42))
			cmhIntTracker, err := sketchtopk.NewCountMinHeap(setup.k, cmhIntHash, 2.0, 1.0/float64(setup.k), setup.del)
			if err == nil {
				cmhInt := heavyhitter.NewDeterministicInteger(cmhIntTracker)
				for i := 0; i < streamSize; i++ {
					cmhInt.Update(zipfInts[i], 1)
				}
				b.Run(fmt.Sprintf("Query_CountMinHeap_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						_ = cmhInt.Query()
					}
					p.Stop(b)
					b.ReportMetric(float64(cmhInt.Space()), "Space")
				})
			}

			// CountSketchHeap Integer
			cshIntHash := carterwegman.New2UniP2(mwc.New(42))
			cshIntTracker, err := sketchtopk.NewCountSketchHeap(setup.k, cshIntHash, 3.0, 1.0/float64(setup.k), setup.del)
			if err == nil {
				cshInt := heavyhitter.NewDeterministicInteger(cshIntTracker)
				for i := 0; i < streamSize; i++ {
					cshInt.Update(zipfInts[i], 1)
				}
				b.Run(fmt.Sprintf("Query_CountSketchHeap_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						_ = cshInt.Query()
					}
					p.Stop(b)
					b.ReportMetric(float64(cshInt.Space()), "Space")
				})
			}

			// CountMedianHeap Integer
			cmdhIntHash := carterwegman.New2UniP2(mwc.New(42))
			cmdhIntTracker, err := sketchtopk.NewCountMedianHeap(setup.k, cmdhIntHash, 3.0, 1.0/float64(setup.k), setup.del)
			if err == nil {
				cmdhInt := heavyhitter.NewDeterministicInteger(cmdhIntTracker)
				for i := 0; i < streamSize; i++ {
					cmdhInt.Update(zipfInts[i], 1)
				}
				b.Run(fmt.Sprintf("Query_CountMedianHeap_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						_ = cmdhInt.Query()
					}
					p.Stop(b)
					b.ReportMetric(float64(cmdhInt.Space()), "Space")
				})
			}

			// Group Testing Integer
			gtIntHash := carterwegman.New2UniP2(mwc.New(42))
			gtInt, err := grouptesting.New(gtIntHash, 1.0/float64(setup.k), 1.0/(2.0*float64(setup.k)), setup.del)
			if err == nil {
				for i := 0; i < streamSize; i++ {
					gtInt.Update(zipfInts[i], 1)
				}
				b.Run(fmt.Sprintf("Query_GroupTesting_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						_ = gtInt.Query()
					}
					p.Stop(b)
					b.ReportMetric(float64(gtInt.Space()), "Space")
				})
			}

			// Sparse Recovery Integer
			//
			// This Query benchmark only times Space/throughput, not accuracy, so
			// it is unaffected by the k-vs-universe-size mismatch explained in
			// the Update benchmark above - but the same caveat applies if you
			// try to read recall out of it indirectly.
			srIntHash := carterwegman.New2UniP2(mwc.New(42))
			srIntFinger := carterwegman.New2UniP2(mwc.New(1337))
			srInt, err := sparserecovery.New(srIntHash, srIntFinger, setup.k)
			if err == nil {
				for i := 0; i < streamSize; i++ {
					srInt.Update(zipfInts[i], 1)
				}
				b.Run(fmt.Sprintf("Query_SparseRecovery_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						_ = srInt.Query()
					}
					p.Stop(b)
					b.ReportMetric(float64(srInt.Space()), "Space")
				})
			}

			// Standard HHH (Count-Min)
			stdCMHash := carterwegman.New2UniP2(mwc.New(42))
			stdHHHCM, err := hierarchical.New(countmin.New, stdCMHash, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
			if err == nil {
				for i := 0; i < streamSize; i++ {
					stdHHHCM.Update(zipfInts[i], 1)
				}
				b.Run(fmt.Sprintf("Query_HierarchicalStandardCM_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						_ = stdHHHCM.Query()
					}
					p.Stop(b)
					b.ReportMetric(float64(stdHHHCM.Space()), "Space")
				})
			}

			// Standard HHH (Count-Sketch)
			stdCSHash := carterwegman.New2UniP2(mwc.New(42))
			stdHHHCS, err := hierarchical.New(countsketch.New, stdCSHash, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
			if err == nil {
				for i := 0; i < streamSize; i++ {
					stdHHHCS.Update(zipfInts[i], 1)
				}
				b.Run(fmt.Sprintf("Query_HierarchicalStandardCS_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						_ = stdHHHCS.Query()
					}
					p.Stop(b)
					b.ReportMetric(float64(stdHHHCS.Space()), "Space")
				})
			}

			// Standard HHH (Count-Median)
			stdCDHash := carterwegman.New2UniP2(mwc.New(42))
			stdHHHCD, err := hierarchical.New(countmedian.New, stdCDHash, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
			if err == nil {
				for i := 0; i < streamSize; i++ {
					stdHHHCD.Update(zipfInts[i], 1)
				}
				b.Run(fmt.Sprintf("Query_HierarchicalStandardCD_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						_ = stdHHHCD.Query()
					}
					p.Stop(b)
					b.ReportMetric(float64(stdHHHCD.Space()), "Space")
				})
			}

			// Constant HHH (Count-Min)
			constCMHash := carterwegman.New2UniP2(mwc.New(42))
			constHHHCM, err := constant.New(countmin.New, constCMHash, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
			if err == nil {
				for i := 0; i < streamSize; i++ {
					constHHHCM.Update(zipfInts[i], 1)
				}
				b.Run(fmt.Sprintf("Query_HierarchicalConstantCM_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						_ = constHHHCM.Query()
					}
					p.Stop(b)
					b.ReportMetric(float64(constHHHCM.Space()), "Space")
				})
			}

			// Constant HHH (Count-Sketch)
			constCSHash := carterwegman.New2UniP2(mwc.New(42))
			constHHHCS, err := constant.New(countsketch.New, constCSHash, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
			if err == nil {
				for i := 0; i < streamSize; i++ {
					constHHHCS.Update(zipfInts[i], 1)
				}
				b.Run(fmt.Sprintf("Query_HierarchicalConstantCS_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						_ = constHHHCS.Query()
					}
					p.Stop(b)
					b.ReportMetric(float64(constHHHCS.Space()), "Space")
				})
			}

			// Constant HHH (Count-Median)
			constCDHash := carterwegman.New2UniP2(mwc.New(42))
			constHHHCD, err := constant.New(countmedian.New, constCDHash, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
			if err == nil {
				for i := 0; i < streamSize; i++ {
					constHHHCD.Update(zipfInts[i], 1)
				}
				b.Run(fmt.Sprintf("Query_HierarchicalConstantCD_Integer_k_%d_phi_%s_eps_%s_del_%s_distribution_%s", setup.k, setup.phiStr, setup.epsStr, setup.delStr, string(dtype)), func(b *testing.B) {
					p := pmu.Start()
					b.ResetTimer()
					for i := 0; b.Loop(); i++ {
						_ = constHHHCD.Query()
					}
					p.Stop(b)
					b.ReportMetric(float64(constHHHCD.Space()), "Space")
				})
			}
		}
	}
}

func reportAccuracy(b *testing.B, tracker interface{}, zipfInts []int64, zipfStrings []string, streamSize int, phi float64, eps float64) {
	b.StopTimer()
	defer b.StartTimer()

	trueFreqs := make(map[string]int64)
	passes := b.N / streamSize
	rem := b.N % streamSize

	streamFreqs := make(map[string]int64)
	for i := 0; i < streamSize; i++ {
		streamFreqs[zipfStrings[i]]++
	}

	for k, v := range streamFreqs {
		trueFreqs[k] = v * int64(passes)
	}
	for i := 0; i < rem; i++ {
		trueFreqs[zipfStrings[i]]++
	}

	thresholdHeavy := phi * float64(b.N)
	thresholdError := (phi - eps) * float64(b.N) // We use eps=0.001 for flat benchmarks (matching setups)
	trueHH := make(map[string]bool)
	trueCandidates := make(map[string]bool) // Items >= (phi-eps)*N
	for k, v := range trueFreqs {
		if float64(v) >= thresholdHeavy {
			trueHH[k] = true
		}
		if float64(v) >= thresholdError {
			trueCandidates[k] = true
		}
	}

	returned := make(map[string]bool)
	switch t := tracker.(type) {
	case heavyhitter.String:
		for _, res := range t.Query() {
			returned[res] = true
		}
	case heavyhitter.Integer:
		for _, res := range t.Query() {
			returned[strconv.FormatInt(res, 10)] = true
		}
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
