//
// comparable_benchmarks_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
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
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/grouptesting"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical"
	constant "github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical-constant"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/lossycounting"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/misragries"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/sketchtopk"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/spacesaving"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/sparserecovery"
	"github.com/mortzdk/go-synopsis/pkg/frequencyestimation/countmedian"
	"github.com/mortzdk/go-synopsis/pkg/frequencyestimation/countmin"
	"github.com/mortzdk/go-synopsis/pkg/frequencyestimation/countsketch"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// Pre-allocated workload size to isolate update throughput from GC/string parsing overheads
const streamSize = 100000

func BenchmarkComparableHH_Update(b *testing.B) {
	// 1. Pre-generate deterministic Zipfian skewed stream inputs
	r := rand.New(rand.NewSource(42))
	zipf := rand.NewZipf(r, 1.1, 1.0, (1<<20)-1) // Universe M = 2^20

	zipfInts := make([]int64, streamSize)
	zipfStrings := make([]string, streamSize)
	for i := 0; i < streamSize; i++ {
		val := int64(zipf.Uint64())
		zipfInts[i] = val
		zipfStrings[i] = strconv.FormatInt(val, 10)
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

	for _, setup := range setups {
		// ============================================
		// Category 1: Flat String Trackers (String Mode)
		// ============================================

		// Flat Space Saving (String)
		ssString := spacesaving.New(setup.k)
		b.Run(fmt.Sprintf("Update_SpaceSaving_String_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, ssString.Space()), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				ssString.Update(zipfStrings[i%streamSize], 1)
			}
			reportAccuracy(b, ssString, zipfInts, zipfStrings, streamSize, setup.phi)
		})

		// Flat Misra-Gries (String)
		mgString := misragries.New(setup.k)
		b.Run(fmt.Sprintf("Update_MisraGries_String_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, mgString.Space()), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				mgString.Update(zipfStrings[i%streamSize], 1)
			}
			reportAccuracy(b, mgString, zipfInts, zipfStrings, streamSize, setup.phi)
		})

		// Flat Lossy Counting (String)
		lcString, err := lossycounting.New(1.0 / float64(setup.k))
		if err == nil {
			b.Run(fmt.Sprintf("Update_LossyCounting_String_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, lcString.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					lcString.Update(zipfStrings[i%streamSize], 1)
				}
				reportAccuracy(b, lcString, zipfInts, zipfStrings, streamSize, setup.phi)
			})
		}

		// Flat Count-Min Heap (String)
		// Flat CM sketch error parameters: eps = 1/k
		cmhHash := carterwegman.New2UniP2(mwc.New(42))
		cmhString, err := sketchtopk.NewCountMinHeap(setup.k, cmhHash, 2.0, 1.0/float64(setup.k), setup.del)
		if err == nil {
			b.Run(fmt.Sprintf("Update_CountMinHeap_String_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, cmhString.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					cmhString.Update(zipfStrings[i%streamSize], 1)
				}
				reportAccuracy(b, cmhString, zipfInts, zipfStrings, streamSize, setup.phi)
			})
		}

		// Flat Count-Sketch Heap (String)
		cshHash := carterwegman.New2UniP2(mwc.New(42))
		cshString, err := sketchtopk.NewCountSketchHeap(setup.k, cshHash, 3.0, 1.0/float64(setup.k), setup.del)
		if err == nil {
			b.Run(fmt.Sprintf("Update_CountSketchHeap_String_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, cshString.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					cshString.Update(zipfStrings[i%streamSize], 1)
				}
			})
		}

		// Flat Count-Median Heap (String)
		cmdhHash := carterwegman.New2UniP2(mwc.New(42))
		cmdhString, err := sketchtopk.NewCountMedianHeap(setup.k, cmdhHash, 2.0, 1.0/float64(setup.k), setup.del)
		if err == nil {
			b.Run(fmt.Sprintf("Update_CountMedianHeap_String_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, cmdhString.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					cmdhString.Update(zipfStrings[i%streamSize], 1)
				}
				reportAccuracy(b, cmdhString, zipfInts, zipfStrings, streamSize, setup.phi)
			})
		}

		// ============================================
		// Category 2: Adapted Integer Trackers (Integer Mode)
		// ============================================

		// Adapted Space Saving (Integer)
		ssIntTracker := spacesaving.New(setup.k)
		ssInt := heavyhitter.NewDeterministicInteger(ssIntTracker)
		b.Run(fmt.Sprintf("Update_SpaceSaving_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, ssInt.Space()), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				ssInt.Update(zipfInts[i%streamSize], 1)
			}
			reportAccuracy(b, ssInt, zipfInts, zipfStrings, streamSize, setup.phi)
		})

		// Adapted Misra-Gries (Integer)
		mgIntTracker := misragries.New(setup.k)
		mgInt := heavyhitter.NewDeterministicInteger(mgIntTracker)
		b.Run(fmt.Sprintf("Update_MisraGries_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, mgInt.Space()), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				mgInt.Update(zipfInts[i%streamSize], 1)
			}
			reportAccuracy(b, mgInt, zipfInts, zipfStrings, streamSize, setup.phi)
		})

		// Adapted Lossy Counting (Integer)
		lcIntTracker, err := lossycounting.New(1.0 / float64(setup.k))
		if err == nil {
			lcInt := heavyhitter.NewDeterministicInteger(lcIntTracker)
			b.Run(fmt.Sprintf("Update_LossyCounting_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, lcInt.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					lcInt.Update(zipfInts[i%streamSize], 1)
				}
				reportAccuracy(b, lcInt, zipfInts, zipfStrings, streamSize, setup.phi)
			})
		}

		// Adapted Count-Min Heap (Integer)
		cmhIntHash := carterwegman.New2UniP2(mwc.New(42))
		cmhIntTracker, err := sketchtopk.NewCountMinHeap(setup.k, cmhIntHash, 2.0, 1.0/float64(setup.k), setup.del)
		if err == nil {
			cmhInt := heavyhitter.NewDeterministicInteger(cmhIntTracker)
			b.Run(fmt.Sprintf("Update_CountMinHeap_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, cmhInt.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					cmhInt.Update(zipfInts[i%streamSize], 1)
				}
				reportAccuracy(b, cmhInt, zipfInts, zipfStrings, streamSize, setup.phi)
			})
		}

		// Adapted Count-Sketch Heap (Integer)
		cshIntHash := carterwegman.New2UniP2(mwc.New(42))
		cshIntTracker, err := sketchtopk.NewCountSketchHeap(setup.k, cshIntHash, 3.0, 1.0/float64(setup.k), setup.del)
		if err == nil {
			cshInt := heavyhitter.NewDeterministicInteger(cshIntTracker)
			b.Run(fmt.Sprintf("Update_CountSketchHeap_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, cshInt.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					cshInt.Update(zipfInts[i%streamSize], 1)
				}
			})
		}

		// Adapted Count-Median Heap (Integer)
		cmdhIntHash := carterwegman.New2UniP2(mwc.New(42))
		cmdhIntTracker, err := sketchtopk.NewCountMedianHeap(setup.k, cmdhIntHash, 2.0, 1.0/float64(setup.k), setup.del)
		if err == nil {
			cmhInt := heavyhitter.NewDeterministicInteger(cmdhIntTracker)
			b.Run(fmt.Sprintf("Update_CountMedianHeap_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, cmhInt.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					cmhInt.Update(zipfInts[i%streamSize], 1)
				}
				reportAccuracy(b, cmhInt, zipfInts, zipfStrings, streamSize, setup.phi)
			})
		}

		// Randomized Group Testing (Integer)
		gtIntHash := carterwegman.New2UniP2(mwc.New(42))
		gtInt, err := grouptesting.New(gtIntHash, 1.0/float64(setup.k), 1.0/(2.0*float64(setup.k)), setup.del)
		if err == nil {
			b.Run(fmt.Sprintf("Update_GroupTesting_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, gtInt.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					gtInt.Update(zipfInts[i%streamSize], 1)
				}
				reportAccuracy(b, gtInt, zipfInts, zipfStrings, streamSize, setup.phi)
			})
		}

		// Sparse Recovery (Integer)
		srIntHash := carterwegman.New2UniP2(mwc.New(42))
		srIntFinger := carterwegman.New2UniP2(mwc.New(1337))
		srInt, err := sparserecovery.New(srIntHash, srIntFinger, setup.k)
		if err == nil {
			b.Run(fmt.Sprintf("Update_SparseRecovery_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, srInt.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					srInt.Update(zipfInts[i%streamSize], 1)
				}
				reportAccuracy(b, srInt, zipfInts, zipfStrings, streamSize, setup.phi)
			})
		}

		// ============================================
		// Category 3: Hierarchical Range Trackers (Integer Mode)
		// ============================================

		// Standard HHH (Count-Min)
		stdCMHash := carterwegman.New2UniP2(mwc.New(42))
		stdHHHCM, err := hierarchical.New(countmin.New, stdCMHash, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
		if err == nil {
			b.Run(fmt.Sprintf("Update_HierarchicalStandardCM_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, stdHHHCM.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					stdHHHCM.Update(zipfInts[i%streamSize], 1)
				}
				reportAccuracy(b, stdHHHCM, zipfInts, zipfStrings, streamSize, setup.phi)
			})
		}

		// Standard HHH (Count-Sketch)
		stdCSHash := carterwegman.New2UniP2(mwc.New(42))
		stdHHHCS, err := hierarchical.New(countsketch.New, stdCSHash, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
		if err == nil {
			b.Run(fmt.Sprintf("Update_HierarchicalStandardCS_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, stdHHHCS.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					stdHHHCS.Update(zipfInts[i%streamSize], 1)
				}
			})
		}

		// Standard HHH (Count-Median)
		stdCDHash := carterwegman.New2UniP2(mwc.New(42))
		stdHHHCD, err := hierarchical.New(countmedian.New, stdCDHash, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, 2.0, setup.universe, setup.gran)
		if err == nil {
			b.Run(fmt.Sprintf("Update_HierarchicalStandardCD_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, stdHHHCD.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					stdHHHCD.Update(zipfInts[i%streamSize], 1)
				}
				reportAccuracy(b, stdHHHCD, zipfInts, zipfStrings, streamSize, setup.phi)
			})
		}

		// Constant HHH (Count-Min)
		constCMHash := carterwegman.New2UniP2(mwc.New(42))
		constHHHCM, err := constant.New(countmin.New, constCMHash, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
		if err == nil {
			b.Run(fmt.Sprintf("Update_HierarchicalConstantCM_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, constHHHCM.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					constHHHCM.Update(zipfInts[i%streamSize], 1)
				}
				reportAccuracy(b, constHHHCM, zipfInts, zipfStrings, streamSize, setup.phi)
			})
		}

		// Constant HHH (Count-Sketch)
		constCSHash := carterwegman.New2UniP2(mwc.New(42))
		constHHHCS, err := constant.New(countsketch.New, constCSHash, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
		if err == nil {
			b.Run(fmt.Sprintf("Update_HierarchicalConstantCS_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, constHHHCS.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					constHHHCS.Update(zipfInts[i%streamSize], 1)
				}
			})
		}

		// Constant HHH (Count-Median)
		constCDHash := carterwegman.New2UniP2(mwc.New(42))
		constHHHCD, err := constant.New(countmedian.New, constCDHash, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, 2.0, setup.universe, setup.gran)
		if err == nil {
			b.Run(fmt.Sprintf("Update_HierarchicalConstantCD_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, constHHHCD.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					constHHHCD.Update(zipfInts[i%streamSize], 1)
				}
				reportAccuracy(b, constHHHCD, zipfInts, zipfStrings, streamSize, setup.phi)
			})
		}
	}
}

