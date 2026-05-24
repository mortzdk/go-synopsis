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
	"github.com/mortzdk/go-synopsis/pkg/sketch/countmedian"
	"github.com/mortzdk/go-synopsis/pkg/sketch/countmin"
	"github.com/mortzdk/go-synopsis/pkg/uhash/multiplyshift"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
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
		})

		// Flat Misra-Gries (String)
		mgString := misragries.New(setup.k)
		b.Run(fmt.Sprintf("Update_MisraGries_String_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, mgString.Space()), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				mgString.Update(zipfStrings[i%streamSize], 1)
			}
		})

		// Flat Lossy Counting (String)
		lcString, err := lossycounting.New(1.0 / float64(setup.k))
		if err == nil {
			b.Run(fmt.Sprintf("Update_LossyCounting_String_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, lcString.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					lcString.Update(zipfStrings[i%streamSize], 1)
				}
			})
		}

		// Flat Count-Min Heap (String)
		// Flat CM sketch error parameters: eps = 1/k
		cmhHash := multiplyshift.New2Uni(xorshift.New(42))
		cmhString, err := sketchtopk.NewCountMinHeap(setup.k, cmhHash, 2.0, 1.0/float64(setup.k), setup.del)
		if err == nil {
			b.Run(fmt.Sprintf("Update_CountMinHeap_String_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, cmhString.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					cmhString.Update(zipfStrings[i%streamSize], 1)
				}
			})
		}

		// Flat Count-Median Heap (String)
		cmdhHash := multiplyshift.New2Uni(xorshift.New(42))
		cmdhString, err := sketchtopk.NewCountMedianHeap(setup.k, cmdhHash, 3.0, 1.0/float64(setup.k), setup.del)
		if err == nil {
			b.Run(fmt.Sprintf("Update_CountMedianHeap_String_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, cmdhString.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					cmdhString.Update(zipfStrings[i%streamSize], 1)
				}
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
		})

		// Adapted Misra-Gries (Integer)
		mgIntTracker := misragries.New(setup.k)
		mgInt := heavyhitter.NewDeterministicInteger(mgIntTracker)
		b.Run(fmt.Sprintf("Update_MisraGries_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, mgInt.Space()), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				mgInt.Update(zipfInts[i%streamSize], 1)
			}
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
			})
		}

		// Adapted Count-Min Heap (Integer)
		cmhIntHash := multiplyshift.New2Uni(xorshift.New(42))
		cmhIntTracker, err := sketchtopk.NewCountMinHeap(setup.k, cmhIntHash, 2.0, 1.0/float64(setup.k), setup.del)
		if err == nil {
			cmhInt := heavyhitter.NewDeterministicInteger(cmhIntTracker)
			b.Run(fmt.Sprintf("Update_CountMinHeap_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, cmhInt.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					cmhInt.Update(zipfInts[i%streamSize], 1)
				}
			})
		}

		// Adapted Count-Median Heap (Integer)
		cmdhIntHash := multiplyshift.New2Uni(xorshift.New(42))
		cmdhIntTracker, err := sketchtopk.NewCountMedianHeap(setup.k, cmdhIntHash, 3.0, 1.0/float64(setup.k), setup.del)
		if err == nil {
			cmhInt := heavyhitter.NewDeterministicInteger(cmdhIntTracker)
			b.Run(fmt.Sprintf("Update_CountMedianHeap_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, cmhInt.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					cmhInt.Update(zipfInts[i%streamSize], 1)
				}
			})
		}

		// Randomized Group Testing (Integer)
		gtIntHash := multiplyshift.New2Uni(xorshift.New(42))
		gtInt, err := grouptesting.New(gtIntHash, 1.0/float64(setup.k), 1.0/(2.0*float64(setup.k)), setup.del)
		if err == nil {
			b.Run(fmt.Sprintf("Update_GroupTesting_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, gtInt.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					gtInt.Update(zipfInts[i%streamSize], 1)
				}
			})
		}

		// ============================================
		// Category 3: Hierarchical Range Trackers (Integer Mode)
		// ============================================

		// Standard HHH (Count-Min)
		stdCMHash := multiplyshift.New2Uni(xorshift.New(42))
		stdHHHCM, err := hierarchical.New(countmin.New, stdCMHash, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
		if err == nil {
			b.Run(fmt.Sprintf("Update_HierarchicalStandardCM_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, stdHHHCM.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					stdHHHCM.Update(zipfInts[i%streamSize], 1)
				}
			})
		}

		// Standard HHH (Count-Median)
		stdCDHash := multiplyshift.New2Uni(xorshift.New(42))
		stdHHHCD, err := hierarchical.New(countmedian.New, stdCDHash, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
		if err == nil {
			b.Run(fmt.Sprintf("Update_HierarchicalStandardCD_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, stdHHHCD.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					stdHHHCD.Update(zipfInts[i%streamSize], 1)
				}
			})
		}

		// Constant HHH (Count-Min)
		constCMHash := multiplyshift.New2Uni(xorshift.New(42))
		constHHHCM, err := constant.New(countmin.New, constCMHash, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
		if err == nil {
			b.Run(fmt.Sprintf("Update_HierarchicalConstantCM_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, constHHHCM.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					constHHHCM.Update(zipfInts[i%streamSize], 1)
				}
			})
		}

		// Constant HHH (Count-Median)
		constCDHash := multiplyshift.New2Uni(xorshift.New(42))
		constHHHCD, err := constant.New(countmedian.New, constCDHash, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
		if err == nil {
			b.Run(fmt.Sprintf("Update_HierarchicalConstantCD_Integer_k_%d_phi_%s_eps_%s_del_%s_space_%d", setup.k, setup.phiStr, setup.epsStr, setup.delStr, constHHHCD.Space()), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					constHHHCD.Update(zipfInts[i%streamSize], 1)
				}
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
		cmhHash := multiplyshift.New2Uni(xorshift.New(42))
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

		// CountMedianHeap String
		cmdhHash := multiplyshift.New2Uni(xorshift.New(42))
		cmdhString, err := sketchtopk.NewCountMedianHeap(setup.k, cmdhHash, 3.0, 1.0/float64(setup.k), setup.del)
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
		cmhIntHash := multiplyshift.New2Uni(xorshift.New(42))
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

		// CountMedianHeap Integer
		cmdhIntHash := multiplyshift.New2Uni(xorshift.New(42))
		cmdhIntTracker, err := sketchtopk.NewCountMedianHeap(setup.k, cmdhIntHash, 3.0, 1.0/float64(setup.k), setup.del)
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
		gtIntHash := multiplyshift.New2Uni(xorshift.New(42))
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

		// Standard HHH (Count-Min)
		stdCMHash := multiplyshift.New2Uni(xorshift.New(42))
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

		// Standard HHH (Count-Median)
		stdCDHash := multiplyshift.New2Uni(xorshift.New(42))
		stdHHHCD, err := hierarchical.New(countmedian.New, stdCDHash, queue.NewFIFO[int64], queue.NewFIFO[*hierarchical.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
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
		constCMHash := multiplyshift.New2Uni(xorshift.New(42))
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

		// Constant HHH (Count-Median)
		constCDHash := multiplyshift.New2Uni(xorshift.New(42))
		constHHHCD, err := constant.New(countmedian.New, constCDHash, queue.NewFIFO[int64], queue.NewFIFO[*constant.Query], setup.phi, setup.eps, setup.del, 3.0, setup.universe, setup.gran)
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
