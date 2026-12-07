//
// compare.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package main

import (
	"fmt"
	"math"
	"os"
	"sort"
	"text/tabwriter"
)

// benchSample holds the repeated measurements for one benchmark name within
// a single log file (multiple samples arise from `go test -count=N`).
type benchSample struct {
	nsOp     []float64
	bytesOp  []uint64
	allocsOp []uint64
}

func (s *benchSample) add(r BenchmarkResult) {
	s.nsOp = append(s.nsOp, r.NsOp)
	s.bytesOp = append(s.bytesOp, r.BytesOp)
	s.allocsOp = append(s.allocsOp, r.AllocsOp)
}

func meanFloat(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	var sum float64
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs))
}

func meanUint(xs []uint64) float64 {
	if len(xs) == 0 {
		return 0
	}
	var sum uint64
	for _, x := range xs {
		sum += x
	}
	return float64(sum) / float64(len(xs))
}

// stdErrOfMean returns the standard error of the mean (sample stddev /
// sqrt(n)), or 0 if there are fewer than 2 samples (no variance estimate
// possible).
func stdErrOfMean(xs []float64) float64 {
	n := len(xs)
	if n < 2 {
		return 0
	}
	m := meanFloat(xs)
	var sumSq float64
	for _, x := range xs {
		d := x - m
		sumSq += d * d
	}
	variance := sumSq / float64(n-1)
	return math.Sqrt(variance / float64(n))
}

func groupByName(results []BenchmarkResult) map[string]*benchSample {
	m := make(map[string]*benchSample)
	for _, r := range results {
		s, ok := m[r.Name]
		if !ok {
			s = &benchSample{}
			m[r.Name] = s
		}
		s.add(r)
	}
	return m
}

type compareRow struct {
	name         string
	oldN, newN   int
	oldMean      float64
	newMean      float64
	deltaPct     float64
	oldBytesMean float64
	newBytesMean float64
	oldAllocMean float64
	newAllocMean float64
	significant  bool
	hasVariance  bool
}

// runCompare parses two go test -bench log files (produced live or via
// `-file`-style capture, optionally with `-count=N` for repeated samples)
// and reports, per benchmark name present in both, the %% change in ns/op
// plus a simple significance check: comparing the gap between the two
// means against their combined standard error (a z-score-style check, not
// a full Mann-Whitney/t-distribution test like golang.org/x/perf/benchstat
// uses - deliberately simple and dependency-free, but it is clearly labeled
// as such below rather than presented as more rigorous than it is).
func runCompare(oldPath, newPath string, thresholdPct float64) error {
	oldLines, err := readLinesFromFile(oldPath)
	if err != nil {
		return fmt.Errorf("reading -old %s: %w", oldPath, err)
	}
	newLines, err := readLinesFromFile(newPath)
	if err != nil {
		return fmt.Errorf("reading -new %s: %w", newPath, err)
	}

	var oldSuite, newSuite BenchmarkSuite
	oldResults := parseBenchmarks(oldLines, &oldSuite)
	newResults := parseBenchmarks(newLines, &newSuite)

	if len(oldResults) == 0 {
		return fmt.Errorf("no benchmark lines parsed from -old %s", oldPath)
	}
	if len(newResults) == 0 {
		return fmt.Errorf("no benchmark lines parsed from -new %s", newPath)
	}

	oldGroups := groupByName(oldResults)
	newGroups := groupByName(newResults)

	var rows []compareRow
	var onlyOld, onlyNew []string

	for name, os_ := range oldGroups {
		ns, ok := newGroups[name]
		if !ok {
			onlyOld = append(onlyOld, name)
			continue
		}

		oldMean := meanFloat(os_.nsOp)
		newMean := meanFloat(ns.nsOp)
		deltaPct := 0.0
		if oldMean != 0 {
			deltaPct = (newMean - oldMean) / oldMean * 100
		}

		oldSE := stdErrOfMean(os_.nsOp)
		newSE := stdErrOfMean(ns.nsOp)
		hasVariance := len(os_.nsOp) >= 2 && len(ns.nsOp) >= 2
		significant := false
		if hasVariance {
			combinedSE := math.Sqrt(oldSE*oldSE + newSE*newSE)
			if combinedSE > 0 {
				z := math.Abs(newMean-oldMean) / combinedSE
				significant = z >= 2.0 // ~95% two-sided under a normal approximation
			}
		}

		rows = append(rows, compareRow{
			name:         name,
			oldN:         len(os_.nsOp),
			newN:         len(ns.nsOp),
			oldMean:      oldMean,
			newMean:      newMean,
			deltaPct:     deltaPct,
			oldBytesMean: meanUint(os_.bytesOp),
			newBytesMean: meanUint(ns.bytesOp),
			oldAllocMean: meanUint(os_.allocsOp),
			newAllocMean: meanUint(ns.allocsOp),
			significant:  significant,
			hasVariance:  hasVariance,
		})
	}
	for name := range newGroups {
		if _, ok := oldGroups[name]; !ok {
			onlyNew = append(onlyNew, name)
		}
	}

	sort.Slice(rows, func(i, j int) bool {
		return math.Abs(rows[i].deltaPct) > math.Abs(rows[j].deltaPct)
	})

	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintf(w, "benchmark\told ns/op\tnew ns/op\tdelta\tB/op (old->new)\tallocs/op (old->new)\tnote\n")

	changedCount := 0
	for _, r := range rows {
		marker := ""
		note := ""
		switch {
		case !r.hasVariance:
			note = "single sample, no significance check"
		case r.significant:
			note = "significant (|z| >= 2)"
		default:
			note = "within noise"
		}
		if math.Abs(r.deltaPct) >= thresholdPct {
			changedCount++
			if r.deltaPct > 0 {
				marker = "+"
			}
		}
		fmt.Fprintf(w, "%s\t%.1f\t%.1f\t%s%.1f%%\t%.0f -> %.0f\t%.1f -> %.1f\t%s\n",
			r.name, r.oldMean, r.newMean, marker, r.deltaPct,
			r.oldBytesMean, r.newBytesMean, r.oldAllocMean, r.newAllocMean, note)
	}
	w.Flush()

	fmt.Printf("\n%d benchmark(s) matched in both files, %d exceed the %.1f%% threshold.\n",
		len(rows), changedCount, thresholdPct)

	if len(onlyOld) > 0 {
		sort.Strings(onlyOld)
		fmt.Printf("\n%d benchmark(s) only in -old (removed in -new):\n", len(onlyOld))
		for _, n := range onlyOld {
			fmt.Printf("  - %s\n", n)
		}
	}
	if len(onlyNew) > 0 {
		sort.Strings(onlyNew)
		fmt.Printf("\n%d benchmark(s) only in -new (added since -old):\n", len(onlyNew))
		for _, n := range onlyNew {
			fmt.Printf("  - %s\n", n)
		}
	}

	return nil
}