func BenchmarkComparableHH_Query(b *testing.B) {
	// 1. Pre-generate deterministic Zipfian skewed stream inputs
	r := rand.New(rand.NewSource(42))
	zipf := rand.NewZipf(r, 1.1, 1.0, (1<<20)-1)

	zipfInts := make([]int64, streamSize)
	zipfStrings := make([]string, streamSize)
	for i := 0; i < streamSize; i++ {
		val := int64(zipf.Uint64())
		zipfInts[i] = val
		zipfStrings[i] = strconv.FormatInt(val, 10)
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

	for _, setup := range setups {
		// SpaceSaving String
		ssString := spacesaving.New(setup.k)
		for i := 0; i < streamSize; i++ {
			ssString.Update(zipfStrings[i], 1)
		}
		b.Run(fmt.Sprintf("Query_SpaceSaving_String_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, ssString.Space()), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = ssString.Query()
			}
		})

		// MisraGries String
		mgString := misragries.New(setup.k)
		for i := 0; i < streamSize; i++ {
			mgString.Update(zipfStrings[i], 1)
		}
		b.Run(fmt.Sprintf("Query_MisraGries_String_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, mgString.Space()), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = mgString.Query()
			}
		})

		// LossyCounting String
		lcString, err := lossycounting.New(1.0 / float64(setup.k))
		if err == nil {
			for i := 0; i < streamSize; i++ {
				lcString.Update(zipfStrings[i], 1)
			}
			b.Run(fmt.Sprintf("Query_LossyCounting_String_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, lcString.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = lcString.Query()
				}
			})
		}

		// CountMinHeap String
		cmhHash := carterwegman.New2UniP2(mwc.New(42))
		cmhString, err := sketchtopk.NewCountMinHeap(setup.k, cmhHash, 2.0, 1.0/float64(setup.k), setup.del)
		if err == nil {
			for i := 0; i < streamSize; i++ {
				cmhString.Update(zipfStrings[i], 1)
			}
			b.Run(fmt.Sprintf("Query_CountMinHeap_String_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, cmhString.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = cmhString.Query()
				}
			})
		}

		// CountSketchHeap String
		cshHash := carterwegman.New2UniP2(mwc.New(42))
		cshString, err := sketchtopk.NewCountSketchHeap(setup.k, cshHash, 3.0, 1.0/float64(setup.k), setup.del)
		if err == nil {
			for i := 0; i < streamSize; i++ {
				cshString.Update(zipfStrings[i], 1)
			}
			b.Run(fmt.Sprintf("Query_CountSketchHeap_String_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, cshString.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = cshString.Query()
				}
			})
		}

		// CountMedianHeap String
		cmdhHash := carterwegman.New2UniP2(mwc.New(42))
		cmdhString, err := sketchtopk.NewCountMedianHeap(setup.k, cmdhHash, 2.0, 1.0/float64(setup.k), setup.del)
		if err == nil {
			for i := 0; i < streamSize; i++ {
				cmdhString.Update(zipfStrings[i], 1)
			}
			b.Run(fmt.Sprintf("Query_CountMedianHeap_String_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, cmdhString.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = cmdhString.Query()
				}
			})
		}

		// SpaceSaving Integer
		ssIntTracker := spacesaving.New(setup.k)
		ssInt := heavyhitter.NewDeterministicInteger(ssIntTracker)
		for i := 0; i < streamSize; i++ {
			ssInt.Update(zipfInts[i], 1)
		}
		b.Run(fmt.Sprintf("Query_SpaceSaving_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, ssInt.Space()), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = ssInt.Query()
			}
		})

		// MisraGries Integer
		mgIntTracker := misragries.New(setup.k)
		mgInt := heavyhitter.NewDeterministicInteger(mgIntTracker)
		for i := 0; i < streamSize; i++ {
			mgInt.Update(zipfInts[i], 1)
		}
		b.Run(fmt.Sprintf("Query_MisraGries_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, mgInt.Space()), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = mgInt.Query()
			}
		})

		// LossyCounting Integer
		lcIntTracker, err := lossycounting.New(1.0 / float64(setup.k))
		if err == nil {
			lcInt := heavyhitter.NewDeterministicInteger(lcIntTracker)
			for i := 0; i < streamSize; i++ {
				lcInt.Update(zipfInts[i], 1)
			}
			b.Run(fmt.Sprintf("Query_LossyCounting_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, lcInt.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = lcInt.Query()
				}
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
			b.Run(fmt.Sprintf("Query_CountMinHeap_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, cmhInt.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = cmhInt.Query()
				}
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
			b.Run(fmt.Sprintf("Query_CountSketchHeap_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, cshInt.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = cshInt.Query()
				}
			})
		}

		// CountMedianHeap Integer
		cmdhIntHash := carterwegman.New2UniP2(mwc.New(42))
		cmdhIntTracker, err := sketchtopk.NewCountMedianHeap(setup.k, cmdhIntHash, 2.0, 1.0/float64(setup.k), setup.del)
		if err == nil {
			cmdhInt := heavyhitter.NewDeterministicInteger(cmdhIntTracker)
			for i := 0; i < streamSize; i++ {
				cmdhInt.Update(zipfInts[i], 1)
			}
			b.Run(fmt.Sprintf("Query_CountMedianHeap_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, cmdhInt.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = cmdhInt.Query()
				}
			})
		}

		// Group Testing Integer
		gtIntHash := carterwegman.New2UniP2(mwc.New(42))
		gtInt, err := grouptesting.New(gtIntHash, 1.0/float64(setup.k), 1.0/(2.0*float64(setup.k)), setup.del)
		if err == nil {
			for i := 0; i < streamSize; i++ {
				gtInt.Update(zipfInts[i], 1)
			}
			b.Run(fmt.Sprintf("Query_GroupTesting_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, gtInt.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = gtInt.Query()
				}
			})
		}

		// Sparse Recovery Integer
		srIntHash := carterwegman.New2UniP2(mwc.New(42))
		srIntFinger := carterwegman.New2UniP2(mwc.New(1337))
		srInt, err := sparserecovery.New(srIntHash, srIntFinger, setup.k)
		if err == nil {
			for i := 0; i < streamSize; i++ {
				srInt.Update(zipfInts[i], 1)
			}
			b.Run(fmt.Sprintf("Query_SparseRecovery_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, srInt.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = srInt.Query()
				}
			})
		}

		// Standard HHH (Count-Min)
		stdCMHash := carterwegman.New2UniP2(mwc.New(42))
		stdHHHCM, err := hierarchical.New(countmin.New, stdCMHash, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
		if err == nil {
			for i := 0; i < streamSize; i++ {
				stdHHHCM.Update(zipfInts[i], 1)
			}
			b.Run(fmt.Sprintf("Query_HierarchicalStandardCM_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, stdHHHCM.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = stdHHHCM.Query()
				}
			})
		}

		// Standard HHH (Count-Sketch)
		stdCSHash := carterwegman.New2UniP2(mwc.New(42))
		stdHHHCS, err := hierarchical.New(countsketch.New, stdCSHash, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
		if err == nil {
			for i := 0; i < streamSize; i++ {
				stdHHHCS.Update(zipfInts[i], 1)
			}
			b.Run(fmt.Sprintf("Query_HierarchicalStandardCS_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, stdHHHCS.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = stdHHHCS.Query()
				}
			})
		}

		// Standard HHH (Count-Median)
		stdCDHash := carterwegman.New2UniP2(mwc.New(42))
		stdHHHCD, err := hierarchical.New(countmedian.New, stdCDHash, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, 2.0, setup.universe, setup.gran)
		if err == nil {
			for i := 0; i < streamSize; i++ {
				stdHHHCD.Update(zipfInts[i], 1)
			}
			b.Run(fmt.Sprintf("Query_HierarchicalStandardCD_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, stdHHHCD.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = stdHHHCD.Query()
				}
			})
		}

		// Constant HHH (Count-Min)
		constCMHash := carterwegman.New2UniP2(mwc.New(42))
		constHHHCM, err := constant.New(countmin.New, constCMHash, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
		if err == nil {
			for i := 0; i < streamSize; i++ {
				constHHHCM.Update(zipfInts[i], 1)
			}
			b.Run(fmt.Sprintf("Query_HierarchicalConstantCM_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, constHHHCM.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = constHHHCM.Query()
				}
			})
		}

		// Constant HHH (Count-Sketch)
		constCSHash := carterwegman.New2UniP2(mwc.New(42))
		constHHHCS, err := constant.New(countsketch.New, constCSHash, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
		if err == nil {
			for i := 0; i < streamSize; i++ {
				constHHHCS.Update(zipfInts[i], 1)
			}
			b.Run(fmt.Sprintf("Query_HierarchicalConstantCS_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, constHHHCS.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = constHHHCS.Query()
				}
			})
		}

		// Constant HHH (Count-Median)
		constCDHash := carterwegman.New2UniP2(mwc.New(42))
		constHHHCD, err := constant.New(countmedian.New, constCDHash, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, 2.0, setup.universe, setup.gran)
		if err == nil {
			for i := 0; i < streamSize; i++ {
				constHHHCD.Update(zipfInts[i], 1)
			}
			b.Run(fmt.Sprintf("Query_HierarchicalConstantCD_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, constHHHCD.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = constHHHCD.Query()
				}
			})
		}
	}
}

func reportAccuracy(b *testing.B, tracker interface{}, zipfInts []int64, zipfStrings []string, streamSize int, phi float64) {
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
	thresholdError := (phi - 0.001) * float64(b.N) // We use eps=0.001 for flat benchmarks (matching setups)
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
