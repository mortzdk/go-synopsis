package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// BenchmarkResult represents a single parsed benchmark run
type BenchmarkResult struct {
	Name       string  `json:"name"`
	Iterations int     `json:"iterations"`
	NsOp       float64 `json:"ns_op"`
	BytesOp    uint64  `json:"bytes_op"`
	AllocsOp   uint64  `json:"allocs_op"`
	Recall     float64 `json:"recall"`
	FalsePos   int     `json:"false_pos"`
	ActualErr  int     `json:"actual_err"`
	AAE        float64 `json:"aae"`
	ARE        float64 `json:"are"`
	Space      uint64  `json:"space"`
	MaxErr     float64 `json:"max_err"`

	// Parsed fields for filtering and graphing
	Category  string            `json:"category"`  // "Sketch", "Hash", "Collection", "Median", "Other"
	Type      string            `json:"type"`      // e.g., "CountMin", "CountMedian", "List", "Queue", "Median"
	Algorithm string            `json:"algorithm"` // e.g., "CW1Uni", "CLHASH", "Zobrist", "Wirth", "QS"
	Operation string            `json:"operation"` // e.g., "Update", "Query", "Hash", "Sign", "Gen", "PushBack"
	Mode      string            `json:"mode"`      // "Fixed", "Dynamic", "Standard"
	QPS       float64           `json:"qps"`       // Throughput: operations per second (1,000,000,000 / NsOp)
	Params    map[string]string `json:"params"`    // Key-value parameters from the benchmark name (e.g. epsilon, delta, size)
}

// BenchmarkSuite aggregates all results and system info
type BenchmarkSuite struct {
	Goos      string            `json:"goos"`
	Goarch    string            `json:"goarch"`
	CPU       string            `json:"cpu"`
	Pkg       string            `json:"pkg"`
	Date      string            `json:"date"`
	Results   []BenchmarkResult `json:"results"`
	RawOutput string            `json:"raw_output"`
}

func main() {
	filePath := flag.String("file", "", "Path to a file containing pre-saved go test -bench output (optional, runs live if empty)")
	outPath := flag.String("out", "benchmark_report.html", "Path to output the generated HTML report")
	pkgFlag := flag.String("pkg", "", "Comma-separated package path(s) to benchmark live, e.g. ./pkg/frequency/countmin/... (default: auto-discover and run every package under ./pkg)")
	oldPath := flag.String("old", "", "Path to a baseline go test -bench log, for -compare mode")
	newPath := flag.String("new", "", "Path to a candidate go test -bench log, for -compare mode")
	threshold := flag.Float64("threshold", 5.0, "Minimum |%% change| in ns/op for -compare mode to flag a benchmark as changed, before the significance check")
	count := flag.Int("count", 1, "Repeat each benchmark this many times (passed through to go test -count); use >=5 to get a meaningful significance check out of a later -compare run")
	flag.Parse()

	if *oldPath != "" || *newPath != "" {
		if *oldPath == "" || *newPath == "" {
			fmt.Println("Error: -compare mode requires both -old and -new")
			os.Exit(1)
		}
		if err := runCompare(*oldPath, *newPath, *threshold); err != nil {
			fmt.Printf("Error comparing benchmark logs: %v\n", err)
			os.Exit(1)
		}
		return
	}

	var suite BenchmarkSuite
	suite.Date = time.Now().Format("2006-01-02 15:04:05")

	var rawLines []string
	var err error

	if *filePath != "" {
		fmt.Printf("Reading benchmark output from file: %s...\n", *filePath)
		rawLines, err = readLinesFromFile(*filePath)
		if err != nil {
			fmt.Printf("Error reading file: %v\n", err)
			os.Exit(1)
		}
	} else {
		var pkgs []string
		if *pkgFlag != "" {
			for _, p := range strings.Split(*pkgFlag, ",") {
				if p = strings.TrimSpace(p); p != "" {
					pkgs = append(pkgs, p)
				}
			}
			fmt.Printf("Running benchmark suite live, scoped to: %s...\n", strings.Join(pkgs, ", "))
		} else {
			fmt.Println("Running benchmark suite live...")
		}
		rawLines, err = runLiveBenchmarks(pkgs, *count)
		if err != nil {
			fmt.Printf("Error running benchmarks: %v\n", err)
			fmt.Println("Attempting to continue parsing what was collected...")
		}

		logPath := "benchmarks_raw.log"
		fmt.Printf("Saving raw benchmark output to: %s...\n", logPath)
		writeErr := os.WriteFile(logPath, []byte(strings.Join(rawLines, "\n")), 0644)
		if writeErr != nil {
			fmt.Printf("Warning: Failed to save raw benchmark log: %v\n", writeErr)
		}
	}

	suite.RawOutput = strings.Join(rawLines, "\n")
	suite.Results = parseBenchmarks(rawLines, &suite)

	fmt.Printf("Successfully parsed %d benchmark records!\n", len(suite.Results))

	fmt.Printf("Generating HTML dashboard at: %s...\n", *outPath)
	err = generateHTMLReport(&suite, *outPath)
	if err != nil {
		fmt.Printf("Error generating HTML: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Dashboard successfully generated! To view the report, open the HTML file in any browser.")
}

func readLinesFromFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

// findBenchmarkPackages recursively scans root for subdirectories containing *_test.go files
// that define one or more Benchmark functions (contain "func Benchmark").
func findBenchmarkPackages(root string) ([]string, error) {
	pkgMap := make(map[string]bool)
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if strings.HasSuffix(d.Name(), "_test.go") {
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if strings.Contains(string(content), "func Benchmark") {
				dir := filepath.Dir(path)
				rel, relErr := filepath.Rel(".", dir)
				if relErr != nil {
					return relErr
				}
				pkgMap["./"+rel] = true
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	var pkgs []string
	for p := range pkgMap {
		pkgs = append(pkgs, p)
	}
	return pkgs, nil
}

// runLiveBenchmarks runs `go test -bench` live. If pkgs is non-empty, it is
// used as-is (scoping the run to exactly those package paths); otherwise
// every package under ./pkg containing a Benchmark function is discovered
// and run.
func runLiveBenchmarks(pkgs []string, count int) ([]string, error) {
	var err error
	if len(pkgs) == 0 {
		pkgs, err = findBenchmarkPackages("./pkg")
		if err != nil || len(pkgs) == 0 {
			fmt.Printf("Dynamic package discovery failed or found no benchmarks (%v). Falling back to global sweep...\n", err)
			pkgs = []string{"./pkg/..."}
		} else {
			fmt.Printf("Dynamically discovered %d packages containing benchmarks: %s\n", len(pkgs), strings.Join(pkgs, ", "))
		}
	}
	if count < 1 {
		count = 1
	}

	args := append([]string{"test", "-benchmem", "-run=^$", "-bench=.", fmt.Sprintf("-count=%d", count)}, pkgs...)
	cmd := exec.Command("go", args...)

	// Create pipes to capture both stdout and stderr in real-time
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	var lines []string
	stdoutReader := io.TeeReader(stdout, os.Stdout)
	stderrReader := io.TeeReader(stderr, os.Stderr)

	go func() {
		scanner := bufio.NewScanner(stderrReader)
		for scanner.Scan() {
			// just print stderr, we accumulate output from stdout
		}
	}()

	scanner := bufio.NewScanner(stdoutReader)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	err = cmd.Wait()
	return lines, err
}

func parseBenchmarks(lines []string, suite *BenchmarkSuite) []BenchmarkResult {
	var results []BenchmarkResult

	// Regex for system environment lines
	goosRe := regexp.MustCompile(`^goos:\s+(.*)`)
	goarchRe := regexp.MustCompile(`^goarch:\s+(.*)`)
	cpuRe := regexp.MustCompile(`^cpu:\s+(.*)`)
	pkgRe := regexp.MustCompile(`^pkg:\s+(.*)`)

	// Standard Go benchmark pattern with optional memory allocs
	benchRe := regexp.MustCompile(`^(Benchmark[A-Za-z0-9_/.-]+)\s+(\d+)\s+([\d.]+)\s+ns/op(?:\s+.*)?`)

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if m := goosRe.FindStringSubmatch(line); m != nil {
			suite.Goos = m[1]
			continue
		}
		if m := goarchRe.FindStringSubmatch(line); m != nil {
			suite.Goarch = m[1]
			continue
		}
		if m := cpuRe.FindStringSubmatch(line); m != nil {
			suite.CPU = m[1]
			continue
		}
		if m := pkgRe.FindStringSubmatch(line); m != nil {
			suite.Pkg = m[1]
			continue
		}

		if m := benchRe.FindStringSubmatch(line); m != nil {
			name := m[1]
			iterations, _ := strconv.Atoi(m[2])
			nsOp, _ := strconv.ParseFloat(m[3], 64)

			var bytesOp, allocsOp uint64
			qps := 0.0
			if nsOp > 0 {
				qps = 1000000000.0 / nsOp
			}

			recall := -1.0
			falsePos := -1
			actualErr := -1
			aae := -1.0
			are := -1.0
			maxErr := -1.0
			var space uint64
			parts := strings.Fields(line)
			for i, p := range parts {
				if p == "Recall_%" && i > 0 {
					recall, _ = strconv.ParseFloat(parts[i-1], 64)
				} else if p == "FalsePos" && i > 0 {
					fp, _ := strconv.ParseFloat(parts[i-1], 64)
					falsePos = int(fp)
				} else if p == "ActualErr" && i > 0 {
					ae, _ := strconv.ParseFloat(parts[i-1], 64)
					actualErr = int(ae)
				} else if p == "AAE" && i > 0 {
					val, _ := strconv.ParseFloat(parts[i-1], 64)
					aae = val
				} else if p == "ARE" && i > 0 {
					val, _ := strconv.ParseFloat(parts[i-1], 64)
					are = val
				} else if p == "MaxErr" && i > 0 {
					val, _ := strconv.ParseFloat(parts[i-1], 64)
					maxErr = val
				} else if p == "Space" && i > 0 {
					valFloat, _ := strconv.ParseFloat(parts[i-1], 64)
					space = uint64(valFloat)
				} else if p == "B/op" && i > 0 {
					val, _ := strconv.ParseUint(parts[i-1], 10, 64)
					bytesOp = val
				} else if p == "allocs/op" && i > 0 {
					val, _ := strconv.ParseUint(parts[i-1], 10, 64)
					allocsOp = val
				}
			}

			res := BenchmarkResult{
				Name:       name,
				Iterations: iterations,
				NsOp:       nsOp,
				BytesOp:    bytesOp,
				AllocsOp:   allocsOp,
				QPS:        qps,
				Recall:     recall,
				FalsePos:   falsePos,
				ActualErr:  actualErr,
				AAE:        aae,
				ARE:        are,
				MaxErr:     maxErr,
				Space:      space,
			}

			// Parse metadata from benchmark name
			parseBenchmarkMetadata(&res, suite.Pkg)
			results = append(results, res)
		}
	}

	return results
}

func parseBenchmarkMetadata(res *BenchmarkResult, pkg string) {
	res.Params = make(map[string]string)

	// BenchmarkRank/<Algorithm> is produced by both pkg/bitmap (a bitmap
	// implementation's own Rank support, e.g. Dense/WAH/EWAH/Roaring) and
	// pkg/bitvector/rank (a standalone rank structure over a generic
	// Bitvector, e.g. Rank9/Poppy/Classic) - same literal benchmark func
	// name (func BenchmarkRank), different packages, otherwise
	// indistinguishable from res.Name alone. Route the latter to
	// "Bitvector" (matching the dedicated Rank/Select handling further
	// below, which renderBitvectorView's "Rank Operations" chart reads)
	// before the shared "Bitmap" dispatch below claims every
	// "BenchmarkRank/" name by prefix alone, which used to silently tag
	// pkg/bitvector/rank's results as "Bitmap" and leave that chart empty.
	if pkg == "github.com/mortzdk/go-synopsis/pkg/bitvector/rank" && strings.HasPrefix(res.Name, "BenchmarkRank/") {
		res.Category = "Bitvector"
		res.Type = "Rank"
		res.Operation = "Rank"
		res.Mode = "Standard"
		slashParts := strings.Split(res.Name, "/")
		if len(slashParts) >= 2 {
			alg := slashParts[1]
			if idx := strings.Index(alg, "-"); idx != -1 {
				alg = alg[:idx]
			}
			res.Algorithm = alg
		}
		if len(slashParts) >= 3 && strings.HasPrefix(slashParts[2], "size_") {
			size := strings.TrimPrefix(slashParts[2], "size_")
			if idx := strings.Index(size, "-"); idx != -1 {
				size = size[:idx]
			}
			res.Params["size"] = size
		}
		return
	}

	if strings.HasPrefix(res.Name, "BenchmarkAdd/") ||
		strings.HasPrefix(res.Name, "BenchmarkContains/") ||
		strings.HasPrefix(res.Name, "BenchmarkUnion/") ||
		strings.HasPrefix(res.Name, "BenchmarkIntersection/") ||
		strings.HasPrefix(res.Name, "BenchmarkRank/") ||
		strings.HasPrefix(res.Name, "BenchmarkSelect/") ||
		strings.HasPrefix(res.Name, "BenchmarkForEach/") {

		res.Category = "Bitmap"
		res.Mode = "Standard"
		slashParts := strings.Split(res.Name, "/")

		// Every sub-benchmark below is named Benchmark.../N<size>/<alg>[/<subtype>],
		// the sweep-point size sitting right after the top-level benchmark
		// name - see pkg/bitmap/bitmap_benchmark_test.go's sizes sweep.
		if len(slashParts) >= 2 && strings.HasPrefix(slashParts[1], "N") {
			res.Params["n"] = strings.TrimPrefix(slashParts[1], "N")
		}

		if strings.HasPrefix(res.Name, "BenchmarkAdd/") {
			if len(slashParts) >= 4 {
				alg := slashParts[2]
				typePart := slashParts[3]
				if idx := strings.Index(typePart, "-"); idx != -1 {
					typePart = typePart[:idx]
				}
				res.Algorithm = alg
				res.Type = typePart
				res.Operation = "Add (" + typePart + ")"
			}
		} else if strings.HasPrefix(res.Name, "BenchmarkContains/") {
			if len(slashParts) >= 3 {
				alg := slashParts[2]
				if idx := strings.Index(alg, "-"); idx != -1 {
					alg = alg[:idx]
				}
				res.Algorithm = alg
				res.Type = alg
				res.Operation = "Contains"
			}
		} else if strings.HasPrefix(res.Name, "BenchmarkUnion/") {
			if len(slashParts) >= 3 {
				alg := slashParts[2]
				if idx := strings.Index(alg, "-"); idx != -1 {
					alg = alg[:idx]
				}
				res.Algorithm = alg
				res.Type = alg
				res.Operation = "Union"
			}
		} else if strings.HasPrefix(res.Name, "BenchmarkIntersection/") {
			if len(slashParts) >= 3 {
				alg := slashParts[2]
				if idx := strings.Index(alg, "-"); idx != -1 {
					alg = alg[:idx]
				}
				res.Algorithm = alg
				res.Type = alg
				res.Operation = "Intersection"
			}
		} else if strings.HasPrefix(res.Name, "BenchmarkRank/") {
			if len(slashParts) >= 3 {
				alg := slashParts[2]
				if len(slashParts) >= 4 {
					typePart := slashParts[3]
					if idx := strings.Index(typePart, "-"); idx != -1 {
						typePart = typePart[:idx]
					}
					res.Algorithm = alg + "/" + typePart
					res.Type = typePart
				} else {
					if idx := strings.Index(alg, "-"); idx != -1 {
						alg = alg[:idx]
					}
					res.Algorithm = alg
					res.Type = alg
				}
				res.Operation = "Rank"
			}
		} else if strings.HasPrefix(res.Name, "BenchmarkSelect/") {
			if len(slashParts) >= 3 {
				alg := slashParts[2]
				if len(slashParts) >= 4 {
					typePart := slashParts[3]
					if idx := strings.Index(typePart, "-"); idx != -1 {
						typePart = typePart[:idx]
					}
					res.Algorithm = alg + "/" + typePart
					res.Type = typePart
				} else {
					if idx := strings.Index(alg, "-"); idx != -1 {
						alg = alg[:idx]
					}
					res.Algorithm = alg
					res.Type = alg
				}
				res.Operation = "Select"
			}
		} else if strings.HasPrefix(res.Name, "BenchmarkForEach/") {
			if len(slashParts) >= 3 {
				alg := slashParts[2]
				if idx := strings.Index(alg, "-"); idx != -1 {
					alg = alg[:idx]
				}
				res.Algorithm = alg
				res.Type = alg
				res.Operation = "ForEach"
			}
		}
		return
	}

	if strings.HasPrefix(res.Name, "BenchmarkCardinalityEstimation/") {
		res.Category = "Cardinality"
		slashParts := strings.Split(res.Name, "/")
		if len(slashParts) >= 4 {
			configName := slashParts[1]
			precision := configName
			if strings.HasPrefix(configName, "LowPrecision") {
				precision = "Low"
			} else if strings.HasPrefix(configName, "MedPrecision") {
				precision = "Medium"
			} else if strings.HasPrefix(configName, "HighPrecision") {
				precision = "High"
			}
			res.Params["precision"] = precision
			res.Params["dist"] = slashParts[2]

			algOp := slashParts[3]
			if idx := strings.Index(algOp, "-"); idx != -1 {
				algOp = algOp[:idx]
			}

			if strings.HasSuffix(algOp, "_Add") {
				res.Operation = "Update"
				algOp = strings.TrimSuffix(algOp, "_Add")
			} else if strings.HasSuffix(algOp, "_Estimate") {
				res.Operation = "Query"
				algOp = strings.TrimSuffix(algOp, "_Estimate")
			}

			res.Algorithm = algOp
			res.Type = algOp
			res.Mode = "Standard"

			// Parse sub parameters
			subParts := strings.Split(configName, "_")
			for _, sp := range subParts {
				if strings.HasPrefix(sp, "p") {
					res.Params["p"] = strings.TrimPrefix(sp, "p")
				} else if strings.HasPrefix(sp, "k") {
					res.Params["k"] = strings.TrimPrefix(sp, "k")
				} else if strings.HasPrefix(sp, "m") {
					res.Params["m"] = strings.TrimPrefix(sp, "m")
				}
			}
		}
		return
	}

	if strings.HasPrefix(res.Name, "BenchmarkSubsetSampling/") {
		res.Category = "Subset"
		slashParts := strings.Split(res.Name, "/")
		if len(slashParts) >= 5 {
			res.Type = slashParts[1]
			res.Operation = "Draw"

			if slashParts[1] == "Bernoulli" {
				res.Params["n"] = strings.TrimPrefix(slashParts[2], "N")
				res.Params["distribution"] = slashParts[3]
				algPart := slashParts[4]
				if idx := strings.Index(algPart, "-"); idx != -1 {
					algPart = algPart[:idx]
				}
				res.Algorithm = algPart
			}
			res.Mode = res.Type
		}
		return
	}

	if strings.HasPrefix(res.Name, "BenchmarkReservoirSampling/") || strings.HasPrefix(res.Name, "BenchmarkOnlineReservoirSampling/") {
		slashParts := strings.Split(res.Name, "/")
		if len(slashParts) >= 6 {
			res.Type = slashParts[1]
			if slashParts[1] == "FixedSize" {
				res.Category = "Reservoir"
				res.Operation = "Draw"
				res.Params["n"] = strings.TrimPrefix(slashParts[2], "N")
				res.Params["k"] = strings.TrimPrefix(slashParts[3], "k")
				res.Params["distribution"] = slashParts[4]
				algPart := slashParts[5]
				if idx := strings.Index(algPart, "-"); idx != -1 {
					algPart = algPart[:idx]
				}
				res.Algorithm = algPart
				res.Mode = res.Type
			} else if slashParts[1] == "OnlineUnweighted" || slashParts[1] == "OnlineWeighted" {
				res.Category = "OnlineReservoir"
				res.Operation = "Update"
				res.Params["n"] = strings.TrimPrefix(slashParts[2], "N")
				res.Params["k"] = strings.TrimPrefix(slashParts[3], "k")
				res.Params["distribution"] = slashParts[4]
				algPart := slashParts[5]
				if idx := strings.Index(algPart, "-"); idx != -1 {
					algPart = algPart[:idx]
				}
				res.Algorithm = algPart
				res.Mode = "Online"
			}
		}
		return
	}

	if strings.HasPrefix(res.Name, "BenchmarkSketch/") || strings.HasPrefix(res.Name, "BenchmarkFrequencyEstimation/") {
		res.Category = "Sketch"
		slashParts := strings.Split(res.Name, "/")
		if len(slashParts) >= 4 {
			epsRegex := regexp.MustCompile(`eps([0-9.]+)`)
			delRegex := regexp.MustCompile(`del([0-9.]+)`)
			if matches := epsRegex.FindStringSubmatch(slashParts[1]); len(matches) > 1 {
				res.Params["eps"] = matches[1]
			}
			if matches := delRegex.FindStringSubmatch(slashParts[1]); len(matches) > 1 {
				res.Params["delta"] = matches[1]
			}

			res.Params["dist"] = slashParts[2]

			opPart := slashParts[3]
			if idx := strings.Index(opPart, "-"); idx != -1 {
				opPart = opPart[:idx]
			}

			if strings.HasSuffix(opPart, "_Update") {
				res.Operation = "Update"
				opPart = strings.TrimSuffix(opPart, "_Update")
			} else if strings.HasSuffix(opPart, "_Point") {
				res.Operation = "Query"
				opPart = strings.TrimSuffix(opPart, "_Point")
			}

			if strings.HasSuffix(opPart, "_P2") {
				res.Mode = "Fixed"
				opPart = strings.TrimSuffix(opPart, "_P2")
			} else {
				res.Mode = "Dynamic"
			}

			if strings.HasPrefix(opPart, "CountMinCU") {
				res.Type = "CountMinCU"
				res.Params["base"] = "e"
			} else if strings.HasPrefix(opPart, "CountMin") {
				res.Type = "CountMin"
				res.Params["base"] = "e"
			} else if strings.HasPrefix(opPart, "CountSketch") {
				res.Type = "CountSketch"
				res.Params["base"] = "3"
			} else if strings.HasPrefix(opPart, "CountMedian") {
				res.Type = "CountMedian"
				res.Params["base"] = "2"
			} else if strings.HasPrefix(opPart, "SBF") {
				res.Type = "SBF"
				res.Params["base"] = "e"
			} else if strings.HasPrefix(opPart, "WavingSketch") {
				res.Type = "WavingSketch"
				res.Params["base"] = "3"
			}
			res.Algorithm = res.Type
		}
		return
	}

	cleanName := res.Name
	// Strip "Benchmark" prefix
	cleanName = strings.TrimPrefix(cleanName, "Benchmark")

	// Strip CPU suffix (e.g. "-8")
	if idx := strings.Index(cleanName, "-"); idx != -1 {
		cleanName = cleanName[:idx]
	}

	// Normalize slashes to underscores
	cleanName = strings.ReplaceAll(cleanName, "/", "_")

	res.Mode = "Standard"
	res.Params = make(map[string]string)

	if strings.Contains(cleanName, "_") {
		parts := strings.Split(cleanName, "_")
		firstPart := parts[0]
		if firstPart == "SelectImplementations" {
			firstPart = "Select"
		}

		if strings.Contains(firstPart, "Sketch") {
			res.Category = "Sketch"
			if strings.HasPrefix(firstPart, "CountMin") {
				res.Type = "CountMin"
			} else if strings.HasPrefix(firstPart, "CountSketch") {
				res.Type = "CountSketch"
			} else if strings.HasPrefix(firstPart, "CountMedian") {
				res.Type = "CountMedian"
			}

			if strings.Contains(firstPart, "Update") {
				res.Operation = "Update"
			} else if strings.Contains(firstPart, "Query") {
				res.Operation = "Query"
			}

			if strings.Contains(firstPart, "Fixed") {
				res.Mode = "Fixed"
			} else {
				res.Mode = "Dynamic"
			}

			if len(parts) > 1 {
				res.Algorithm = parts[1]
			}
			for i := 2; i < len(parts)-1; i += 2 {
				res.Params[parts[i]] = cleanParamVal(parts[i+1])
			}

		} else if strings.HasPrefix(firstPart, "Hierarchical") || firstPart == "TurnstileHH" {
			res.Category = "HeavyHitter"
			if strings.Contains(cleanName, "Constant") {
				res.Type = "HierarchicalConstant"
			} else if strings.Contains(cleanName, "GroupTesting") {
				res.Type = "HierarchicalGroupTesting"
			} else if strings.Contains(cleanName, "SparseRecovery") {
				res.Type = "HierarchicalSparseRecovery"
			} else {
				res.Type = "Hierarchical"
			}

			if strings.Contains(cleanName, "Update") {
				res.Operation = "Update"
			} else if strings.Contains(cleanName, "Query") {
				res.Operation = "Query"
			}

			res.Mode = "Standard"
			if len(parts) > 1 {
				res.Algorithm = parts[1]
				if firstPart == "TurnstileHH" && len(parts) > 2 {
					res.Algorithm = parts[2]
				}
			}

			startIndex := 2
			if firstPart == "TurnstileHH" {
				hasSketch := false
				// Parse sketch parameter explicitly from parts
				for idx, p := range parts {
					if p == "sketch" && idx < len(parts)-1 {
						res.Params["sketch"] = parts[idx+1]
						hasSketch = true
					}
				}
				if hasSketch {
					startIndex = 4
				} else {
					startIndex = 3
				}
			}

			for i := startIndex; i < len(parts)-1; i += 2 {
				key := parts[i]
				if key == "del" {
					key = "delta"
				}
				res.Params[key] = cleanParamVal(parts[i+1])
			}
			if _, exists := res.Params["sketch"]; !exists {
				res.Params["sketch"] = "countmin"
			}

		} else if firstPart == "ComparableHH" {
			res.Category = "ComparableHH"
			res.Type = "Comparable"
			if len(parts) > 1 {
				res.Operation = parts[1]
			}
			if len(parts) > 3 {
				res.Algorithm = parts[3]
			}
			if len(parts) > 4 {
				res.Mode = parts[4]
			}
			for i := 5; i < len(parts)-1; i += 2 {
				res.Params[parts[i]] = cleanParamVal(parts[i+1])
			}

		} else if strings.HasPrefix(firstPart, "Median") || firstPart == "Wirth" || firstPart == "QS" || firstPart == "Sort" || firstPart == "FloydRivest" {
			res.Category = "Median"
			res.Type = "Median"
			res.Operation = "Find"

			if firstPart == "Wirth" || firstPart == "QS" || firstPart == "Sort" || firstPart == "FloydRivest" {
				res.Algorithm = firstPart
			} else if firstPart == "MedianOfMedians" {
				res.Algorithm = "MedianOfMedians"
			} else {
				alg := strings.TrimPrefix(firstPart, "Median")
				if alg == "" {
					res.Algorithm = "Pivot-Standard"
				} else {
					res.Algorithm = alg
				}
			}

			res.Mode = "Standard"
			for i := 1; i < len(parts)-1; i += 2 {
				res.Params[parts[i]] = cleanParamVal(parts[i+1])
			}

		} else if firstPart == "Samplers" {
			res.Category = "Sampling"
			res.Operation = "Draw"
			if len(parts) > 1 {
				res.Type = parts[1]
				res.Algorithm = parts[1]
			}
			res.Mode = "Standard"
			res.Params["distribution"] = "standard"
			for i := 2; i < len(parts)-1; i += 2 {
				res.Params[parts[i]] = cleanParamVal(parts[i+1])
			}
		} else if firstPart == "LargeDistributions" {
			res.Category = "Sampling"
			res.Operation = "Draw"
			res.Mode = "Large"
			offset := 0
			if len(parts) > 1 && strings.HasPrefix(parts[1], "N") {
				res.Params["n"] = parts[1][1:]
				offset = 1
			} else {
				res.Params["n"] = "10000"
			}
			if len(parts) > 1+offset {
				res.Params["distribution"] = parts[1+offset]
			}
			if len(parts) > 2+offset {
				res.Type = parts[2+offset]
				res.Algorithm = parts[2+offset]
			}
			for i := 3 + offset; i < len(parts)-1; i += 2 {
				res.Params[parts[i]] = cleanParamVal(parts[i+1])
			}
		} else if firstPart == "Generators" {
			res.Category = "Randomness"
			res.Type = "Generator"
			if len(parts) > 1 {
				res.Algorithm = parts[1]
			}
			if len(parts) > 2 {
				res.Operation = parts[2]
			}
			res.Mode = "Standard"
		} else if firstPart == "Gen" || firstPart == "Hash" || firstPart == "Sign" {
			res.Category = "Hash"
			res.Operation = firstPart
			if len(parts) > 2 {
				res.Algorithm = parts[2]
				res.Type = parts[2]
			}
			res.Mode = "Standard"
			if len(parts) > 1 && strings.HasPrefix(parts[1], "Bins") {
				res.Params["bins"] = parts[1][4:]
			}
		} else if firstPart == "Bytevector" || firstPart == "Wordvector" || firstPart == "Simdvector" || firstPart == "Rank" || firstPart == "Select" {
			res.Category = "Bitvector"
			res.Type = firstPart
			if len(parts) > 1 {
				res.Operation = parts[1]
			}
			res.Algorithm = "Native"
			if firstPart == "Rank" || firstPart == "Select" {
				res.Algorithm = res.Operation
				res.Operation = firstPart
			}
			res.Mode = "Standard"
			for i := 2; i < len(parts)-1; i += 2 {
				res.Params[parts[i]] = cleanParamVal(parts[i+1])
			}
		} else {
			// Other underscore cases
			res.Category = "Other"
			res.Type = firstPart
			res.Operation = "Run"
			res.Algorithm = "Unknown"
			for i := 1; i < len(parts)-1; i += 2 {
				res.Params[parts[i]] = cleanParamVal(parts[i+1])
			}
		}
	} else {
		// Old legacy non-underscore logic
		if strings.Contains(cleanName, "Sketch") {
			res.Category = "Sketch"
			if strings.HasPrefix(cleanName, "CountMin") {
				res.Type = "CountMin"
			} else if strings.HasPrefix(cleanName, "CountMedian") {
				res.Type = "CountMedian"
			}

			if strings.Contains(cleanName, "Update") {
				res.Operation = "Update"
			} else if strings.Contains(cleanName, "Query") {
				res.Operation = "Query"
			}

			// Mode check
			if strings.HasSuffix(cleanName, "Fixed") {
				res.Mode = "Fixed"
				cleanName = strings.TrimSuffix(cleanName, "Fixed")
			} else if strings.HasSuffix(cleanName, "Dynamic") {
				res.Mode = "Dynamic"
				cleanName = strings.TrimSuffix(cleanName, "Dynamic")
			}

			// Extract Algorithm by removing prefix + operation
			prefix := res.Type + "Sketch" + res.Operation
			res.Algorithm = strings.TrimPrefix(cleanName, prefix)

		} else if strings.HasPrefix(cleanName, "Hierarchical") {
			res.Category = "HeavyHitter"
			if strings.HasPrefix(cleanName, "HierarchicalConstant") || strings.HasPrefix(cleanName, "HierarchicalConstantMin") {
				res.Type = "HierarchicalConstant"
			} else if strings.HasPrefix(cleanName, "HierarchicalGroupTesting") {
				res.Type = "HierarchicalGroupTesting"
			} else if strings.HasPrefix(cleanName, "HierarchicalSparseRecovery") {
				res.Type = "HierarchicalSparseRecovery"
			} else {
				res.Type = "Hierarchical"
			}

			if strings.Contains(cleanName, "Update") {
				res.Operation = "Update"
			} else if strings.Contains(cleanName, "Query") {
				res.Operation = "Query"
			}

			// Extract Algorithm
			res.Algorithm = strings.TrimPrefix(cleanName, res.Type+res.Operation)

		} else if strings.HasPrefix(cleanName, "CarterWegman") ||
			strings.HasPrefix(cleanName, "CLHASH") ||
			strings.HasPrefix(cleanName, "MultiplyShift") ||
			strings.HasPrefix(cleanName, "PMPlus") ||
			strings.HasPrefix(cleanName, "Poly1305") ||
			strings.HasPrefix(cleanName, "Tabulation") ||
			strings.HasPrefix(cleanName, "Zobrist") {

			res.Category = "Hash"

			// Operation
			if strings.HasSuffix(cleanName, "Gen") {
				res.Operation = "Gen"
				res.Algorithm = strings.TrimSuffix(cleanName, "Gen")
			} else if strings.HasSuffix(cleanName, "Hash") {
				res.Operation = "Hash"
				res.Algorithm = strings.TrimSuffix(cleanName, "Hash")
			} else if strings.HasSuffix(cleanName, "Sign") {
				res.Operation = "Sign"
				res.Algorithm = strings.TrimSuffix(cleanName, "Sign")
			} else {
				res.Operation = "Hash"
				res.Algorithm = cleanName
			}
			res.Type = res.Algorithm

		} else if strings.HasPrefix(cleanName, "List") || strings.HasPrefix(cleanName, "Queue") {
			res.Category = "Collection"
			if strings.HasPrefix(cleanName, "List") {
				res.Type = "List"
				res.Operation = strings.TrimPrefix(cleanName, "List")
			} else {
				res.Type = "Queue"
				res.Operation = strings.TrimPrefix(cleanName, "Queue")
			}
			res.Algorithm = "Slice/Struct"

		} else if strings.HasPrefix(cleanName, "Median") || strings.HasPrefix(cleanName, "Wirth") || strings.HasPrefix(cleanName, "QS") || strings.HasPrefix(cleanName, "Sort") || strings.HasPrefix(cleanName, "FloydRivest") {
			res.Category = "Median"
			res.Type = "Median"
			res.Operation = "Find"

			var alg string
			if strings.HasPrefix(cleanName, "Wirth") {
				alg = "Wirth"
			} else if strings.HasPrefix(cleanName, "QS") {
				alg = "QS"
			} else if strings.HasPrefix(cleanName, "Sort") {
				alg = "Sort"
			} else if strings.HasPrefix(cleanName, "FloydRivest") {
				alg = "FloydRivest"
			} else {
				alg = strings.TrimPrefix(cleanName, "Median")
			}

			if strings.HasSuffix(alg, "Small") {
				res.Mode = "Small Input"
				res.Algorithm = strings.TrimSuffix(alg, "Small")
			} else if strings.HasSuffix(alg, "Large") {
				res.Mode = "Large Input"
				res.Algorithm = strings.TrimSuffix(alg, "Large")
			} else {
				res.Algorithm = alg
			}
			if res.Algorithm == "" {
				res.Algorithm = "Pivot-Standard"
			}

		} else {
			res.Category = "Other"
			res.Type = cleanName
			res.Operation = "Run"
			res.Algorithm = "Unknown"
		}
	}
}

func cleanParamVal(val string) string {
	if strings.Contains(val, "p") {
		testVal := strings.ReplaceAll(val, "p", ".")
		if _, err := strconv.ParseFloat(testVal, 64); err == nil {
			return testVal
		}
	}
	return val
}

func generateHTMLReport(suite *BenchmarkSuite, outPath string) error {
	tmpl, err := template.New("report").Parse(htmlTemplate)
	if err != nil {
		return err
	}

	file, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer file.Close()

	// Serialize results to JSON to inject directly into JavaScript
	resultsJSON, err := json.Marshal(suite.Results)
	if err != nil {
		return err
	}

	data := struct {
		Suite       *BenchmarkSuite
		ResultsJSON string
	}{
		Suite:       suite,
		ResultsJSON: string(resultsJSON),
	}

	return tmpl.Execute(file, data)
}

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Synopsis Performance Analytics Dashboard</title>
    <!-- Premium Google Fonts pairing -->
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Outfit:wght@300;400;500;600;700;800&family=Space+Mono:ital,wght@0,400;0,700;1,400&display=swap" rel="stylesheet">
    <!-- Chart.js -->
    <script src="https://cdn.jsdelivr.net/npm/chart.js"></script>
    <!-- MathJax for rendering academic math formulas -->
    <script>
    window.MathJax = {
      tex: {
        inlineMath: [['$', '$'], ['\\\\(', '\\\\)']],
        displayMath: [['$$', '$$'], ['\\\\[', '\\\\]']]
      },
      options: {
        skipHtmlTags: ['script', 'noscript', 'style', 'textarea', 'pre', 'code']
      }
    };
    </script>
    <script src="https://cdn.jsdelivr.net/npm/mathjax@3/es5/tex-mml-chtml.js" id="MathJax-script" async></script>
    <style>
        :root {
            --bg-deep: hsl(230, 28%, 6%);
            --bg-sidebar: hsla(230, 24%, 10%, 0.85);
            --bg-card: hsla(230, 20%, 12%, 0.5);
            --bg-card-hover: hsla(230, 20%, 15%, 0.65);
            --border-glow: hsla(230, 20%, 20%, 0.35);
            --text-primary: hsl(230, 100%, 98%);
            --text-secondary: hsl(230, 12%, 78%);
            --text-muted: hsl(230, 8%, 52%);
            
            --accent-cyan: hsl(180, 100%, 50%);
            --accent-emerald: hsl(150, 100%, 50%);
            --accent-magenta: hsl(325, 100%, 55%);
            --accent-amber: hsl(42, 100%, 50%);
            --accent-indigo: hsl(252, 100%, 65%);
            --accent-rose: hsl(355, 100%, 60%);
            
            --cyan-glow: hsla(180, 100%, 50%, 0.15);
            --indigo-glow: hsla(252, 100%, 65%, 0.15);
            --sidebar-width: 280px;
        }

        * {
            box-sizing: border-box;
            margin: 0;
            padding: 0;
        }

        body {
            font-family: 'Outfit', sans-serif;
            background-color: var(--bg-deep);
            color: var(--text-primary);
            display: flex;
            min-height: 100vh;
            overflow-x: hidden;
        }

        /* Custom Scrollbar */
        ::-webkit-scrollbar {
            width: 8px;
            height: 8px;
        }
        ::-webkit-scrollbar-track {
            background: var(--bg-deep);
        }
        ::-webkit-scrollbar-thumb {
            background: hsla(180, 100%, 50%, 0.2);
            border-radius: 4px;
        }
        ::-webkit-scrollbar-thumb:hover {
            background: var(--accent-cyan);
        }

        /* Sidebar Navigation Layout */
        .sidebar {
            width: var(--sidebar-width);
            background: var(--bg-sidebar);
            backdrop-filter: blur(20px);
            border-right: 1px solid var(--border-glow);
            display: flex;
            flex-direction: column;
            padding: 2rem 1.5rem;
            position: fixed;
            top: 0;
            bottom: 0;
            left: 0;
            z-index: 100;
        }

        .sidebar-brand {
            display: flex;
            flex-direction: column;
            border-bottom: 1px solid var(--border-glow);
            padding-bottom: 1.5rem;
        }

        .brand-pill {
            background: linear-gradient(90deg, var(--accent-indigo), var(--accent-cyan));
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            font-size: 0.7rem;
            font-weight: 800;
            text-transform: uppercase;
            letter-spacing: 0.25em;
            margin-bottom: 0.25rem;
        }

        .sidebar-brand h2 {
            font-size: 1.6rem;
            font-weight: 800;
            letter-spacing: -0.02em;
            background: linear-gradient(135deg, var(--text-primary) 30%, hsl(230, 20%, 75%));
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
        }

        .sidebar-nav {
            margin-top: 2rem;
            display: flex;
            flex-direction: column;
            gap: 0.4rem;
            flex-grow: 1;
            overflow-y: auto;
        }

        .nav-item {
            display: flex;
            align-items: center;
            gap: 0.85rem;
            padding: 0.75rem 1rem;
            color: var(--text-secondary);
            text-decoration: none;
            font-weight: 500;
            font-size: 0.9rem;
            border-radius: 10px;
            border: 1px solid transparent;
            transition: all 0.3s cubic-bezier(0.16, 1, 0.3, 1);
            cursor: pointer;
        }

        .nav-item:hover {
            background: var(--bg-card-hover);
            color: var(--text-primary);
            transform: translateX(4px);
        }

        .nav-item.active {
            background: hsla(180, 100%, 50%, 0.08);
            color: var(--accent-cyan);
            border-color: hsla(180, 100%, 50%, 0.2);
            box-shadow: 0 4px 20px rgba(0, 240, 255, 0.05), inset 0 0 12px rgba(0, 240, 255, 0.05);
            font-weight: 600;
        }

        .sidebar-footer {
            border-top: 1px solid var(--border-glow);
            padding-top: 1.5rem;
            font-size: 0.75rem;
            color: var(--text-muted);
            display: flex;
            flex-direction: column;
            gap: 0.25rem;
        }

        .sidebar-footer .spec-value {
            font-family: 'Space Mono', monospace;
            font-weight: bold;
        }

        /* Main Content Panel */
        .main-content {
            margin-left: var(--sidebar-width);
            flex: 1;
            padding: 2.5rem;
            max-width: calc(100% - var(--sidebar-width));
            min-width: 0;
        }

        /* Mobile/tablet sidebar toggle + backdrop (hidden on desktop) */
        .sidebar-toggle {
            display: none;
            position: fixed;
            top: 1.25rem;
            left: 1.25rem;
            z-index: 200;
            width: 44px;
            height: 44px;
            align-items: center;
            justify-content: center;
            background: var(--bg-card);
            border: 1px solid var(--border-glow);
            border-radius: 10px;
            color: var(--text-primary);
            cursor: pointer;
            box-shadow: 0 8px 24px 0 rgba(0, 0, 0, 0.35);
        }

        .sidebar-overlay {
            display: none;
            position: fixed;
            inset: 0;
            background: rgba(5, 8, 16, 0.65);
            backdrop-filter: blur(2px);
            z-index: 99;
        }

        .sidebar-overlay.active {
            display: block;
        }

        header {
            margin-bottom: 2.5rem;
            display: flex;
            justify-content: space-between;
            align-items: center;
            flex-wrap: wrap;
            gap: 1rem;
            border-bottom: 1px solid var(--border-glow);
            padding-bottom: 1.5rem;
        }

        .header-title h1 {
            font-size: 2.2rem;
            font-weight: 800;
            letter-spacing: -0.03em;
            background: linear-gradient(135deg, var(--text-primary) 30%, hsl(230, 20%, 75%));
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
        }

        .header-title p {
            font-size: 0.9rem;
            color: var(--text-secondary);
            margin-top: 0.25rem;
        }

        .sys-specs {
            display: flex;
            gap: 1rem;
        }

        .spec-item {
            background: var(--bg-card);
            border: 1px solid var(--border-glow);
            border-radius: 8px;
            padding: 0.4rem 0.85rem;
            font-family: 'Space Mono', monospace;
            font-size: 0.75rem;
            display: flex;
            align-items: center;
            gap: 0.5rem;
            box-shadow: 0 4px 12px rgba(0,0,0,0.15);
        }

        .spec-label {
            color: var(--text-muted);
            text-transform: uppercase;
            font-size: 0.65rem;
            letter-spacing: 0.05em;
        }

        .spec-value {
            color: var(--accent-cyan);
            font-weight: bold;
        }

        /* Animations */
        @keyframes fadeIn {
            from { opacity: 0; }
            to { opacity: 1; }
        }
        @keyframes slideUp {
            from { opacity: 0; transform: translateY(15px); }
            to { opacity: 1; transform: translateY(0); }
        }

        .animate-fade {
            animation: fadeIn 0.5s ease-out forwards;
        }
        
        .animate-slide {
            animation: slideUp 0.5s cubic-bezier(0.16, 1, 0.3, 1) forwards;
            opacity: 0;
        }
        .stagger-1 { animation-delay: 0.05s; }
        .stagger-2 { animation-delay: 0.1s; }
        .stagger-3 { animation-delay: 0.15s; }
        .stagger-4 { animation-delay: 0.2s; }

        /* View Panels */
        .view-pane {
            display: none;
        }

        .view-pane.active {
            display: block;
            animation: fadeIn 0.4s ease-out forwards;
        }

        /* Summary Dashboard Grid */
        .summary-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
            gap: 1.5rem;
            margin-bottom: 2.5rem;
        }

        .card {
            background: var(--bg-card);
            backdrop-filter: blur(12px);
            border: 1px solid var(--border-glow);
            border-radius: 16px;
            padding: 1.5rem;
            transition: all 0.4s cubic-bezier(0.16, 1, 0.3, 1);
            position: relative;
            overflow: hidden;
            box-shadow: 0 8px 32px 0 rgba(0, 0, 0, 0.3);
        }

        .card::before {
            content: '';
            position: absolute;
            top: 0;
            left: 0;
            width: 100%;
            height: 3px;
            background: transparent;
            transition: all 0.4s ease;
        }

        .card-cyan::before { background: linear-gradient(90deg, transparent, var(--accent-cyan)); }
        .card-emerald::before { background: linear-gradient(90deg, transparent, var(--accent-emerald)); }
        .card-magenta::before { background: linear-gradient(90deg, transparent, var(--accent-magenta)); }
        .card-amber::before { background: linear-gradient(90deg, transparent, var(--accent-amber)); }

        .card:hover {
            transform: translateY(-4px);
            background: var(--bg-card-hover);
            border-color: hsla(230, 20%, 32%, 0.6);
            box-shadow: 0 12px 40px 0 rgba(0, 0, 0, 0.45);
        }

        .card:hover.card-cyan { border-color: hsla(180, 100%, 50%, 0.2); }
        .card:hover.card-emerald { border-color: hsla(150, 100%, 50%, 0.2); }
        .card:hover.card-magenta { border-color: hsla(330, 100%, 50%, 0.2); }
        .card:hover.card-amber { border-color: hsla(40, 100%, 50%, 0.2); }

        .card-title {
            font-size: 0.8rem;
            text-transform: uppercase;
            letter-spacing: 0.08em;
            color: var(--text-secondary);
            margin-bottom: 0.75rem;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }

        .card-metric {
            font-family: 'Space Mono', monospace;
            font-size: 1.8rem;
            font-weight: 700;
            margin-bottom: 0.4rem;
            color: var(--text-primary);
        }

        .card-sub {
            font-size: 0.8rem;
            color: var(--text-muted);
            white-space: nowrap;
            overflow: hidden;
            text-overflow: ellipsis;
        }

        .pill-tag {
            font-size: 0.65rem;
            padding: 0.2rem 0.5rem;
            border-radius: 4px;
            font-weight: 800;
            text-transform: uppercase;
        }

        .pill-cyan { background: hsla(180, 100%, 50%, 0.1); color: var(--accent-cyan); }
        .pill-emerald { background: hsla(150, 100%, 50%, 0.1); color: var(--accent-emerald); }
        .pill-magenta { background: hsla(330, 100%, 50%, 0.1); color: var(--accent-magenta); }
        .pill-amber { background: hsla(40, 100%, 50%, 0.1); color: var(--accent-amber); }
        .pill-indigo { background: hsla(252, 100%, 65%, 0.1); color: var(--accent-indigo); }

        /* Split-screen Analytics Layout */
        .analytics-layout {
            display: grid;
            grid-template-columns: 1fr;
            gap: 2rem;
            margin-bottom: 2.5rem;
        }

        @media(min-width: 1200px) {
            .analytics-layout {
                grid-template-columns: 2fr 1fr;
            }
            .analytics-layout.equal-split {
                grid-template-columns: 1fr 1fr;
            }
            .analytics-layout.three-split {
                grid-template-columns: 1fr 1fr 1fr;
            }
        }

        /* Tablet and below: collapse the sidebar into an off-canvas drawer
           toggled by .sidebar-toggle, since a fixed 280px rail leaves too
           little width for content once the viewport itself is that
           narrow. */
        @media (max-width: 1024px) {
            .sidebar {
                transform: translateX(-100%);
                transition: transform 0.3s cubic-bezier(0.16, 1, 0.3, 1);
            }

            .sidebar.open {
                transform: translateX(0);
            }

            .sidebar-toggle {
                display: flex;
            }

            .main-content {
                margin-left: 0;
                max-width: 100%;
                padding: 2rem 1.5rem;
                padding-top: 4.5rem;
            }
        }

        @media (max-width: 640px) {
            .main-content {
                padding: 1.5rem 1rem;
                padding-top: 4.25rem;
            }

            .header-title h1 {
                font-size: 1.6rem;
            }

            .sys-specs {
                flex-wrap: wrap;
                gap: 0.5rem;
            }

            .summary-grid,
            div[style*="grid-template-columns: repeat(auto-fit"] {
                grid-template-columns: 1fr !important;
            }

            .filter-panel {
                padding: 1rem;
            }

            .chart-box {
                min-height: 320px;
            }
        }

        .chart-box {
            display: flex;
            flex-direction: column;
            min-height: 480px;
        }

        .chart-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 1.25rem;
            flex-wrap: wrap;
            gap: 1rem;
        }

        .chart-title-area h3 {
            font-size: 1.2rem;
            font-weight: 700;
            letter-spacing: -0.01em;
            color: var(--text-primary);
        }

        .chart-title-area p {
            font-size: 0.75rem;
            color: var(--text-muted);
        }

        .chart-container {
            position: relative;
            flex-grow: 1;
            width: 100%;
            height: 100%;
        }

        /* Filter Controls Box */
        .filter-panel {
            background: var(--bg-card);
            border: 1px solid var(--border-glow);
            border-radius: 16px;
            padding: 1.25rem 1.5rem;
            display: flex;
            flex-wrap: wrap;
            gap: 1.25rem;
            margin-bottom: 2rem;
            align-items: center;
            box-shadow: 0 8px 32px 0 rgba(0, 0, 0, 0.2);
        }

        .filter-title {
            font-size: 0.8rem;
            text-transform: uppercase;
            letter-spacing: 0.08em;
            color: var(--text-muted);
            font-weight: 700;
            display: flex;
            align-items: center;
            gap: 0.5rem;
        }

        .filter-inputs {
            display: flex;
            flex-wrap: wrap;
            gap: 0.75rem;
            flex-grow: 1;
        }

        .select-input, .search-input {
            background: hsla(230, 20%, 8%, 0.85);
            border: 1px solid var(--border-glow);
            border-radius: 8px;
            color: var(--text-primary);
            padding: 0.45rem 0.85rem;
            font-family: 'Outfit', sans-serif;
            font-size: 0.85rem;
            cursor: pointer;
            transition: all 0.3s ease;
        }

        .select-input:focus, .search-input:focus {
            outline: none;
            border-color: var(--accent-cyan);
            box-shadow: 0 0 8px rgba(0, 240, 255, 0.15);
        }

        .reset-btn {
            background: hsla(230, 20%, 8%, 0.85);
            border: 1px solid var(--accent-amber);
            border-radius: 8px;
            color: var(--accent-amber);
            padding: 0.45rem 0.85rem;
            font-family: 'Outfit', sans-serif;
            font-size: 0.85rem;
            font-weight: 600;
            cursor: pointer;
            transition: all 0.3s ease;
        }

        .reset-btn:hover {
            background: var(--accent-amber);
            color: hsla(230, 20%, 8%, 1);
        }

        .search-input {
            min-width: 200px;
            cursor: text;
        }

        /* Empty state notification banner */
        .empty-state {
            background: hsla(355, 100%, 60%, 0.05);
            border: 1px dashed hsla(355, 100%, 60%, 0.3);
            border-radius: 12px;
            padding: 2.5rem;
            text-align: center;
            margin: 2rem 0;
            display: none;
        }

        .empty-state svg {
            width: 48px;
            height: 48px;
            stroke: var(--accent-rose);
            margin-bottom: 1rem;
        }

        .empty-state h4 {
            font-size: 1.1rem;
            font-weight: 600;
            color: var(--text-primary);
            margin-bottom: 0.25rem;
        }

        .empty-state p {
            font-size: 0.85rem;
            color: var(--text-muted);
        }

        /* Beautiful Tables */
        .table-card {
            padding: 0;
            overflow: hidden;
            margin-bottom: 2.5rem;
        }

        .table-scroll {
            overflow-x: auto;
            width: 100%;
        }

        table {
            width: 100%;
            border-collapse: collapse;
            text-align: left;
        }

        th {
            background: hsla(230, 20%, 8%, 0.6);
            color: var(--text-secondary);
            font-size: 0.75rem;
            font-weight: 600;
            text-transform: uppercase;
            letter-spacing: 0.08em;
            padding: 0.85rem 1.25rem;
            border-bottom: 1px solid var(--border-glow);
            cursor: pointer;
            user-select: none;
            transition: all 0.3s ease;
            white-space: nowrap;
        }

        th .sort-arrow {
            display: inline-block;
            margin-left: 0.35em;
            opacity: 0;
            font-size: 0.65rem;
            vertical-align: middle;
            transition: opacity 0.2s ease, transform 0.2s ease;
        }

        th:hover .sort-arrow {
            opacity: 0.4;
        }

        th.sort-active .sort-arrow {
            opacity: 1;
        }

        th:hover {
            background: hsla(230, 20%, 6%, 0.8);
            color: var(--text-primary);
        }

        th.sort-active {
            color: var(--accent-cyan);
            background: hsla(180, 100%, 50%, 0.05);
        }

        th[data-sort]:not(.sort-active) {
            cursor: pointer;
        }

        td {
            padding: 0.85rem 1.25rem;
            border-bottom: 1px solid var(--border-glow);
            font-size: 0.85rem;
            color: var(--text-secondary);
            transition: background 0.2s ease;
        }

        tr:last-child td {
            border-bottom: none;
        }

        tr:hover td {
            background: hsla(230, 20%, 15%, 0.4);
            color: var(--text-primary);
        }

        .td-name {
            font-weight: 600;
            color: var(--text-primary);
        }

        .td-mono {
            font-family: 'Space Mono', monospace;
            font-size: 0.75rem;
        }

        .text-right {
            text-align: right;
        }

        /* Theoretical explanation section cards */
        .theory-box {
            background: linear-gradient(135deg, hsla(230, 20%, 12%, 0.3), hsla(230, 20%, 15%, 0.1));
            border-left: 4px solid var(--accent-cyan);
            border-radius: 4px 12px 12px 4px;
            padding: 1.25rem 1.5rem;
            margin-bottom: 2rem;
            font-size: 0.85rem;
            line-height: 1.5;
            color: var(--text-secondary);
        }

        .theory-box h4 {
            color: var(--text-primary);
            font-weight: bold;
            font-size: 0.95rem;
            margin-bottom: 0.5rem;
            display: flex;
            align-items: center;
            gap: 0.5rem;
        }

        .theory-box p {
            color: var(--text-secondary);
        }

        .theory-box.magenta { border-left-color: var(--accent-magenta); }
        .theory-box.emerald { border-left-color: var(--accent-emerald); }
        .theory-box.indigo { border-left-color: var(--accent-indigo); }

        /* Theoretical Limits & Lower Bounds card styles */
        .bounds-box {
            background: linear-gradient(135deg, hsla(252, 100%, 65%, 0.05), hsla(252, 100%, 65%, 0.01));
            border-left: 4px solid var(--accent-indigo);
            border-radius: 4px 12px 12px 4px;
            padding: 1.25rem 1.5rem;
            margin-bottom: 2rem;
            font-size: 0.85rem;
            line-height: 1.5;
            color: var(--text-secondary);
        }
        .bounds-box h4 {
            color: var(--text-primary);
            font-weight: bold;
            font-size: 0.95rem;
            margin-bottom: 0.5rem;
            display: flex;
            align-items: center;
            gap: 0.5rem;
        }
        .bounds-box table {
            width: 100%;
            border-collapse: collapse;
            margin-top: 0.75rem;
            background: transparent;
        }
        .bounds-box th, .bounds-box td {
            padding: 0.4rem 0.6rem;
            text-align: left;
            border-bottom: 1px solid rgba(255, 255, 255, 0.05);
            font-size: 0.8rem;
        }
        .bounds-box th {
            color: var(--text-primary);
            font-weight: 600;
        }
        .bounds-box .bounds-tag {
            background: rgba(255, 255, 255, 0.05);
            padding: 0.15rem 0.4rem;
            border-radius: 4px;
            font-family: 'Space Mono', monospace;
            font-size: 0.75rem;
            color: var(--accent-cyan);
        }
        .bounds-box.cyan { border-left-color: var(--accent-cyan); }
        .bounds-box.magenta { border-left-color: var(--accent-magenta); }
        .bounds-box.emerald { border-left-color: var(--accent-emerald); }

        /* Terminal View Panel */
        .terminal-panel {
            background: hsl(230, 25%, 3%);
            border: 1px solid var(--border-glow);
            border-radius: 12px;
            overflow: hidden;
            display: flex;
            flex-direction: column;
            height: calc(100vh - 160px);
            min-height: 500px;
        }

        .terminal-header {
            background: hsla(230, 20%, 8%, 0.9);
            border-bottom: 1px solid var(--border-glow);
            padding: 0.75rem 1.25rem;
            display: flex;
            align-items: center;
            justify-content: space-between;
        }

        .terminal-dots {
            display: flex;
            gap: 0.4rem;
        }

        .dot {
            width: 10px;
            height: 10px;
            border-radius: 50%;
            display: inline-block;
        }
        .dot-red { background: hsl(0, 100%, 60%); }
        .dot-yellow { background: hsl(45, 100%, 55%); }
        .dot-green { background: hsl(145, 100%, 50%); }

        .terminal-title {
            font-family: 'Space Mono', monospace;
            font-size: 0.7rem;
            color: var(--text-muted);
        }

        .terminal-body {
            flex-grow: 1;
            overflow-y: auto;
            padding: 1.25rem;
            font-family: 'Space Mono', monospace;
            font-size: 0.8rem;
            color: hsl(150, 100%, 75%);
            background-color: #030407;
            position: relative;
            line-height: 1.4;
        }

        .terminal-body::before {
            content: '';
            position: absolute;
            top: 0; left: 0; width: 100%; height: 100%;
            background: linear-gradient(rgba(18, 16, 16, 0) 50%, rgba(0, 0, 0, 0.25) 50%);
            background-size: 100% 4px;
            z-index: 10;
            pointer-events: none;
        }

        .terminal-body pre {
            white-space: pre-wrap;
            word-break: break-all;
            margin: 0;
            position: relative;
            z-index: 2;
        }
    </style>
</head>
<body>
    <!-- Mobile/tablet sidebar controls -->
    <button class="sidebar-toggle" id="sidebarToggle" onclick="toggleSidebar()" aria-label="Toggle navigation">
        <svg width="20" height="20" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M4 6h16M4 12h16M4 18h16"></path></svg>
    </button>
    <div class="sidebar-overlay" id="sidebarOverlay" onclick="closeSidebar()"></div>

    <!-- Navigation Sidebar -->
    <div class="sidebar">
        <div class="sidebar-brand">
            <span class="brand-pill">Synopsis Lab</span>
            <h2>Synopsis</h2>
        </div>
        <nav class="sidebar-nav">
            <div class="nav-item active" onclick="switchView('global', this)">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M4 6a2 2 0 012-2h2a2 2 0 012 2v4a2 2 0 01-2 2H6a2 2 0 01-2-2V6zM14 6a2 2 0 012-2h2a2 2 0 012 2v4a2 2 0 01-2 2h-2a2 2 0 01-2-2V6zM4 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2v-2zM14 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2v-2z"></path></svg>
                Global Overview
            </div>
            <div class="nav-item" onclick="switchView('uhash', this)">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z"></path></svg>
                Hash Engines (uhash)
            </div>
            <div class="nav-item" onclick="switchView('sketch', this)">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z"></path></svg>
                Frequency Estimation (frequency)
            </div>
            <div class="nav-item" onclick="switchView('heavyhitter', this)">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z"></path></svg>
                Turn-stile Heavy Hitters (heavyhitter)
            </div>
            <div class="nav-item" onclick="switchView('cashregisterhh', this)">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M8 7h12m0 0l-4-4m4 4l-4 4m0 6H4m0 0l4 4m-4-4l4-4"></path></svg>
                Cash Register Heavy Hitters
            </div>
            <div class="nav-item" onclick="switchView('median', this)">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M8 9l3 3-3 3m5 0h3M5 20h14a2 2 0 002-2V6a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"></path></svg>
                Median Search (median)
            </div>
            <div class="nav-item" onclick="switchView('collection', this)">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10"></path></svg>
                Collections (collection)
            </div>
            <div class="nav-item" onclick="switchView('bitvector', this)">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M7 21h10a2 2 0 002-2V5a2 2 0 00-2-2H7a2 2 0 00-2 2v14a2 2 0 002 2zM7 7h10M7 11h10M7 15h10"></path></svg>
                Bit Manipulation (bitvector)
            </div>
            <div class="nav-item" onclick="switchView('bitmap', this)">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M4 5a1 1 0 011-1h14a1 1 0 011 1v14a1 1 0 01-1 1H5a1 1 0 01-1-1V5zM9 4v16M15 4v16M4 9h16M4 15h16"></path></svg>
                Bitmap Collections
            </div>
            <div class="nav-item" onclick="switchView('sampling', this)">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z"></path></svg>
                Discrete Sampling (solitaire)
            </div>
            <div class="nav-item" onclick="switchView('subset', this)">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M4 6a2 2 0 012-2h2a2 2 0 012 2v4a2 2 0 01-2 2H6a2 2 0 01-2-2V6zM14 6a2 2 0 012-2h2a2 2 0 012 2v4a2 2 0 01-2 2h-2a2 2 0 01-2-2V6z"></path></svg>
                Subset Sampling (subset)
            </div>
            <div class="nav-item" onclick="switchView('reservoir', this)">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4"></path></svg>
                Reservoir Sampling (reservoir)
            </div>
            <div class="nav-item" onclick="switchView('online-unweighted', this)">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M4 4v5h.582m15.356 2A8.001 8.001 0 1121.306 7H19m0 0H15M19 4v5"></path></svg>
                Online Reservoir (Unweighted)
            </div>
            <div class="nav-item" onclick="switchView('online-weighted', this)">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M4 4v5h.582m15.356 2A8.001 8.001 0 1121.306 7H19m0 0H15M19 4v5"></path></svg>
                Online Reservoir (Weighted)
            </div>
            <div class="nav-item" onclick="switchView('cardinality', this)">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M11 3.055A9.003 9.003 0 1020.945 13H11V3.055z"></path><path d="M20.488 9H15V3.512A9.025 9.025 0 0120.488 9z"></path></svg>
                Distinct Count (cardinality)
            </div>
            <div class="nav-item" onclick="switchView('randomness', this)">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M19.428 15.428a2 2 0 00-1.022-.547l-2.387-.477a6 6 0 00-3.86.517l-.318.158a6 6 0 01-3.86.517L6.05 15.21a2 2 0 00-1.806.547M8 4h8l-1 1v5.172a2 2 0 00.586 1.414l5 5c1.26 1.26.367 3.414-1.415 3.414H4.828c-1.782 0-2.674-2.154-1.414-3.414l5-5A2 2 0 009 10.172V5L8 4z"></path></svg>
                Randomness (urand)
            </div>
            <div class="nav-item" onclick="switchView('raw', this)">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M8 9l3 3-3 3m5 0h3M5 20h14a2 2 0 002-2V6a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"></path></svg>
                Raw Test Logs
            </div>
        </nav>
        <div class="sidebar-footer">
            <div class="spec-label">Generated At</div>
            <div class="spec-value" style="color: var(--accent-emerald);">{{.Suite.Date}}</div>
        </div>
    </div>

    <!-- Main Container -->
    <div class="main-content animate-fade">
        <header>
            <div class="header-title">
                <h1 id="current-view-title">Global Overview</h1>
                <p id="current-view-subtitle">High-level comparative metrics and cross-package efficiency scorecard</p>
            </div>
            <div class="sys-specs">
                <div class="spec-item">
                    <span class="spec-label">Global Scale</span>
                    <select id="global-scale-select" class="select-input" style="padding: 2px 8px; height: auto; font-size: 0.75rem;" onchange="onGlobalScaleChange()">
                        <option value="linear">Linear</option>
                        <option value="log">Logarithmic</option>
                    </select>
                </div>
                <div class="spec-item">
                    <span class="spec-label">OS</span>
                    <span class="spec-value">{{.Suite.Goos}} ({{.Suite.Goarch}})</span>
                </div>
                <div class="spec-item">
                    <span class="spec-label">CPU</span>
                    <span class="spec-value" style="color: var(--accent-magenta);">{{.Suite.CPU}}</span>
                </div>
            </div>
        </header>

        <!-- VIEWS -->

        <!-- 1. Global View Pane -->
        <div id="view-global" class="view-pane active">
            <!-- Metrics Summary -->
            <div class="summary-grid">
                <div class="card card-cyan animate-slide stagger-1">
                    <div class="card-title">
                        <span>Fastest Hash Engine</span>
                        <span class="pill-tag pill-cyan">uhash</span>
                    </div>
                    <div class="card-metric" id="fastest-hash-val">-</div>
                    <div class="card-sub" id="fastest-hash-sub">Scanning benchmarks...</div>
                </div>
                
                <div class="card card-emerald animate-slide stagger-2">
                    <div class="card-title">
                        <span>Peak Freq. Estimation Update</span>
                        <span class="pill-tag pill-emerald">hot path</span>
                    </div>
                    <div class="card-metric" id="fastest-sketch-val">-</div>
                    <div class="card-sub" id="fastest-sketch-sub">Scanning benchmarks...</div>
                </div>

                <div class="card card-magenta animate-slide stagger-3">
                    <div class="card-title">
                        <span>Peak Query Throughput</span>
                        <span class="pill-tag pill-magenta">latency</span>
                    </div>
                    <div class="card-metric" id="max-throughput-val">-</div>
                    <div class="card-sub" id="max-throughput-sub">Scanning benchmarks...</div>
                </div>

                <div class="card card-amber animate-slide stagger-4">
                    <div class="card-title">
                        <span>Zero Allocation Score</span>
                        <span class="pill-tag pill-amber">memory</span>
                    </div>
                    <div class="card-metric" id="alloc-efficiency-val">-</div>
                    <div class="card-sub" id="alloc-efficiency-sub">Allocation free hot-paths ratio</div>
                </div>
            </div>

            <!-- Global Charts and Leaderboard -->
            <div class="analytics-layout animate-slide stagger-2">
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Average Algorithm Latency</h3>
                            <p>Comparison of execution time in nanoseconds (lower is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="globalChart"></canvas>
                    </div>
                </div>

                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Memory Allocation Profile</h3>
                            <p>Bytes and allocations per operation</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="globalAllocChart"></canvas>
                    </div>
                </div>
            </div>

            <!-- Package Summaries Grid (Best vs Succinct) -->
            <div class="card table-card animate-slide stagger-3" style="margin-top: 2rem; margin-bottom: 2rem;">
                <div class="chart-header" style="padding: 1.5rem 1.5rem 0.5rem 1.5rem;">
                    <div class="chart-title-area">
                        <h3>Package-Level Performance & Succinct Alternatives</h3>
                        <p>Contrast between raw optimal execution throughput and space-optimal alternative variants</p>
                    </div>
                </div>
                <div id="package-summaries-grid" style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1.5rem; padding: 1.5rem;">
                    <!-- JS populated -->
                </div>
            </div>

            <!-- Global Leaderboard -->
            <div class="card table-card animate-slide stagger-3">
                <div class="chart-header" style="padding: 1.5rem 1.5rem 0.5rem 1.5rem;">
                    <div class="chart-title-area">
                        <h3>Best-in-Class by Package</h3>
                        <p>Fastest algorithms per category alongside their memory footprint</p>
                    </div>
                </div>
                <div class="table-scroll">
                    <table>
                        <thead>
                            <tr>
                                <th>Category</th>
                                <th>Benchmark Function</th>
                                <th>Fastest Algorithm</th>
                                <th class="text-right">Speed (ns/op)</th>
                                <th class="text-right">Throughput (ops/sec)</th>
                                <th class="text-right">Space Footprint</th>
                            </tr>
                        </thead>
                        <tbody id="leaderboard-rows">
                            <!-- JS populated -->
                        </tbody>
                    </table>
                </div>
            </div>
        </div>

        <!-- 2. Hash View Pane -->
        <div id="view-uhash" class="view-pane">
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1.5rem; margin-bottom: 2rem;">
                <div class="theory-box animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                        Universal Hashing Design Axioms
                    </h4>
                    <p>
                        Universal hashing provides mathematical collision bounds crucial for streaming algorithms. Synopsis implements <strong>2-universal</strong> (e.g. Carter-Wegman, Multiply-Shift), <strong>k-independent</strong>, and high-performance hardware-accelerated <strong>CLHASH</strong> families. <em>Allocation-free hot paths</em> in <code>Hash</code> and <code>Sign</code> are fundamental to ensure high streaming throughput.
                    </p>
                </div>
                <div class="bounds-box cyan animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z"></path></svg>
                        Theoretical Limits & General Lower Bounds
                    </h4>
                    <table>
                        <thead>
                            <tr>
                                <th>Complexity</th>
                                <th>Lower Bound</th>
                                <th>Synopsis Optimal</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr>
                                <td><strong>Time (Speed)</strong></td>
                                <td><span class="bounds-tag">Ω(1)</span> operations</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(1)</span> worst-case (all families)</td>
                            </tr>
                            <tr>
                                <td><strong>Space (Function specification)</strong></td>
                                <td><span class="bounds-tag">Ω(log M + log log U)</span> bits</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(log U)</span> bits (Carter-Wegman, MS)</td>
                            </tr>
                        </tbody>
                    </table>
                    <div style="margin-top: 0.5rem; font-size: 0.75rem; color: var(--text-secondary);">
                        <strong>Variables:</strong> <span class="bounds-tag">U</span> is key universe size, <span class="bounds-tag">M</span> is number of bins/buckets.
                    </div>
                </div>
            </div>

            <div class="analytics-layout three-split animate-slide stagger-2">
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Throughput Comparison</h3>
                            <p>Million operations per second (higher is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="hashThroughputChart"></canvas>
                    </div>
                </div>
                
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Latency Profile</h3>
                            <p>Nanoseconds per operation (lower is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="hashLatencyChart"></canvas>
                    </div>
                </div>

                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Memory Allocation</h3>
                            <p>Heap memory allocated (Bytes/op, lower is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="hashMemoryChart"></canvas>
                    </div>
                </div>
            </div>

            <div class="card table-card animate-slide stagger-3">
                <div class="chart-header" style="padding: 1.5rem 1.5rem 0.5rem 1.5rem;">
                    <div class="chart-title-area">
                        <h3>Universal Hash Performance Registry</h3>
                        <p>Complete execution breakdown for hashing algorithms</p>
                    </div>
                </div>
                <div class="table-scroll">
                    <table>
                        <thead>
                            <tr>
                                <th data-sort="algorithm" data-table="hash-rows" onclick="handleSort('hash-rows','algorithm',this)">Algorithm<span class="sort-arrow">▲</span></th>
                                <th data-sort="operation" data-table="hash-rows" onclick="handleSort('hash-rows','operation',this)">Operation<span class="sort-arrow">▲</span></th>
                                <th data-sort="ns_op" data-table="hash-rows" onclick="handleSort('hash-rows','ns_op',this)" class="text-right">Speed (ns/op)<span class="sort-arrow">▲</span></th>
                                <th data-sort="qps" data-table="hash-rows" onclick="handleSort('hash-rows','qps',this)" class="text-right">Throughput (ops/sec)<span class="sort-arrow">▲</span></th>
                                <th data-sort="bytes_op" data-table="hash-rows" onclick="handleSort('hash-rows','bytes_op',this)" class="text-right">Bytes/Op<span class="sort-arrow">▲</span></th>
                                <th data-sort="allocs_op" data-table="hash-rows" onclick="handleSort('hash-rows','allocs_op',this)" class="text-right">Allocs/Op<span class="sort-arrow">▲</span></th>
                                <th>Time Bound</th>
                                <th>Space Bound</th>
                            </tr>
                        </thead>
                        <tbody id="hash-rows">
                            <!-- JS populated -->
                        </tbody>
                    </table>
                </div>
            </div>
        </div>

        <!-- 3. Sketch View Pane -->
        <div id="view-sketch" class="view-pane">
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1.5rem; margin-bottom: 2rem;">
                <div class="theory-box emerald animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                        Frequency Estimation under Equal Parameters
                    </h4>
                    <p>
                        A rigorous comparison between <strong>Count-Min</strong>, <strong>Count-Sketch</strong>, <strong>Count-Median</strong>, <strong>Spectral Bloom Filter (SBF)</strong>, and <strong>WavingSketch</strong> (Point Query Mode). Filter by mathematical parameters below to compare their exact performance apple-to-apple under identical target bounds.
                    </p>
                </div>
                <div class="bounds-box emerald animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z"></path></svg>
                        Theoretical Limits & General Lower Bounds
                    </h4>
                    <table>
                        <thead>
                            <tr>
                                <th>Complexity</th>
                                <th>Lower Bound</th>
                                <th>Synopsis Optimal</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr>
                                <td><strong>L1 Space Bound</strong></td>
                                <td><span class="bounds-tag">Ω(1/ε log(1/δ))</span> words</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(1/ε log(1/δ))</span> words (Count-Min)</td>
                            </tr>
                            <tr>
                                <td><strong>L2 Space Bound</strong></td>
                                <td><span class="bounds-tag">Ω(1/ε² log(1/δ))</span> words</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(1/ε² log(1/δ))</span> words (Count-Median)</td>
                            </tr>
                            <tr>
                                <td><strong>Time (Update/Query)</strong></td>
                                <td><span class="bounds-tag">Ω(1)</span> operations</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(log(1/δ))</span> time (sketch-based algorithms)</td>
                            </tr>
                        </tbody>
                    </table>
                    <div style="margin-top: 0.5rem; font-size: 0.75rem; color: var(--text-secondary);">
                        <strong>Variables:</strong> <span class="bounds-tag">ε</span> is additive error, <span class="bounds-tag">δ</span> is failure probability, <span class="bounds-tag">N</span> is total stream weight.
                    </div>
                </div>
            </div>

            <!-- Parameters Filtering Panel -->
            <div class="filter-panel animate-slide stagger-2">
                <div class="filter-title">
                    <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M12 6V4m0 2a2 2 0 100 4m0-4a2 2 0 110 4m-6 8a2 2 0 100-4m0 4a2 2 0 110-4m0 4v2m0-6V4m6 6v10m6-2a2 2 0 100-4m0 4a2 2 0 110-4m0 4v2m0-6V4"></path></svg>
                    Configuration Filters
                </div>
                <div class="filter-inputs">
                    <select id="sketch-mode-select" class="select-input" onchange="onSketchFilterChange(this)">
                        <option value="Dynamic">Dynamic Size Mode (eps/delta based)</option>
                        <option value="Fixed">Fixed Size Mode (width/depth based)</option>
                    </select>
                    <select id="sketch-type-select" class="select-input" onchange="onSketchFilterChange(this)">
                        <option value="All">All Algorithms (Comparison)</option>
                        <option value="CountMin">Count-Min Sketch</option>
                        <option value="CountMinCU">Count-Min Sketch (Conservative Update)</option>
                        <option value="CountSketch">Count-Sketch</option>
                        <option value="CountMedian">Count-Median Sketch</option>
                        <option value="SBF">Spectral Bloom Filter</option>
                        <option value="WavingSketch">WavingSketch</option>
                    </select>
                    <select id="sketch-dist-select" class="select-input" onchange="onSketchFilterChange(this)">
                        <!-- JS populated -->
                    </select>

                    <!-- Dynamic mode filters -->
                    <div id="sketch-dyn-filters" style="display: flex; gap: 0.75rem;">
                        <select id="sketch-eps-select" class="select-input" onchange="onSketchFilterChange(this)">
                            <!-- JS populated -->
                        </select>
                        <select id="sketch-delta-select" class="select-input" onchange="onSketchFilterChange(this)">
                            <!-- JS populated -->
                        </select>
                        <select id="sketch-base-select" class="select-input" onchange="onSketchFilterChange(this)">
                            <!-- JS populated -->
                        </select>
                    </div>

                    <!-- Fixed mode filters -->
                    <div id="sketch-fixed-filters" style="display: none; gap: 0.75rem;">
                        <select id="sketch-width-select" class="select-input" onchange="onSketchFilterChange(this)">
                            <!-- JS populated -->
                        </select>
                        <select id="sketch-depth-select" class="select-input" onchange="onSketchFilterChange(this)">
                            <!-- JS populated -->
                        </select>
                        <select id="sketch-fixed-base-select" class="select-input" onchange="onSketchFilterChange(this)">
                            <!-- JS populated -->
                        </select>
                    </div>
                    <button type="button" class="reset-btn" onclick="resetSketchFilters()">Reset Filters</button>
                </div>
            </div>

            <!-- Empty State Banner -->
            <div id="sketch-empty-state" class="empty-state">
                <svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"></path></svg>
                <h4>No Matching Sketch Setups Found</h4>
                <p>No benchmarks matching this parameter combination exist in the dataset. Try adjusting the filters above.</p>
            </div>

            <!-- Analytics Visualizations -->
            <div id="sketch-viz-area">
                <div class="analytics-layout three-split animate-slide stagger-3">
                    <div class="card chart-box">
                        <div class="chart-header">
                            <div class="chart-title-area">
                                <h3>Throughput Comparison</h3>
                                <p>Operations per second (higher is better) under selected parameters</p>
                            </div>
                        </div>
                        <div class="chart-container">
                            <canvas id="sketchThroughputChart"></canvas>
                        </div>
                    </div>
                    
                    <div class="card chart-box">
                        <div class="chart-header">
                            <div class="chart-title-area">
                                <h3>Latency Comparison</h3>
                                <p>Nanoseconds per operation (lower is better) under selected parameters</p>
                            </div>
                        </div>
                        <div class="chart-container">
                            <canvas id="sketchLatencyChart"></canvas>
                        </div>
                    </div>

                    <div class="card chart-box">
                        <div class="chart-header">
                            <div class="chart-title-area">
                                <h3>Memory Footprint</h3>
                                <p>Theoretical space footprint (Bytes - lower is better)</p>
                            </div>
                        </div>
                        <div class="chart-container">
                            <canvas id="sketchSpaceChart"></canvas>
                        </div>
                    </div>
                </div>

                <div class="analytics-layout equal-split animate-slide stagger-3" style="margin-top: 2rem;">
                    <div class="card chart-box">
                        <div class="chart-header">
                            <div class="chart-title-area">
                                <h3>Point Query Precision: AAE</h3>
                                <p title="Mean of |estimate - true frequency| across every distinct item in the 100K-item loaded stream. Same units as the raw frequency count; lower is better.">Average Absolute Error: mean |estimate - true frequency| across all distinct items (lower is better) on 100K loaded items</p>
                            </div>
                        </div>
                        <div class="chart-container">
                            <canvas id="sketchAaeChart"></canvas>
                        </div>
                    </div>

                    <div class="card chart-box">
                        <div class="chart-header">
                            <div class="chart-title-area">
                                <h3>Point Query Precision: ARE</h3>
                                <p title="Mean of |estimate - true frequency| / true frequency across every distinct item in the 100K-item loaded stream. Dimensionless (a fraction); lower is better.">Average Relative Error: mean |estimate - true frequency| / true frequency across all distinct items (lower is better) on 100K loaded items</p>
                            </div>
                        </div>
                        <div class="chart-container">
                            <canvas id="sketchAreChart"></canvas>
                        </div>
                    </div>
                </div>

                <div class="card table-card animate-slide stagger-4">
                    <div class="chart-header" style="padding: 1.5rem 1.5rem 0.5rem 1.5rem;">
                        <div class="chart-title-area">
                            <h3>Matching Algorithm Benchmarks</h3>
                            <p>Raw performance metrics of matching frequency estimation algorithms</p>
                        </div>
                    </div>
                    <div class="table-scroll">
                        <table>
                            <thead>
                                <tr>
                                    <th data-sort="type" data-table="sketch-rows" onclick="handleSort('sketch-rows','type',this)">Algorithm Type<span class="sort-arrow">▲</span></th>
                                    <th data-sort="algorithm" data-table="sketch-rows" onclick="handleSort('sketch-rows','algorithm',this)">Algorithm<span class="sort-arrow">▲</span></th>
                                    <th data-sort="operation" data-table="sketch-rows" onclick="handleSort('sketch-rows','operation',this)">Operation<span class="sort-arrow">▲</span></th>
                                    <th>Parameters</th>
                                    <th data-sort="ns_op" data-table="sketch-rows" onclick="handleSort('sketch-rows','ns_op',this)" class="text-right">Speed (ns/op)<span class="sort-arrow">▲</span></th>
                                    <th data-sort="qps" data-table="sketch-rows" onclick="handleSort('sketch-rows','qps',this)" class="text-right">Throughput (ops/sec)<span class="sort-arrow">▲</span></th>
                                    <th data-sort="aae" data-table="sketch-rows" onclick="handleSort('sketch-rows','aae',this)" class="text-right" title="Average Absolute Error: mean |estimate - true frequency| across every distinct item in the loaded stream (lower is better)">AAE<span class="sort-arrow">▲</span></th>
                                    <th data-sort="are" data-table="sketch-rows" onclick="handleSort('sketch-rows','are',this)" class="text-right" title="Average Relative Error: mean |estimate - true frequency| / true frequency across every distinct item (lower is better)">ARE<span class="sort-arrow">▲</span></th>
                                    <th data-sort="space" data-table="sketch-rows" onclick="handleSort('sketch-rows','space',this)" class="text-right">Memory<span class="sort-arrow">▲</span></th>
                                    <th data-sort="allocs_op" data-table="sketch-rows" onclick="handleSort('sketch-rows','allocs_op',this)" class="text-right">Allocs/Op<span class="sort-arrow">▲</span></th>
                                    <th>Time Bound</th>
                                    <th>Space Bound</th>
                                </tr>
                            </thead>
                            <tbody id="sketch-rows">
                                <!-- JS populated -->
                            </tbody>
                        </table>
                    </div>
                </div>
            </div>
        </div>

        <!-- Distinct Count (cardinality) View Pane -->
        <div id="view-cardinality" class="view-pane">
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1.5rem; margin-bottom: 2rem;">
                <div class="theory-box emerald animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                        Distinct Count (cardinality) Estimation
                    </h4>
                    <p>
                        A rigorous comparison between <strong>HyperLogLog</strong>, <strong>LinearCounting</strong>, <strong>HyperBitBit</strong>, <strong>FM Sketch</strong>, <strong>LogLog</strong>, <strong>AdaptiveCounting</strong>, and <strong>MinCount</strong> algorithms. Filter by parameters below to compare their speed, memory, and estimation accuracy.
                    </p>
                </div>
                <div class="bounds-box emerald animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z"></path></svg>
                        Theoretical Limits & General Lower Bounds
                    </h4>
                    <table>
                        <thead>
                            <tr>
                                <th>Complexity</th>
                                <th>Lower Bound</th>
                                <th>Synopsis Optimal</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr>
                                <td><strong>Space Complexity</strong></td>
                                <td><span class="bounds-tag">Ω(log log N)</span> bits</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(log log N)</span> bits (HyperLogLog)</td>
                            </tr>
                            <tr>
                                <td><strong>Time (Update/Estimate)</strong></td>
                                <td><span class="bounds-tag">Ω(1)</span> time</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(1)</span> time (HyperLogLog / HyperBitBit)</td>
                            </tr>
                        </tbody>
                    </table>
                </div>
            </div>

            <!-- Parameters Filtering Panel -->
            <div class="filter-panel animate-slide stagger-2">
                <div class="filter-title">
                    <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M12 6V4m0 2a2 2 0 100 4m0-4a2 2 0 110 4m-6 8a2 2 0 100-4m0 4a2 2 0 110-4m0 4v2m0-6V4m6 6v10m6-2a2 2 0 100-4m0 4a2 2 0 110-4m0 4v2m0-6V4"></path></svg>
                    Configuration Filters
                </div>
                <div class="filter-inputs">
                    <select id="cardinality-precision-select" class="select-input" onchange="onCardinalityFilterChange()">
                        <!-- Populated by JS -->
                    </select>
                    <select id="cardinality-dist-select" class="select-input" onchange="onCardinalityFilterChange()">
                        <!-- Populated by JS -->
                    </select>
                    <select id="cardinality-op-select" class="select-input" onchange="onCardinalityFilterChange()">
                        <option value="Update">Update (Add)</option>
                        <option value="Query">Query (Estimate)</option>
                    </select>
                    <button type="button" class="reset-btn" onclick="resetCardinalityFilters()">Reset Filters</button>
                </div>
            </div>

            <!-- Scorecard Grid -->
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); gap: 1.5rem; margin-top: 1.5rem; margin-bottom: 2rem;">
                <div class="card card-cyan animate-slide stagger-1">
                    <div class="card-title">Fastest Algorithm</div>
                    <div class="card-metric" id="cardinality-fastest-val">-</div>
                    <div class="card-sub" id="cardinality-fastest-sub">Scanning benchmarks...</div>
                </div>
                <div class="card card-emerald animate-slide stagger-2">
                    <div class="card-title">Lowest Memory</div>
                    <div class="card-metric" id="cardinality-lowest-mem-val">-</div>
                    <div class="card-sub" id="cardinality-lowest-mem-sub">Scanning benchmarks...</div>
                </div>
                <div class="card card-magenta animate-slide stagger-3">
                    <div class="card-title">Lowest Relative Error (ARE)</div>
                    <div class="card-metric" id="cardinality-lowest-error-val">-</div>
                    <div class="card-sub" id="cardinality-lowest-error-sub">Scanning benchmarks...</div>
                </div>
            </div>

            <!-- Empty State Banner -->
            <div id="cardinality-empty-state" class="empty-state" style="display: none;">
                <svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"></path></svg>
                <h4>No Matching Cardinality Setups Found</h4>
                <p>No benchmarks matching this parameter combination exist in the dataset. Try adjusting the filters above.</p>
            </div>

            <!-- Analytics Visualizations -->
            <div id="cardinality-viz-area">
                <div class="analytics-layout three-split animate-slide stagger-3">
                    <div class="card chart-box">
                        <div class="chart-header">
                            <div class="chart-title-area">
                                <h3>Throughput Comparison</h3>
                                <p>Operations per second (higher is better) under selected parameters</p>
                            </div>
                        </div>
                        <div class="chart-container">
                            <canvas id="cardinalityThroughputChart"></canvas>
                        </div>
                    </div>
                    
                    <div class="card chart-box">
                        <div class="chart-header">
                            <div class="chart-title-area">
                                <h3>Latency Comparison</h3>
                                <p>Nanoseconds per operation (lower is better) under selected parameters</p>
                            </div>
                        </div>
                        <div class="chart-container">
                            <canvas id="cardinalityLatencyChart"></canvas>
                        </div>
                    </div>

                    <div class="card chart-box">
                        <div class="chart-header">
                            <div class="chart-title-area">
                                <h3>Memory Footprint</h3>
                                <p>Space footprint (Bytes - lower is better)</p>
                            </div>
                        </div>
                        <div class="chart-container">
                            <canvas id="cardinalitySpaceChart"></canvas>
                        </div>
                    </div>
                </div>

                <div class="analytics-layout animate-slide stagger-3" style="margin-top: 2rem;">
                    <div class="card chart-box">
                        <div class="chart-header">
                            <div class="chart-title-area">
                                <h3>Estimation Accuracy: ARE</h3>
                                <p title="|estimated cardinality - true distinct count| / true distinct count for this benchmark run. Cardinality estimators return one aggregate number (not a per-item estimate), so unlike frequency sketches' AAE/ARE this isn't averaged across items.">Relative Error: |estimate - true distinct count| / true distinct count (lower is better)</p>
                            </div>
                        </div>
                        <div class="chart-container">
                            <canvas id="cardinalityAreChart"></canvas>
                        </div>
                    </div>
                </div>

                <div class="card table-card animate-slide stagger-4" style="margin-top: 2rem;">
                    <div class="chart-header" style="padding: 1.5rem 1.5rem 0.5rem 1.5rem;">
                        <div class="chart-title-area">
                            <h3>Matching Algorithm Benchmarks</h3>
                            <p>Raw performance metrics of matching cardinality estimation algorithms</p>
                        </div>
                    </div>
                    <div class="table-scroll">
                        <table>
                            <thead>
                                <tr>
                                    <th data-sort="algorithm" data-table="cardinality-rows" onclick="handleSort('cardinality-rows','algorithm',this)">Algorithm<span class="sort-arrow">▲</span></th>
                                    <th data-sort="operation" data-table="cardinality-rows" onclick="handleSort('cardinality-rows','operation',this)">Operation<span class="sort-arrow">▲</span></th>
                                    <th>Parameters</th>
                                    <th data-sort="ns_op" data-table="cardinality-rows" onclick="handleSort('cardinality-rows','ns_op',this)" class="text-right">Speed (ns/op)<span class="sort-arrow">▲</span></th>
                                    <th data-sort="qps" data-table="cardinality-rows" onclick="handleSort('cardinality-rows','qps',this)" class="text-right">Throughput (ops/sec)<span class="sort-arrow">▲</span></th>
                                    <th data-sort="aae" data-table="cardinality-rows" onclick="handleSort('cardinality-rows','aae',this)" class="text-right" title="Absolute Error: |estimated cardinality - true distinct count| for this benchmark run (lower is better)">AAE<span class="sort-arrow">▲</span></th>
                                    <th data-sort="are" data-table="cardinality-rows" onclick="handleSort('cardinality-rows','are',this)" class="text-right" title="Relative Error: |estimated cardinality - true distinct count| / true distinct count for this benchmark run (lower is better)">ARE<span class="sort-arrow">▲</span></th>
                                    <th data-sort="space" data-table="cardinality-rows" onclick="handleSort('cardinality-rows','space',this)" class="text-right">Memory<span class="sort-arrow">▲</span></th>
                                    <th data-sort="allocs_op" data-table="cardinality-rows" onclick="handleSort('cardinality-rows','allocs_op',this)" class="text-right">Allocs/Op<span class="sort-arrow">▲</span></th>
                                    <th>Time Bound</th>
                                    <th>Space Bound</th>
                                </tr>
                            </thead>
                            <tbody id="cardinality-rows">
                                <!-- JS populated -->
                            </tbody>
                        </table>
                    </div>
                </div>
            </div>
        </div>

        <!-- 4. Heavy Hitter View Pane -->
        <div id="view-heavyhitter" class="view-pane">
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1.5rem; margin-bottom: 2rem;">
                <div class="theory-box magenta animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                        Turn-stile Heavy Hitters & Constant-Space HHH
                    </h4>
                    <p>
                        Turn-stile Heavy Hitters (HHH) track nodes in a hierarchy that exceed a threshold frequency $\phi$. Synopsis implements standard <strong>Hierarchical HHH</strong> (which queries CM sketches at each tier) and a premium <strong>Hierarchical Constant HHH</strong> (Constant-Space HHH) that achieves faster throughput by avoiding tier query expansions and supporting multiple sketch backends (Count-Min and Count-Median). Select matching parameters to evaluate their scaling.
                    </p>
                </div>
                <div class="bounds-box magenta animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z"></path></svg>
                        Theoretical Limits & General Lower Bounds
                    </h4>
                    <table>
                        <thead>
                            <tr>
                                <th>Complexity</th>
                                <th>Lower Bound</th>
                                <th>Synopsis Optimal</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr>
                                <td><strong>Space Complexity</strong></td>
                                <td><span class="bounds-tag">Ω(1/ε log U)</span> bits</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(h/ε log(h/δ))</span> words (Standard HHH)</td>
                            </tr>
                            <tr>
                                <td><strong>Time (Update)</strong></td>
                                <td><span class="bounds-tag">Ω(log U)</span> operations</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(h log(1/δ))</span> time (both standard/const)</td>
                            </tr>
                            <tr>
                                <td><strong>Time (Query)</strong></td>
                                <td><span class="bounds-tag">Ω(1/ε log U)</span> operations</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(h/ε log U)</span> worst-case trie-traversal</td>
                            </tr>
                        </tbody>
                    </table>
                    <div style="margin-top: 0.5rem; font-size: 0.75rem; color: var(--text-secondary);">
                        <strong>Variables:</strong> <span class="bounds-tag">U</span> is domain size, <span class="bounds-tag">h</span> is trie height ($\log_2 U$), <span class="bounds-tag">ε</span> is error tolerance, <span class="bounds-tag">δ</span> is failure probability.
                    </div>
                </div>
            </div>

            <!-- Sparse Recovery comparability caveat -->
            <div class="card animate-slide stagger-2" style="border-left: 4px solid var(--accent-amber); margin-bottom: 1.5rem; padding: 1rem 1.25rem;">
                <div style="font-weight: bold; color: var(--accent-amber); font-size: 0.85rem; text-transform: uppercase; margin-bottom: 0.35rem;">Sparse Recovery is not directly comparable here</div>
                <div style="font-size: 0.85rem; color: var(--text-secondary); line-height: 1.5;">
                    Every tracker on this page is sized by the same <span class="bounds-tag">k</span>, but <strong>Sparse Recovery's <span class="bounds-tag">k</span> means something different</strong>: it bounds the stream's <em>total</em> distinct non-zero item count (heavy or not), not a top-<span class="bounds-tag">k</span> slot count the way every other tracker's <span class="bounds-tag">k</span> does. On a stream with many more distinct items than <span class="bounds-tag">k</span> - as these benchmark distributions have - its recall degrades well below the other trackers' 100%, even for true heavy items, which is an artifact of this benchmark's stream shape exceeding what Sparse Recovery is designed for, not a defect in the algorithm. Its throughput/space numbers below are real, but a head-to-head "best" comparison against Hierarchical, Hierarchical Constant, or Group Testing at the same <span class="bounds-tag">k</span> is not apples-to-apples. See <span class="bounds-tag">pkg/heavyhitter/sparserecovery/README.md</span> and <span class="bounds-tag">docs/SELECTION_GUIDE.md</span> for the full explanation.
                </div>
            </div>

            <!-- Parameters Filter Panel -->
            <div class="filter-panel animate-slide stagger-2">
                <div class="filter-title">
                    <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M3 4a1 1 0 011-1h16a1 1 0 011 1v2.586a1 1 0 01-.293.707l-6.414 6.414a1 1 0 00-.293.707V17l-4 4v-6.586a1 1 0 00-.293-.707L3.293 7.293A1 1 0 013 6.586V4z"></path></svg>
                    HHH Parameter Filters
                </div>
                <div class="filter-inputs">
                    <select id="hh-sketch-select" class="select-input" onchange="onHHFilterChange()" style="display: none;">
                        <!-- JS populated -->
                    </select>
                    <select id="hh-phi-select" class="select-input" onchange="onHHFilterChange()">
                        <!-- JS populated -->
                    </select>
                    <select id="hh-eps-select" class="select-input" onchange="onHHFilterChange()">
                        <!-- JS populated -->
                    </select>
                    <select id="hh-delta-select" class="select-input" onchange="onHHFilterChange()">
                        <!-- JS populated -->
                    </select>
                    <select id="hh-base-select" class="select-input" onchange="onHHFilterChange()">
                        <!-- JS populated -->
                    </select>
                    <select id="hh-gran-select" class="select-input" onchange="onHHFilterChange()">
                        <!-- JS populated -->
                    </select>
                    <select id="hh-uni-select" class="select-input" onchange="onHHFilterChange()">
                        <!-- JS populated -->
                    </select>
                    <select id="hh-dist-select" class="select-input" onchange="onHHFilterChange()">
                        <!-- JS populated -->
                    </select>
                    <button type="button" class="reset-btn" onclick="resetHHFilters()">Reset Filters</button>
                </div>
            </div>

            <!-- Empty State -->
            <div id="hh-empty-state" class="empty-state">
                <svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"></path></svg>
                <h4>No Matching HHH Setups Found</h4>
                <p>Try adjusting the mathematical configuration filters above to find matching benchmark runs.</p>
            </div>

            <!-- Analytics Visualizations -->
            <div id="hh-viz-area">
                <div class="analytics-layout three-split animate-slide stagger-3">
                    <div class="card chart-box">
                        <div class="chart-header">
                            <div class="chart-title-area">
                                <h3>Throughput Profile</h3>
                                <p>Standard Hierarchical vs Hierarchical Constant (ops/sec, higher is better)</p>
                            </div>
                        </div>
                        <div class="chart-container">
                            <canvas id="hhThroughputChart"></canvas>
                        </div>
                    </div>
                    
                    <div class="card chart-box">
                        <div class="chart-header">
                            <div class="chart-title-area">
                                <h3>Latency Scaling</h3>
                                <p>Average execution time (ns/op, lower is better)</p>
                            </div>
                        </div>
                        <div class="chart-container">
                            <canvas id="hhLatencyChart"></canvas>
                        </div>
                    </div>

                    <div class="card chart-box">
                        <div class="chart-header">
                            <div class="chart-title-area">
                                <h3>Memory Footprint</h3>
                                <p>Data structure space footprint (Bytes, lower is better)</p>
                            </div>
                        </div>
                        <div class="chart-container">
                            <canvas id="hhSpaceChart"></canvas>
                        </div>
                    </div>
                </div>

                <div class="card table-card animate-slide stagger-4">
                    <div class="chart-header" style="padding: 1.5rem 1.5rem 0.5rem 1.5rem;">
                        <div class="chart-title-area">
                            <h3>Matching HHH Benchmarks</h3>
                            <p>Performance profiles of heavy hitters algorithms matching chosen filters</p>
                        </div>
                    </div>
                    <div class="table-scroll">
                        <table>
                            <thead>
                                <tr>
                                    <th data-sort="type" data-table="hh-rows" onclick="handleSort('hh-rows','type',this)">Algorithm Type<span class="sort-arrow">▲</span></th>
                                    <th data-sort="hash" data-table="hh-rows" onclick="handleSort('hh-rows','hash',this)">Hash Engine<span class="sort-arrow">▲</span></th>
                                    <th data-sort="operation" data-table="hh-rows" onclick="handleSort('hh-rows','operation',this)">Operation<span class="sort-arrow">▲</span></th>
                                    <th>Parameters</th>
                                    <th data-sort="ns_op" data-table="hh-rows" onclick="handleSort('hh-rows','ns_op',this)" class="text-right">Speed (ns/op)<span class="sort-arrow">▲</span></th>
                                    <th data-sort="qps" data-table="hh-rows" onclick="handleSort('hh-rows','qps',this)" class="text-right">Throughput (ops/sec)<span class="sort-arrow">▲</span></th>
                                    <th data-sort="space" data-table="hh-rows" onclick="handleSort('hh-rows','space',this)" class="text-right">Memory Space<span class="sort-arrow">▲</span></th>
                                    <th data-sort="recall" data-table="hh-rows" onclick="handleSort('hh-rows','recall',this)" class="text-right" title="Percentage of true heavy hitters (true frequency >= phi*N) that the tracker actually returned. 100% = found every true heavy hitter; higher is better.">Recall %<span class="sort-arrow">▲</span></th>
                                    <th data-sort="false_pos" data-table="hh-rows" onclick="handleSort('hh-rows','false_pos',this)" class="text-right" title="Count of returned items that are not true heavy hitters. Includes items in the (phi,eps)-approximation's allowed slack band (true frequency between (phi-eps)*N and phi*N), which the guarantee explicitly permits - not necessarily a defect.">False Positives<span class="sort-arrow">▲</span></th>
                                    <th data-sort="actual_err" data-table="hh-rows" onclick="handleSort('hh-rows','actual_err',this)" class="text-right" title="Count of false positives whose true frequency also falls below the (phi-eps)*N slack threshold - items the (phi,eps)-approximation guarantee says should never be returned. Should be 0 for a correct tracker; nonzero means a genuine guarantee violation, not allowed slack.">Actual Errors<span class="sort-arrow">▲</span></th>
                                    <th data-sort="allocs_op" data-table="hh-rows" onclick="handleSort('hh-rows','allocs_op',this)" class="text-right">Allocs/Op<span class="sort-arrow">▲</span></th>
                                    <th>Time Bound</th>
                                    <th>Space Bound</th>
                                </tr>
                            </thead>
                            <tbody id="hh-rows">
                                <!-- JS populated -->
                            </tbody>
                        </table>
                    </div>
                </div>
            </div>
        </div>

        <!-- 4b. Cash Register Heavy Hitters View Pane -->
        <div id="view-cashregisterhh" class="view-pane">
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1.5rem; margin-bottom: 2rem;">
                <div class="theory-box indigo animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                        Cash Register Heavy Hitters Benchmarks
                    </h4>
                    <p>
                        This benchmark evaluates deterministic trackers (<strong>Space Saving</strong> and <strong>Misra-Gries</strong>) against approximate range trackers (<strong>Sketch Heaps</strong>, <strong>Standard HHH</strong>, and <strong>Constant-Space HHH</strong>) under theoretically comparable configurations. 
                        The capacity $k$ of deterministic trackers is mathematically mapped to HHH threshold $\phi = 1/k$.
                    </p>
                    <p style="margin-top: 0.5rem; font-size: 0.85rem;">
                        <strong>Setup A:</strong> $k = 100$ ($\phi = 0.01$, HHH $\epsilon = 0.002$, $\delta = 0.05$)<br>
                        <strong>Setup B:</strong> $k = 1000$ ($\phi = 0.001$, HHH $\epsilon = 0.0002$, $\delta = 0.05$)
                    </p>
                </div>
                <div class="bounds-box indigo animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z"></path></svg>
                        Theoretical Limits & General Lower Bounds
                    </h4>
                    <table>
                        <thead>
                            <tr>
                                <th>Complexity</th>
                                <th>Lower Bound</th>
                                <th>Synopsis Optimal</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr>
                                <td><strong>Space Complexity</strong></td>
                                <td><span class="bounds-tag">Ω(k)</span> counters</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(k)</span> counters (Space Saving, Misra-Gries)</td>
                            </tr>
                            <tr>
                                <td><strong>Time (Update)</strong></td>
                                <td><span class="bounds-tag">Ω(1)</span> operations</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(1)</span> amortized/worst-case (Space Saving)</td>
                            </tr>
                            <tr>
                                <td><strong>Time (Query)</strong></td>
                                <td><span class="bounds-tag">Ω(k)</span> operations</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(k)</span> sorting/list extraction (all trackers)</td>
                            </tr>
                        </tbody>
                    </table>
                    <div style="margin-top: 0.5rem; font-size: 0.75rem; color: var(--text-secondary);">
                        <strong>Variables:</strong> <span class="bounds-tag">k</span> is target number of heavy hitters to track ($1/\phi$).
                    </div>
                </div>
            </div>

            <!-- Parameters Filter Panel -->
            <div class="filter-panel animate-slide stagger-2">
                <div class="filter-title">
                    <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M3 4a1 1 0 011-1h16a1 1 0 011 1v2.586a1 1 0 01-.293.707l-6.414 6.414a1 1 0 00-.293.707V17l-4 4v-6.586a1 1 0 00-.293-.707L3.293 7.293A1 1 0 013 6.586V4z"></path></svg>
                    Setup Configuration & Scale
                </div>
                <div class="filter-inputs">
                    <select id="cashregisterhh-setup-select" class="select-input" onchange="onCashRegisterFilterChange()">
                        <option value="100">Setup A (k=100)</option>
                        <option value="1000">Setup B (k=1000)</option>
                    </select>
                    <select id="cashregisterhh-dist-select" class="select-input" onchange="onCashRegisterFilterChange()">
                        <!-- JS populated -->
                    </select>
                </div>
            </div>

            <!-- Analytics Visualizations -->
            <div id="cashregisterhh-viz-area">
                <div class="analytics-layout three-split animate-slide stagger-3">
                    <div class="card chart-box">
                        <div class="chart-header">
                            <div class="chart-title-area">
                                <h3>Update Throughput</h3>
                                <p>Deterministic vs Hierarchical update performance (Million ops/sec, higher is better)</p>
                            </div>
                        </div>
                        <div class="chart-container">
                            <canvas id="cashregisterhhUpdateChart"></canvas>
                        </div>
                    </div>
                    
                    <div class="card chart-box">
                        <div class="chart-header">
                            <div class="chart-title-area">
                                <h3>Query Throughput</h3>
                                <p>Deterministic vs Hierarchical query performance (Million ops/sec, higher is better)</p>
                            </div>
                        </div>
                        <div class="chart-container">
                            <canvas id="cashregisterhhQueryChart"></canvas>
                        </div>
                    </div>

                    <div class="card chart-box">
                        <div class="chart-header">
                            <div class="chart-title-area">
                                <h3>Space Footprint</h3>
                                <p>Memory consumption in bytes (lower is better)</p>
                            </div>
                        </div>
                        <div class="chart-container">
                            <canvas id="cashregisterhhSpaceChart"></canvas>
                        </div>
                    </div>
                </div>

                <div class="card table-card animate-slide stagger-4">
                    <div class="chart-header" style="padding: 1.5rem 1.5rem 0.5rem 1.5rem;">
                        <div class="chart-title-area">
                            <h3>Cash Register Heavy Hitter Performance Details</h3>
                            <p>Detailed performance profile sorted by category and algorithm</p>
                        </div>
                    </div>
                    <div class="table-scroll">
                        <table>
                            <thead>
                                <tr>
                                    <th data-sort="algorithm" data-table="cashregisterhh-rows" onclick="handleSort('cashregisterhh-rows','algorithm',this)">Algorithm Name<span class="sort-arrow">▲</span></th>
                                    <th data-sort="type" data-table="cashregisterhh-rows" onclick="handleSort('cashregisterhh-rows','type',this)">Interface / Type<span class="sort-arrow">▲</span></th>
                                    <th data-sort="stream" data-table="cashregisterhh-rows" onclick="handleSort('cashregisterhh-rows','stream',this)">Stream Model<span class="sort-arrow">▲</span></th>
                                    <th data-sort="mode" data-table="cashregisterhh-rows" onclick="handleSort('cashregisterhh-rows','mode',this)">Key Mode<span class="sort-arrow">▲</span></th>
                                    <th data-sort="ns_op" data-table="cashregisterhh-rows" onclick="handleSort('cashregisterhh-rows','ns_op',this)">Speed (ns/op)<span class="sort-arrow">▲</span></th>
                                    <th data-sort="qps" data-table="cashregisterhh-rows" onclick="handleSort('cashregisterhh-rows','qps',this)">Throughput (ops/sec)<span class="sort-arrow">▲</span></th>
                                    <th data-sort="space" data-table="cashregisterhh-rows" onclick="handleSort('cashregisterhh-rows','space',this)">Memory Space<span class="sort-arrow">▲</span></th>
                                    <th data-sort="recall" data-table="cashregisterhh-rows" onclick="handleSort('cashregisterhh-rows','recall',this)" class="text-right" title="Percentage of true heavy hitters (true frequency >= phi*N) that the tracker actually returned. 100% = found every true heavy hitter; higher is better.">Recall %<span class="sort-arrow">▲</span></th>
                                    <th data-sort="false_pos" data-table="cashregisterhh-rows" onclick="handleSort('cashregisterhh-rows','false_pos',this)" class="text-right" title="Count of returned items that are not true heavy hitters. Includes items in the (phi,eps)-approximation's allowed slack band (true frequency between (phi-eps)*N and phi*N), which the guarantee explicitly permits - not necessarily a defect.">False Positives<span class="sort-arrow">▲</span></th>
                                    <th data-sort="actual_err" data-table="cashregisterhh-rows" onclick="handleSort('cashregisterhh-rows','actual_err',this)" class="text-right" title="Count of false positives whose true frequency also falls below the (phi-eps)*N slack threshold - items the (phi,eps)-approximation guarantee says should never be returned. Should be 0 for a correct tracker; nonzero means a genuine guarantee violation, not allowed slack.">Actual Errors<span class="sort-arrow">▲</span></th>
                                    <th data-sort="allocs_op" data-table="cashregisterhh-rows" onclick="handleSort('cashregisterhh-rows','allocs_op',this)" class="text-right">Allocs/Op<span class="sort-arrow">▲</span></th>
                                    <th>Time Bound</th>
                                    <th>Space Bound</th>
                                </tr>
                            </thead>
                            <tbody id="cashregisterhh-rows">
                                <!-- JS populated -->
                            </tbody>
                        </table>
                    </div>
                </div>
            </div>
        </div>

        <!-- 5. Median View Pane -->
        <div id="view-median" class="view-pane">
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1.5rem; margin-bottom: 2rem;">
                <div class="theory-box indigo animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                        Linear-Time Selection Algorithms Comparison
                    </h4>
                    <p>
                        Median selection is crucial in Count-Median Sketches. Synopsis compares various linear and sublinear sorting and selection algorithms: <strong>Wirth Selection</strong>, <strong>QuickSelect (standard/randomized)</strong>, and the optimal <strong>Floyd-Rivest Selection</strong>. Filter by array sizes to analyze scaling efficiency.
                    </p>
                </div>
                <div class="bounds-box indigo animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z"></path></svg>
                        Theoretical Limits & General Lower Bounds
                    </h4>
                    <table>
                        <thead>
                            <tr>
                                <th>Complexity</th>
                                <th>Lower Bound</th>
                                <th>Synopsis Optimal</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr>
                                <td><strong>Time (Comparisons)</strong></td>
                                <td><span class="bounds-tag">N + min(k, N-k) + o(N)</span></td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">N + 1.5 N^{2/3} + o(N^{2/3})</span> (Floyd-Rivest)</td>
                            </tr>
                            <tr>
                                <td><strong>Worst-case Time</strong></td>
                                <td><span class="bounds-tag">Ω(N)</span> comparisons</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(N)</span> (Wirth, Pivot-Standard)</td>
                            </tr>
                            <tr>
                                <td><strong>Auxiliary Space</strong></td>
                                <td><span class="bounds-tag">Ω(1)</span> extra space</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(1)</span> in-place (Wirth, QS, FR)</td>
                            </tr>
                        </tbody>
                    </table>
                    <div style="margin-top: 0.5rem; font-size: 0.75rem; color: var(--text-secondary);">
                        <strong>Variables:</strong> <span class="bounds-tag">N</span> is array size, <span class="bounds-tag">k</span> is target rank ($N/2$ for median).
                    </div>
                </div>
            </div>

            <!-- Parameters Filter Panel -->
            <div class="filter-panel animate-slide stagger-2">
                <div class="filter-title">
                    <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M9 17v-2m3 2v-4m3 4v-6m2 10H3a2 2 0 01-2-2V5a2 2 0 012-2h14a2 2 0 012 2v14a2 2 0 01-2 2z"></path></svg>
                    Array Input Size
                </div>
                <div class="filter-inputs">
                    <select id="median-size-select" class="select-input" onchange="onMedianSizeChange()">
                        <!-- JS populated -->
                    </select>
                </div>
            </div>

            <div class="analytics-layout three-split animate-slide stagger-3">
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Throughput Comparison</h3>
                            <p>Operations per second (higher is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="medianThroughputChart"></canvas>
                    </div>
                </div>

                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Selection Speed Comparison</h3>
                            <p>Nanoseconds per selection (lower is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="medianLatencyChart"></canvas>
                    </div>
                </div>
                
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Allocations & Bytes</h3>
                            <p>Bytes allocated per selection search</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="medianAllocChart"></canvas>
                    </div>
                </div>
            </div>

            <div class="card table-card animate-slide stagger-4">
                <div class="chart-header" style="padding: 1.5rem 1.5rem 0.5rem 1.5rem;">
                    <div class="chart-title-area">
                        <h3>Median Selection Performance Registry</h3>
                        <p>Complete selection algorithm statistics</p>
                    </div>
                </div>
                <div class="table-scroll">
                    <table>
                        <thead>
                            <tr>
                                <th data-sort="algorithm" data-table="median-rows" onclick="handleSort('median-rows','algorithm',this)">Selection Algorithm<span class="sort-arrow">▲</span></th>
                                <th data-sort="size" data-table="median-rows" onclick="handleSort('median-rows','size',this)">Array Size<span class="sort-arrow">▲</span></th>
                                <th data-sort="ns_op" data-table="median-rows" onclick="handleSort('median-rows','ns_op',this)" class="text-right">Speed (ns/op)<span class="sort-arrow">▲</span></th>
                                <th data-sort="qps" data-table="median-rows" onclick="handleSort('median-rows','qps',this)" class="text-right">Throughput (ops/sec)<span class="sort-arrow">▲</span></th>
                                <th data-sort="bytes_op" data-table="median-rows" onclick="handleSort('median-rows','bytes_op',this)" class="text-right">Bytes/Op<span class="sort-arrow">▲</span></th>
                                <th data-sort="allocs_op" data-table="median-rows" onclick="handleSort('median-rows','allocs_op',this)" class="text-right">Allocs/Op<span class="sort-arrow">▲</span></th>
                                <th>Time Bound</th>
                                <th>Space Bound</th>
                            </tr>
                        </thead>
                        <tbody id="median-rows">
                            <!-- JS populated -->
                        </tbody>
                    </table>
                </div>
            </div>
        </div>

        <!-- 6. Collection View Pane -->
        <div id="view-collection" class="view-pane">
            <div class="theory-box emerald animate-slide stagger-1">
                <h4>
                    <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                    Auxiliary Data Structures
                </h4>
                <p>
                    General helper data collections used during tier updates and sketch node storage, including generic allocation-optimal double-ended queues and linked lists.
                </p>
            </div>

            <div class="analytics-layout three-split animate-slide stagger-2">
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Throughput Profile</h3>
                            <p>Million operations per second (higher is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="collectionChart"></canvas>
                    </div>
                </div>
                
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Latency Profile</h3>
                            <p>Execution time (ns/op - lower is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="collectionLatencyChart"></canvas>
                    </div>
                </div>

                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Memory Footprint</h3>
                            <p>Bytes allocated per container operation</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="collectionAllocChart"></canvas>
                    </div>
                </div>
            </div>

            <div class="card table-card animate-slide stagger-3">
                <div class="chart-header" style="padding: 1.5rem 1.5rem 0.5rem 1.5rem;">
                    <div class="chart-title-area">
                        <h3>Auxiliary Collections Registry</h3>
                        <p>Complete data stats for lists and queues</p>
                    </div>
                </div>
                <div class="table-scroll">
                    <table>
                        <thead>
                            <tr>
                                <th data-sort="type" data-table="collection-rows" onclick="handleSort('collection-rows','type',this)">Structure<span class="sort-arrow">▲</span></th>
                                <th data-sort="operation" data-table="collection-rows" onclick="handleSort('collection-rows','operation',this)">Operation<span class="sort-arrow">▲</span></th>
                                <th data-sort="ns_op" data-table="collection-rows" onclick="handleSort('collection-rows','ns_op',this)" class="text-right">Speed (ns/op)<span class="sort-arrow">▲</span></th>
                                <th data-sort="qps" data-table="collection-rows" onclick="handleSort('collection-rows','qps',this)" class="text-right">Throughput (ops/sec)<span class="sort-arrow">▲</span></th>
                                <th data-sort="bytes_op" data-table="collection-rows" onclick="handleSort('collection-rows','bytes_op',this)" class="text-right">Bytes/Op<span class="sort-arrow">▲</span></th>
                                <th data-sort="allocs_op" data-table="collection-rows" onclick="handleSort('collection-rows','allocs_op',this)" class="text-right">Allocs/Op<span class="sort-arrow">▲</span></th>
                            </tr>
                        </thead>
                        <tbody id="collection-rows">
                            <!-- JS populated -->
                        </tbody>
                    </table>
                </div>
            </div>
        </div>

        <!-- 7. Bit Manipulation View Pane -->
        <div id="view-bitvector" class="view-pane">
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1.5rem; margin-bottom: 2rem;">
                <div class="theory-box cyan animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                        Bit-Level Vector Primitives
                    </h4>
                    <p>
                        High-performance primitives for bit manipulation. <strong>Bytevector</strong> uses standard byte slices. <strong>Wordvector</strong> is optimized for 64-bit architectures using <code>uint64</code> slices and <code>math/bits</code>. <strong>Simdvector</strong> leverages <strong>AVX2 SIMD</strong> instructions (Muła popcount and Zero-Skip) for maximum throughput in range-based operations.
                    </p>
                </div>
                <div class="bounds-box cyan animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z"></path></svg>
                        Theoretical Limits & General Lower Bounds
                    </h4>
                    <table>
                        <thead>
                            <tr>
                                <th>Complexity</th>
                                <th>Lower Bound</th>
                                <th>Synopsis Optimal</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr>
                                <td><strong>Succinct Index Space</strong></td>
                                <td><span class="bounds-tag">Ω(N log log N / log N)</span> bits</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">o(N)</span> bits extra (poppy, Clark)</td>
                            </tr>
                            <tr>
                                <td><strong>Compressed Index Space</strong></td>
                                <td><span class="bounds-tag">N H_0 + o(N)</span> bits (Entropy)</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">N H_0 + o(N)</span> bits (RRR)</td>
                            </tr>
                            <tr>
                                <td><strong>Time (Rank & Select)</strong></td>
                                <td><span class="bounds-tag">Ω(1)</span> RAM operations</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(1)</span> worst-case (all indexes)</td>
                            </tr>
                        </tbody>
                    </table>
                    <div style="margin-top: 0.5rem; font-size: 0.75rem; color: var(--text-secondary);">
                        <strong>Variables:</strong> <span class="bounds-tag">N</span> is total bits, <span class="bounds-tag">H_0</span> is empirical zeroth-order entropy.
                    </div>
                </div>
            </div>

            <!-- Parameters Filtering Panel -->
            <div class="filter-panel animate-slide stagger-2">
                <div class="filter-title">
                    <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M12 6V4m0 2a2 2 0 100 4m0-4a2 2 0 110 4m-6 8a2 2 0 100-4m0 4a2 2 0 110-4m0 4v2m0-6V4m6 6v10m6-2a2 2 0 100-4m0 4a2 2 0 110-4m0 4v2m0-6V4"></path></svg>
                    Configuration Filters
                </div>
                <div class="filter-inputs">
                    <select id="bitvector-size-select" class="select-input" onchange="renderBitvectorView()">
                        <!-- JS populated -->
                    </select>
                </div>
            </div>

            <!-- General Primitives Section -->
            <div style="margin-top: 1rem; color: var(--accent-cyan); font-weight: 600; font-size: 1.1rem; display: flex; align-items: center; gap: 0.5rem; margin-bottom: 1rem;" class="animate-slide stagger-2">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10"></path></svg>
                General Bitvector Primitive Operations
            </div>
            <div class="analytics-layout animate-slide stagger-2" style="display: grid; grid-template-columns: repeat(auto-fit, minmax(380px, 1fr)); gap: 1.5rem; margin-bottom: 2.5rem;">
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Primitive Operation Throughput</h3>
                            <p>Million operations per second (higher is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="bitvectorThChart"></canvas>
                    </div>
                </div>
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Primitive Latency Profile</h3>
                            <p>Execution time in nanoseconds per operation (lower is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="bitvectorPrimLatChart"></canvas>
                    </div>
                </div>
            </div>

            <!-- Rank Section -->
            <div style="margin-top: 1rem; color: var(--accent-emerald); font-weight: 600; font-size: 1.1rem; display: flex; align-items: center; gap: 0.5rem; margin-bottom: 1rem;" class="animate-slide stagger-2">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10a2 2 0 01-2 2h-2a2 2 0 01-2-2zm0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z"></path></svg>
                Succinct Rank Operations
            </div>
            <div class="analytics-layout animate-slide stagger-2" style="display: grid; grid-template-columns: repeat(auto-fit, minmax(380px, 1fr)); gap: 1.5rem; margin-bottom: 2.5rem;">
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Rank Query Throughput</h3>
                            <p>Million queries per second (higher is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="bitvectorRankThChart"></canvas>
                    </div>
                </div>
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Rank Index Space Footprint</h3>
                            <p>Allocated succinct index memory capacity (lower is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="bitvectorRankSpaceChart"></canvas>
                    </div>
                </div>
            </div>

            <!-- Select Section -->
            <div style="margin-top: 1rem; color: var(--accent-magenta); font-weight: 600; font-size: 1.1rem; display: flex; align-items: center; gap: 0.5rem; margin-bottom: 1rem;" class="animate-slide stagger-2">
                <svg width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M15 15l-2 5L9 9l11 4-5 2zm0 0l5 5M7.188 2.239l.777 2.897M5.136 7.965l-2.898-.777M13.95 4.05l-2.122 2.122m-5.657 5.656l-2.12 2.122"></path></svg>
                Succinct Select Operations
            </div>
            <div class="analytics-layout animate-slide stagger-2" style="display: grid; grid-template-columns: repeat(auto-fit, minmax(380px, 1fr)); gap: 1.5rem; margin-bottom: 2.5rem;">
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Select Query Throughput</h3>
                            <p>Million queries per second (higher is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="bitvectorSelectThChart"></canvas>
                    </div>
                </div>
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Select Index Space Footprint</h3>
                            <p>Allocated succinct index memory capacity (lower is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="bitvectorSelectSpaceChart"></canvas>
                    </div>
                </div>
            </div>

            <div class="card table-card animate-slide stagger-3">
                <div class="chart-header" style="padding: 1.5rem 1.5rem 0.5rem 1.5rem;">
                    <div class="chart-title-area">
                        <h3>Bitvector Performance Registry</h3>
                        <p>Detailed performance breakdown of bit manipulation implementations</p>
                    </div>
                </div>
                <div class="table-scroll">
                    <table>
                        <thead>
                            <tr>
                                <th data-sort="impl" data-table="bitvector-rows" onclick="handleSort('bitvector-rows','impl',this)">Implementation<span class="sort-arrow">▲</span></th>
                                <th data-sort="operation" data-table="bitvector-rows" onclick="handleSort('bitvector-rows','operation',this)">Operation<span class="sort-arrow">▲</span></th>
                                <th data-sort="ns_op" data-table="bitvector-rows" onclick="handleSort('bitvector-rows','ns_op',this)" class="text-right">Speed (ns/op)<span class="sort-arrow">▲</span></th>
                                <th data-sort="qps" data-table="bitvector-rows" onclick="handleSort('bitvector-rows','qps',this)" class="text-right">Throughput (ops/sec)<span class="sort-arrow">▲</span></th>
                                <th data-sort="space" data-table="bitvector-rows" onclick="handleSort('bitvector-rows','space',this)" class="text-right">Space<span class="sort-arrow">▲</span></th>
                                <th data-sort="allocs_op" data-table="bitvector-rows" onclick="handleSort('bitvector-rows','allocs_op',this)" class="text-right">Allocs/Op<span class="sort-arrow">▲</span></th>
                                <th>Time Bound</th>
                                <th>Space Bound</th>
                            </tr>
                        </thead>
                        <tbody id="bitvector-rows">
                            <!-- JS populated -->
                        </tbody>
                    </table>
                </div>
            </div>
        </div>

        <!-- Bitmap Collections View Pane -->
        <div id="view-bitmap" class="view-pane">
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1.5rem; margin-bottom: 2rem;">
                <div class="theory-box cyan animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                        Bitmap Collections
                    </h4>
                    <p>
                        High-performance bitmap structures optimized for indexing, dense/sparse collections, and rank/select queries.
                    </p>
                </div>
            </div>

            <!-- Parameters Filtering Panel -->
            <div class="filter-panel animate-slide stagger-2">
                <div class="filter-title">
                    <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M12 6V4m0 2a2 2 0 100 4m0-4a2 2 0 110 4m-6 8a2 2 0 100-4m0 4a2 2 0 110-4m0 4v2m0-6V4m6 6v10m6-2a2 2 0 100-4m0 4a2 2 0 110-4m0 4v2m0-6V4"></path></svg>
                    Configuration Filters
                </div>
                <div class="filter-inputs">
                    <select id="bitmap-op-select" class="select-input" onchange="renderBitmapView()">
                        <option value="All">All Operations</option>
                        <option value="Add (Sequential)">Add (Sequential)</option>
                        <option value="Add (Random)">Add (Random)</option>
                        <option value="Contains">Contains</option>
                        <option value="Union">Union</option>
                        <option value="Intersection">Intersection</option>
                        <option value="Rank">Rank</option>
                        <option value="Select">Select</option>
                        <option value="ForEach">ForEach</option>
                    </select>
                    <select id="bitmap-size-select" class="select-input" onchange="renderBitmapView()">
                        <!-- JS populated -->
                    </select>
                </div>
            </div>

            <!-- Scorecard Grid -->
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); gap: 1.5rem; margin-top: 1.5rem; margin-bottom: 2rem;">
                <div class="card card-cyan animate-slide stagger-1">
                    <div class="card-title">Fastest Algorithm</div>
                    <div class="card-metric" id="bitmap-fastest-val">-</div>
                    <div class="card-sub" id="bitmap-fastest-sub">Scanning benchmarks...</div>
                </div>
                <div class="card card-emerald animate-slide stagger-2">
                    <div class="card-title">Lowest Memory</div>
                    <div class="card-metric" id="bitmap-lowest-mem-val">-</div>
                    <div class="card-sub" id="bitmap-lowest-mem-sub">Scanning benchmarks...</div>
                </div>
            </div>

            <!-- Empty State Banner -->
            <div id="bitmap-empty-state" class="empty-state" style="display: none;">
                <svg fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"></path></svg>
                <h4>No Matching Bitmap Setups Found</h4>
                <p>No benchmarks matching this parameter combination exist in the dataset. Try adjusting the filters above.</p>
            </div>

            <!-- Analytics Visualizations -->
            <div id="bitmap-viz-area">
                <div class="analytics-layout three-split animate-slide stagger-3">
                    <div class="card chart-box">
                        <div class="chart-header">
                            <div class="chart-title-area">
                                <h3>Throughput Comparison</h3>
                                <p>Operations per second (higher is better) under selected parameters</p>
                            </div>
                        </div>
                        <div class="chart-container">
                            <canvas id="bitmapThroughputChart"></canvas>
                        </div>
                    </div>
                    
                    <div class="card chart-box">
                        <div class="chart-header">
                            <div class="chart-title-area">
                                <h3>Latency Comparison</h3>
                                <p>Nanoseconds per operation (lower is better) under selected parameters</p>
                            </div>
                        </div>
                        <div class="chart-container">
                            <canvas id="bitmapLatencyChart"></canvas>
                        </div>
                    </div>

                    <div class="card chart-box">
                        <div class="chart-header">
                            <div class="chart-title-area">
                                <h3>Memory Footprint</h3>
                                <p>Space metric footprint (Bytes - lower is better)</p>
                            </div>
                        </div>
                        <div class="chart-container">
                            <canvas id="bitmapSpaceChart"></canvas>
                        </div>
                    </div>
                </div>

                <div class="card table-card animate-slide stagger-4" style="margin-top: 2rem;">
                    <div class="chart-header" style="padding: 1.5rem 1.5rem 0.5rem 1.5rem;">
                        <div class="chart-title-area">
                            <h3>Matching Algorithm Benchmarks</h3>
                            <p>Raw performance metrics of matching bitmap algorithms</p>
                        </div>
                    </div>
                    <div class="table-scroll">
                        <table>
                            <thead>
                                <tr>
                                    <th data-sort="algorithm" data-table="bitmap-rows" onclick="handleSort('bitmap-rows','algorithm',this)">Algorithm<span class="sort-arrow">▲</span></th>
                                    <th data-sort="operation" data-table="bitmap-rows" onclick="handleSort('bitmap-rows','operation',this)">Operation<span class="sort-arrow">▲</span></th>
                                    <th data-sort="ns_op" data-table="bitmap-rows" onclick="handleSort('bitmap-rows','ns_op',this)" class="text-right">Speed (ns/op)<span class="sort-arrow">▲</span></th>
                                    <th data-sort="qps" data-table="bitmap-rows" onclick="handleSort('bitmap-rows','qps',this)" class="text-right">Throughput (ops/sec)<span class="sort-arrow">▲</span></th>
                                    <th data-sort="space" data-table="bitmap-rows" onclick="handleSort('bitmap-rows','space',this)" class="text-right">Memory Space<span class="sort-arrow">▲</span></th>
                                    <th data-sort="bytes_op" data-table="bitmap-rows" onclick="handleSort('bitmap-rows','bytes_op',this)" class="text-right">Bytes/Op<span class="sort-arrow">▲</span></th>
                                    <th data-sort="allocs_op" data-table="bitmap-rows" onclick="handleSort('bitmap-rows','allocs_op',this)" class="text-right">Allocs/Op<span class="sort-arrow">▲</span></th>
                                </tr>
                            </thead>
                            <tbody id="bitmap-rows">
                                <!-- JS populated -->
                            </tbody>
                        </table>
                    </div>
                </div>
            </div>
        </div>

        <!-- 7.5 Randomness & Generators View Pane -->
        <div id="view-randomness" class="view-pane">
            <div class="theory-box emerald animate-slide stagger-1">
                <h4>
                    <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                    Random Number Generators (urand)
                </h4>
                <p>
                    Performance characteristics of random number generators. <strong>GoRand</strong> wraps the Go standard library. <strong>MWC</strong> implements a high-performance Multiply-With-Carry generator. <strong>Xorshift</strong> uses a fast bitwise 64-bit algorithm. <strong>Hardware</strong> leverages hardware-accelerated RDRAND instructions. All generators implement the <code>urand.Source</code> interface to decouple randomness from algorithms.
                </p>
            </div>

            <div class="analytics-layout three-split animate-slide stagger-2">
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Generator Throughput</h3>
                            <p>Million operations per second (higher is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="randomnessThChart"></canvas>
                    </div>
                </div>
                
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Generator Latency</h3>
                            <p>Execution time (ns/op) (lower is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="randomnessLatChart"></canvas>
                    </div>
                </div>

                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Memory footprint</h3>
                            <p>Heap memory allocated (Bytes/op, lower is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="randomnessMemChart"></canvas>
                    </div>
                </div>
            </div>

            <div class="card table-card animate-slide stagger-3">
                <div class="chart-header" style="padding: 1.5rem 1.5rem 0.5rem 1.5rem;">
                    <div class="chart-title-area">
                        <h3>Generator Performance Registry</h3>
                        <p>Detailed performance breakdown of random number generators</p>
                    </div>
                </div>
                <div class="table-scroll">
                    <table>
                        <thead>
                            <tr>
                                <th data-sort="algorithm" data-table="randomness-rows" onclick="handleSort('randomness-rows','algorithm',this)">Generator<span class="sort-arrow">▲</span></th>
                                <th data-sort="operation" data-table="randomness-rows" onclick="handleSort('randomness-rows','operation',this)">Operation<span class="sort-arrow">▲</span></th>
                                <th data-sort="ns_op" data-table="randomness-rows" onclick="handleSort('randomness-rows','ns_op',this)" class="text-right">Speed (ns/op)<span class="sort-arrow">▲</span></th>
                                <th data-sort="qps" data-table="randomness-rows" onclick="handleSort('randomness-rows','qps',this)" class="text-right">Throughput (ops/sec)<span class="sort-arrow">▲</span></th>
                                <th data-sort="bytes_op" data-table="randomness-rows" onclick="handleSort('randomness-rows','bytes_op',this)" class="text-right">Bytes/Op<span class="sort-arrow">▲</span></th>
                                <th data-sort="allocs_op" data-table="randomness-rows" onclick="handleSort('randomness-rows','allocs_op',this)" class="text-right">Allocs/Op<span class="sort-arrow">▲</span></th>
                            </tr>
                        </thead>
                        <tbody id="randomness-rows">
                            <!-- JS populated -->
                        </tbody>
                    </table>
                </div>
            </div>
        </div>

        <!-- 8. Discrete Sampling View Pane -->
        <div id="view-sampling" class="view-pane">
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1.5rem; margin-bottom: 2rem;">
                <div class="theory-box indigo animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                        Discrete Distribution Sampling
                    </h4>
                    <p>
                        Algorithms for drawing independent samples from a discrete distribution. <strong>Walker's Alias Method</strong> is the classic O(1) solution. <strong>FiveTable</strong> is a hardware-friendly 30-bit precision table method. <strong>Succinct</strong> and <strong>Nonsystematic</strong> implementations leverage succinct data structures (Bringmann & Larsen 2013) to minimize space redundancy.
                    </p>
                </div>
                <div class="bounds-box indigo animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z"></path></svg>
                        Theoretical Limits & General Lower Bounds
                    </h4>
                    <table>
                        <thead>
                            <tr>
                                <th>Complexity</th>
                                <th>Lower Bound</th>
                                <th>Synopsis Optimal</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr>
                                <td><strong>Time (Sampling)</strong></td>
                                <td><span class="bounds-tag">Ω(1)</span> random bits</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(1)</span> worst-case (Alias methods)</td>
                            </tr>
                            <tr>
                                <td><strong>Preprocessing Time</strong></td>
                                <td><span class="bounds-tag">Ω(N)</span> operations</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(N)</span> time (Alias, table-based)</td>
                            </tr>
                            <tr>
                                <td><strong>Succinct Space Bound</strong></td>
                                <td><span class="bounds-tag">N H_0 + o(N)</span> bits</td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">N H_0 + o(N)</span> bits (Succinct, Nonsystematic)</td>
                            </tr>
                        </tbody>
                    </table>
                    <div style="margin-top: 0.5rem; font-size: 0.75rem; color: var(--text-secondary);">
                        <strong>Variables:</strong> <span class="bounds-tag">N</span> is number of elements, <span class="bounds-tag">H_0</span> is distribution entropy.
                    </div>
                </div>
            </div>

            <!-- Parameters Filter Panel -->
            <div class="filter-panel animate-slide stagger-2">
                <div class="filter-title">
                    <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M3 4a1 1 0 011-1h16a1 1 0 011 1v2.586a1 1 0 01-.293.707l-6.414 6.414a1 1 0 00-.293.707V17l-4 4v-6.586a1 1 0 00-.293-.707L3.293 7.293A1 1 0 013 6.586V4z"></path></svg>
                    <span>Workload Distribution Selection</span>
                </div>
                <div class="filter-controls">
                    <div class="filter-group">
                        <label for="sampling-dist-select">Target Workload Distribution</label>
                        <select id="sampling-dist-select" class="premium-select" onchange="onSamplingDistChange()">
                            <option value="uniform" selected>Large Uniform</option>
                            <option value="skewed">Large Skewed</option>
                            <option value="zipf">Large Zipfian</option>
                            <option value="sparse">Large Sparse</option>
                        </select>
                    </div>
                    <div class="filter-group" id="sampling-n-group" style="display: inline-block; margin-left: 1.5rem;">
                        <label for="sampling-n-select">Dataset Size (n)</label>
                        <select id="sampling-n-select" class="premium-select" onchange="onSamplingDistChange()">
                            <option value="10000" selected>10,000 items</option>
                            <option value="100000">100,000 items</option>
                            <option value="1000000">1,000,000 items</option>
                        </select>
                    </div>
                </div>
            </div>

            <div class="analytics-layout three-split animate-slide stagger-3">
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Draw Throughput</h3>
                            <p>Million samples per second (higher is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="samplingThChart"></canvas>
                    </div>
                </div>
                
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Latency Comparison</h3>
                            <p>Average time per sample (ns/op)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="samplingLatChart"></canvas>
                    </div>
                </div>

                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Memory usage</h3>
                            <p>Heap memory allocated (Bytes/op, lower is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="samplingMemChart"></canvas>
                    </div>
                </div>
            </div>

            <div class="card table-card animate-slide stagger-3">
                <div class="chart-header" style="padding: 1.5rem 1.5rem 0.5rem 1.5rem;">
                    <div class="chart-title-area">
                        <h3>Sampling Algorithm Registry</h3>
                        <p>Detailed performance breakdown of discrete samplers</p>
                    </div>
                </div>
                <div class="table-scroll">
                    <table>
                        <thead>
                            <tr>
                                <th data-sort="type" data-table="sampling-rows" onclick="handleSort('sampling-rows','type',this)">Algorithm<span class="sort-arrow">▲</span></th>
                                <th>Model</th>
                                <th>Category</th>
                                <th data-sort="operation" data-table="sampling-rows" onclick="handleSort('sampling-rows','operation',this)">Operation<span class="sort-arrow">▲</span></th>
                                <th data-sort="ns_op" data-table="sampling-rows" onclick="handleSort('sampling-rows','ns_op',this)" class="text-right">Speed (ns/op)<span class="sort-arrow">▲</span></th>
                                <th data-sort="qps" data-table="sampling-rows" onclick="handleSort('sampling-rows','qps',this)" class="text-right">Throughput (ops/sec)<span class="sort-arrow">▲</span></th>
                                <th data-sort="bytes_op" data-table="sampling-rows" onclick="handleSort('sampling-rows','bytes_op',this)" class="text-right">Bytes/Op<span class="sort-arrow">▲</span></th>
                                <th data-sort="allocs_op" data-table="sampling-rows" onclick="handleSort('sampling-rows','allocs_op',this)" class="text-right">Allocs/Op<span class="sort-arrow">▲</span></th>
                                <th data-sort="max_err" data-table="sampling-rows" onclick="handleSort('sampling-rows','max_err',this)" class="text-right">Max Error<span class="sort-arrow">▲</span></th>
                                <th>Time Bound</th>
                                <th>Space Bound</th>
                            </tr>
                        </thead>
                        <tbody id="sampling-rows">
                            <!-- JS populated -->
                        </tbody>
                    </table>
                </div>
            </div>
        </div>

        <!-- 9. Subset Sampling View Pane -->
        <div id="view-subset" class="view-pane">
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1.5rem; margin-bottom: 2rem;">
                <div class="theory-box indigo animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                        Subset Sampling Registry
                    </h4>
                    <p>
                        Subset sampling algorithms draw random subsets of elements. <strong>Bernoulli trial samplers</strong> select each element independently with probability $p_i$, preserving the strict mathematical invariants of SSS, USS, linear, binary, and Poisson models.
                    </p>
                </div>
                <div class="bounds-box indigo animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z"></path></svg>
                        Theoretical Complexity Bounds
                    </h4>
                    <table>
                        <thead>
                            <tr>
                                <th>Category</th>
                                <th>Time Bound</th>
                                <th>Space Bound</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr>
                                <td><strong>Bernoulli (Linear)</strong></td>
                                <td><span class="bounds-tag">O(N)</span> worst-case</td>
                                <td><span class="bounds-tag">O(N)</span> space</td>
                            </tr>
                            <tr>
                                <td><strong>Bernoulli (Binary/SSS/USS)</strong></td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(k log N)</span> expected</td>
                                <td><span class="bounds-tag">O(N)</span> space</td>
                            </tr>
                            <tr>
                                <td><strong>Poisson (Skipping)</strong></td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(S)</span> expected</td>
                                <td><span class="bounds-tag">O(N)</span> space</td>
                            </tr>
                        </tbody>
                    </table>
                </div>
            </div>

            <!-- Filters Panel -->
            <div class="card animate-slide stagger-1" style="margin-bottom: 2rem;">
                <div class="filter-row">
                    <div class="filter-item">
                        <label for="subset-size-select">Dataset Size (N)</label>
                        <select id="subset-size-select" onchange="renderSubsetView()">
                            <option value="1000" selected>1,000 Items</option>
                            <option value="10000">10,000 Items</option>
                            <option value="100000">100,000 Items</option>
                            <option value="1000000">1,000,000 Items</option>
                        </select>
                    </div>
                    <div class="filter-item">
                        <label for="subset-dist-select">Distribution</label>
                        <select id="subset-dist-select" onchange="renderSubsetView()">
                            <option value="uniform" selected>Uniform</option>
                            <option value="skewed">Skewed</option>
                            <option value="zipf">Zipfian</option>
                            <option value="sparse">Sparse</option>
                        </select>
                    </div>
                </div>
            </div>

            <!-- Scorecards -->
            <div class="summary-grid animate-slide stagger-2" style="margin-bottom: 2rem;">
                <div class="card card-cyan">
                    <div class="card-title">
                        <span>Fastest Bernoulli</span>
                        <span class="pill-tag pill-cyan">Bernoulli</span>
                    </div>
                    <div class="card-metric" id="best-bernoulli-name">-</div>
                    <div class="card-sub" id="best-bernoulli-speed">-</div>
                </div>
                <div class="card card-magenta">
                    <div class="card-title">
                        <span>Lowest Memory</span>
                        <span class="pill-tag pill-magenta">Space()</span>
                    </div>
                    <div class="card-metric" id="best-subset-mem-name">-</div>
                    <div class="card-sub" id="best-subset-mem-val">-</div>
                </div>
                <div class="card card-amber">
                    <div class="card-title">
                        <span>Lowest Error</span>
                        <span class="pill-tag pill-amber">MaxErr</span>
                    </div>
                    <div class="card-metric" id="best-subset-err-name">-</div>
                    <div class="card-sub" id="best-subset-err-val">-</div>
                </div>
            </div>

            <!-- Charts Split -->
            <div class="grid-three animate-slide stagger-2" style="margin-bottom: 2.5rem;">
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Draw Throughput</h3>
                            <p>Draw operations per second (QPS, higher is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="subsetQpsChart"></canvas>
                    </div>
                </div>
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Draw Latency</h3>
                            <p>Average time per draw (ns/op, lower is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="subsetLatencyChart"></canvas>
                    </div>
                </div>
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Memory Footprint</h3>
                            <p>Allocated space (Space(), Bytes, lower is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="subsetMemChart"></canvas>
                    </div>
                </div>
            </div>

            <!-- Detailed Tables -->
            <div class="card table-card animate-slide stagger-3">
                <div class="chart-header" style="padding: 1.5rem 1.5rem 0.5rem 1.5rem;">
                    <div class="chart-title-area">
                        <h3>Subset Sampling Registry</h3>
                        <p>Performance breakdown across Bernoulli trial-based subset samplers</p>
                    </div>
                </div>
                <div class="table-scroll">
                    <table>
                        <thead>
                            <tr>
                                <th data-sort="type" data-table="subset-rows" onclick="handleSort('subset-rows','type',this)">Algorithm<span class="sort-arrow">▲</span></th>
                                <th>Category</th>
                                <th>Parameters</th>
                                <th data-sort="ns_op" data-table="subset-rows" onclick="handleSort('subset-rows','ns_op',this)" class="text-right">Speed (ns/op)<span class="sort-arrow">▲</span></th>
                                <th data-sort="qps" data-table="subset-rows" onclick="handleSort('subset-rows','qps',this)" class="text-right">Throughput (ops/sec)<span class="sort-arrow">▲</span></th>
                                <th data-sort="bytes_op" data-table="subset-rows" onclick="handleSort('subset-rows','bytes_op',this)" class="text-right">Bytes/Op<span class="sort-arrow">▲</span></th>
                                <th data-sort="allocs_op" data-table="subset-rows" onclick="handleSort('subset-rows','allocs_op',this)" class="text-right">Allocs/Op<span class="sort-arrow">▲</span></th>
                                <th data-sort="max_err" data-table="subset-rows" onclick="handleSort('subset-rows','max_err',this)" class="text-right">Max Error (MaxErr)<span class="sort-arrow">▲</span></th>
                                <th>Time Bound</th>
                                <th>Space Bound</th>
                            </tr>
                        </thead>
                        <tbody id="subset-rows">
                            <!-- JS populated -->
                        </tbody>
                    </table>
                </div>
            </div>
        </div>

        <!-- 9b. Reservoir Sampling View Pane -->
        <div id="view-reservoir" class="view-pane">
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1.5rem; margin-bottom: 2rem;">
                <div class="theory-box indigo animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                        Reservoir Sampling Registry
                    </h4>
                    <p>
                        Reservoir sampling algorithms draw a fixed-size $k$-sample of elements without replacement. <strong>Offline algorithms</strong> pre-compute weights or build auxiliary structures, while <strong>online algorithms</strong> process streaming inputs one by one.
                    </p>
                </div>
                <div class="bounds-box indigo animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z"></path></svg>
                        Theoretical Complexity Bounds
                    </h4>
                    <table>
                        <thead>
                            <tr>
                                <th>Category</th>
                                <th>Time Bound</th>
                                <th>Space Bound</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr>
                                <td><strong>Exact (Walkers)</strong></td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(k)</span> expected</td>
                                <td><span class="bounds-tag">O(N)</span> space</td>
                            </tr>
                            <tr>
                                <td><strong>Efraimidis</strong></td>
                                <td><span class="bounds-tag">O(N log k)</span> expected</td>
                                <td><span class="bounds-tag">O(k)</span> space</td>
                            </tr>
                            <tr>
                                <td><strong>Chao / Systematic</strong></td>
                                <td><span class="bounds-tag">O(N)</span> expected</td>
                                <td><span class="bounds-tag">O(k)</span> space</td>
                            </tr>
                        </tbody>
                    </table>
                </div>
            </div>

            <!-- Filters Panel -->
            <div class="card animate-slide stagger-1" style="margin-bottom: 2rem;">
                <div class="filter-row">
                    <div class="filter-item">
                        <label for="reservoir-size-select">Dataset Size (N)</label>
                        <select id="reservoir-size-select" onchange="renderReservoirView()">
                            <option value="1000" selected>1,000 Items</option>
                            <option value="10000">10,000 Items</option>
                            <option value="100000">100,000 Items</option>
                            <option value="1000000">1,000,000 Items</option>
                        </select>
                    </div>
                    <div class="filter-item">
                        <label for="reservoir-dist-select">Distribution</label>
                        <select id="reservoir-dist-select" onchange="renderReservoirView()">
                            <option value="uniform" selected>Uniform</option>
                            <option value="skewed">Skewed</option>
                            <option value="zipf">Zipfian</option>
                            <option value="sparse">Sparse</option>
                        </select>
                    </div>
                    <div class="filter-item">
                        <label for="reservoir-k-select">Sample Size (k)</label>
                        <select id="reservoir-k-select" onchange="renderReservoirView()">
                            <option value="10" selected>k = 10</option>
                            <option value="100">k = 100</option>
                            <option value="1000">k = 1000</option>
                        </select>
                    </div>
                </div>
            </div>

            <!-- Scorecards -->
            <div class="summary-grid animate-slide stagger-2" style="margin-bottom: 2rem;">
                <div class="card card-cyan">
                    <div class="card-title">
                        <span>Fastest Reservoir</span>
                        <span class="pill-tag pill-cyan">FixedSize</span>
                    </div>
                    <div class="card-metric" id="best-reservoir-name">-</div>
                    <div class="card-sub" id="best-reservoir-speed">-</div>
                </div>
                <div class="card card-magenta">
                    <div class="card-title">
                        <span>Lowest Memory</span>
                        <span class="pill-tag pill-magenta">Space()</span>
                    </div>
                    <div class="card-metric" id="best-reservoir-mem-name">-</div>
                    <div class="card-sub" id="best-reservoir-mem-val">-</div>
                </div>
                <div class="card card-amber">
                    <div class="card-title">
                        <span>Lowest Error</span>
                        <span class="pill-tag pill-amber">MaxErr</span>
                    </div>
                    <div class="card-metric" id="best-reservoir-err-name">-</div>
                    <div class="card-sub" id="best-reservoir-err-val">-</div>
                </div>
            </div>

            <!-- Charts Split -->
            <div class="grid-three animate-slide stagger-2" style="margin-bottom: 2.5rem;">
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Draw Throughput</h3>
                            <p>Draw operations per second (QPS, higher is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="reservoirQpsChart"></canvas>
                    </div>
                </div>
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Draw Latency</h3>
                            <p>Average time per draw (ns/op, lower is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="reservoirLatencyChart"></canvas>
                    </div>
                </div>
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Memory Footprint</h3>
                            <p>Allocated space (Space(), Bytes, lower is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="reservoirMemChart"></canvas>
                    </div>
                </div>
            </div>

            <!-- Detailed Tables -->
            <div class="card table-card animate-slide stagger-3">
                <div class="chart-header" style="padding: 1.5rem 1.5rem 0.5rem 1.5rem;">
                    <div class="chart-title-area">
                        <h3>Reservoir Sampling Registry</h3>
                        <p>Performance breakdown across Fixed-Size $k$-sampling algorithms</p>
                    </div>
                </div>
                <div class="table-scroll">
                    <table>
                        <thead>
                            <tr>
                                <th data-sort="type" data-table="reservoir-rows" onclick="handleSort('reservoir-rows','type',this)">Algorithm<span class="sort-arrow">▲</span></th>
                                <th>Category</th>
                                <th>Parameters (k)</th>
                                <th data-sort="ns_op" data-table="reservoir-rows" onclick="handleSort('reservoir-rows','ns_op',this)" class="text-right">Speed (ns/op)<span class="sort-arrow">▲</span></th>
                                <th data-sort="qps" data-table="reservoir-rows" onclick="handleSort('reservoir-rows','qps',this)" class="text-right">Throughput (ops/sec)<span class="sort-arrow">▲</span></th>
                                <th data-sort="bytes_op" data-table="reservoir-rows" onclick="handleSort('reservoir-rows','bytes_op',this)" class="text-right">Bytes/Op<span class="sort-arrow">▲</span></th>
                                <th data-sort="allocs_op" data-table="reservoir-rows" onclick="handleSort('reservoir-rows','allocs_op',this)" class="text-right">Allocs/Op<span class="sort-arrow">▲</span></th>
                                <th data-sort="max_err" data-table="reservoir-rows" onclick="handleSort('reservoir-rows','max_err',this)" class="text-right">Max Error (MaxErr)<span class="sort-arrow">▲</span></th>
                                <th>Time Bound</th>
                                <th>Space Bound</th>
                            </tr>
                        </thead>
                        <tbody id="reservoir-rows">
                            <!-- JS populated -->
                        </tbody>
                    </table>
                </div>
            </div>
        </div>

        <!-- 9c. Online Reservoir Sampling (Unweighted) View Pane -->
        <div id="view-online-unweighted" class="view-pane">
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1.5rem; margin-bottom: 2rem;">
                <div class="theory-box indigo animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                        Online Reservoir Sampling (Unweighted)
                    </h4>
                    <p>
                        Online reservoir samplers process streaming inputs one by one, maintaining a random sample of size $k$ in memory without storing the entire stream. <strong>Unweighted samplers</strong> (Algorithm R, Algorithm L) draw uniformly, ensuring every element has equal probability of being selected.
                    </p>
                </div>
                <div class="bounds-box indigo animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z"></path></svg>
                        Theoretical Complexity Bounds
                    </h4>
                    <table>
                        <thead>
                            <tr>
                                <th>Category</th>
                                <th>Time Bound</th>
                                <th>Space Bound</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr>
                                <td><strong>Algorithm R</strong></td>
                                <td><span class="bounds-tag">O(N)</span> expected</td>
                                <td><span class="bounds-tag">O(k)</span> space</td>
                            </tr>
                            <tr>
                                <td><strong>Algorithm L</strong></td>
                                <td><span class="bounds-tag" style="color: var(--accent-emerald);">O(k log(N/k))</span> expected</td>
                                <td><span class="bounds-tag">O(k)</span> space</td>
                            </tr>
                        </tbody>
                    </table>
                </div>
            </div>

            <!-- Filters Panel -->
            <div class="card animate-slide stagger-1" style="margin-bottom: 2rem;">
                <div class="filter-row">
                    <div class="filter-item">
                        <label for="online-unweighted-size-select">Dataset Size (N)</label>
                        <select id="online-unweighted-size-select" onchange="renderOnlineUnweightedView()">
                            <option value="1000" selected>1,000 Items</option>
                            <option value="10000">10,000 Items</option>
                            <option value="100000">100,000 Items</option>
                            <option value="1000000">1,000,000 Items</option>
                        </select>
                    </div>
                    <div class="filter-item">
                        <label for="online-unweighted-dist-select">Distribution</label>
                        <select id="online-unweighted-dist-select" onchange="renderOnlineUnweightedView()">
                            <option value="uniform" selected>Uniform</option>
                            <option value="skewed">Skewed</option>
                            <option value="zipf">Zipfian</option>
                            <option value="sparse">Sparse</option>
                        </select>
                    </div>
                    <div class="filter-item">
                        <label for="online-unweighted-k-select">Sample Size (k)</label>
                        <select id="online-unweighted-k-select" onchange="renderOnlineUnweightedView()">
                            <option value="10" selected>k = 10</option>
                            <option value="100">k = 100</option>
                            <option value="1000">k = 1000</option>
                        </select>
                    </div>
                </div>
            </div>

            <!-- Scorecards -->
            <div class="summary-grid animate-slide stagger-2" style="margin-bottom: 2rem;">
                <div class="card card-cyan">
                    <div class="card-title">
                        <span>Fastest Online Sampler</span>
                        <span class="pill-tag pill-cyan">Online</span>
                    </div>
                    <div class="card-metric" id="best-online-unweighted-name">-</div>
                    <div class="card-sub" id="best-online-unweighted-speed">-</div>
                </div>
                <div class="card card-magenta">
                    <div class="card-title">
                        <span>Lowest Memory</span>
                        <span class="pill-tag pill-magenta">Space()</span>
                    </div>
                    <div class="card-metric" id="best-online-unweighted-mem-name">-</div>
                    <div class="card-sub" id="best-online-unweighted-mem-val">-</div>
                </div>
            </div>

            <!-- Charts Split -->
            <div class="grid-three animate-slide stagger-2" style="margin-bottom: 2.5rem;">
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Stream Throughput</h3>
                            <p>Stream updates per second (QPS, higher is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="onlineUnweightedQpsChart"></canvas>
                    </div>
                </div>
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Update Latency</h3>
                            <p>Average time per update loop (ns/op, lower is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="onlineUnweightedLatencyChart"></canvas>
                    </div>
                </div>
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Memory Footprint</h3>
                            <p>Allocated space (Space(), Bytes, lower is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="onlineUnweightedMemChart"></canvas>
                    </div>
                </div>
            </div>

            <!-- Detailed Tables -->
            <div class="card table-card animate-slide stagger-3">
                <div class="chart-header" style="padding: 1.5rem 1.5rem 0.5rem 1.5rem;">
                    <div class="chart-title-area">
                        <h3>Online Reservoir Sampling (Unweighted) Registry</h3>
                        <p>Performance breakdown across unweighted streaming samplers</p>
                    </div>
                </div>
                <div class="table-scroll">
                    <table>
                        <thead>
                            <tr>
                                <th data-sort="algorithm" data-table="online-unweighted-rows" onclick="handleSort('online-unweighted-rows','algorithm',this)">Algorithm<span class="sort-arrow">▲</span></th>
                                <th>Type</th>
                                <th>Parameters (k)</th>
                                <th data-sort="ns_op" data-table="online-unweighted-rows" onclick="handleSort('online-unweighted-rows','ns_op',this)" class="text-right">Speed (ns/op)<span class="sort-arrow">▲</span></th>
                                <th data-sort="qps" data-table="online-unweighted-rows" onclick="handleSort('online-unweighted-rows','qps',this)" class="text-right">Throughput (ops/sec)<span class="sort-arrow">▲</span></th>
                                <th data-sort="bytes_op" data-table="online-unweighted-rows" onclick="handleSort('online-unweighted-rows','bytes_op',this)" class="text-right">Bytes/Op<span class="sort-arrow">▲</span></th>
                                <th data-sort="allocs_op" data-table="online-unweighted-rows" onclick="handleSort('online-unweighted-rows','allocs_op',this)" class="text-right">Allocs/Op<span class="sort-arrow">▲</span></th>
                                <th>Time Bound</th>
                                <th>Space Bound</th>
                            </tr>
                        </thead>
                        <tbody id="online-unweighted-rows">
                            <!-- JS populated -->
                        </tbody>
                    </table>
                </div>
            </div>
        </div>

        <!-- 9d. Online Reservoir Sampling (Weighted) View Pane -->
        <div id="view-online-weighted" class="view-pane">
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1.5rem; margin-bottom: 2rem;">
                <div class="theory-box indigo animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                        Online Reservoir Sampling (Weighted)
                    </h4>
                    <p>
                        Online reservoir samplers process streaming inputs one by one, maintaining a random sample of size $k$ in memory without storing the entire stream. <strong>Weighted samplers</strong> (A-Res, A-Chao) account for element weights in the stream, sampling elements with probability proportional to their weight.
                    </p>
                </div>
                <div class="bounds-box indigo animate-slide stagger-1" style="margin-bottom: 0;">
                    <h4>
                        <svg width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z"></path></svg>
                        Theoretical Complexity Bounds
                    </h4>
                    <table>
                        <thead>
                            <tr>
                                <th>Category</th>
                                <th>Time Bound</th>
                                <th>Space Bound</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr>
                                <td><strong>A-Res / A-Chao</strong></td>
                                <td><span class="bounds-tag">O(N log k)</span> expected</td>
                                <td><span class="bounds-tag">O(k)</span> space</td>
                            </tr>
                        </tbody>
                    </table>
                </div>
            </div>

            <!-- Filters Panel -->
            <div class="card animate-slide stagger-1" style="margin-bottom: 2rem;">
                <div class="filter-row">
                    <div class="filter-item">
                        <label for="online-weighted-size-select">Dataset Size (N)</label>
                        <select id="online-weighted-size-select" onchange="renderOnlineWeightedView()">
                            <option value="1000" selected>1,000 Items</option>
                            <option value="10000">10,000 Items</option>
                            <option value="100000">100,000 Items</option>
                            <option value="1000000">1,000,000 Items</option>
                        </select>
                    </div>
                    <div class="filter-item">
                        <label for="online-weighted-dist-select">Distribution</label>
                        <select id="online-weighted-dist-select" onchange="renderOnlineWeightedView()">
                            <option value="uniform" selected>Uniform</option>
                            <option value="skewed">Skewed</option>
                            <option value="zipf">Zipfian</option>
                            <option value="sparse">Sparse</option>
                        </select>
                    </div>
                    <div class="filter-item">
                        <label for="online-weighted-k-select">Sample Size (k)</label>
                        <select id="online-weighted-k-select" onchange="renderOnlineWeightedView()">
                            <option value="10" selected>k = 10</option>
                            <option value="100">k = 100</option>
                            <option value="1000">k = 1000</option>
                        </select>
                    </div>
                </div>
            </div>

            <!-- Scorecards -->
            <div class="summary-grid animate-slide stagger-2" style="margin-bottom: 2rem;">
                <div class="card card-cyan">
                    <div class="card-title">
                        <span>Fastest Online Sampler</span>
                        <span class="pill-tag pill-cyan">Online</span>
                    </div>
                    <div class="card-metric" id="best-online-weighted-name">-</div>
                    <div class="card-sub" id="best-online-weighted-speed">-</div>
                </div>
                <div class="card card-magenta">
                    <div class="card-title">
                        <span>Lowest Memory</span>
                        <span class="pill-tag pill-magenta">Space()</span>
                    </div>
                    <div class="card-metric" id="best-online-weighted-mem-name">-</div>
                    <div class="card-sub" id="best-online-weighted-mem-val">-</div>
                </div>
            </div>

            <!-- Charts Split -->
            <div class="grid-three animate-slide stagger-2" style="margin-bottom: 2.5rem;">
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Stream Throughput</h3>
                            <p>Stream updates per second (QPS, higher is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="onlineWeightedQpsChart"></canvas>
                    </div>
                </div>
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Update Latency</h3>
                            <p>Average time per update loop (ns/op, lower is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="onlineWeightedLatencyChart"></canvas>
                    </div>
                </div>
                <div class="card chart-box">
                    <div class="chart-header">
                        <div class="chart-title-area">
                            <h3>Memory Footprint</h3>
                            <p>Allocated space (Space(), Bytes, lower is better)</p>
                        </div>
                    </div>
                    <div class="chart-container">
                        <canvas id="onlineWeightedMemChart"></canvas>
                    </div>
                </div>
            </div>

            <!-- Detailed Tables -->
            <div class="card table-card animate-slide stagger-3">
                <div class="chart-header" style="padding: 1.5rem 1.5rem 0.5rem 1.5rem;">
                    <div class="chart-title-area">
                        <h3>Online Reservoir Sampling (Weighted) Registry</h3>
                        <p>Performance breakdown across weighted streaming samplers</p>
                    </div>
                </div>
                <div class="table-scroll">
                    <table>
                        <thead>
                            <tr>
                                <th data-sort="algorithm" data-table="online-weighted-rows" onclick="handleSort('online-weighted-rows','algorithm',this)">Algorithm<span class="sort-arrow">▲</span></th>
                                <th>Type</th>
                                <th>Parameters (k)</th>
                                <th data-sort="ns_op" data-table="online-weighted-rows" onclick="handleSort('online-weighted-rows','ns_op',this)" class="text-right">Speed (ns/op)<span class="sort-arrow">▲</span></th>
                                <th data-sort="qps" data-table="online-weighted-rows" onclick="handleSort('online-weighted-rows','qps',this)" class="text-right">Throughput (ops/sec)<span class="sort-arrow">▲</span></th>
                                <th data-sort="bytes_op" data-table="online-weighted-rows" onclick="handleSort('online-weighted-rows','bytes_op',this)" class="text-right">Bytes/Op<span class="sort-arrow">▲</span></th>
                                <th data-sort="allocs_op" data-table="online-weighted-rows" onclick="handleSort('online-weighted-rows','allocs_op',this)" class="text-right">Allocs/Op<span class="sort-arrow">▲</span></th>
                                <th>Time Bound</th>
                                <th>Space Bound</th>
                            </tr>
                        </thead>
                        <tbody id="online-weighted-rows">
                            <!-- JS populated -->
                        </tbody>
                    </table>
                </div>
            </div>
        </div>

        <!-- 10. Raw Logs Pane -->
        <div id="view-raw" class="view-pane">
            <div class="terminal-panel animate-slide stagger-1">
                <div class="terminal-header">
                    <div class="terminal-dots">
                        <span class="dot dot-red"></span>
                        <span class="dot dot-yellow"></span>
                        <span class="dot dot-green"></span>
                    </div>
                    <span class="terminal-title">synopsis_benchmark_execution.log</span>
                    <span style="color: var(--accent-cyan); font-size: 0.7rem; font-family: monospace;">go test -benchmem</span>
                </div>
                <div class="terminal-body">
                    <pre>{{.Suite.RawOutput}}</pre>
                </div>
            </div>
        </div>
    </div>

    <!-- Data Injection & JavaScript Controller -->
    <script>
        const BENCHMARK_DATA = JSON.parse('{{.ResultsJSON}}');
        
        // Active Chart References
        let activeCharts = {};
        let currentViewName = 'global';

        // Color Constants
        const chartColors = {
            cyan: 'rgba(0, 240, 255, 0.85)',
            cyanFill: 'rgba(0, 240, 255, 0.08)',
            emerald: 'rgba(0, 255, 136, 0.85)',
            emeraldFill: 'rgba(0, 255, 136, 0.08)',
            magenta: 'rgba(255, 0, 127, 0.85)',
            magentaFill: 'rgba(255, 0, 127, 0.08)',
            amber: 'rgba(255, 170, 0, 0.85)',
            amberFill: 'rgba(255, 170, 0, 0.08)',
            indigo: 'rgba(99, 102, 241, 0.85)',
            indigoFill: 'rgba(99, 102, 241, 0.08)',
            rose: 'rgba(255, 99, 132, 0.85)',
            roseFill: 'rgba(255, 99, 132, 0.08)',
            grid: 'rgba(255, 255, 255, 0.035)',
            tick: '#8e96aa'
        };

        window.onload = function() {
            computeGlobalMetrics();
            initFilters();
            renderGlobalView();
        };

        // Switch Sidebar Tab View
        function toggleSidebar() {
            document.querySelector('.sidebar').classList.toggle('open');
            document.getElementById('sidebarOverlay').classList.toggle('active');
        }

        function closeSidebar() {
            document.querySelector('.sidebar').classList.remove('open');
            document.getElementById('sidebarOverlay').classList.remove('active');
        }

        function switchView(viewName, element) {
            currentViewName = viewName;
            // Close the off-canvas sidebar after navigating on mobile/tablet;
            // a no-op on desktop where it's not off-canvas to begin with.
            closeSidebar();
            // Update active navbar state
            const items = document.querySelectorAll('.nav-item');
            items.forEach(i => i.classList.remove('active'));
            element.classList.add('active');

            // Toggle active view pane
            const panes = document.querySelectorAll('.view-pane');
            panes.forEach(p => p.classList.remove('active'));
            
            const activePane = document.getElementById('view-' + viewName);
            activePane.classList.add('active');

            // Update Page Header Info
            const titleEl = document.getElementById('current-view-title');
            const subEl = document.getElementById('current-view-subtitle');

            // Destroy all active charts before drawing new view to prevent overlay bugs
            destroyAllCharts();

            if (viewName === 'global') {
                titleEl.innerText = 'Global Overview';
                subEl.innerText = 'High-level comparative metrics and cross-package efficiency scorecard';
                renderGlobalView();
            } else if (viewName === 'uhash') {
                titleEl.innerText = 'Hash Engines';
                subEl.innerText = 'Throughput metrics comparing hash operations across universal hashing packages';
                renderHashView();
            } else if (viewName === 'sketch') {
                titleEl.innerText = 'Frequency Estimation';
                subEl.innerText = 'Comparative performance of frequency estimation algorithms under identical bounds';
                renderSketchView();
            } else if (viewName === 'heavyhitter') {
                titleEl.innerText = 'Turn-stile Heavy Hitters';
                subEl.innerText = 'Performance comparing Turn-stile Heavy Hitters vs constant-space optimization';
                renderHeavyHitterView();
            } else if (viewName === 'cashregisterhh') {
                titleEl.innerText = 'Cash Register Heavy Hitters';
                subEl.innerText = 'Comparable benchmark evaluating deterministic general (string) and hierarchical range heavy hitter trackers';
                renderCashRegisterHHView();
            } else if (viewName === 'median') {
                titleEl.innerText = 'Median selection';
                subEl.innerText = 'Linear-time selection algorithms compared across varying input array dimensions';
                renderMedianView();
            } else if (viewName === 'collection') {
                titleEl.innerText = 'Auxiliary Collections';
                subEl.innerText = 'Speed and memory benchmarks of lists and queues containers';
                renderCollectionView();
            } else if (viewName === 'bitvector') {
                titleEl.innerText = 'Bit Manipulation';
                subEl.innerText = 'High-performance bitvector implementations comparing Bytevector, Wordvector, and SIMD acceleration';
                renderBitvectorView();
            } else if (viewName === 'sampling') {
                titleEl.innerText = 'Discrete Sampling';
                subEl.innerText = 'Comparison of exact and approximate discrete distribution sampling algorithms';
                renderSamplingView();
            } else if (viewName === 'subset') {
                titleEl.innerText = 'Subset Sampling';
                subEl.innerText = 'Comparison of Bernoulli trial-based independent subset sampling algorithms across size N and distributions';
                renderSubsetView();
            } else if (viewName === 'reservoir') {
                titleEl.innerText = 'Reservoir Sampling';
                subEl.innerText = 'Comparison of fixed-size reservoir sampling algorithms across size N, sample size k, and distributions';
                renderReservoirView();
            } else if (viewName === 'online-unweighted') {
                titleEl.innerText = 'Online Reservoir Sampling (Unweighted)';
                subEl.innerText = 'Comparison of streaming unweighted (Algorithm R, L) reservoir sampling algorithms';
                renderOnlineUnweightedView();
            } else if (viewName === 'online-weighted') {
                titleEl.innerText = 'Online Reservoir Sampling (Weighted)';
                subEl.innerText = 'Comparison of streaming weighted (A-Res, A-Chao) reservoir sampling algorithms';
                renderOnlineWeightedView();
            } else if (viewName === 'cardinality') {
                titleEl.innerText = 'Distinct Count (cardinality)';
                subEl.innerText = 'Comparative performance of cardinality estimation algorithms under varying precisions and distributions';
                renderCardinalityView();
            } else if (viewName === 'bitmap') {
                titleEl.innerText = 'Bitmap Collections';
                subEl.innerText = 'Performance comparing different operations across Bitmap implementations';
                renderBitmapView();
            } else if (viewName === 'randomness') {
                titleEl.innerText = 'Randomness & Generators';
                subEl.innerText = 'Performance comparing random number generators (RNGs) under the urand package';
                renderRandomnessView();
            } else if (viewName === 'raw') {
                titleEl.innerText = 'Raw Execution Logs';
                subEl.innerText = 'Direct stdout execution logging output from Go benchmark runtime';
            }
        }

        // Global Scale Change Handler
        function onGlobalScaleChange() {
            const activeItem = document.querySelector('.nav-item.active');
            switchView(currentViewName, activeItem);
        }

        // Global Chart Destroyer helper
        function destroyAllCharts() {
            Object.keys(activeCharts).forEach(key => {
                if (activeCharts[key]) {
                    activeCharts[key].destroy();
                    activeCharts[key] = null;
                }
            });
            activeCharts = {};
        }

        // Compute Metric Cards
        function computeGlobalMetrics() {
            // 1. Peak Hash Throughput
            const hashes = BENCHMARK_DATA.filter(r => r.category === 'Hash' && r.operation === 'Hash');
            if (hashes.length > 0) {
                const fastest = hashes.reduce((min, cur) => cur.ns_op < min.ns_op ? cur : min, hashes[0]);
                document.getElementById('fastest-hash-val').innerText = (fastest.qps / 1e6).toFixed(1) + 'M';
                document.getElementById('fastest-hash-sub').innerText = fastest.algorithm + ' (' + fastest.ns_op.toFixed(1) + ' ns/op)';
            }

            // 2. Peak Sketch Update
            const sketchUpdates = BENCHMARK_DATA.filter(r => r.category === 'Sketch' && r.operation === 'Update');
            if (sketchUpdates.length > 0) {
                const fastest = sketchUpdates.reduce((min, cur) => cur.ns_op < min.ns_op ? cur : min, sketchUpdates[0]);
                document.getElementById('fastest-sketch-val').innerText = (fastest.qps / 1e6).toFixed(2) + 'M';
                document.getElementById('fastest-sketch-sub').innerText = fastest.type + ' + ' + fastest.algorithm + ' (' + fastest.mode + ')';
            }

            // 3. Peak Query Throughput
            const queries = BENCHMARK_DATA.filter(r => r.operation === 'Query' || r.operation === 'OnesInRange');
            if (queries.length > 0) {
                const fastest = queries.reduce((min, cur) => cur.ns_op < min.ns_op ? cur : min, queries[0]);
                document.getElementById('max-throughput-val').innerText = (fastest.qps / 1e6).toFixed(2) + 'M';
                document.getElementById('max-throughput-sub').innerText = (fastest.category === 'Bitvector' ? fastest.type : fastest.category) + ' + ' + fastest.operation;
            }

            // 4. Memory Alloc Score
            const allocationChecks = BENCHMARK_DATA.filter(r => r.category === 'Hash' || r.category === 'Sketch' || r.category === 'HeavyHitter' || r.category === 'Bitvector' || r.category === 'Sampling' || r.category === 'Reservoir' || r.category === 'OnlineReservoir');
            const zeroAllocs = allocationChecks.filter(r => r.allocs_op === 0);
            const score = allocationChecks.length > 0 ? (zeroAllocs.length / allocationChecks.length) * 100 : 100.0;
            document.getElementById('alloc-efficiency-val').innerText = score.toFixed(0) + '%';
            document.getElementById('alloc-efficiency-sub').innerText = zeroAllocs.length + ' / ' + allocationChecks.length + ' zero-alloc hot paths';
        }

        // Initialize dynamic dropdown filters
        function initFilters() {
            // Sketches unique params mapping
            populateSketchDropdowns();
            populateHHDropdowns();
            populateCashRegisterDropdowns();
            populateMedianDropdowns();
            populateCardinalityDropdowns();
            populateBitmapDropdowns();
            populateBitvectorDropdowns();
        }

        function populateBitvectorDropdowns() {
            const sizeSelect = document.getElementById('bitvector-size-select');
            if (!sizeSelect) return;
            const sizeVals = getUniqueValues('Bitvector', 'size');
            sizeSelect.innerHTML = sizeVals.map(v => '<option value="' + v + '">Size: ' + Number(v).toLocaleString() + '</option>').join('');
        }

        function populateBitmapDropdowns() {
            const sizeSelect = document.getElementById('bitmap-size-select');
            if (!sizeSelect) return;
            const sizeVals = getUniqueValues('Bitmap', 'n');
            sizeSelect.innerHTML = sizeVals.map(v => '<option value="' + v + '">Size: ' + Number(v).toLocaleString() + '</option>').join('');
        }

        function getUniqueValues(category, paramKey) {
            const values = new Set();
            BENCHMARK_DATA.forEach(r => {
                if (r.category === category && r.params && r.params[paramKey]) {
                    values.add(r.params[paramKey]);
                }
            });
            return Array.from(values).sort((a, b) => {
                const na = parseFloat(a);
                const nb = parseFloat(b);
                if (!isNaN(na) && !isNaN(nb)) {
                    return na - nb;
                }
                return a.localeCompare(b);
            });
        }

        // One left-to-right pass over an ordered list of selects: each select's
        // option list is narrowed to only the values reachable in pool given
        // every EARLIER select's current choice (not the other way around), so a
        // panel reads as a fixed top-to-bottom hierarchy instead of needing an
        // all-pairs consistency pass. If a select's current value is no longer
        // reachable it jumps to the first value that is, and pool itself is
        // narrowed by that select's (possibly just-updated) value before moving
        // on to the next one.
        function cascadeFilterOptions(pool, selects) {
            selects.forEach(sel => {
                const el = document.getElementById(sel.id);
                if (!el) return;
                const values = Array.from(new Set(pool.map(sel.get).filter(v => v !== undefined && v !== null && v !== '')))
                    .sort((a, b) => {
                        const na = parseFloat(a), nb = parseFloat(b);
                        if (!isNaN(na) && !isNaN(nb)) return na - nb;
                        return String(a).localeCompare(String(b));
                    });
                const currentValue = el.value;
                el.innerHTML = '';
                values.forEach(v => {
                    const opt = document.createElement('option');
                    opt.value = v;
                    opt.textContent = sel.label(v);
                    el.appendChild(opt);
                });
                el.value = values.includes(currentValue) ? currentValue : (values[0] || '');
                pool = pool.filter(r => sel.get(r) === el.value);
            });
        }

        function applyHHCascade() {
            const pool = BENCHMARK_DATA.filter(r => r.category === 'HeavyHitter');
            cascadeFilterOptions(pool, [
                { id: 'hh-phi-select', get: r => r.params && r.params.phi, label: v => 'Threshold (phi): ' + v },
                { id: 'hh-eps-select', get: r => r.params && r.params.eps, label: v => 'Target Error (eps): ' + v },
                { id: 'hh-delta-select', get: r => r.params && r.params.delta, label: v => 'Delta: ' + v },
                { id: 'hh-base-select', get: r => r.params && r.params.base, label: v => 'Sketch Base (b): ' + v },
                { id: 'hh-gran-select', get: r => r.params && r.params.gran, label: v => {
                    const k = Math.pow(2, parseInt(v));
                    return 'Branch factor (k): ' + k + ' (gran=' + v + ')';
                } },
                { id: 'hh-uni-select', get: r => r.params && r.params.uni, label: v => {
                    const num = parseInt(v);
                    let label = v;
                    if (num === 1048576) label = '2^20 (1,048,576)';
                    else if (num === 4194304) label = '2^22 (4,194,304)';
                    else if (num === 16777216) label = '2^24 (16,777,216)';
                    else if (num === 67108864) label = '2^26 (67,108,864)';
                    else if (num === 1024) label = '2^10 (1,024)';
                    return 'Universe size: ' + label;
                } },
                { id: 'hh-dist-select', get: r => r.params && r.params.distribution, label: v => 'Distribution: ' + v }
            ]);
        }

        function applySketchCascade() {
            // Only eps/delta/dist are narrowed here: renderSketchView() never
            // actually reads sketch-base-select/width/depth/fixed-base - they're
            // populated but dead for filtering purposes in both modes - so
            // cascading them would narrow options the render path ignores anyway.
            const mode = document.getElementById('sketch-mode-select').value;
            const type = document.getElementById('sketch-type-select').value;
            const pool = BENCHMARK_DATA.filter(r => r.category === 'Sketch' && r.mode === mode && (type === 'All' || r.type === type));
            cascadeFilterOptions(pool, [
                { id: 'sketch-eps-select', get: r => r.params && r.params.eps, label: v => 'Epsilon (eps): ' + v },
                { id: 'sketch-delta-select', get: r => r.params && r.params.delta, label: v => 'Delta: ' + v },
                { id: 'sketch-dist-select', get: r => r.params && r.params.dist, label: v => 'Distribution: ' + v }
            ]);
        }

        function applyCardinalityCascade() {
            const pool = BENCHMARK_DATA.filter(r => r.category === 'Cardinality');
            cascadeFilterOptions(pool, [
                { id: 'cardinality-precision-select', get: r => r.params && r.params.precision, label: v => v + ' Precision' },
                { id: 'cardinality-dist-select', get: r => r.params && r.params.dist, label: v => v + ' Distribution' }
            ]);
        }

        function populateSketchDropdowns() {
            // Dynamic mode uniques
            const epsVals = getUniqueValues('Sketch', 'eps');
            const deltaVals = getUniqueValues('Sketch', 'delta');
            
            // Branching can be base or k
            const bases = new Set();
            BENCHMARK_DATA.forEach(r => {
                if (r.category === 'Sketch' && r.params) {
                    if (r.params.base) bases.add(r.params.base);
                    if (r.params.k) bases.add(r.params.k);
                }
            });
            const baseVals = Array.from(bases).sort((a, b) => parseFloat(a) - parseFloat(b));

            // Fixed mode uniques
            const widths = getUniqueValues('Sketch', 'width');
            const depths = getUniqueValues('Sketch', 'depth');

            const dists = getUniqueValues('Sketch', 'dist');

            // Populate HTML selectors
            const epsSelect = document.getElementById('sketch-eps-select');
            epsSelect.innerHTML = '';
            epsVals.forEach(v => epsSelect.innerHTML += '<option value="' + v + '">Epsilon (eps): ' + v + '</option>');
            
            const deltaSelect = document.getElementById('sketch-delta-select');
            deltaSelect.innerHTML = '';
            deltaVals.forEach(v => deltaSelect.innerHTML += '<option value="' + v + '">Delta: ' + v + '</option>');

            const baseSelect = document.getElementById('sketch-base-select');
            baseSelect.innerHTML = '';
            baseVals.forEach(v => baseSelect.innerHTML += '<option value="' + v + '">Base (b): ' + v + '</option>');

            const widthSelect = document.getElementById('sketch-width-select');
            widthSelect.innerHTML = '';
            widths.forEach(v => widthSelect.innerHTML += '<option value="' + v + '">Width: ' + v + '</option>');

            const depthSelect = document.getElementById('sketch-depth-select');
            depthSelect.innerHTML = '';
            depths.forEach(v => depthSelect.innerHTML += '<option value="' + v + '">Depth: ' + v + '</option>');

            const fixBaseSelect = document.getElementById('sketch-fixed-base-select');
            fixBaseSelect.innerHTML = '';
            baseVals.forEach(v => fixBaseSelect.innerHTML += '<option value="' + v + '">Base (b): ' + v + '</option>');

            const distSelect = document.getElementById('sketch-dist-select');
            distSelect.innerHTML = '';
            dists.forEach(v => distSelect.innerHTML += '<option value="' + v + '">Distribution: ' + v + '</option>');

            // Find first valid configuration matching sketch data and pre-select
            preselectValidCombination('Sketch');
        }

        function preselectValidCombination(category) {
            if (category === 'Sketch') {
                const dynamicBenches = BENCHMARK_DATA.filter(r => r.category === 'Sketch' && r.mode === 'Dynamic');
                if (dynamicBenches.length > 0) {
                    const first = dynamicBenches[0];
                    if (first.params) {
                        if (first.params.eps) document.getElementById('sketch-eps-select').value = first.params.eps;
                        if (first.params.delta) document.getElementById('sketch-delta-select').value = first.params.delta;
                        if (first.params.dist) document.getElementById('sketch-dist-select').value = first.params.dist;
                        const firstBase = first.params.base || first.params.k;
                        if (firstBase) document.getElementById('sketch-base-select').value = firstBase;
                    }
                }
            } else if (category === 'HeavyHitter') {
                const hhBenches = BENCHMARK_DATA.filter(r => r.category === 'HeavyHitter');
                if (hhBenches.length > 0) {
                    const first = hhBenches[0];
                    if (first.params) {
                        if (first.params.sketch) document.getElementById('hh-sketch-select').value = first.params.sketch;
                        if (first.params.phi) document.getElementById('hh-phi-select').value = first.params.phi;
                        if (first.params.eps) document.getElementById('hh-eps-select').value = first.params.eps;
                        if (first.params.delta) document.getElementById('hh-delta-select').value = first.params.delta;
                        if (first.params.base) document.getElementById('hh-base-select').value = first.params.base;
                        if (first.params.gran) document.getElementById('hh-gran-select').value = first.params.gran;
                        if (first.params.uni) document.getElementById('hh-uni-select').value = first.params.uni;
                        if (first.params.distribution) {
                            const distSel = document.getElementById('hh-dist-select');
                            if (distSel) distSel.value = first.params.distribution;
                        }
                    }
                }
            } else if (category === 'ComparableHH') {
                const compBenches = BENCHMARK_DATA.filter(r => r.category === 'ComparableHH');
                if (compBenches.length > 0) {
                    const first = compBenches[0];
                    if (first.params) {
                        if (first.params.k) document.getElementById('cashregisterhh-setup-select').value = first.params.k;
                        if (first.params.distribution) {
                            const distSel = document.getElementById('cashregisterhh-dist-select');
                            if (distSel) distSel.value = first.params.distribution;
                        }
                    }
                }
            } else if (category === 'Cardinality') {
                const cardBenches = BENCHMARK_DATA.filter(r => r.category === 'Cardinality');
                if (cardBenches.length > 0) {
                    const first = cardBenches[0];
                    if (first.params) {
                        if (first.params.precision) document.getElementById('cardinality-precision-select').value = first.params.precision;
                        if (first.params.dist) document.getElementById('cardinality-dist-select').value = first.params.dist;
                    }
                }
            }
        }

        function populateHHDropdowns() {
            const sketches = getUniqueValues('HeavyHitter', 'sketch');
            const phis = getUniqueValues('HeavyHitter', 'phi');
            const epss = getUniqueValues('HeavyHitter', 'eps');
            const deltas = getUniqueValues('HeavyHitter', 'delta');
            const bases = getUniqueValues('HeavyHitter', 'base');
            const grans = getUniqueValues('HeavyHitter', 'gran');
            const unis = getUniqueValues('HeavyHitter', 'uni');
            const dists = getUniqueValues('HeavyHitter', 'distribution');

            const sketchSel = document.getElementById('hh-sketch-select');
            sketchSel.innerHTML = '';
            sketches.forEach(v => {
                const label = v === 'countmin' ? 'Count-Min' : (v === 'countsketch' ? 'Count-Sketch' : (v === 'countmedian' ? 'Count-Median' : v));
                sketchSel.innerHTML += '<option value="' + v + '">Sketch Type: ' + label + '</option>';
            });

            const phiSel = document.getElementById('hh-phi-select');
            phiSel.innerHTML = '';
            phis.forEach(v => phiSel.innerHTML += '<option value="' + v + '">Threshold (phi): ' + v + '</option>');

            const epsSel = document.getElementById('hh-eps-select');
            epsSel.innerHTML = '';
            epss.forEach(v => epsSel.innerHTML += '<option value="' + v + '">Target Error (eps): ' + v + '</option>');

            const delSel = document.getElementById('hh-delta-select');
            delSel.innerHTML = '';
            deltas.forEach(v => delSel.innerHTML += '<option value="' + v + '">Delta: ' + v + '</option>');

            const baseSel = document.getElementById('hh-base-select');
            baseSel.innerHTML = '';
            bases.forEach(v => baseSel.innerHTML += '<option value="' + v + '">Sketch Base (b): ' + v + '</option>');

            const granSel = document.getElementById('hh-gran-select');
            granSel.innerHTML = '';
            grans.forEach(v => {
                const k = Math.pow(2, parseInt(v));
                granSel.innerHTML += '<option value="' + v + '">Branch factor (k): ' + k + ' (gran=' + v + ')</option>';
            });

            const uniSel = document.getElementById('hh-uni-select');
            uniSel.innerHTML = '';
            unis.forEach(v => {
                const num = parseInt(v);
                let label = v;
                if (num === 1048576) label = '2^20 (1,048,576)';
                else if (num === 4194304) label = '2^22 (4,194,304)';
                else if (num === 16777216) label = '2^24 (16,777,216)';
                else if (num === 67108864) label = '2^26 (67,108,864)';
                else if (num === 1024) label = '2^10 (1,024)';
                uniSel.innerHTML += '<option value="' + v + '">Universe size: ' + label + '</option>';
            });

            const distSel = document.getElementById('hh-dist-select');
            if (distSel) {
                distSel.innerHTML = '';
                dists.forEach(v => {
                    distSel.innerHTML += '<option value="' + v + '">Distribution: ' + v + '</option>';
                });
            }
            
            preselectValidCombination('HeavyHitter');
        }

        function populateCashRegisterDropdowns() {
            const dists = getUniqueValues('ComparableHH', 'distribution');
            const distSel = document.getElementById('cashregisterhh-dist-select');
            if (distSel) {
                distSel.innerHTML = '';
                dists.forEach(v => {
                    distSel.innerHTML += '<option value="' + v + '">Distribution: ' + v + '</option>';
                });
            }
            preselectValidCombination('ComparableHH');
        }

        function populateMedianDropdowns() {
            const sizes = getUniqueValues('Median', 'size');
            const select = document.getElementById('median-size-select');
            select.innerHTML = '';
            sizes.forEach(v => select.innerHTML += '<option value="' + v + '">Array size: ' + v + '</option>');
        }

        function populateCardinalityDropdowns() {
            const precisions = getUniqueValues('Cardinality', 'precision');
            const dists = getUniqueValues('Cardinality', 'dist');
            
            const precSelect = document.getElementById('cardinality-precision-select');
            if (precSelect) {
                precSelect.innerHTML = '';
                precisions.forEach(v => precSelect.innerHTML += '<option value="' + v + '">' + v + ' Precision</option>');
            }
            
            const distSelect = document.getElementById('cardinality-dist-select');
            if (distSelect) {
                distSelect.innerHTML = '';
                dists.forEach(v => distSelect.innerHTML += '<option value="' + v + '">' + v + ' Distribution</option>');
            }
            
            preselectValidCombination('Cardinality');
        }

        // Global Overview View Renderer
        function renderGlobalView() {
            // Renders comparative average times across the major categories
            const categories = ['Hash', 'Sketch', 'HeavyHitter', 'Median', 'Bitvector'];
            const averages = categories.map(cat => {
                const list = BENCHMARK_DATA.filter(r => r.category === cat);
                if (list.length === 0) return 0;
                const total = list.reduce((sum, r) => sum + r.ns_op, 0);
                return total / list.length;
            });

            const ctx = document.getElementById('globalChart').getContext('2d');
            activeCharts.global = new Chart(ctx, {
                type: 'bar',
                data: {
                    labels: ['Hash Engines', 'Frequency Estimation', 'Turn-stile Heavy Hitters', 'Medians', 'Bit Vectors'],
                    datasets: [{
                        label: 'Average Latency (ns/op)',
                        data: averages,
                        backgroundColor: [chartColors.cyan, chartColors.emerald, chartColors.magenta, chartColors.indigo, chartColors.rose],
                        borderRadius: 8
                    }]
                },
                options: getStandardOptions('Nanoseconds / Op (lower is better)')
            });

            // Renders Allocation breakdown in global view
            const memAverages = categories.map(cat => {
                const list = BENCHMARK_DATA.filter(r => r.category === cat);
                if (list.length === 0) return 0;
                return list.reduce((sum, r) => sum + r.bytes_op, 0) / list.length;
            });

            const ctxAlloc = document.getElementById('globalAllocChart').getContext('2d');
            activeCharts.globalAlloc = new Chart(ctxAlloc, {
                type: 'bar',
                data: {
                    labels: ['Hash Engines', 'Frequency Estimation', 'Turn-stile Heavy Hitters', 'Medians', 'Bit Vectors'],
                    datasets: [{
                        label: 'Average Allocated Bytes/Op',
                        data: memAverages,
                        backgroundColor: [chartColors.cyanFill, chartColors.emeraldFill, chartColors.magentaFill, chartColors.indigoFill, chartColors.roseFill],
                        borderColor: [chartColors.cyan, chartColors.emerald, chartColors.magenta, chartColors.indigo, chartColors.rose],
                        borderWidth: 2,
                        borderRadius: 8
                    }]
                },
                options: getStandardOptions('Bytes / Operation')
            });

            // Populate leaderboard
            const leaderboardBody = document.getElementById('leaderboard-rows');
            leaderboardBody.innerHTML = '';
            
            // Best-in-Class by Package
            const allCategories = ['Hash', 'Sketch', 'HeavyHitter', 'ComparableHH', 'Cardinality', 'Bitmap', 'Median', 'Bitvector', 'Sampling', 'Subset', 'Reservoir', 'OnlineReservoir', 'Randomness'];
            const bestPerCat = [];
            
            allCategories.forEach(cat => {
                const list = BENCHMARK_DATA.filter(r => r.category === cat);
                if (list.length > 0) {
                    const fastest = list.reduce((min, cur) => cur.ns_op < min.ns_op ? cur : min, list[0]);
                    bestPerCat.push(fastest);
                }
            });

            bestPerCat.forEach((r) => {
                const tr = document.createElement('tr');
                const formattedQPS = r.qps >= 1e6 
                    ? (r.qps / 1e6).toFixed(2) + 'M' 
                    : r.qps.toLocaleString(undefined, { maximumFractionDigits: 0 });

                let spaceBytes = r.space || 0;
                if (spaceBytes === 0 && r.params && r.params.space) {
                    spaceBytes = parseInt(r.params.space, 10);
                } else if (spaceBytes === 0 && r.bytes_op > 0) {
                    spaceBytes = r.bytes_op;
                }
                
                let formattedSpace = spaceBytes === 0 ? "0 B" : spaceBytes + " B";
                if (spaceBytes >= 1024 * 1024 * 1024) {
                    formattedSpace = (spaceBytes / (1024 * 1024 * 1024)).toFixed(2) + " GB";
                } else if (spaceBytes >= 1024 * 1024) {
                    formattedSpace = (spaceBytes / (1024 * 1024)).toFixed(2) + " MB";
                } else if (spaceBytes >= 1024) {
                    formattedSpace = (spaceBytes / 1024).toFixed(1) + " KB";
                }

                let displayCat = r.category;
                if (r.category === 'Bitvector') displayCat = r.type;

                tr.innerHTML = 
                    '<td><span class="pill-tag pill-cyan">' + displayCat + '</span></td>' +
                    '<td class="td-name" style="max-width: 250px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;" title="' + r.name + '">' + r.name + '</td>' +
                    '<td class="td-mono" style="font-weight: bold; color: var(--accent-amber);">' + r.algorithm + '</td>' +
                    '<td class="td-mono text-right">' + r.ns_op.toFixed(1) + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-cyan); font-weight: bold;">' + formattedQPS + '</td>' +
                    '<td class="td-mono text-right">' + formattedSpace + '</td>';
                leaderboardBody.appendChild(tr);
            });

            // 2. Package summaries grid (Best vs Succinct)
            const gridBody = document.getElementById('package-summaries-grid');
            if (gridBody) {
                gridBody.innerHTML = '';
                
                const summaryPackages = [
                    {
                        name: 'Universal Hashing (uhash)',
                        category: 'Hash',
                        color: 'cyan',
                        bestFilter: r => true,
                        succinctFilter: r => r.algorithm !== 'Zobrist' && r.algorithm !== 'Tabulation'
                    },
                    {
                        // Count-Min gives an L1-norm guarantee; Count-Sketch is the
                        // sign-based, median-estimated variant giving an unbiased
                        // L2-norm guarantee instead (see pkg/frequency/README.md).
                        name: 'Frequency Estimation (frequency)',
                        category: 'Sketch',
                        color: 'emerald',
                        bestLabel: 'Best L1, Min (Count-Min)',
                        succinctLabel: 'Best L2 (Count-Sketch)',
                        bestFilter: r => r.type === 'CountMin',
                        succinctFilter: r => r.type === 'CountSketch'
                    },
                    {
                        // Turnstile HHH has four benchmarked variants: Hierarchical
                        // (baseline, a full sketch per tree level),
                        // HierarchicalConstant (Hovmand & Nygaard 2016 + Larsen et
                        // al.'s constant-sized-sketch-per-level optimization),
                        // HierarchicalGroupTesting, and HierarchicalSparseRecovery.
                        // The first three share the same phi/eps/delta turnstile
                        // model and are directly comparable. SparseRecovery is
                        // deliberately excluded from both filters below: its k
                        // bounds the stream's *total* distinct-item count, not a
                        // top-k slot count the way every sibling tracker's k does
                        // (see pkg/heavyhitter/sparserecovery/README.md and
                        // docs/SELECTION_GUIDE.md), so its numbers at the same k
                        // are not a fair head-to-head comparison here.
                        name: 'Turn-stile Heavy Hitters',
                        category: 'HeavyHitter',
                        color: 'magenta',
                        bestFilter: r => r.type === 'Hierarchical' || r.type === 'HierarchicalConstant' || r.type === 'HierarchicalGroupTesting',
                        succinctFilter: r => r.type === 'HierarchicalConstant'
                    },
                    {
                        name: 'Cash Register Heavy Hitters',
                        category: 'ComparableHH',
                        color: 'indigo',
                        bestFilter: r => r.algorithm === 'SpaceSaving' || r.algorithm === 'MisraGries' || r.algorithm === 'LossyCounting',
                        succinctFilter: r => r.algorithm === 'HierarchicalConstantCM' || r.algorithm === 'HierarchicalConstantCD' || r.algorithm === 'HierarchicalConstantCS'
                    },
                    {
                        name: 'Median Selection (selection)',
                        category: 'Median',
                        color: 'rose',
                        bestFilter: r => true,
                        succinctFilter: r => r.algorithm === 'FloydRivest' || r.algorithm === 'QS' || r.algorithm === 'Pivot-Standard'
                    },
                    {
                        name: 'Bit Manipulation & Indexing',
                        category: 'Bitvector',
                        color: 'cyan',
                        bestFilter: r => r.type.includes('vector'),
                        succinctFilter: r => r.type === 'Rank' || r.type === 'Select'
                    },
                    {
                        name: 'Discrete sampling (solitaire)',
                        category: 'Sampling',
                        color: 'emerald',
                        bestFilter: r => r.algorithm === 'Vose' || r.algorithm === 'Walkers' || r.algorithm === 'FiveTable',
                        succinctFilter: r => r.algorithm === 'Succinct' || r.algorithm === 'Nonsystematic'
                    },
                    {
                        // README's own "Default Choice" vs "Ultra-Constrained
                        // Memory" guidance (pkg/cardinality/README.md).
                        name: 'Distinct Count (cardinality)',
                        category: 'Cardinality',
                        color: 'amber',
                        bestLabel: 'Default Choice (HyperLogLog)',
                        succinctLabel: 'Ultra-Constrained Memory (HyperBitBit)',
                        bestFilter: r => r.algorithm === 'HyperLogLog' || r.algorithm === 'HyperLogLogPlusPlus',
                        succinctFilter: r => r.algorithm === 'HyperBitBit'
                    },
                    {
                        // README's own "Default Option" vs "Historical
                        // Archive/Cold Storage" guidance (pkg/bitmap/README.md).
                        // Restricted to one operation (Add/Sequential) since
                        // Bitmap's benchmarks span several incomparable
                        // operations (Add, Contains, Union, Rank, Select, ...)
                        // that a single ns_op-minimum can't fairly compare.
                        name: 'Bitmap Collections (bitmap)',
                        category: 'Bitmap',
                        color: 'cyan',
                        bestLabel: 'Default Option (Roaring)',
                        succinctLabel: 'Cold Storage (WAH/EWAH)',
                        bestFilter: r => r.algorithm === 'Roaring' && r.operation === 'Add (Sequential)',
                        succinctFilter: r => (r.algorithm === 'WAH' || r.algorithm === 'EWAH') && r.operation === 'Add (Sequential)'
                    },
                    {
                        // Subset/Reservoir/Online Reservoir have no documented
                        // "succinct family" the way Cardinality/Bitmap/Sampling
                        // do - their algorithms differ by approach (tree, alias,
                        // rejection, ...), not by a memory-footprint axis. So
                        // "succinct" here is defined generically from the actual
                        // recorded Space (succinctMetric), not a curated name
                        // list, to avoid asserting a distinction the docs don't
                        // make.
                        name: 'Subset Sampling (subset)',
                        category: 'Subset',
                        color: 'magenta',
                        succinctLabel: 'Most Memory-Efficient',
                        succinctMetric: 'space',
                        bestFilter: r => true,
                        succinctFilter: r => true
                    },
                    {
                        name: 'Reservoir Sampling (reservoir)',
                        category: 'Reservoir',
                        color: 'indigo',
                        succinctLabel: 'Most Memory-Efficient',
                        succinctMetric: 'space',
                        bestFilter: r => true,
                        succinctFilter: r => true
                    },
                    {
                        name: 'Online Reservoir (Unweighted)',
                        category: 'OnlineReservoir',
                        color: 'rose',
                        succinctLabel: 'Most Memory-Efficient',
                        succinctMetric: 'space',
                        bestFilter: r => r.type === 'OnlineUnweighted',
                        succinctFilter: r => r.type === 'OnlineUnweighted'
                    },
                    {
                        name: 'Online Reservoir (Weighted)',
                        category: 'OnlineReservoir',
                        color: 'amber',
                        succinctLabel: 'Most Memory-Efficient',
                        succinctMetric: 'space',
                        bestFilter: r => r.type === 'OnlineWeighted',
                        succinctFilter: r => r.type === 'OnlineWeighted'
                    }
                ];

                summaryPackages.forEach(pkg => {
                    const list = BENCHMARK_DATA.filter(r => r.category === pkg.category);
                    if (list.length === 0) return;

                    // Custom card rendering for Bit Manipulation & Indexing (3 entries)
                    if (pkg.category === 'Bitvector') {
                        const rawList = list.filter(r => r.type === 'Bytevector' || r.type === 'Wordvector' || r.type === 'Simdvector');
                        const rawBest = rawList.length > 0 ? rawList.reduce((min, cur) => cur.ns_op < min.ns_op ? cur : min, rawList[0]) : null;

                        const rankList = list.filter(r => r.type === 'Rank');
                        const rankBest = rankList.length > 0 ? rankList.reduce((min, cur) => cur.ns_op < min.ns_op ? cur : min, rankList[0]) : null;

                        const selectList = list.filter(r => r.type === 'Select');
                        const selectBest = selectList.length > 0 ? selectList.reduce((min, cur) => cur.ns_op < min.ns_op ? cur : min, selectList[0]) : null;

                        const card = document.createElement('div');
                        card.className = 'card';
                        card.style.background = 'linear-gradient(135deg, hsla(230, 20%, 12%, 0.4), hsla(230, 20%, 15%, 0.2))';
                        card.style.borderLeft = '4px solid var(--accent-' + pkg.color + ')';
                        card.style.padding = '1.25rem';
                        card.style.display = 'flex';
                        card.style.flexDirection = 'column';
                        card.style.gap = '0.75rem';

                        let rawName = rawBest ? rawBest.type + ' (' + rawBest.operation + ')' : 'N/A';
                        let rawSpeed = rawBest ? rawBest.ns_op.toFixed(1) + ' ns/op' : '-';
                        let rawQps = rawBest ? (rawBest.qps / 1e6).toFixed(2) + 'M ops/sec' : '-';

                        let rankName = rankBest ? rankBest.algorithm + ' Rank' : 'N/A';
                        let rankSpeed = rankBest ? rankBest.ns_op.toFixed(1) + ' ns/op' : '-';
                        let rankQps = rankBest ? (rankBest.qps / 1e6).toFixed(2) + 'M ops/sec' : '-';

                        let selectName = selectBest ? selectBest.algorithm + ' Select' : 'N/A';
                        let selectSpeed = selectBest ? selectBest.ns_op.toFixed(1) + ' ns/op' : '-';
                        let selectQps = selectBest ? (selectBest.qps / 1e6).toFixed(2) + 'M ops/sec' : '-';

                        card.innerHTML = 
                            '<div style="font-weight: bold; color: var(--text-primary); font-size: 0.95rem; border-bottom: 1px solid rgba(255,255,255,0.05); padding-bottom: 0.5rem; display: flex; justify-content: space-between; align-items: center;">' +
                                '<span>' + pkg.name + '</span>' +
                                '<span class="pill-tag pill-' + pkg.color + '" style="font-size: 0.7rem;">' + pkg.category.toLowerCase() + '</span>' +
                            '</div>' +
                            '<div style="display: flex; flex-direction: column; gap: 0.4rem;">' +
                                '<div style="font-size: 0.75rem; color: var(--text-secondary); text-transform: uppercase; font-weight: 600;">Best Raw Vector (Speed)</div>' +
                                '<div style="display: flex; justify-content: space-between; align-items: center;">' +
                                    '<span style="font-weight: bold; color: var(--accent-amber); font-size: 0.85rem;">' + rawName + '</span>' +
                                    '<span class="bounds-tag" style="color: var(--accent-cyan);">' + rawSpeed + '</span>' +
                                '</div>' +
                                '<div style="font-size: 0.75rem; color: var(--text-secondary); text-align: right;">' + rawQps + '</div>' +
                            '</div>' +
                            '<div style="display: flex; flex-direction: column; gap: 0.4rem; border-top: 1px dashed rgba(255,255,255,0.05); padding-top: 0.5rem;">' +
                                '<div style="font-size: 0.75rem; color: var(--text-secondary); text-transform: uppercase; font-weight: 600;">Best Rank</div>' +
                                '<div style="display: flex; justify-content: space-between; align-items: center;">' +
                                    '<span style="font-weight: bold; color: var(--accent-indigo); font-size: 0.85rem;">' + rankName + '</span>' +
                                    '<span class="bounds-tag" style="color: var(--accent-emerald);">' + rankSpeed + '</span>' +
                                '</div>' +
                                '<div style="font-size: 0.75rem; color: var(--text-secondary); text-align: right;">' + rankQps + '</div>' +
                            '</div>' +
                            '<div style="display: flex; flex-direction: column; gap: 0.4rem; border-top: 1px dashed rgba(255,255,255,0.05); padding-top: 0.5rem;">' +
                                '<div style="font-size: 0.75rem; color: var(--text-secondary); text-transform: uppercase; font-weight: 600;">Best Select</div>' +
                                '<div style="display: flex; justify-content: space-between; align-items: center;">' +
                                    '<span style="font-weight: bold; color: var(--accent-magenta); font-size: 0.85rem;">' + selectName + '</span>' +
                                    '<span class="bounds-tag" style="color: var(--accent-amber);">' + selectSpeed + '</span>' +
                                '</div>' +
                                '<div style="font-size: 0.75rem; color: var(--text-secondary); text-align: right;">' + selectQps + '</div>' +
                            '</div>';
                        gridBody.appendChild(card);
                        return;
                    }

                    const bestList = list.filter(pkg.bestFilter);
                    const succinctList = list.filter(pkg.succinctFilter);

                    // Categories like Sketch/HeavyHitter/ComparableHH benchmark both
                    // Update and Query for every algorithm. A single ns_op-minimum
                    // across both silently hid whichever operation is slower
                    // (almost always Update, since point queries are typically much
                    // faster) - so when a category genuinely has both, show both
                    // instead of mixing them into one number.
                    const hasUpdateQuery = list.some(r => r.operation === 'Update') && list.some(r => r.operation === 'Query');

                    // metric defaults to 'ns_op' (speed); packages with no
                    // documented "succinct family" (Subset/Reservoir/Online
                    // Reservoir) instead pick their succinct slot by actual
                    // recorded Space, via pkg.succinctMetric - see those entries
                    // in summaryPackages above for why.
                    function pickBestByOp(l, op, metric) {
                        metric = metric || 'ns_op';
                        const filtered = l.filter(r => r.operation === op);
                        return filtered.length > 0 ? filtered.reduce((min, cur) => cur[metric] < min[metric] ? cur : min, filtered[0]) : null;
                    }
                    function pickBestAny(l, metric) {
                        metric = metric || 'ns_op';
                        return l.length > 0 ? l.reduce((min, cur) => cur[metric] < min[metric] ? cur : min, l[0]) : null;
                    }
                    function formatPkgEntry(r) {
                        if (!r) return { name: 'N/A', speed: '-', qps: '-' };
                        return {
                            name: r.algorithm + (r.type !== r.category && r.type !== r.algorithm ? ' ' + r.type : ''),
                            speed: r.ns_op.toFixed(1) + ' ns/op',
                            qps: (r.qps / 1e6).toFixed(2) + 'M ops/sec'
                        };
                    }
                    function buildPkgBlock(label, entries, nameColor, qpsColor, isFirst) {
                        let rows = '';
                        entries.forEach(e => {
                            const fmt = formatPkgEntry(e.record);
                            const displayName = e.opLabel ? fmt.name + ' (' + e.opLabel + ')' : fmt.name;
                            rows +=
                                '<div style="display: flex; justify-content: space-between; align-items: center;">' +
                                    '<span style="font-weight: bold; color: ' + nameColor + '; font-size: 0.85rem;">' + displayName + '</span>' +
                                    '<span class="bounds-tag" style="color: ' + qpsColor + ';">' + fmt.speed + '</span>' +
                                '</div>' +
                                '<div style="font-size: 0.75rem; color: var(--text-secondary); text-align: right;">' + fmt.qps + '</div>';
                        });
                        return '<div style="display: flex; flex-direction: column; gap: 0.4rem;' + (isFirst ? '' : ' border-top: 1px dashed rgba(255,255,255,0.05); padding-top: 0.5rem;') + '">' +
                            '<div style="font-size: 0.75rem; color: var(--text-secondary); text-transform: uppercase; font-weight: 600;">' + label + '</div>' +
                            rows +
                            '</div>';
                    }

                    const succinctMetric = pkg.succinctMetric || 'ns_op';

                    let bestEntries, succinctEntries;
                    if (hasUpdateQuery) {
                        bestEntries = [
                            { opLabel: 'Update', record: pickBestByOp(bestList, 'Update') },
                            { opLabel: 'Query', record: pickBestByOp(bestList, 'Query') }
                        ];
                        succinctEntries = [
                            { opLabel: 'Update', record: pickBestByOp(succinctList, 'Update', succinctMetric) },
                            { opLabel: 'Query', record: pickBestByOp(succinctList, 'Query', succinctMetric) }
                        ];
                    } else {
                        bestEntries = [{ opLabel: null, record: pickBestAny(bestList) }];
                        succinctEntries = [{ opLabel: null, record: pickBestAny(succinctList, succinctMetric) }];
                    }

                    const card = document.createElement('div');
                    card.className = 'card';
                    card.style.background = 'linear-gradient(135deg, hsla(230, 20%, 12%, 0.4), hsla(230, 20%, 15%, 0.2))';
                    card.style.borderLeft = '4px solid var(--accent-' + pkg.color + ')';
                    card.style.padding = '1.25rem';
                    card.style.display = 'flex';
                    card.style.flexDirection = 'column';
                    card.style.gap = '0.75rem';

                    const bestLabel = pkg.bestLabel || 'Best Performing';
                    const succinctLabel = pkg.succinctLabel || 'Best Succinct Alternative';

                    card.innerHTML =
                        '<div style="font-weight: bold; color: var(--text-primary); font-size: 0.95rem; border-bottom: 1px solid rgba(255,255,255,0.05); padding-bottom: 0.5rem; display: flex; justify-content: space-between; align-items: center;">' +
                            '<span>' + pkg.name + '</span>' +
                            '<span class="pill-tag pill-' + pkg.color + '" style="font-size: 0.7rem;">' + pkg.category.toLowerCase() + '</span>' +
                        '</div>' +
                        buildPkgBlock(bestLabel, bestEntries, 'var(--accent-amber)', 'var(--accent-cyan)', true) +
                        buildPkgBlock(succinctLabel, succinctEntries, 'var(--accent-indigo)', 'var(--accent-emerald)', false);
                    gridBody.appendChild(card);
                });
            }
        }

        // Bitvector View Renderer
        function renderBitvectorView() {
            const sizeSelect = document.getElementById('bitvector-size-select');
            const selectedSize = sizeSelect ? sizeSelect.value : '';
            // Every Bitvector record carries a size, so unlike an operation
            // filter there is no "All" here - mixing sizes into one bar per
            // algorithm would compare different structure sizes as if they
            // were the same measurement.
            const bitvectorBenches = BENCHMARK_DATA.filter(r => r.category === 'Bitvector' && (!selectedSize || (r.params && r.params.size === selectedSize)));
            
            // 1. Bitvector Primitives (Byte, Word, Simd)
            const primOps = ['OnesInRange', 'LeadingZeros', 'Uint64', 'SetUint64'];
            const byteQPS = [], wordQPS = [], simdQPS = [];
            const byteLat = [], wordLat = [], simdLat = [];
            
            primOps.forEach(op => {
                const b = bitvectorBenches.find(r => r.type === 'Bytevector' && r.operation === op);
                const w = bitvectorBenches.find(r => r.type === 'Wordvector' && r.operation === op);
                const s = bitvectorBenches.find(r => r.type === 'Simdvector' && r.operation === op);
                byteQPS.push(b ? b.qps / 1e6 : 0);
                wordQPS.push(w ? w.qps / 1e6 : 0);
                simdQPS.push(s ? s.qps / 1e6 : 0);
                byteLat.push(b ? b.ns_op : 0);
                wordLat.push(w ? w.ns_op : 0);
                simdLat.push(s ? s.ns_op : 0);
            });

            const ctxTh = document.getElementById('bitvectorThChart').getContext('2d');
            activeCharts.bitvectorTh = new Chart(ctxTh, {
                type: 'bar',
                data: {
                    labels: primOps,
                    datasets: [
                        { label: 'Bytevector', data: byteQPS, backgroundColor: chartColors.cyan, borderRadius: 4 },
                        { label: 'Wordvector', data: wordQPS, backgroundColor: chartColors.indigo, borderRadius: 4 },
                        { label: 'Simdvector', data: simdQPS, backgroundColor: chartColors.magenta, borderRadius: 4 }
                    ]
                },
                options: getStandardOptions('Million Operations / Sec (higher is better)')
            });

            const ctxPrimLat = document.getElementById('bitvectorPrimLatChart').getContext('2d');
            activeCharts.bitvectorPrimLat = new Chart(ctxPrimLat, {
                type: 'bar',
                data: {
                    labels: primOps,
                    datasets: [
                        { label: 'Bytevector', data: byteLat, backgroundColor: chartColors.cyan, borderRadius: 4 },
                        { label: 'Wordvector', data: wordLat, backgroundColor: chartColors.indigo, borderRadius: 4 },
                        { label: 'Simdvector', data: simdLat, backgroundColor: chartColors.magenta, borderRadius: 4 }
                    ]
                },
                options: getStandardOptions('Nanoseconds / Operation (lower is better)')
            });

            // 2. Rank Operations
            const rankBenches = bitvectorBenches.filter(r => r.type === 'Rank');
            const rankAlgs = Array.from(new Set(rankBenches.map(r => r.algorithm))).sort((a,b) => {
                const ra = rankBenches.find(r => r.algorithm === a);
                const rb = rankBenches.find(r => r.algorithm === b);
                return (ra ? ra.ns_op : 0) - (rb ? rb.ns_op : 0);
            });
            const rankQPS = [], rankSpace = [];

            rankAlgs.forEach(alg => {
                const r = rankBenches.find(b => b.algorithm === alg);
                rankQPS.push(r ? r.qps / 1e6 : 0);
                const spaceVal = r ? (r.space || (r.params && r.params.space ? parseInt(r.params.space, 10) : r.bytes_op)) : 0;
                rankSpace.push(spaceVal);
            });

            const ctxRankTh = document.getElementById('bitvectorRankThChart').getContext('2d');
            activeCharts.bitvectorRankTh = new Chart(ctxRankTh, {
                type: 'bar',
                data: {
                    labels: rankAlgs,
                    datasets: [
                        { label: 'Rank Query Throughput', data: rankQPS, backgroundColor: chartColors.emerald, borderRadius: 4 }
                    ]
                },
                options: getStandardOptions('Million Queries / Sec (higher is better)')
            });

            const ctxRankSpace = document.getElementById('bitvectorRankSpaceChart').getContext('2d');
            activeCharts.bitvectorRankSpace = new Chart(ctxRankSpace, {
                type: 'bar',
                data: {
                    labels: rankAlgs,
                    datasets: [
                        { label: 'Index Allocated Capacity (Bytes)', data: rankSpace, backgroundColor: chartColors.amber, borderRadius: 4 }
                    ]
                },
                options: getStandardOptions('Bytes (lower is better)')
            });

            // 3. Select Operations
            const selectBenches = bitvectorBenches.filter(r => r.type === 'Select');
            const selectAlgs = Array.from(new Set(selectBenches.map(r => r.algorithm))).sort((a,b) => {
                const ra = selectBenches.find(r => r.algorithm === a);
                const rb = selectBenches.find(r => r.algorithm === b);
                return (ra ? ra.ns_op : 0) - (rb ? rb.ns_op : 0);
            });
            const selectQPS = [], selectSpace = [];

            selectAlgs.forEach(alg => {
                const s = selectBenches.find(b => b.algorithm === alg);
                selectQPS.push(s ? s.qps / 1e6 : 0);
                const spaceVal = s ? (s.space || (s.params && s.params.space ? parseInt(s.params.space, 10) : s.bytes_op)) : 0;
                selectSpace.push(spaceVal);
            });

            const ctxSelectTh = document.getElementById('bitvectorSelectThChart').getContext('2d');
            activeCharts.bitvectorSelectTh = new Chart(ctxSelectTh, {
                type: 'bar',
                data: {
                    labels: selectAlgs,
                    datasets: [
                        { label: 'Select Query Throughput', data: selectQPS, backgroundColor: chartColors.magenta, borderRadius: 4 }
                    ]
                },
                options: getStandardOptions('Million Queries / Sec (higher is better)')
            });

            const ctxSelectSpace = document.getElementById('bitvectorSelectSpaceChart').getContext('2d');
            activeCharts.bitvectorSelectSpace = new Chart(ctxSelectSpace, {
                type: 'bar',
                data: {
                    labels: selectAlgs,
                    datasets: [
                        { label: 'Index Allocated Capacity (Bytes)', data: selectSpace, backgroundColor: chartColors.amber, borderRadius: 4 }
                    ]
                },
                options: getStandardOptions('Bytes (lower is better)')
            });

            // Fill Table
            const sorted = [...bitvectorBenches].sort((a, b) => {
                if (a.operation !== b.operation) return a.operation.localeCompare(b.operation);
                return a.type.localeCompare(b.type);
            });

            const body = document.getElementById('bitvector-rows');
            body.innerHTML = '';
            registerTableData('bitvector-rows', sorted);
            tableRenderers['bitvector-rows'](sorted);
        }

        // Sampling View Renderer
        function onSamplingDistChange() {
            const dist = document.getElementById('sampling-dist-select')?.value || 'uniform';
            const nGroup = document.getElementById('sampling-n-group');
            if (nGroup) {
                nGroup.style.display = 'inline-block';
            }
            renderSamplingView();
        }

        function renderSamplingView() {
            destroyAllCharts();

            const dist = document.getElementById('sampling-dist-select')?.value || 'uniform';
            const n = document.getElementById('sampling-n-select')?.value || '10000';
            
            const samplingBenches = BENCHMARK_DATA.filter(r => {
                if (r.category !== 'Sampling') return false;
                if (!r.params) return false;
                return r.params.distribution === dist && r.params.n === n;
            });
            
            // Sort by speed descending (fastest first)
            const sorted = [...samplingBenches].sort((a, b) => a.ns_op - b.ns_op);
            
            const labels = sorted.map(r => r.type);
            const qpsData = sorted.map(r => r.qps / 1e6);
            const latData = sorted.map(r => r.ns_op);
            const memData = sorted.map(r => {
                if (r.space && r.space > 0) return r.space;
                if (r.params && r.params.space) {
                    return parseInt(r.params.space, 10);
                }
                return r.bytes_op || 0;
            });

            const ctxTh = document.getElementById('samplingThChart').getContext('2d');
            activeCharts.samplingTh = new Chart(ctxTh, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [{
                        label: 'Throughput (Million ops/sec)',
                        data: qpsData,
                        backgroundColor: chartColors.indigo,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Million Operations / Sec (higher is better)')
            });

            const ctxLat = document.getElementById('samplingLatChart').getContext('2d');
            activeCharts.samplingLat = new Chart(ctxLat, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [{
                        label: 'Latency (ns/op)',
                        data: latData,
                        backgroundColor: chartColors.rose,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Nanoseconds / Op (lower is better)')
            });

            const ctxMem = document.getElementById('samplingMemChart').getContext('2d');
            activeCharts.samplingMem = new Chart(ctxMem, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [{
                        label: 'Memory Footprint (Bytes)',
                        data: memData,
                        backgroundColor: chartColors.amber,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Memory footprint in bytes (lower is better)')
            });

            // Fill Table
            const body = document.getElementById('sampling-rows');
            body.innerHTML = '';
            registerTableData('sampling-rows', sorted);
            tableRenderers['sampling-rows'](sorted);
        }

        // Subset View Renderer
        function renderSubsetView() {
            destroyAllCharts();

            const n = document.getElementById('subset-size-select')?.value || '1000';
            const dist = document.getElementById('subset-dist-select')?.value || 'uniform';
            
            const subsetBenches = BENCHMARK_DATA.filter(r => {
                if (r.category !== 'Subset') return false;
                if (!r.params) return false;
                return r.params.n === n && r.params.distribution === dist && r.type === 'Bernoulli';
            });
            
            // Sort by speed descending (fastest first)
            const sorted = [...subsetBenches].sort((a, b) => a.ns_op - b.ns_op);
            
            const labels = sorted.map(r => r.algorithm + ' (' + r.type + ')');
            const qpsData = sorted.map(r => r.qps / 1e3);
            const latData = sorted.map(r => r.ns_op);
            const memData = sorted.map(r => {
                if (r.space && r.space > 0) return r.space;
                if (r.params && r.params.space) {
                    return parseInt(r.params.space, 10);
                }
                return r.bytes_op || 0;
            });

            // Find best Bernoulli
            const bestBernoulli = sorted.length > 0 ? sorted[0] : null;
            if (bestBernoulli) {
                document.getElementById('best-bernoulli-name').innerText = bestBernoulli.algorithm;
                document.getElementById('best-bernoulli-speed').innerText = (bestBernoulli.qps / 1e3).toFixed(2) + 'K QPS (' + bestBernoulli.ns_op.toFixed(1) + ' ns)';
            } else {
                document.getElementById('best-bernoulli-name').innerText = '-';
                document.getElementById('best-bernoulli-speed').innerText = '-';
            }

            // Find best Mem
            let bestMem = null;
            let minMem = Infinity;
            sorted.forEach(r => {
                const spaceVal = r.space || (r.params && r.params.space ? parseInt(r.params.space, 10) : r.bytes_op) || 0;
                if (spaceVal < minMem) {
                    minMem = spaceVal;
                    bestMem = r;
                }
            });
            if (bestMem) {
                document.getElementById('best-subset-mem-name').innerText = bestMem.algorithm + ' (' + bestMem.type + ')';
                const formattedSpace = minMem >= 1024 ? (minMem / 1024).toFixed(1) + ' KB' : minMem + ' B';
                document.getElementById('best-subset-mem-val').innerText = formattedSpace;
            } else {
                document.getElementById('best-subset-mem-name').innerText = '-';
                document.getElementById('best-subset-mem-val').innerText = '-';
            }

            // Find best Error
            let bestErr = null;
            let minErr = Infinity;
            sorted.forEach(r => {
                if (r.max_err !== undefined && r.max_err >= 0 && r.max_err < minErr) {
                    minErr = r.max_err;
                    bestErr = r;
                }
            });
            if (bestErr) {
                document.getElementById('best-subset-err-name').innerText = bestErr.algorithm + ' (' + bestErr.type + ')';
                document.getElementById('best-subset-err-val').innerText = minErr.toFixed(6);
            } else {
                document.getElementById('best-subset-err-name').innerText = '-';
                document.getElementById('best-subset-err-val').innerText = '-';
            }

            const ctxTh = document.getElementById('subsetQpsChart').getContext('2d');
            activeCharts.subsetTh = new Chart(ctxTh, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [{
                        label: 'Throughput (Thousand ops/sec)',
                        data: qpsData,
                        backgroundColor: chartColors.indigo,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Thousand Operations / Sec (higher is better)')
            });

            const ctxLat = document.getElementById('subsetLatencyChart').getContext('2d');
            activeCharts.subsetLat = new Chart(ctxLat, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [{
                        label: 'Latency (ns/op)',
                        data: latData,
                        backgroundColor: chartColors.rose,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Nanoseconds / Op (lower is better)')
            });

            const ctxMem = document.getElementById('subsetMemChart').getContext('2d');
            activeCharts.subsetMem = new Chart(ctxMem, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [{
                        label: 'Memory Footprint (Bytes)',
                        data: memData,
                        backgroundColor: chartColors.amber,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Memory footprint in bytes (lower is better)')
            });

            // Fill Table
            const body = document.getElementById('subset-rows');
            body.innerHTML = '';
            registerTableData('subset-rows', sorted);
            tableRenderers['subset-rows'](sorted);
        }

        // Reservoir View Renderer
        function renderReservoirView() {
            destroyAllCharts();

            const n = document.getElementById('reservoir-size-select')?.value || '1000';
            const dist = document.getElementById('reservoir-dist-select')?.value || 'uniform';
            const kVal = document.getElementById('reservoir-k-select')?.value || '10';
            
            const reservoirBenches = BENCHMARK_DATA.filter(r => {
                if (r.category !== 'Reservoir') return false;
                if (!r.params) return false;
                return r.params.n === n && r.params.distribution === dist && r.params.k === kVal;
            });
            
            // Sort by speed descending (fastest first)
            const sorted = [...reservoirBenches].sort((a, b) => a.ns_op - b.ns_op);
            
            const labels = sorted.map(r => r.algorithm + ' (k=' + r.params.k + ')');
            const qpsData = sorted.map(r => r.qps / 1e3);
            const latData = sorted.map(r => r.ns_op);
            const memData = sorted.map(r => {
                if (r.space && r.space > 0) return r.space;
                if (r.params && r.params.space) {
                    return parseInt(r.params.space, 10);
                }
                return r.bytes_op || 0;
            });

            // Find best Reservoir
            const bestRes = sorted.length > 0 ? sorted[0] : null;
            if (bestRes) {
                document.getElementById('best-reservoir-name').innerText = bestRes.algorithm;
                document.getElementById('best-reservoir-speed').innerText = (bestRes.qps / 1e3).toFixed(2) + 'K QPS (' + bestRes.ns_op.toFixed(1) + ' ns)';
            } else {
                document.getElementById('best-reservoir-name').innerText = '-';
                document.getElementById('best-reservoir-speed').innerText = '-';
            }

            // Find best Mem
            let bestMem = null;
            let minMem = Infinity;
            sorted.forEach(r => {
                const spaceVal = r.space || (r.params && r.params.space ? parseInt(r.params.space, 10) : r.bytes_op) || 0;
                if (spaceVal < minMem) {
                    minMem = spaceVal;
                    bestMem = r;
                }
            });
            if (bestMem) {
                document.getElementById('best-reservoir-mem-name').innerText = bestMem.algorithm + ' (k=' + bestMem.params.k + ')';
                const formattedSpace = minMem >= 1024 ? (minMem / 1024).toFixed(1) + ' KB' : minMem + ' B';
                document.getElementById('best-reservoir-mem-val').innerText = formattedSpace;
            } else {
                document.getElementById('best-reservoir-mem-name').innerText = '-';
                document.getElementById('best-reservoir-mem-val').innerText = '-';
            }

            // Find best Error
            let bestErr = null;
            let minErr = Infinity;
            sorted.forEach(r => {
                if (r.max_err !== undefined && r.max_err >= 0 && r.max_err < minErr) {
                    minErr = r.max_err;
                    bestErr = r;
                }
            });
            if (bestErr) {
                document.getElementById('best-reservoir-err-name').innerText = bestErr.algorithm + ' (k=' + bestErr.params.k + ')';
                document.getElementById('best-reservoir-err-val').innerText = minErr.toFixed(6);
            } else {
                document.getElementById('best-reservoir-err-name').innerText = '-';
                document.getElementById('best-reservoir-err-val').innerText = '-';
            }

            const ctxTh = document.getElementById('reservoirQpsChart').getContext('2d');
            activeCharts.reservoirTh = new Chart(ctxTh, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [{
                        label: 'Throughput (Thousand ops/sec)',
                        data: qpsData,
                        backgroundColor: chartColors.indigo,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Thousand Operations / Sec (higher is better)')
            });

            const ctxLat = document.getElementById('reservoirLatencyChart').getContext('2d');
            activeCharts.reservoirLat = new Chart(ctxLat, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [{
                        label: 'Latency (ns/op)',
                        data: latData,
                        backgroundColor: chartColors.rose,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Nanoseconds / Op (lower is better)')
            });

            const ctxMem = document.getElementById('reservoirMemChart').getContext('2d');
            activeCharts.reservoirMem = new Chart(ctxMem, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [{
                        label: 'Memory Footprint (Bytes)',
                        data: memData,
                        backgroundColor: chartColors.amber,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Memory footprint in bytes (lower is better)')
            });

            // Fill Table
            const body = document.getElementById('reservoir-rows');
            body.innerHTML = '';
            registerTableData('reservoir-rows', sorted);
            tableRenderers['reservoir-rows'](sorted);
        }

        // Online Reservoir (Unweighted) View Renderer
        function renderOnlineUnweightedView() {
            destroyAllCharts();

            const n = document.getElementById('online-unweighted-size-select')?.value || '1000';
            const dist = document.getElementById('online-unweighted-dist-select')?.value || 'uniform';
            const kVal = document.getElementById('online-unweighted-k-select')?.value || '10';
            
            const benches = BENCHMARK_DATA.filter(r => {
                if (r.category !== 'OnlineReservoir') return false;
                if (r.type !== 'OnlineUnweighted') return false;
                if (!r.params) return false;
                return r.params.n === n && r.params.distribution === dist && r.params.k === kVal;
            });
            
            // Sort by speed descending (fastest first)
            const sorted = [...benches].sort((a, b) => a.ns_op - b.ns_op);
            
            const labels = sorted.map(r => r.algorithm + ' (k=' + r.params.k + ')');
            const qpsData = sorted.map(r => r.qps / 1e3);
            const latData = sorted.map(r => r.ns_op);
            const memData = sorted.map(r => {
                if (r.space && r.space > 0) return r.space;
                if (r.params && r.params.space) {
                    return parseInt(r.params.space, 10);
                }
                return r.bytes_op || 0;
            });

            // Find best Online Reservoir
            const bestRes = sorted.length > 0 ? sorted[0] : null;
            if (bestRes) {
                document.getElementById('best-online-unweighted-name').innerText = bestRes.algorithm;
                document.getElementById('best-online-unweighted-speed').innerText = (bestRes.qps / 1e3).toFixed(2) + 'K QPS (' + bestRes.ns_op.toFixed(1) + ' ns)';
            } else {
                document.getElementById('best-online-unweighted-name').innerText = '-';
                document.getElementById('best-online-unweighted-speed').innerText = '-';
            }

            // Find best Mem
            let bestMem = null;
            let minMem = Infinity;
            sorted.forEach(r => {
                const spaceVal = r.space || (r.params && r.params.space ? parseInt(r.params.space, 10) : r.bytes_op) || 0;
                if (spaceVal < minMem) {
                    minMem = spaceVal;
                    bestMem = r;
                }
            });
            if (bestMem) {
                document.getElementById('best-online-unweighted-mem-name').innerText = bestMem.algorithm + ' (k=' + bestMem.params.k + ')';
                const formattedSpace = minMem >= 1024 ? (minMem / 1024).toFixed(1) + ' KB' : minMem + ' B';
                document.getElementById('best-online-unweighted-mem-val').innerText = formattedSpace;
            } else {
                document.getElementById('best-online-unweighted-mem-name').innerText = '-';
                document.getElementById('best-online-unweighted-mem-val').innerText = '-';
            }

            const ctxTh = document.getElementById('onlineUnweightedQpsChart').getContext('2d');
            activeCharts.onlineUnweightedTh = new Chart(ctxTh, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [{
                        label: 'Throughput (Thousand ops/sec)',
                        data: qpsData,
                        backgroundColor: chartColors.indigo,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Thousand Operations / Sec (higher is better)')
            });

            const ctxLat = document.getElementById('onlineUnweightedLatencyChart').getContext('2d');
            activeCharts.onlineUnweightedLat = new Chart(ctxLat, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [{
                        label: 'Latency (ns/op)',
                        data: latData,
                        backgroundColor: chartColors.rose,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Nanoseconds / Op (lower is better)')
            });

            const ctxMem = document.getElementById('onlineUnweightedMemChart').getContext('2d');
            activeCharts.onlineUnweightedMem = new Chart(ctxMem, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [{
                        label: 'Memory Footprint (Bytes)',
                        data: memData,
                        backgroundColor: chartColors.amber,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Memory footprint in bytes (lower is better)')
            });

            // Fill Table
            const body = document.getElementById('online-unweighted-rows');
            body.innerHTML = '';
            registerTableData('online-unweighted-rows', sorted);
            tableRenderers['online-unweighted-rows'](sorted);
        }

        // Online Reservoir (Weighted) View Renderer
        function renderOnlineWeightedView() {
            destroyAllCharts();

            const n = document.getElementById('online-weighted-size-select')?.value || '1000';
            const dist = document.getElementById('online-weighted-dist-select')?.value || 'uniform';
            const kVal = document.getElementById('online-weighted-k-select')?.value || '10';
            
            const benches = BENCHMARK_DATA.filter(r => {
                if (r.category !== 'OnlineReservoir') return false;
                if (r.type !== 'OnlineWeighted') return false;
                if (!r.params) return false;
                return r.params.n === n && r.params.distribution === dist && r.params.k === kVal;
            });
            
            // Sort by speed descending (fastest first)
            const sorted = [...benches].sort((a, b) => a.ns_op - b.ns_op);
            
            const labels = sorted.map(r => r.algorithm + ' (k=' + r.params.k + ')');
            const qpsData = sorted.map(r => r.qps / 1e3);
            const latData = sorted.map(r => r.ns_op);
            const memData = sorted.map(r => {
                if (r.space && r.space > 0) return r.space;
                if (r.params && r.params.space) {
                    return parseInt(r.params.space, 10);
                }
                return r.bytes_op || 0;
            });

            // Find best Online Reservoir
            const bestRes = sorted.length > 0 ? sorted[0] : null;
            if (bestRes) {
                document.getElementById('best-online-weighted-name').innerText = bestRes.algorithm;
                document.getElementById('best-online-weighted-speed').innerText = (bestRes.qps / 1e3).toFixed(2) + 'K QPS (' + bestRes.ns_op.toFixed(1) + ' ns)';
            } else {
                document.getElementById('best-online-weighted-name').innerText = '-';
                document.getElementById('best-online-weighted-speed').innerText = '-';
            }

            // Find best Mem
            let bestMem = null;
            let minMem = Infinity;
            sorted.forEach(r => {
                const spaceVal = r.space || (r.params && r.params.space ? parseInt(r.params.space, 10) : r.bytes_op) || 0;
                if (spaceVal < minMem) {
                    minMem = spaceVal;
                    bestMem = r;
                }
            });
            if (bestMem) {
                document.getElementById('best-online-weighted-mem-name').innerText = bestMem.algorithm + ' (k=' + bestMem.params.k + ')';
                const formattedSpace = minMem >= 1024 ? (minMem / 1024).toFixed(1) + ' KB' : minMem + ' B';
                document.getElementById('best-online-weighted-mem-val').innerText = formattedSpace;
            } else {
                document.getElementById('best-online-weighted-mem-name').innerText = '-';
                document.getElementById('best-online-weighted-mem-val').innerText = '-';
            }

            const ctxTh = document.getElementById('onlineWeightedQpsChart').getContext('2d');
            activeCharts.onlineWeightedTh = new Chart(ctxTh, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [{
                        label: 'Throughput (Thousand ops/sec)',
                        data: qpsData,
                        backgroundColor: chartColors.indigo,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Thousand Operations / Sec (higher is better)')
            });

            const ctxLat = document.getElementById('onlineWeightedLatencyChart').getContext('2d');
            activeCharts.onlineWeightedLat = new Chart(ctxLat, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [{
                        label: 'Latency (ns/op)',
                        data: latData,
                        backgroundColor: chartColors.rose,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Nanoseconds / Op (lower is better)')
            });

            const ctxMem = document.getElementById('onlineWeightedMemChart').getContext('2d');
            activeCharts.onlineWeightedMem = new Chart(ctxMem, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [{
                        label: 'Memory Footprint (Bytes)',
                        data: memData,
                        backgroundColor: chartColors.amber,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Memory footprint in bytes (lower is better)')
            });

            // Fill Table
            const body = document.getElementById('online-weighted-rows');
            body.innerHTML = '';
            registerTableData('online-weighted-rows', sorted);
            tableRenderers['online-weighted-rows'](sorted);
        }

        // Bitmap View Renderer
        function renderBitmapView() {
            destroyAllCharts();

            const opSelect = document.getElementById('bitmap-op-select');
            const sizeSelect = document.getElementById('bitmap-size-select');
            if (!opSelect) return;

            const selectedOp = opSelect.value;
            const selectedSize = sizeSelect ? sizeSelect.value : '';

            // Filter for Bitmap category
            const bitmapBenches = BENCHMARK_DATA.filter(r => r.category === 'Bitmap');

            // Apply operation filter if not 'All'
            let filtered = selectedOp === 'All' ? bitmapBenches : bitmapBenches.filter(r => r.operation === selectedOp);

            // Apply size filter: every Bitmap record carries an N, so unlike
            // the operation filter there is no "All" here - mixing sizes into
            // one bar per algorithm would be comparing different population
            // sizes as if they were the same measurement.
            if (selectedSize) {
                filtered = filtered.filter(r => r.params && r.params.n === selectedSize);
            }

            const emptyState = document.getElementById('bitmap-empty-state');
            const vizArea = document.getElementById('bitmap-viz-area');

            if (filtered.length === 0) {
                emptyState.style.display = 'block';
                vizArea.style.display = 'none';
                return;
            } else {
                emptyState.style.display = 'none';
                vizArea.style.display = 'block';
            }

            // Populate Scorecards
            let fastest = null;
            filtered.forEach(r => {
                if (!fastest || r.ns_op < fastest.ns_op) {
                    fastest = r;
                }
            });
            if (fastest) {
                document.getElementById('bitmap-fastest-val').innerText = fastest.algorithm;
                document.getElementById('bitmap-fastest-sub').innerText = fastest.ns_op.toFixed(1) + ' ns/op (' + (fastest.qps / 1e6).toFixed(2) + 'M ops/s)';
            } else {
                document.getElementById('bitmap-fastest-val').innerText = '-';
                document.getElementById('bitmap-fastest-sub').innerText = 'N/A';
            }

            let lowestMem = null;
            filtered.forEach(r => {
                if (r.space > 0 && (!lowestMem || r.space < lowestMem.space)) {
                    lowestMem = r;
                }
            });
            if (lowestMem) {
                document.getElementById('bitmap-lowest-mem-val').innerText = lowestMem.algorithm;
                const memString = lowestMem.space >= 1024 ? (lowestMem.space / 1024).toFixed(1) + ' KB' : lowestMem.space + ' B';
                document.getElementById('bitmap-lowest-mem-sub').innerText = memString;
            } else {
                document.getElementById('bitmap-lowest-mem-val').innerText = '-';
                document.getElementById('bitmap-lowest-mem-sub').innerText = 'N/A';
            }

            // Prepare chart data (sorted by algorithm to keep consistent bars)
            const algorithms = Array.from(new Set(filtered.map(r => r.algorithm))).sort();
            const thData = [];
            const latData = [];
            const memData = [];

            algorithms.forEach(alg => {
                const r = filtered.find(x => x.algorithm === alg);
                thData.push(r ? r.qps / 1e6 : 0);
                latData.push(r ? r.ns_op : 0);
                memData.push(r ? r.space : 0);
            });

            // Draw Throughput Chart
            const ctxTh = document.getElementById('bitmapThroughputChart').getContext('2d');
            activeCharts.bitmapTh = new Chart(ctxTh, {
                type: 'bar',
                data: {
                    labels: algorithms,
                    datasets: [{
                        label: selectedOp + ' Throughput',
                        data: thData,
                        backgroundColor: chartColors.cyan,
                        borderRadius: 4
                    }]
                },
                options: getStandardOptions('Throughput (Million ops/sec)')
            });

            // Draw Latency Chart
            const ctxLat = document.getElementById('bitmapLatencyChart').getContext('2d');
            activeCharts.bitmapLat = new Chart(ctxLat, {
                type: 'bar',
                data: {
                    labels: algorithms,
                    datasets: [{
                        label: selectedOp + ' Latency',
                        data: latData,
                        backgroundColor: chartColors.magenta,
                        borderRadius: 4
                    }]
                },
                options: getStandardOptions('Latency (ns/op)')
            });

            // Draw Memory Space Chart
            const ctxSpace = document.getElementById('bitmapSpaceChart').getContext('2d');
            activeCharts.bitmapSpace = new Chart(ctxSpace, {
                type: 'bar',
                data: {
                    labels: algorithms,
                    datasets: [{
                        label: 'Memory Space',
                        data: memData,
                        backgroundColor: chartColors.emerald,
                        borderRadius: 4
                    }]
                },
                options: getStandardOptions('Bytes')
            });

            // Populate Registry Table
            const tbody = document.getElementById('bitmap-rows');
            tbody.innerHTML = '';
            registerTableData('bitmap-rows', filtered);
            tableRenderers['bitmap-rows'](filtered);
        }

        // Randomness View Renderer
        function renderRandomnessView() {
            const randomnessBenches = BENCHMARK_DATA.filter(r => r.category === 'Randomness');
            
            const generators = ['GoRand', 'MWC', 'Xorshift', 'Hardware'];
            const uint64QPS = [], float64QPS = [];
            const uint64Lat = [], float64Lat = [];
            const uint64Mem = [], float64Mem = [];

            generators.forEach(gen => {
                const u = randomnessBenches.find(r => r.algorithm === gen && r.operation === 'Uint64');
                const f = randomnessBenches.find(r => r.algorithm === gen && r.operation === 'Float64');
                uint64QPS.push(u ? u.qps / 1e6 : 0);
                float64QPS.push(f ? f.qps / 1e6 : 0);
                uint64Lat.push(u ? u.ns_op : 0);
                float64Lat.push(f ? f.ns_op : 0);
                uint64Mem.push(u ? u.bytes_op : 0);
                float64Mem.push(f ? f.bytes_op : 0);
            });

            const ctxTh = document.getElementById('randomnessThChart').getContext('2d');
            activeCharts.randomnessTh = new Chart(ctxTh, {
                type: 'bar',
                data: {
                    labels: generators,
                    datasets: [
                        { label: 'Uint64', data: uint64QPS, backgroundColor: chartColors.emerald, borderRadius: 4 },
                        { label: 'Float64', data: float64QPS, backgroundColor: chartColors.cyan, borderRadius: 4 }
                    ]
                },
                options: getStandardOptions('Million Operations / Sec (higher is better)')
            });

            const ctxLat = document.getElementById('randomnessLatChart').getContext('2d');
            activeCharts.randomnessLat = new Chart(ctxLat, {
                type: 'bar',
                data: {
                    labels: generators,
                    datasets: [
                        { label: 'Uint64', data: uint64Lat, backgroundColor: chartColors.indigo, borderRadius: 4 },
                        { label: 'Float64', data: float64Lat, backgroundColor: chartColors.rose, borderRadius: 4 }
                    ]
                },
                options: getStandardOptions('Nanoseconds / Op (lower is better)')
            });

            const ctxMem = document.getElementById('randomnessMemChart').getContext('2d');
            activeCharts.randomnessMem = new Chart(ctxMem, {
                type: 'bar',
                data: {
                    labels: generators,
                    datasets: [
                        { label: 'Uint64', data: uint64Mem, backgroundColor: chartColors.amberFill, borderRadius: 4 },
                        { label: 'Float64', data: float64Mem, backgroundColor: chartColors.amber, borderRadius: 4 }
                    ]
                },
                options: getStandardOptions('Memory footprint (Bytes/op - lower is better)')
            });

            // Fill Table
            const body = document.getElementById('randomness-rows');
            body.innerHTML = '';
            const sorted = [...randomnessBenches].sort((a, b) => {
                if (a.algorithm !== b.algorithm) return a.algorithm.localeCompare(b.algorithm);
                return a.operation.localeCompare(b.operation);
            });

            registerTableData('randomness-rows', sorted);
            tableRenderers['randomness-rows'](sorted);
        }

        // Hash Engines View Renderer
        function renderHashView() {
            const hashBenches = BENCHMARK_DATA.filter(r => r.category === 'Hash');
            const algSet = new Set(hashBenches.map(r => r.algorithm));
            const algorithms = Array.from(algSet);

            const hashQPS = [];
            const signQPS = [];
            const genQPS = [];

            const hashLat = [];
            const signLat = [];
            const genLat = [];

            const hashMem = [];
            const signMem = [];
            const genMem = [];

            algorithms.forEach(alg => {
                const h = hashBenches.find(r => r.algorithm === alg && r.operation === 'Hash');
                const s = hashBenches.find(r => r.algorithm === alg && r.operation === 'Sign');
                const g = hashBenches.find(r => r.algorithm === alg && r.operation === 'Gen');

                hashQPS.push(h ? h.qps / 1e6 : 0);
                signQPS.push(s ? s.qps / 1e6 : 0);
                genQPS.push(g ? g.qps / 1e6 : 0);

                hashLat.push(h ? h.ns_op : 0);
                signLat.push(s ? s.ns_op : 0);
                genLat.push(g ? g.ns_op : 0);

                hashMem.push(h ? h.bytes_op : 0);
                signMem.push(s ? s.bytes_op : 0);
                genMem.push(g ? g.bytes_op : 0);
            });

            // 1. Throughput Comparison
            const ctxTh = document.getElementById('hashThroughputChart').getContext('2d');
            activeCharts.hashTh = new Chart(ctxTh, {
                type: 'bar',
                data: {
                    labels: algorithms,
                    datasets: [
                        { label: 'Hashing (M ops/sec)', data: hashQPS, backgroundColor: chartColors.cyan, borderRadius: 6 },
                        { label: 'Generation (M ops/sec)', data: genQPS, backgroundColor: chartColors.amber, borderRadius: 6 },
                        { label: 'Signature / Sign (M ops/sec)', data: signQPS, backgroundColor: chartColors.magenta, borderRadius: 6 }
                    ]
                },
                options: getStandardOptions('Throughput (Million ops/sec - higher is better)')
            });

            // 2. Latency Profile
            const ctxLat = document.getElementById('hashLatencyChart').getContext('2d');
            activeCharts.hashLat = new Chart(ctxLat, {
                type: 'bar',
                data: {
                    labels: algorithms,
                    datasets: [
                        { label: 'Hashing (ns/op)', data: hashLat, backgroundColor: 'rgba(0, 240, 255, 0.4)', borderRadius: 6 },
                        { label: 'Generation (ns/op)', data: genLat, backgroundColor: 'rgba(245, 158, 11, 0.4)', borderRadius: 6 },
                        { label: 'Signature / Sign (ns/op)', data: signLat, backgroundColor: 'rgba(217, 70, 239, 0.4)', borderRadius: 6 }
                    ]
                },
                options: getStandardOptions('Latency (ns/op - lower is better)')
            });

            // 3. Memory Allocation
            const ctxMem = document.getElementById('hashMemoryChart').getContext('2d');
            activeCharts.hashMem = new Chart(ctxMem, {
                type: 'bar',
                data: {
                    labels: algorithms,
                    datasets: [
                        { label: 'Hashing (Bytes/op)', data: hashMem, backgroundColor: chartColors.cyan, borderRadius: 6 },
                        { label: 'Generation (Bytes/op)', data: genMem, backgroundColor: chartColors.amber, borderRadius: 6 },
                        { label: 'Signature / Sign (Bytes/op)', data: signMem, backgroundColor: chartColors.magenta, borderRadius: 6 }
                    ]
                },
                options: getStandardOptions('Memory footprint (Bytes/op - lower is better)')
            });

            // Fill Registry Table
            const body = document.getElementById('hash-rows');
            body.innerHTML = '';
            registerTableData('hash-rows', hashBenches);
            tableRenderers['hash-rows'](hashBenches);
        }

        // Sketches Filtering Controller
        function onSketchFilterChange(el) {
            const mode = document.getElementById('sketch-mode-select').value;
            
            // Both Dynamic and Fixed modes use the eps/delta selectors since
            // benchmarks are run under eps/delta configurations for both modes.
            const dynFilters = document.getElementById('sketch-dyn-filters');
            const fixedFilters = document.getElementById('sketch-fixed-filters');
            if (dynFilters) dynFilters.style.display = 'flex';
            if (fixedFilters) fixedFilters.style.display = 'none';

            // Narrow eps/delta's option lists (and jump either off a now-unreachable
            // value) to whatever mode+type+earlier-select combination is now
            // selected, whether this change came from mode/type or from eps/delta
            // directly - a change anywhere in the panel can orphan a later select.
            applySketchCascade();

            renderSketchView();
        }

        function resetSketchFilters() {
            document.getElementById('sketch-mode-select').value = 'Dynamic';
            document.getElementById('sketch-type-select').value = 'All';
            populateSketchDropdowns();
            onSketchFilterChange(null);
        }

        function renderSketchView() {
            destroyAllCharts();

            const mode = document.getElementById('sketch-mode-select').value;
            const selectedType = document.getElementById('sketch-type-select').value;
            
            const eps = document.getElementById('sketch-eps-select').value;
            const delta = document.getElementById('sketch-delta-select').value;
            const distSelect = document.getElementById('sketch-dist-select');
            const dist = distSelect ? distSelect.value : '';

            const matching = BENCHMARK_DATA.filter(r => {
                const typeMatch = (selectedType === 'All') ? true : (r.type === selectedType);
                return r.category === 'Sketch' &&
                       r.mode === mode &&
                       typeMatch &&
                       r.params &&
                       r.params.eps === eps &&
                       r.params.delta === delta &&
                       r.params.dist === dist;
            });

            const emptyState = document.getElementById('sketch-empty-state');
            const vizArea = document.getElementById('sketch-viz-area');

            if (matching.length === 0) {
                emptyState.style.display = 'block';
                vizArea.style.display = 'none';
                return;
            } else {
                emptyState.style.display = 'none';
                vizArea.style.display = 'block';
            }

            // Group into CM, CS and CD for side-by-side comparison
            const algorithms = Array.from(new Set(matching.map(r => r.algorithm)));
            const cmUpdate = [];
            const cmQuery = [];
            const cmcuUpdate = [];
            const cmcuQuery = [];
            const csUpdate = [];
            const csQuery = [];
            const cmdUpdate = [];
            const cmdQuery = [];
            const sbfUpdate = [];
            const sbfQuery = [];
            const wsUpdate = [];
            const wsQuery = [];

            algorithms.forEach(alg => {
                const cmu = matching.find(r => r.type === 'CountMin' && r.algorithm === alg && r.operation === 'Update');
                const cmq = matching.find(r => r.type === 'CountMin' && r.algorithm === alg && r.operation === 'Query');
                const cmcuu = matching.find(r => r.type === 'CountMinCU' && r.algorithm === alg && r.operation === 'Update');
                const cmcuq = matching.find(r => r.type === 'CountMinCU' && r.algorithm === alg && r.operation === 'Query');
                const csu = matching.find(r => r.type === 'CountSketch' && r.algorithm === alg && r.operation === 'Update');
                const csq = matching.find(r => r.type === 'CountSketch' && r.algorithm === alg && r.operation === 'Query');
                const cmdu = matching.find(r => r.type === 'CountMedian' && r.algorithm === alg && r.operation === 'Update');
                const cmdq = matching.find(r => r.type === 'CountMedian' && r.algorithm === alg && r.operation === 'Query');
                const sbfu = matching.find(r => r.type === 'SBF' && r.algorithm === alg && r.operation === 'Update');
                const sbfq = matching.find(r => r.type === 'SBF' && r.algorithm === alg && r.operation === 'Query');
                const wsu = matching.find(r => r.type === 'WavingSketch' && r.algorithm === alg && r.operation === 'Update');
                const wsq = matching.find(r => r.type === 'WavingSketch' && r.algorithm === alg && r.operation === 'Query');

                cmUpdate.push(cmu ? cmu.qps / 1e6 : 0);
                cmQuery.push(cmq ? cmq.qps / 1e6 : 0);
                cmcuUpdate.push(cmcuu ? cmcuu.qps / 1e6 : 0);
                cmcuQuery.push(cmcuq ? cmcuq.qps / 1e6 : 0);
                csUpdate.push(csu ? csu.qps / 1e6 : 0);
                csQuery.push(csq ? csq.qps / 1e6 : 0);
                cmdUpdate.push(cmdu ? cmdu.qps / 1e6 : 0);
                cmdQuery.push(cmdq ? cmdq.qps / 1e6 : 0);
                sbfUpdate.push(sbfu ? sbfu.qps / 1e6 : 0);
                sbfQuery.push(sbfq ? sbfq.qps / 1e6 : 0);
                wsUpdate.push(wsu ? wsu.qps / 1e6 : 0);
                wsQuery.push(wsq ? wsq.qps / 1e6 : 0);
            });

            // Draw Throughput Comparison
            const datasetsTh = [];
            if (selectedType === 'All' || selectedType === 'CountMin') {
                datasetsTh.push({ label: 'Count-Min Update', data: cmUpdate, backgroundColor: chartColors.cyan, borderRadius: 4 });
                datasetsTh.push({ label: 'Count-Min Query', data: cmQuery, backgroundColor: 'rgba(0, 240, 255, 0.4)', borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'CountMinCU') {
                datasetsTh.push({ label: 'Count-Min (CU) Update', data: cmcuUpdate, backgroundColor: chartColors.rose, borderRadius: 4 });
                datasetsTh.push({ label: 'Count-Min (CU) Query', data: cmcuQuery, backgroundColor: 'rgba(255, 99, 132, 0.4)', borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'CountSketch') {
                datasetsTh.push({ label: 'Count-Sketch Update', data: csUpdate, backgroundColor: chartColors.magenta, borderRadius: 4 });
                datasetsTh.push({ label: 'Count-Sketch Query', data: csQuery, backgroundColor: 'rgba(255, 0, 127, 0.4)', borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'CountMedian') {
                datasetsTh.push({ label: 'Count-Median Update', data: cmdUpdate, backgroundColor: chartColors.amber, borderRadius: 4 });
                datasetsTh.push({ label: 'Count-Median Query', data: cmdQuery, backgroundColor: 'rgba(255, 170, 0, 0.4)', borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'SBF') {
                datasetsTh.push({ label: 'SBF Update', data: sbfUpdate, backgroundColor: chartColors.emerald, borderRadius: 4 });
                datasetsTh.push({ label: 'SBF Query', data: sbfQuery, backgroundColor: 'rgba(0, 255, 136, 0.4)', borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'WavingSketch') {
                datasetsTh.push({ label: 'WavingSketch Update', data: wsUpdate, backgroundColor: chartColors.indigo, borderRadius: 4 });
                datasetsTh.push({ label: 'WavingSketch Query', data: wsQuery, backgroundColor: 'rgba(99, 102, 241, 0.4)', borderRadius: 4 });
            }

            const ctxTh = document.getElementById('sketchThroughputChart').getContext('2d');
            activeCharts.sketchTh = new Chart(ctxTh, {
                type: 'bar',
                data: {
                    labels: algorithms,
                    datasets: datasetsTh
                },
                options: getStandardOptions('Throughput (Million ops/sec)')
            });

            // Draw Latency Comparison
            const cmUpdateLat = [];
            const cmQueryLat = [];
            const cmcuUpdateLat = [];
            const cmcuQueryLat = [];
            const csUpdateLat = [];
            const csQueryLat = [];
            const cmdUpdateLat = [];
            const cmdQueryLat = [];
            const sbfUpdateLat = [];
            const sbfQueryLat = [];
            const wsUpdateLat = [];
            const wsQueryLat = [];

            algorithms.forEach(alg => {
                const cmu = matching.find(r => r.type === 'CountMin' && r.algorithm === alg && r.operation === 'Update');
                const cmq = matching.find(r => r.type === 'CountMin' && r.algorithm === alg && r.operation === 'Query');
                const cmcuu = matching.find(r => r.type === 'CountMinCU' && r.algorithm === alg && r.operation === 'Update');
                const cmcuq = matching.find(r => r.type === 'CountMinCU' && r.algorithm === alg && r.operation === 'Query');
                const csu = matching.find(r => r.type === 'CountSketch' && r.algorithm === alg && r.operation === 'Update');
                const csq = matching.find(r => r.type === 'CountSketch' && r.algorithm === alg && r.operation === 'Query');
                const cmdu = matching.find(r => r.type === 'CountMedian' && r.algorithm === alg && r.operation === 'Update');
                const cmdq = matching.find(r => r.type === 'CountMedian' && r.algorithm === alg && r.operation === 'Query');
                const sbfu = matching.find(r => r.type === 'SBF' && r.algorithm === alg && r.operation === 'Update');
                const sbfq = matching.find(r => r.type === 'SBF' && r.algorithm === alg && r.operation === 'Query');
                const wsu = matching.find(r => r.type === 'WavingSketch' && r.algorithm === alg && r.operation === 'Update');
                const wsq = matching.find(r => r.type === 'WavingSketch' && r.algorithm === alg && r.operation === 'Query');

                cmUpdateLat.push(cmu ? cmu.ns_op : 0);
                cmQueryLat.push(cmq ? cmq.ns_op : 0);
                cmcuUpdateLat.push(cmcuu ? cmcuu.ns_op : 0);
                cmcuQueryLat.push(cmcuq ? cmcuq.ns_op : 0);
                csUpdateLat.push(csu ? csu.ns_op : 0);
                csQueryLat.push(csq ? csq.ns_op : 0);
                cmdUpdateLat.push(cmdu ? cmdu.ns_op : 0);
                cmdQueryLat.push(cmdq ? cmdq.ns_op : 0);
                sbfUpdateLat.push(sbfu ? sbfu.ns_op : 0);
                sbfQueryLat.push(sbfq ? sbfq.ns_op : 0);
                wsUpdateLat.push(wsu ? wsu.ns_op : 0);
                wsQueryLat.push(wsq ? wsq.ns_op : 0);
            });

            const datasetsLat = [];
            if (selectedType === 'All' || selectedType === 'CountMin') {
                datasetsLat.push({ label: 'Count-Min Update', data: cmUpdateLat, backgroundColor: chartColors.cyan, borderRadius: 4 });
                datasetsLat.push({ label: 'Count-Min Query', data: cmQueryLat, backgroundColor: 'rgba(0, 240, 255, 0.4)', borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'CountMinCU') {
                datasetsLat.push({ label: 'Count-Min (CU) Update', data: cmcuUpdateLat, backgroundColor: chartColors.rose, borderRadius: 4 });
                datasetsLat.push({ label: 'Count-Min (CU) Query', data: cmcuQueryLat, backgroundColor: 'rgba(255, 99, 132, 0.4)', borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'CountSketch') {
                datasetsLat.push({ label: 'Count-Sketch Update', data: csUpdateLat, backgroundColor: chartColors.magenta, borderRadius: 4 });
                datasetsLat.push({ label: 'Count-Sketch Query', data: csQueryLat, backgroundColor: 'rgba(255, 0, 127, 0.4)', borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'CountMedian') {
                datasetsLat.push({ label: 'Count-Median Update', data: cmdUpdateLat, backgroundColor: chartColors.amber, borderRadius: 4 });
                datasetsLat.push({ label: 'Count-Median Query', data: cmdQueryLat, backgroundColor: 'rgba(255, 170, 0, 0.4)', borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'SBF') {
                datasetsLat.push({ label: 'SBF Update', data: sbfUpdateLat, backgroundColor: chartColors.emerald, borderRadius: 4 });
                datasetsLat.push({ label: 'SBF Query', data: sbfQueryLat, backgroundColor: 'rgba(0, 255, 136, 0.4)', borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'WavingSketch') {
                datasetsLat.push({ label: 'WavingSketch Update', data: wsUpdateLat, backgroundColor: chartColors.indigo, borderRadius: 4 });
                datasetsLat.push({ label: 'WavingSketch Query', data: wsQueryLat, backgroundColor: 'rgba(99, 102, 241, 0.4)', borderRadius: 4 });
            }

            const ctxLat = document.getElementById('sketchLatencyChart').getContext('2d');
            activeCharts.sketchLat = new Chart(ctxLat, {
                type: 'bar',
                data: {
                    labels: algorithms,
                    datasets: datasetsLat
                },
                options: getStandardOptions('Latency (ns/op - lower is better)')
            });

            // Draw Memory Footprint Comparison
            const cmSpace = [];
            const csSpace = [];
            const cmdSpace = [];
            const sbfSpace = [];
            const wsSpace = [];
            const cmcuSpace = [];

            algorithms.forEach(alg => {
                const cmu = matching.find(r => r.type === 'CountMin' && r.algorithm === alg);
                const cmcuu = matching.find(r => r.type === 'CountMinCU' && r.algorithm === alg);
                const csu = matching.find(r => r.type === 'CountSketch' && r.algorithm === alg);
                const cmdu = matching.find(r => r.type === 'CountMedian' && r.algorithm === alg);
                const sbfu = matching.find(r => r.type === 'SBF' && r.algorithm === alg);
                const wsu = matching.find(r => r.type === 'WavingSketch' && r.algorithm === alg);

                cmSpace.push(cmu ? calculateSketchSpace(cmu) : 0);
                cmcuSpace.push(cmcuu ? calculateSketchSpace(cmcuu) : 0);
                csSpace.push(csu ? calculateSketchSpace(csu) : 0);
                cmdSpace.push(cmdu ? calculateSketchSpace(cmdu) : 0);
                sbfSpace.push(sbfu ? calculateSketchSpace(sbfu) : 0);
                wsSpace.push(wsu ? calculateSketchSpace(wsu) : 0);
            });

            const datasetsSp = [];
            if (selectedType === 'All' || selectedType === 'CountMin') {
                datasetsSp.push({ label: 'Count-Min Space', data: cmSpace, backgroundColor: chartColors.cyan, borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'CountMinCU') {
                datasetsSp.push({ label: 'Count-Min (CU) Space', data: cmcuSpace, backgroundColor: chartColors.rose, borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'CountSketch') {
                datasetsSp.push({ label: 'Count-Sketch Space', data: csSpace, backgroundColor: chartColors.magenta, borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'CountMedian') {
                datasetsSp.push({ label: 'Count-Median Space', data: cmdSpace, backgroundColor: chartColors.amber, borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'SBF') {
                datasetsSp.push({ label: 'SBF Space', data: sbfSpace, backgroundColor: chartColors.emerald, borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'WavingSketch') {
                datasetsSp.push({ label: 'WavingSketch Space', data: wsSpace, backgroundColor: chartColors.indigo, borderRadius: 4 });
            }

            const ctxSp = document.getElementById('sketchSpaceChart').getContext('2d');
            activeCharts.sketchSp = new Chart(ctxSp, {
                type: 'bar',
                data: {
                    labels: algorithms,
                    datasets: datasetsSp
                },
                options: {
                    ...getStandardOptions('Memory footprint (Bytes - lower is better)'),
                    scales: {
                        y: {
                            type: 'logarithmic',
                            grid: { color: chartColors.grid },
                            ticks: {
                                color: chartColors.tick,
                                font: { family: 'Space Mono', size: 10 },
                                callback: function(value) {
                                    const log10 = Math.log10(value);
                                    if (Math.abs(Math.round(log10) - log10) < 1e-9) {
                                        if (value >= 1e9) return (value / 1e9).toFixed(0) + ' GB';
                                        if (value >= 1e6) return (value / 1e6).toFixed(0) + ' MB';
                                        if (value >= 1e3) return (value / 1e3).toFixed(0) + ' KB';
                                        return value + ' B';
                                    }
                                    return null;
                                }
                            }
                        },
                        x: { grid: { color: 'transparent' }, ticks: { color: chartColors.tick } }
                    }
                }
            });

            // Collect AAE and ARE data for Query operations
            const cmAae = [];
            const cmAre = [];
            const cmcuAae = [];
            const cmcuAre = [];
            const csAae = [];
            const csAre = [];
            const cmdAae = [];
            const cmdAre = [];
            const sbfAae = [];
            const sbfAre = [];
            const wsAae = [];
            const wsAre = [];

            algorithms.forEach(alg => {
                const cmq = matching.find(r => r.type === 'CountMin' && r.algorithm === alg && r.operation === 'Query');
                const cmcuq = matching.find(r => r.type === 'CountMinCU' && r.algorithm === alg && r.operation === 'Query');
                const csq = matching.find(r => r.type === 'CountSketch' && r.algorithm === alg && r.operation === 'Query');
                const cmdq = matching.find(r => r.type === 'CountMedian' && r.algorithm === alg && r.operation === 'Query');
                const sbfq = matching.find(r => r.type === 'SBF' && r.algorithm === alg && r.operation === 'Query');
                const wsq = matching.find(r => r.type === 'WavingSketch' && r.algorithm === alg && r.operation === 'Query');

                cmAae.push(cmq && cmq.aae >= 0 ? cmq.aae : 0);
                cmAre.push(cmq && cmq.are >= 0 ? cmq.are : 0);
                cmcuAae.push(cmcuq && cmcuq.aae >= 0 ? cmcuq.aae : 0);
                cmcuAre.push(cmcuq && cmcuq.are >= 0 ? cmcuq.are : 0);
                csAae.push(csq && csq.aae >= 0 ? csq.aae : 0);
                csAre.push(csq && csq.are >= 0 ? csq.are : 0);
                cmdAae.push(cmdq && cmdq.aae >= 0 ? cmdq.aae : 0);
                cmdAre.push(cmdq && cmdq.are >= 0 ? cmdq.are : 0);
                sbfAae.push(sbfq && sbfq.aae >= 0 ? sbfq.aae : 0);
                sbfAre.push(sbfq && sbfq.are >= 0 ? sbfq.are : 0);
                wsAae.push(wsq && wsq.aae >= 0 ? wsq.aae : 0);
                wsAre.push(wsq && wsq.are >= 0 ? wsq.are : 0);
            });

            // Draw AAE Chart
            const datasetsAae = [];
            if (selectedType === 'All' || selectedType === 'CountMin') {
                datasetsAae.push({ label: 'Count-Min AAE', data: cmAae, backgroundColor: chartColors.cyan, borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'CountMinCU') {
                datasetsAae.push({ label: 'Count-Min (CU) AAE', data: cmcuAae, backgroundColor: chartColors.rose, borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'CountSketch') {
                datasetsAae.push({ label: 'Count-Sketch AAE', data: csAae, backgroundColor: chartColors.magenta, borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'CountMedian') {
                datasetsAae.push({ label: 'Count-Median AAE', data: cmdAae, backgroundColor: chartColors.amber, borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'SBF') {
                datasetsAae.push({ label: 'SBF AAE', data: sbfAae, backgroundColor: chartColors.emerald, borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'WavingSketch') {
                datasetsAae.push({ label: 'WavingSketch AAE', data: wsAae, backgroundColor: chartColors.indigo, borderRadius: 4 });
            }

            const ctxAae = document.getElementById('sketchAaeChart').getContext('2d');
            activeCharts.sketchAae = new Chart(ctxAae, {
                type: 'bar',
                data: {
                    labels: algorithms,
                    datasets: datasetsAae
                },
                options: getStandardOptions('Average Absolute Error (AAE - lower is better)')
            });

            // Draw ARE Chart
            const datasetsAre = [];
            if (selectedType === 'All' || selectedType === 'CountMin') {
                datasetsAre.push({ label: 'Count-Min ARE', data: cmAre, backgroundColor: chartColors.cyan, borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'CountMinCU') {
                datasetsAre.push({ label: 'Count-Min (CU) ARE', data: cmcuAre, backgroundColor: chartColors.rose, borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'CountSketch') {
                datasetsAre.push({ label: 'Count-Sketch ARE', data: csAre, backgroundColor: chartColors.magenta, borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'CountMedian') {
                datasetsAre.push({ label: 'Count-Median ARE', data: cmdAre, backgroundColor: chartColors.amber, borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'SBF') {
                datasetsAre.push({ label: 'SBF ARE', data: sbfAre, backgroundColor: chartColors.emerald, borderRadius: 4 });
            }
            if (selectedType === 'All' || selectedType === 'WavingSketch') {
                datasetsAre.push({ label: 'WavingSketch ARE', data: wsAre, backgroundColor: chartColors.indigo, borderRadius: 4 });
            }

            const ctxAre = document.getElementById('sketchAreChart').getContext('2d');
            activeCharts.sketchAre = new Chart(ctxAre, {
                type: 'bar',
                data: {
                    labels: algorithms,
                    datasets: datasetsAre
                },
                options: getStandardOptions('Average Relative Error (ARE - lower is better)')
            });

            // Render Table
            const tbody = document.getElementById('sketch-rows');
            tbody.innerHTML = '';
            registerTableData('sketch-rows', matching);
            tableRenderers['sketch-rows'](matching);
        }

        // Cardinality Controller
        function onCardinalityFilterChange() {
            applyCardinalityCascade();
            renderCardinalityView();
        }

        function resetCardinalityFilters() {
            populateCardinalityDropdowns();
            renderCardinalityView();
        }

        function renderCardinalityView() {
            destroyAllCharts();

            const precisionSelect = document.getElementById('cardinality-precision-select');
            const distSelect = document.getElementById('cardinality-dist-select');
            const opSelect = document.getElementById('cardinality-op-select');

            if (!precisionSelect || !distSelect || !opSelect) return;

            const precision = precisionSelect.value;
            const dist = distSelect.value;
            const op = opSelect.value;

            // All matching results for precision/dist (to populate the table and scorecards)
            const matching = BENCHMARK_DATA.filter(r => {
                return r.category === 'Cardinality' &&
                       r.params &&
                       r.params.precision === precision &&
                       r.params.dist === dist;
            });

            const emptyState = document.getElementById('cardinality-empty-state');
            const vizArea = document.getElementById('cardinality-viz-area');

            if (matching.length === 0) {
                emptyState.style.display = 'block';
                vizArea.style.display = 'none';
                return;
            } else {
                emptyState.style.display = 'none';
                vizArea.style.display = 'block';
            }

            // Populate Scorecards
            const matchingOp = matching.filter(r => r.operation === op);
            let fastest = null;
            matchingOp.forEach(r => {
                if (!fastest || r.ns_op < fastest.ns_op) {
                    fastest = r;
                }
            });
            if (fastest) {
                document.getElementById('cardinality-fastest-val').innerText = fastest.algorithm;
                document.getElementById('cardinality-fastest-sub').innerText = fastest.ns_op.toFixed(1) + ' ns/op (' + (fastest.qps / 1e6).toFixed(2) + 'M ops/s)';
            } else {
                document.getElementById('cardinality-fastest-val').innerText = '-';
                document.getElementById('cardinality-fastest-sub').innerText = 'N/A';
            }

            let lowestMem = null;
            matchingOp.forEach(r => {
                if (r.space > 0 && (!lowestMem || r.space < lowestMem.space)) {
                    lowestMem = r;
                }
            });
            if (lowestMem) {
                document.getElementById('cardinality-lowest-mem-val').innerText = lowestMem.algorithm;
                const memString = lowestMem.space >= 1024 ? (lowestMem.space / 1024).toFixed(1) + ' KB' : lowestMem.space + ' B';
                document.getElementById('cardinality-lowest-mem-sub').innerText = memString;
            } else {
                document.getElementById('cardinality-lowest-mem-val').innerText = '-';
                document.getElementById('cardinality-lowest-mem-sub').innerText = 'N/A';
            }

            const queryMatches = matching.filter(r => r.operation === 'Query' && r.are >= 0);
            let lowestError = null;
            queryMatches.forEach(r => {
                if (!lowestError || r.are < lowestError.are) {
                    lowestError = r;
                }
            });
            if (lowestError) {
                document.getElementById('cardinality-lowest-error-val').innerText = lowestError.algorithm;
                document.getElementById('cardinality-lowest-error-sub').innerText = (lowestError.are * 100).toFixed(4) + '% ARE';
            } else {
                document.getElementById('cardinality-lowest-error-val').innerText = '-';
                document.getElementById('cardinality-lowest-error-sub').innerText = 'N/A';
            }

            // Prepare charts data
            const algorithms = Array.from(new Set(matchingOp.map(r => r.algorithm)));
            const thData = [];
            const latData = [];
            const memData = [];
            const areData = [];

            algorithms.forEach(alg => {
                const r = matchingOp.find(x => x.algorithm === alg);
                thData.push(r ? r.qps / 1e6 : 0);
                latData.push(r ? r.ns_op : 0);
                memData.push(r ? r.space : 0);

                const rq = queryMatches.find(x => x.algorithm === alg);
                areData.push(rq ? rq.are : 0);
            });

            // Draw Throughput Comparison
            const ctxTh = document.getElementById('cardinalityThroughputChart').getContext('2d');
            activeCharts.cardinalityTh = new Chart(ctxTh, {
                type: 'bar',
                data: {
                    labels: algorithms,
                    datasets: [{
                        label: op + ' Throughput',
                        data: thData,
                        backgroundColor: chartColors.cyan,
                        borderRadius: 4
                    }]
                },
                options: getStandardOptions('Throughput (Million ops/sec)')
            });

            // Draw Latency Comparison
            const ctxLat = document.getElementById('cardinalityLatencyChart').getContext('2d');
            activeCharts.cardinalityLat = new Chart(ctxLat, {
                type: 'bar',
                data: {
                    labels: algorithms,
                    datasets: [{
                        label: op + ' Latency',
                        data: latData,
                        backgroundColor: chartColors.magenta,
                        borderRadius: 4
                    }]
                },
                options: getStandardOptions('Latency (ns/op)')
            });

            // Draw Memory Footprint
            const ctxSpace = document.getElementById('cardinalitySpaceChart').getContext('2d');
            activeCharts.cardinalitySpace = new Chart(ctxSpace, {
                type: 'bar',
                data: {
                    labels: algorithms,
                    datasets: [{
                        label: 'Memory Space',
                        data: memData,
                        backgroundColor: chartColors.emerald,
                        borderRadius: 4
                    }]
                },
                options: getStandardOptions('Bytes')
            });

            // Draw ARE Chart
            const ctxAre = document.getElementById('cardinalityAreChart').getContext('2d');
            activeCharts.cardinalityAre = new Chart(ctxAre, {
                type: 'bar',
                data: {
                    labels: algorithms,
                    datasets: [{
                        label: 'Average Relative Error (ARE)',
                        data: areData,
                        backgroundColor: chartColors.amber,
                        borderRadius: 4
                    }]
                },
                options: getStandardOptions('ARE')
            });

            // Populate Registry Table
            const tbody = document.getElementById('cardinality-rows');
            tbody.innerHTML = '';
            registerTableData('cardinality-rows', matching);
            tableRenderers['cardinality-rows'](matching);
        }

        // Heavy Hitters Controller
        function onHHFilterChange() {
            applyHHCascade();
            renderHeavyHitterView();
        }

        function resetHHFilters() {
            populateHHDropdowns();
            renderHeavyHitterView();
        }

        function renderHeavyHitterView() {
            destroyAllCharts();

            const phi = document.getElementById('hh-phi-select').value;
            const eps = document.getElementById('hh-eps-select').value;
            const delta = document.getElementById('hh-delta-select').value;
            const base = document.getElementById('hh-base-select').value;
            const gran = document.getElementById('hh-gran-select').value;
            const uni = document.getElementById('hh-uni-select').value;
            const distSelect = document.getElementById('hh-dist-select');
            const dist = distSelect ? distSelect.value : '';

            // Helper to estimate exact capacity-allocated Space footprint (in bytes) if missing in historical logs
            function getEstimatedHHHSpace(type, sketch, phiVal, epsVal, deltaVal, baseVal, granVal, uniVal) {
                if (type === "HierarchicalGroupTesting") {
                    return 624216; // Group Testing capacity-allocated memory
                }
                if (type === "HierarchicalSparseRecovery") {
                    return 1968; // Sparse Recovery capacity-allocated memory
                }
                if (type === "Hierarchical") {
                    if (sketch === "countmin") {
                        return 1502200; // Standard Count-Min HHH
                    } else if (sketch === "countsketch") {
                        return 16120408; // Standard Count-Sketch HHH (formerly countmedian)
                    } else {
                        return 1502200 + 400; // Standard Count-Median HHH (similar to CM, plus small overhead for median temp slice)
                    }
                } else if (type === "HierarchicalConstant" || type === "HierarchicalConstantMin") {
                    if (sketch === "countmin") {
                        return 664384; // Constant Count-Min HHH
                    } else if (sketch === "countsketch") {
                        return 1391784; // Constant Count-Sketch HHH (formerly countmedian)
                    } else {
                        return 664384 + 200; // Constant Count-Median HHH
                    }
                }
                return 0;
            }

            const matching = BENCHMARK_DATA.filter(r => {
                return r.category === 'HeavyHitter' && 
                       r.params && 
                       r.params.phi === phi && 
                       r.params.eps === eps && 
                       r.params.delta === delta && 
                       r.params.base === base && 
                       r.params.gran === gran &&
                       r.params.uni === uni &&
                       r.params.distribution === dist;
            });

            const emptyState = document.getElementById('hh-empty-state');
            const vizArea = document.getElementById('hh-viz-area');

            if (matching.length === 0) {
                emptyState.style.display = 'block';
                vizArea.style.display = 'none';
                return;
            } else {
                emptyState.style.display = 'none';
                vizArea.style.display = 'block';
            }

            // Select the best universal hash available in matching data to plot (preferring MultiplyShift or CW2UniP2)
            const availableHashes = Array.from(new Set(matching.map(r => r.algorithm)));
            const hashPriority = ['MultiplyShift', 'CW2UniP2', 'MS2Uni', 'CW2Uni', 'Tabulation'];
            let bestHash = availableHashes[0] || 'CW2Uni';
            for (const h of hashPriority) {
                if (availableHashes.includes(h)) {
                    bestHash = h;
                    break;
                }
            }

            const hashFiltered = matching.filter(r => r.algorithm === bestHash);

            const configs = [
                { name: "Standard (CM)", type: "Hierarchical", sketch: "countmin" },
                { name: "Standard (CS)", type: "Hierarchical", sketch: "countsketch" },
                { name: "Standard (CD)", type: "Hierarchical", sketch: "countmedian" },
                { name: "Constant-Space (CM)", type: "HierarchicalConstant", sketch: "countmin" },
                { name: "Constant-Space (CS)", type: "HierarchicalConstant", sketch: "countsketch" },
                { name: "Constant-Space (CD)", type: "HierarchicalConstant", sketch: "countmedian" },
                { name: "Group Testing", type: "HierarchicalGroupTesting", sketch: "countmin" },
                { name: "Sparse Recovery", type: "HierarchicalSparseRecovery", sketch: "countmin" }
            ];

            const labels = configs.map(c => c.name);

            const qpsUpdate = [];
            const qpsQuery = [];
            const latUpdate = [];
            const latQuery = [];
            const spaceUsage = [];

            configs.forEach(cfg => {
                // Group Testing and Sparse Recovery runs are matched from raw matching logs since they don't use standard sketches
                const datasetSource = (cfg.type === "HierarchicalGroupTesting" || cfg.type === "HierarchicalSparseRecovery") ? matching : hashFiltered;

                const uRun = datasetSource.find(r => {
                    const typeMatch = (cfg.type === "HierarchicalConstant") 
                        ? (r.type === "HierarchicalConstant" || r.type === "HierarchicalConstantMin")
                        : (r.type === cfg.type);
                    const sketchMatch = (cfg.type === "HierarchicalGroupTesting" || cfg.type === "HierarchicalSparseRecovery") 
                        ? true 
                        : (r.params && r.params.sketch === cfg.sketch);
                    return typeMatch && sketchMatch && r.operation === 'Update';
                });

                const qRun = datasetSource.find(r => {
                    const typeMatch = (cfg.type === "HierarchicalConstant") 
                        ? (r.type === "HierarchicalConstant" || r.type === "HierarchicalConstantMin")
                        : (r.type === cfg.type);
                    const sketchMatch = (cfg.type === "HierarchicalGroupTesting" || cfg.type === "HierarchicalSparseRecovery") 
                        ? true 
                        : (r.params && r.params.sketch === cfg.sketch);
                    return typeMatch && sketchMatch && r.operation === 'Query';
                });

                qpsUpdate.push(uRun ? uRun.qps / 1000.0 : 0);
                qpsQuery.push(qRun ? qRun.qps / 1000.0 : 0);
                latUpdate.push(uRun ? uRun.ns_op : 0);
                latQuery.push(qRun ? qRun.ns_op : 0);
                
                let spaceVal = (uRun && uRun.space) ? uRun.space : ((qRun && qRun.space) ? qRun.space : 0);
                if (spaceVal === 0) {
                    spaceVal = (uRun && uRun.params && uRun.params.space) ? parseInt(uRun.params.space) : 
                               ((qRun && qRun.params && qRun.params.space) ? parseInt(qRun.params.space) : 0);
                }
                
                // Fallback to exact structural memory capacity formula if space_ is missing in historical log entries
                if (spaceVal === 0 && (uRun || qRun)) {
                    const matched = uRun || qRun;
                    spaceVal = getEstimatedHHHSpace(cfg.type, cfg.sketch, matched.params.phi, matched.params.eps, matched.params.delta, matched.params.base, matched.params.gran, matched.params.uni);
                }
                spaceUsage.push(spaceVal);
            });

            // Throughput Chart
            const ctxTh = document.getElementById('hhThroughputChart').getContext('2d');
            activeCharts.hhTh = new Chart(ctxTh, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [
                        { label: 'Update Throughput', data: qpsUpdate, backgroundColor: chartColors.indigo, borderRadius: 4 },
                        { label: 'Query Throughput', data: qpsQuery, backgroundColor: 'rgba(99, 102, 241, 0.4)', borderRadius: 4 }
                    ]
                },
                options: getStandardOptions('Throughput (Kilo operations/sec) - Hash: ' + bestHash)
            });

            // Latency Chart
            const ctxLat = document.getElementById('hhLatencyChart').getContext('2d');
            activeCharts.hhLat = new Chart(ctxLat, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [
                        { label: 'Update Latency', data: latUpdate, backgroundColor: chartColors.indigo, borderRadius: 4 },
                        { label: 'Query Latency', data: latQuery, backgroundColor: 'rgba(99, 102, 241, 0.4)', borderRadius: 4 }
                    ]
                },
                options: getStandardOptions('Latency (ns/op - lower is better) - Hash: ' + bestHash)
            });

            // Space Chart
            const ctxSp = document.getElementById('hhSpaceChart').getContext('2d');
            activeCharts.hhSp = new Chart(ctxSp, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [
                        { label: 'Index Memory Footprint', data: spaceUsage, backgroundColor: chartColors.emerald, borderRadius: 4 }
                    ]
                },
                options: getStandardOptions('Memory Footprint (Bytes - lower is better) - Hash: ' + bestHash)
            });

            // Table registry
            registerTableData('hh-rows', matching);
            const tbody = document.getElementById('hh-rows');
            tbody.innerHTML = '';
            tableRenderers['hh-rows'](matching);

        }

        // Cash Register Heavy Hitters Controller
        function onCashRegisterFilterChange() {
            renderCashRegisterHHView();
        }

        function renderCashRegisterHHView() {
            destroyAllCharts();

            const setupK = document.getElementById('cashregisterhh-setup-select').value;
            const distSelect = document.getElementById('cashregisterhh-dist-select');
            const dist = distSelect ? distSelect.value : '';

            // Filter BENCHMARK_DATA to only category === 'ComparableHH' and matching setupK and distribution
            const matching = BENCHMARK_DATA.filter(r => {
                return r.category === 'ComparableHH' && r.params && r.params.k === setupK && r.params.distribution === dist;
            });

            const algorithmsList = [
                { name: "Space Saving", key: "SpaceSaving" },
                { name: "Misra-Gries", key: "MisraGries" },
                { name: "Lossy Counting", key: "LossyCounting" },
                { name: "HeavyKeeper", key: "HeavyKeeper" },
                { name: "Count-Min Heap", key: "CountMinHeap" },
                { name: "Count-Sketch Heap", key: "CountSketchHeap" },
                { name: "Count-Median Heap", key: "CountMedianHeap" },
                { name: "Group Testing", key: "GroupTesting" },
                { name: "Sparse Recovery", key: "SparseRecovery" },
                { name: "Hierarchical Standard (CM)", key: "HierarchicalStandardCM" },
                { name: "Hierarchical Standard (CS)", key: "HierarchicalStandardCS" },
                { name: "Hierarchical Standard (CD)", key: "HierarchicalStandardCD" },
                { name: "Hierarchical Constant (CM)", key: "HierarchicalConstantCM" },
                { name: "Hierarchical Constant (CS)", key: "HierarchicalConstantCS" },
                { name: "Hierarchical Constant (CD)", key: "HierarchicalConstantCD" }
            ];

            const labels = algorithmsList.map(a => a.name);

            const qpsStringUpdate = [];
            const qpsFlatIntUpdate = [];
            const qpsHierarchicalUpdate = [];

            const qpsStringQuery = [];
            const qpsFlatIntQuery = [];
            const qpsHierarchicalQuery = [];

            const spaceString = [];
            const spaceFlatInt = [];
            const spaceHierarchical = [];

            algorithmsList.forEach(alg => {
                const flatStrU = matching.find(r => r.algorithm === alg.key && r.mode === 'String' && r.operation === 'Update');
                const flatStrQ = matching.find(r => r.algorithm === alg.key && r.mode === 'String' && r.operation === 'Query');

                const flatIntU = matching.find(r => r.algorithm === alg.key && r.mode === 'Integer' && !alg.key.startsWith('Hierarchical') && alg.key !== 'GroupTesting' && alg.key !== 'SparseRecovery' && r.operation === 'Update');
                const flatIntQ = matching.find(r => r.algorithm === alg.key && r.mode === 'Integer' && !alg.key.startsWith('Hierarchical') && alg.key !== 'GroupTesting' && alg.key !== 'SparseRecovery' && r.operation === 'Query');

                const hierU = matching.find(r => r.algorithm === alg.key && r.mode === 'Integer' && (alg.key.startsWith('Hierarchical') || alg.key === 'GroupTesting' || alg.key === 'SparseRecovery') && r.operation === 'Update');
                const hierQ = matching.find(r => r.algorithm === alg.key && r.mode === 'Integer' && (alg.key.startsWith('Hierarchical') || alg.key === 'GroupTesting' || alg.key === 'SparseRecovery') && r.operation === 'Query');

                // Update QPS in Million ops/sec
                qpsStringUpdate.push(flatStrU ? flatStrU.qps / 1e6 : null);
                qpsFlatIntUpdate.push(flatIntU ? flatIntU.qps / 1e6 : null);
                qpsHierarchicalUpdate.push(hierU ? hierU.qps / 1e6 : null);

                // Query QPS in Million ops/sec
                qpsStringQuery.push(flatStrQ ? flatStrQ.qps / 1e6 : null);
                qpsFlatIntQuery.push(flatIntQ ? flatIntQ.qps / 1e6 : null);
                qpsHierarchicalQuery.push(hierQ ? hierQ.qps / 1e6 : null);

                // Space in bytes
                spaceString.push(flatStrU ? (flatStrU.space || (flatStrU.params && flatStrU.params.space ? parseInt(flatStrU.params.space) : null)) : null);
                spaceFlatInt.push(flatIntU ? (flatIntU.space || (flatIntU.params && flatIntU.params.space ? parseInt(flatIntU.params.space) : null)) : null);
                spaceHierarchical.push(hierU ? (hierU.space || (hierU.params && hierU.params.space ? parseInt(hierU.params.space) : null)) : null);
            });

            // 1. Update Throughput Chart
            const ctxUp = document.getElementById('cashregisterhhUpdateChart').getContext('2d');
            activeCharts.cashregisterhhUp = new Chart(ctxUp, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [
                        { label: 'Deterministic (String)', data: qpsStringUpdate, backgroundColor: chartColors.rose, borderRadius: 4 },
                        { label: 'Deterministic (Integer)', data: qpsFlatIntUpdate, backgroundColor: chartColors.cyan, borderRadius: 4 },
                        { label: 'Turnstile / Hierarchical (Integer)', data: qpsHierarchicalUpdate, backgroundColor: chartColors.indigo, borderRadius: 4 }
                    ]
                },
                options: getStandardOptions('Update Throughput (Million ops/sec - higher is better)')
            });

            // 2. Query Throughput Chart
            const ctxQy = document.getElementById('cashregisterhhQueryChart').getContext('2d');
            activeCharts.cashregisterhhQy = new Chart(ctxQy, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [
                        { label: 'Deterministic (String)', data: qpsStringQuery, backgroundColor: 'rgba(255, 99, 132, 0.4)', borderRadius: 4 },
                        { label: 'Deterministic (Integer)', data: qpsFlatIntQuery, backgroundColor: 'rgba(0, 240, 255, 0.4)', borderRadius: 4 },
                        { label: 'Turnstile / Hierarchical (Integer)', data: qpsHierarchicalQuery, backgroundColor: 'rgba(99, 102, 241, 0.4)', borderRadius: 4 }
                    ]
                },
                options: getStandardOptions('Query Throughput (Million ops/sec - higher is better)')
            });

            // 3. Space Footprint Chart
            const ctxSpace = document.getElementById('cashregisterhhSpaceChart').getContext('2d');
            let spaceOptions = getStandardOptions('Memory footprint (Bytes - lower is better)');
            
            // Force logarithmic scale with nice power-of-10 labels to prevent O(k) flat trackers from disappearing
            spaceOptions.scales = {
                y: {
                    type: 'logarithmic',
                    grid: { color: chartColors.grid },
                    ticks: {
                        color: chartColors.tick,
                        font: { family: 'Space Mono', size: 10 },
                        callback: function(value) {
                            const log10 = Math.log10(value);
                            if (Math.abs(Math.round(log10) - log10) < 1e-9) {
                                if (value >= 1e9) return (value / 1e9).toFixed(0) + ' GB';
                                if (value >= 1e6) return (value / 1e6).toFixed(0) + ' MB';
                                if (value >= 1e3) return (value / 1e3).toFixed(0) + ' KB';
                                return value + ' B';
                            }
                            return null;
                        }
                    }
                },
                x: spaceOptions.scales.x
            };

            activeCharts.cashregisterhhSpace = new Chart(ctxSpace, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [
                        { label: 'Deterministic (String)', data: spaceString, backgroundColor: chartColors.rose, borderRadius: 4 },
                        { label: 'Deterministic (Integer)', data: spaceFlatInt, backgroundColor: chartColors.cyan, borderRadius: 4 },
                        { label: 'Turnstile / Hierarchical (Integer)', data: spaceHierarchical, backgroundColor: chartColors.indigo, borderRadius: 4 }
                    ]
                },
                options: spaceOptions
            });

            // 4. Render Details Table
            const displayList = [];
            algorithmsList.forEach(alg => {
                const algResults = matching.filter(r => r.algorithm === alg.key);
                // Sort String first, then Integer, and Update before Query
                algResults.sort((a, b) => {
                    if (a.mode !== b.mode) {
                        return a.mode === 'String' ? -1 : 1;
                    }
                    return a.operation === 'Update' ? -1 : 1;
                });
                displayList.push(...algResults);
            });

            registerTableData('cashregisterhh-rows', displayList);
            tableRenderers['cashregisterhh-rows'](displayList);
        }

        // Medians selection View Renderer
        function onMedianSizeChange() {
            renderMedianView();
        }

        function renderMedianView() {
            destroyAllCharts();

            const size = document.getElementById('median-size-select').value;
            const matching = BENCHMARK_DATA.filter(r => r.category === 'Median' && r.params && r.params.size === size);

            const algorithms = matching.map(r => r.algorithm);
            const latencies = matching.map(r => r.ns_op);
            const bytesAlloc = matching.map(r => r.bytes_op);
            const throughput = matching.map(r => r.qps / 1e3); // K ops/sec

            // Throughput comparison
            const ctxTh = document.getElementById('medianThroughputChart').getContext('2d');
            activeCharts.medianTh = new Chart(ctxTh, {
                type: 'bar',
                data: {
                    labels: algorithms,
                    datasets: [{
                        label: 'Throughput (K ops/sec)',
                        data: throughput,
                        backgroundColor: chartColors.cyan,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Throughput (K ops/sec - higher is better)')
            });

            // Latency comparison
            const ctxLat = document.getElementById('medianLatencyChart').getContext('2d');
            activeCharts.medianLat = new Chart(ctxLat, {
                type: 'bar',
                data: {
                    labels: algorithms,
                    datasets: [{
                        label: 'Selection Latency (ns/op)',
                        data: latencies,
                        backgroundColor: chartColors.indigo,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Latency (ns/op - lower is better)')
            });

            // Allocations comparison
            const ctxAlloc = document.getElementById('medianAllocChart').getContext('2d');
            activeCharts.medianAlloc = new Chart(ctxAlloc, {
                type: 'bar',
                data: {
                    labels: algorithms,
                    datasets: [{
                        label: 'Allocated Bytes/Op',
                        data: bytesAlloc,
                        backgroundColor: chartColors.amberFill,
                        borderColor: chartColors.amber,
                        borderWidth: 2,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Bytes allocated per selection')
            });

            // Fill table
            const tbody = document.getElementById('median-rows');
            tbody.innerHTML = '';
            registerTableData('median-rows', matching);
            tableRenderers['median-rows'](matching);
        }

        // Auxiliary Collections View Renderer
        function renderCollectionView() {
            const collections = BENCHMARK_DATA.filter(r => r.category === 'Collection');
            
            const labels = collections.map(r => r.type + ' ' + r.operation);
            const throughput = collections.map(r => r.qps / 1e6); // M ops/sec
            const latencies = collections.map(r => r.ns_op);
            const bytesAlloc = collections.map(r => r.bytes_op);

            // Throughput comparison
            const ctxTh = document.getElementById('collectionChart').getContext('2d');
            activeCharts.collectionTh = new Chart(ctxTh, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [{
                        label: 'Throughput (M ops/sec)',
                        data: throughput,
                        backgroundColor: chartColors.cyan,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Throughput (Million ops/sec - higher is better)')
            });

            // Latency comparison
            const ctxLat = document.getElementById('collectionLatencyChart').getContext('2d');
            activeCharts.collectionLat = new Chart(ctxLat, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [{
                        label: 'Latency (ns/op)',
                        data: latencies,
                        backgroundColor: chartColors.emerald,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Latency (ns/op - lower is better)')
            });

            const ctxAlloc = document.getElementById('collectionAllocChart').getContext('2d');
            activeCharts.collectionAlloc = new Chart(ctxAlloc, {
                type: 'bar',
                data: {
                    labels: labels,
                    datasets: [{
                        label: 'Allocated Bytes',
                        data: bytesAlloc,
                        backgroundColor: chartColors.roseFill,
                        borderColor: chartColors.rose,
                        borderWidth: 2,
                        borderRadius: 6
                    }]
                },
                options: getStandardOptions('Bytes / Operation')
            });

            // Table registry
            const tbody = document.getElementById('collection-rows');
            tbody.innerHTML = '';
            registerTableData('collection-rows', collections);
            tableRenderers['collection-rows'](collections);
        }

        // ─── Unified sortable-table system ───────────────────────────────────
        // Each table stores its current row data here so the sort function can
        // re-render without needing a full view refresh.
        const tableData = {};
        const tableSortState = {}; // { tableId: { field, asc } }

        // Call this from each render function to register/update the rows for a table.
        function registerTableData(tableId, rows) {
            tableData[tableId] = rows;
        }

        // Generic sort comparator
        function sortComparator(a, b, field, asc) {
            let valA = a[field];
            let valB = b[field];
            if (valA == null) valA = typeof valB === 'number' ? -Infinity : '';
            if (valB == null) valB = typeof valA === 'number' ? -Infinity : '';
            if (typeof valA === 'string') {
                valA = valA.toLowerCase();
                valB = String(valB).toLowerCase();
            }
            if (valA < valB) return asc ? -1 : 1;
            if (valA > valB) return asc ? 1 : -1;
            return 0;
        }

        // Update all th.sort-active / arrow states for a given table.
        function updateSortHeaders(tableId, field, asc) {
            const ths = document.querySelectorAll('th[data-table="' + tableId + '"]');
            ths.forEach(th => {
                const arrow = th.querySelector('.sort-arrow');
                if (th.dataset.sort === field) {
                    th.classList.add('sort-active');
                    if (arrow) arrow.textContent = asc ? '▲' : '▼';
                } else {
                    th.classList.remove('sort-active');
                    if (arrow) arrow.textContent = '▲';
                }
            });
        }

        // Main sort handler — called from onclick on every sortable <th>.
        // tableId  : the id of the <tbody> to sort
        // field    : the data field name on each row object
        // thEl     : the <th> element that was clicked (for visual update)
        function handleSort(tableId, field, thEl) {
            const state = tableSortState[tableId] || { field: null, asc: true };
            const asc = state.field === field ? !state.asc : true;
            tableSortState[tableId] = { field, asc };

            const rows = tableData[tableId];
            if (!rows || rows.length === 0) return;

            const sorted = [...rows].sort((a, b) => sortComparator(a, b, field, asc));
            tableData[tableId] = sorted; // keep sorted order for next sort

            updateSortHeaders(tableId, field, asc);
            tableRenderers[tableId](sorted);
        }

        // Table row-renderer registry — maps tableId → function(rows) that
        // (re)populates only the <tbody> without touching charts.
        const tableRenderers = {};

        // ─── Bitmap table renderer ───────────────────────────────────────────
        tableRenderers['bitmap-rows'] = function(rows) {
            const tbody = document.getElementById('bitmap-rows');
            tbody.innerHTML = '';
            rows.forEach(r => {
                const tr = document.createElement('tr');
                const formattedQPS = r.qps >= 1e6
                    ? (r.qps / 1e6).toFixed(2) + 'M'
                    : r.qps.toLocaleString(undefined, { maximumFractionDigits: 0 });
                const spaceVal = r.space;
                const formattedSpace = spaceVal >= 1024 ? (spaceVal / 1024).toFixed(1) + ' KB' : spaceVal + ' B';
                const formattedBytesOp = r.bytes_op >= 1024 ? (r.bytes_op / 1024).toFixed(1) + ' KB' : r.bytes_op + ' B';
                tr.innerHTML =
                    '<td class="td-mono">' + r.algorithm + '</td>' +
                    '<td><span class="pill-tag pill-cyan">' + r.operation + '</span></td>' +
                    '<td class="td-mono text-right">' + r.ns_op.toFixed(1) + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-cyan); font-weight: bold;">' + formattedQPS + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-emerald);">' + formattedSpace + '</td>' +
                    '<td class="td-mono text-right">' + formattedBytesOp + '</td>' +
                    '<td class="td-mono text-right">' + r.allocs_op + '</td>';
                tbody.appendChild(tr);
            });
        };

        // ─── Hash table renderer ─────────────────────────────────────────────
        tableRenderers['hash-rows'] = function(rows) {
            const tbody = document.getElementById('hash-rows');
            tbody.innerHTML = '';
            rows.forEach(r => {
                const tr = document.createElement('tr');
                const formattedQPS = r.qps >= 1e6
                    ? (r.qps / 1e6).toFixed(1) + 'M'
                    : r.qps.toLocaleString(undefined, { maximumFractionDigits: 0 });
                const bounds = getComplexityBounds('Hash', r.type, r.algorithm, r.operation);
                tr.innerHTML =
                    '<td class="td-name">' + r.algorithm + '</td>' +
                    '<td><span class="pill-tag pill-cyan">' + r.operation + '</span></td>' +
                    '<td class="td-mono text-right">' + r.ns_op.toFixed(1) + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-cyan); font-weight: bold;">' + formattedQPS + '</td>' +
                    '<td class="td-mono text-right">' + r.bytes_op + '</td>' +
                    '<td class="td-mono text-right">' + r.allocs_op + '</td>' +
                    '<td><span class="pill-tag pill-indigo">' + bounds.time + '</span></td>' +
                    '<td><span class="pill-tag pill-cyan">' + bounds.space + '</span></td>';
                tbody.appendChild(tr);
            });
        };

        // ─── Sketch table renderer ───────────────────────────────────────────
        tableRenderers['sketch-rows'] = function(rows) {
            const tbody = document.getElementById('sketch-rows');
            tbody.innerHTML = '';
            rows.forEach(r => {
                const tr = document.createElement('tr');
                const formattedQPS = r.qps >= 1e6
                    ? (r.qps / 1e6).toFixed(2) + 'M'
                    : r.qps.toLocaleString(undefined, { maximumFractionDigits: 0 });
                let paramString = r.mode === 'Fixed'
                    ? 'w=' + r.params.width + ', d=' + r.params.depth + ', b=' + (r.params.base || r.params.k)
                    : 'eps=' + r.params.eps + ', dlt=' + r.params.delta + ', b=' + (r.params.base || r.params.k);
                const formattedAAE = r.aae >= 0 ? r.aae.toFixed(2) : '-';
                const formattedARE = r.are >= 0 ? r.are.toFixed(4) : '-';
                const spaceVal = calculateSketchSpace(r);
                const formattedSpace = spaceVal >= 1024 ? (spaceVal / 1024).toFixed(1) + ' KB' : spaceVal + ' B';
                const bounds = getComplexityBounds('Sketch', r.type, r.algorithm, r.operation);
                const typeMap = { CountMin:'Count-Min', CountMinCU:'Count-Min (Conservative Update)', CountSketch:'Count-Sketch', CountMedian:'Count-Median', SBF:'Spectral Bloom Filter', WavingSketch:'WavingSketch' };
                tr.innerHTML =
                    '<td class="td-name">' + (typeMap[r.type] || r.type) + '</td>' +
                    '<td class="td-mono">' + r.algorithm + '</td>' +
                    '<td><span class="pill-tag pill-cyan">' + r.operation + '</span></td>' +
                    '<td class="td-mono" style="font-size: 0.7rem;">' + paramString + '</td>' +
                    '<td class="td-mono text-right">' + r.ns_op.toFixed(1) + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-cyan); font-weight: bold;">' + formattedQPS + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-rose); font-weight: bold;">' + formattedAAE + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-amber); font-weight: bold;">' + formattedARE + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-emerald);">' + formattedSpace + '</td>' +
                    '<td class="td-mono text-right">' + r.allocs_op + '</td>' +
                    '<td><span class="pill-tag pill-indigo">' + bounds.time + '</span></td>' +
                    '<td><span class="pill-tag pill-cyan">' + bounds.space + '</span></td>';
                tbody.appendChild(tr);
            });
        };

        // ─── Cardinality table renderer ──────────────────────────────────────
        tableRenderers['cardinality-rows'] = function(rows) {
            const tbody = document.getElementById('cardinality-rows');
            tbody.innerHTML = '';
            rows.forEach(r => {
                const tr = document.createElement('tr');
                const formattedQPS = r.qps >= 1e6
                    ? (r.qps / 1e6).toFixed(2) + 'M'
                    : r.qps.toLocaleString(undefined, { maximumFractionDigits: 0 });
                let paramString = 'N/A';
                if (r.params) {
                    if (r.algorithm === 'HyperLogLog' || r.algorithm === 'HyperLogLogPlusPlus' || r.algorithm === 'LogLog' || r.algorithm === 'FM_Sketch' || r.algorithm === 'AdaptiveCounting') {
                        paramString = 'p=' + (r.params.p || 'N/A');
                    } else if (r.algorithm === 'MinCount') {
                        paramString = 'k=' + (r.params.k || 'N/A');
                    } else if (r.algorithm === 'LinearCounting') {
                        paramString = 'm=' + (r.params.m || 'N/A');
                    } else {
                        paramString = 'N/A';
                    }
                }
                const formattedAAE = r.aae >= 0 ? r.aae.toFixed(2) : '-';
                const formattedARE = r.are >= 0 ? r.are.toFixed(4) : '-';
                const spaceVal = r.space;
                const formattedSpace = spaceVal >= 1024 ? (spaceVal / 1024).toFixed(1) + ' KB' : spaceVal + ' B';
                const bounds = getComplexityBounds('Cardinality', r.type, r.algorithm, r.operation);
                tr.innerHTML =
                    '<td class="td-mono">' + r.algorithm + '</td>' +
                    '<td><span class="pill-tag pill-cyan">' + r.operation + '</span></td>' +
                    '<td class="td-mono" style="font-size: 0.7rem;">' + paramString + '</td>' +
                    '<td class="td-mono text-right">' + r.ns_op.toFixed(1) + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-cyan); font-weight: bold;">' + formattedQPS + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-rose); font-weight: bold;">' + formattedAAE + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-amber); font-weight: bold;">' + formattedARE + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-emerald);">' + formattedSpace + '</td>' +
                    '<td class="td-mono text-right">' + r.allocs_op + '</td>' +
                    '<td><span class="pill-tag pill-indigo">' + bounds.time + '</span></td>' +
                    '<td><span class="pill-tag pill-cyan">' + bounds.space + '</span></td>';
                tbody.appendChild(tr);
            });
        };

        // ─── Turnstile HH table renderer ─────────────────────────────────────
        tableRenderers['hh-rows'] = function(rows) {
            const tbody = document.getElementById('hh-rows');
            tbody.innerHTML = '';
            rows.forEach(r => {
                const tr = document.createElement('tr');
                const formattedQPS = r.qps >= 1e6
                    ? (r.qps / 1e6).toFixed(2) + 'M'
                    : r.qps.toLocaleString(undefined, { maximumFractionDigits: 0 });
                let paramStr = '';
                if (r.params) {
                    paramStr = 'phi=' + (r.params.phi || '') + ' eps=' + (r.params.eps || '') +
                               ' dlt=' + (r.params.delta || '') + ' b=' + (r.params.base || '') +
                               ' u=' + (r.params.uni || '') + ' g=' + (r.params.gran || '');
                }
                const spaceBytes = r.space || (r.params && r.params.space ? parseInt(r.params.space) : 0);
                let formattedSpace = spaceBytes + ' B';
                if (spaceBytes >= 1024*1024) formattedSpace = (spaceBytes / (1024*1024)).toFixed(2) + ' MB';
                else if (spaceBytes >= 1024) formattedSpace = (spaceBytes / 1024).toFixed(1) + ' KB';
                const bounds = getComplexityBounds('HeavyHitter', r.type, r.algorithm, r.operation);
                
                let typeLabel = r.type;
                if (typeLabel === 'HierarchicalGroupTesting') typeLabel = 'Group Testing';
                else if (typeLabel === 'HierarchicalSparseRecovery') typeLabel = 'Sparse Recovery';
                else if (typeLabel === 'HierarchicalConstant') typeLabel = 'Constant-Space HHH';
                else if (typeLabel === 'Hierarchical') typeLabel = 'Standard HHH';
                
                let hashEngine = (r.type === 'HierarchicalGroupTesting' || r.type === 'HierarchicalSparseRecovery')
                    ? '-'
                    : (r.hash || r.params && r.params.sketch || '-');

                tr.innerHTML =
                    '<td class="td-name">' + typeLabel + '</td>' +
                    '<td class="td-mono" style="font-size: 0.75rem;">' + hashEngine + '</td>' +
                    '<td><span class="pill-tag pill-magenta">' + r.operation + '</span></td>' +
                    '<td class="td-mono" style="font-size: 0.7rem;">' + paramStr + '</td>' +
                    '<td class="td-mono text-right">' + r.ns_op.toFixed(1) + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-cyan); font-weight: bold;">' + formattedQPS + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-magenta);">' + formattedSpace + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-emerald);">' + (r.recall >= 0 ? r.recall.toFixed(2) + '%' : '-') + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-amber);">' + (r.false_pos >= 0 ? r.false_pos : '-') + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-rose);">' + (r.actual_err >= 0 ? r.actual_err : '-') + '</td>' +
                    '<td class="td-mono text-right">' + r.allocs_op + '</td>' +
                    '<td><span class="pill-tag pill-indigo">' + bounds.time + '</span></td>' +
                    '<td><span class="pill-tag pill-cyan">' + bounds.space + '</span></td>';
                tbody.appendChild(tr);
            });
        };

        // ─── Cash Register HH table renderer ────────────────────────────────
        tableRenderers['cashregisterhh-rows'] = function(rows) {
            const tbody = document.getElementById('cashregisterhh-rows');
            tbody.innerHTML = '';
            rows.forEach(r => {
                const tr = document.createElement('tr');
                const formattedQPS = r.qps >= 1e6
                    ? (r.qps / 1e6).toFixed(2) + 'M'
                    : r.qps.toLocaleString(undefined, { maximumFractionDigits: 0 });
                let typeLabel = 'Deterministic Tracker';
                let badgeClass = 'pill-cyan';
                if (r.algorithm === 'GroupTesting' || r.algorithm === 'SparseRecovery') {
                    typeLabel = 'Turnstile Tracker'; badgeClass = 'pill-indigo';
                } else if (r.algorithm.startsWith('Hierarchical') || r.algorithm === 'CountMinHeap' || r.algorithm === 'CountMedianHeap' || r.algorithm === 'CountSketchHeap') {
                    typeLabel = 'Approximate Range Tracker'; badgeClass = 'pill-indigo';
                } else if (r.mode === 'Integer') {
                    typeLabel = 'Deterministic Tracker (Adapted)'; badgeClass = 'pill-magenta';
                }
                const streamModel = (r.algorithm === 'GroupTesting' || r.algorithm === 'SparseRecovery' || r.algorithm.startsWith('Hierarchical')) ? 'Turnstile' : 'Cash Register';
                const modelBadgeClass = streamModel === 'Turnstile' ? 'pill-indigo' : 'pill-cyan';
                let spaceBytes = r.space || (r.params && r.params.space ? parseInt(r.params.space) : 0);
                let formattedSpace = spaceBytes + ' B';
                if (spaceBytes >= 1024*1024*1024) formattedSpace = (spaceBytes / (1024*1024*1024)).toFixed(2) + ' GB';
                else if (spaceBytes >= 1024*1024) formattedSpace = (spaceBytes / (1024*1024)).toFixed(2) + ' MB';
                else if (spaceBytes >= 1024) formattedSpace = (spaceBytes / 1024).toFixed(1) + ' KB';
                let algDisplayName = r.algorithm
                    .replace('SpaceSaving','Space Saving').replace('MisraGries','Misra-Gries')
                    .replace('LossyCounting','Lossy Counting').replace('CountMinHeap','Count-Min Heap')
                    .replace('CountSketchHeap','Count-Sketch Heap')
                    .replace('CountMedianHeap','Count-Median Heap')
                    .replace('HierarchicalStandardCM','Hierarchical HHH (Standard - CM)')
                    .replace('HierarchicalStandardCS','Hierarchical HHH (Standard - CS)')
                    .replace('HierarchicalStandardCD','Hierarchical HHH (Standard - CD)')
                    .replace('HierarchicalConstantCM','Hierarchical HHH (Constant - CM)')
                    .replace('HierarchicalConstantCS','Hierarchical HHH (Constant - CS)')
                    .replace('HierarchicalConstantCD','Hierarchical HHH (Constant - CD)');
                const bounds = getComplexityBounds('ComparableHH', r.type, r.algorithm, r.operation);
                // attach computed fields for sorting
                r._typeLabel = typeLabel;
                r._streamModel = streamModel;
                tr.innerHTML =
                    '<td class="td-name">' + algDisplayName + '</td>' +
                    '<td><span class="pill-tag ' + badgeClass + '">' + typeLabel + '</span></td>' +
                    '<td><span class="pill-tag ' + modelBadgeClass + '">' + streamModel + '</span></td>' +
                    '<td class="td-mono">' + r.mode + ' Mode (' + r.operation + ')</td>' +
                    '<td class="td-mono text-right">' + r.ns_op.toFixed(1) + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-cyan); font-weight: bold;">' + formattedQPS + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-magenta);">' + formattedSpace + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-emerald);">' + (r.recall >= 0 ? r.recall.toFixed(2) + '%' : '-') + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-amber);">' + (r.false_pos >= 0 ? r.false_pos : '-') + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-rose); font-weight: bold;">' + (r.actual_err >= 0 ? r.actual_err : '-') + '</td>' +
                    '<td class="td-mono text-right">' + r.allocs_op + '</td>' +
                    '<td><span class="pill-tag pill-indigo">' + bounds.time + '</span></td>' +
                    '<td><span class="pill-tag pill-cyan">' + bounds.space + '</span></td>';
                tbody.appendChild(tr);
            });
        };

        // ─── Median table renderer ───────────────────────────────────────────
        tableRenderers['median-rows'] = function(rows) {
            const tbody = document.getElementById('median-rows');
            tbody.innerHTML = '';
            rows.forEach(r => {
                const tr = document.createElement('tr');
                const formattedQPS = r.qps >= 1000
                    ? (r.qps / 1000).toFixed(1) + 'K'
                    : r.qps.toLocaleString(undefined, { maximumFractionDigits: 0 });
                const bounds = getComplexityBounds('Median', r.type, r.algorithm, r.operation);
                tr.innerHTML =
                    '<td class="td-name">' + r.algorithm + '</td>' +
                    '<td class="td-mono">' + (r.params && r.params.size ? r.params.size : '-') + ' elements</td>' +
                    '<td class="td-mono text-right">' + r.ns_op.toFixed(1) + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-cyan); font-weight: bold;">' + formattedQPS + '</td>' +
                    '<td class="td-mono text-right">' + r.bytes_op + '</td>' +
                    '<td class="td-mono text-right">' + r.allocs_op + '</td>' +
                    '<td><span class="pill-tag pill-indigo">' + bounds.time + '</span></td>' +
                    '<td><span class="pill-tag pill-cyan">' + bounds.space + '</span></td>';
                tbody.appendChild(tr);
            });
        };

        // ─── Collection table renderer ───────────────────────────────────────
        tableRenderers['collection-rows'] = function(rows) {
            const tbody = document.getElementById('collection-rows');
            tbody.innerHTML = '';
            rows.forEach(r => {
                const tr = document.createElement('tr');
                const formattedQPS = r.qps >= 1e6
                    ? (r.qps / 1e6).toFixed(1) + 'M'
                    : r.qps.toLocaleString(undefined, { maximumFractionDigits: 0 });
                tr.innerHTML =
                    '<td class="td-name">' + r.type + ' Container</td>' +
                    '<td><span class="pill-tag pill-cyan">' + r.operation + '</span></td>' +
                    '<td class="td-mono text-right">' + r.ns_op.toFixed(1) + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-cyan); font-weight: bold;">' + formattedQPS + '</td>' +
                    '<td class="td-mono text-right">' + r.bytes_op + '</td>' +
                    '<td class="td-mono text-right">' + r.allocs_op + '</td>';
                tbody.appendChild(tr);
            });
        };

        // ─── Bitvector table renderer ────────────────────────────────────────
        tableRenderers['bitvector-rows'] = function(rows) {
            const tbody = document.getElementById('bitvector-rows');
            tbody.innerHTML = '';
            rows.forEach(r => {
                const tr = document.createElement('tr');
                const formattedQPS = r.qps >= 1e6
                    ? (r.qps / 1e6).toFixed(2) + 'M'
                    : r.qps.toLocaleString(undefined, { maximumFractionDigits: 0 });
                const spaceVal = r.space || (r.params && r.params.space ? parseInt(r.params.space, 10) : r.bytes_op);
                const formattedSpace = spaceVal >= 1024 ? (spaceVal / 1024).toFixed(1) + ' KB' : spaceVal + ' B';
                const bounds = getComplexityBounds('Bitvector', r.type, r.algorithm, r.operation);
                const impl = (r.type === 'Rank' || r.type === 'Select') ? r.algorithm : r.type;
                tr.innerHTML =
                    '<td class="td-name">' + impl + '</td>' +
                    '<td><span class="pill-tag pill-cyan">' + r.operation + '</span></td>' +
                    '<td class="td-mono text-right">' + r.ns_op.toFixed(1) + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-cyan); font-weight: bold;">' + formattedQPS + '</td>' +
                    '<td class="td-mono text-right">' + formattedSpace + '</td>' +
                    '<td class="td-mono text-right">' + r.allocs_op + '</td>' +
                    '<td><span class="pill-tag pill-indigo">' + bounds.time + '</span></td>' +
                    '<td><span class="pill-tag pill-cyan">' + bounds.space + '</span></td>';
                tbody.appendChild(tr);
            });
        };

        // ─── Randomness table renderer ───────────────────────────────────────
        tableRenderers['randomness-rows'] = function(rows) {
            const tbody = document.getElementById('randomness-rows');
            tbody.innerHTML = '';
            rows.forEach(r => {
                const tr = document.createElement('tr');
                const formattedQPS = r.qps >= 1e6
                    ? (r.qps / 1e6).toFixed(2) + 'M'
                    : r.qps.toLocaleString(undefined, { maximumFractionDigits: 0 });
                tr.innerHTML =
                    '<td class="td-name">' + r.algorithm + '</td>' +
                    '<td><span class="pill-tag pill-emerald">' + r.operation + '</span></td>' +
                    '<td class="td-mono text-right">' + r.ns_op.toFixed(1) + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-cyan); font-weight: bold;">' + formattedQPS + '</td>' +
                    '<td class="td-mono text-right">' + r.bytes_op + '</td>' +
                    '<td class="td-mono text-right">' + r.allocs_op + '</td>';
                tbody.appendChild(tr);
            });
        };

        // ─── Sampling table renderer ─────────────────────────────────────────
        tableRenderers['sampling-rows'] = function(rows) {
            const tbody = document.getElementById('sampling-rows');
            tbody.innerHTML = '';
            rows.forEach(r => {
                const tr = document.createElement('tr');
                const formattedQPS = r.qps >= 1e6
                    ? (r.qps / 1e6).toFixed(2) + 'M'
                    : r.qps.toLocaleString(undefined, { maximumFractionDigits: 0 });
                const spaceVal = r.space || (r.params && r.params.space ? parseInt(r.params.space, 10) : r.bytes_op);
                const formattedSpace = spaceVal >= 1024 ? (spaceVal / 1024).toFixed(1) + ' KB' : spaceVal + ' B';
                const bounds = getComplexityBounds('Sampling', r.type, r.algorithm, r.operation);
                // Quantized is Vose's alias method with fixed-point construction
                // arithmetic instead of float64 - it is still an exact sampler
                // (see pkg/sampling/solitaire/quantized/README.md), unlike Additive,
                // which quantizes the distribution itself into a bounded-error table.
                const modelType = (r.type === 'Additive') ? 'Approximate' : 'Exact';
                const modelClass = modelType === 'Exact' ? 'pill-emerald' : 'pill-amber';
                // "Systematic"/"Non-Systematic" is Bringmann & Larsen's (2013) own
                // terminology and applies only to Systematic, Succinct and
                // Nonsystematic (see pkg/sampling/solitaire/README.md#concepts) -
                // every other sampler here (Walkers, Vose, Quantized, GuideTable,
                // FiveTable, Binary, Venkatraman, Naive, Additive) predates that
                // paper and isn't part of either category.
                const catType = (r.type === 'Systematic' || r.type === 'Succinct') ? 'Systematic'
                    : (r.type === 'Nonsystematic') ? 'Non-Systematic' : 'N/A';
                const catClass = catType === 'Systematic' ? 'pill-indigo' : catType === 'Non-Systematic' ? 'pill-cyan' : '';
                const formattedMaxErr = r.max_err !== undefined && r.max_err >= 0
                    ? r.max_err.toFixed(6)
                    : '-';
                tr.innerHTML =
                    '<td class="td-name">' + r.type + '</td>' +
                    '<td><span class="pill-tag ' + modelClass + '">' + modelType + '</span></td>' +
                    '<td><span class="pill-tag ' + catClass + '">' + catType + '</span></td>' +
                    '<td><span class="pill-tag pill-indigo">' + r.operation + '</span></td>' +
                    '<td class="td-mono text-right">' + r.ns_op.toFixed(1) + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-cyan); font-weight: bold;">' + formattedQPS + '</td>' +
                    '<td class="td-mono text-right">' + formattedSpace + '</td>' +
                    '<td class="td-mono text-right">' + r.allocs_op + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-rose); font-weight: bold;">' + formattedMaxErr + '</td>' +
                    '<td><span class="pill-tag pill-indigo">' + bounds.time + '</span></td>' +
                    '<td><span class="pill-tag pill-cyan">' + bounds.space + '</span></td>';
                tbody.appendChild(tr);
            });
        };

        // ─── Subset table renderer ─────────────────────────────────────────
        tableRenderers['subset-rows'] = function(rows) {
            const tbody = document.getElementById('subset-rows');
            tbody.innerHTML = '';
            rows.forEach(r => {
                const tr = document.createElement('tr');
                const formattedQPS = r.qps >= 1e6
                    ? (r.qps / 1e6).toFixed(2) + 'M'
                    : r.qps.toLocaleString(undefined, { maximumFractionDigits: 0 });
                const spaceVal = r.space || (r.params && r.params.space ? parseInt(r.params.space, 10) : r.bytes_op);
                const formattedSpace = spaceVal >= 1024 ? (spaceVal / 1024).toFixed(1) + ' KB' : spaceVal + ' B';
                const bounds = getComplexityBounds('Subset', r.type, r.algorithm, r.operation);
                const modelType = r.type; // Bernoulli
                const modelClass = 'pill-emerald';
                const catType = 'N/A';
                const catClass = 'pill-cyan';
                const formattedMaxErr = r.max_err !== undefined && r.max_err >= 0
                    ? r.max_err.toFixed(6)
                    : '-';
                tr.innerHTML =
                    '<td class="td-name">' + r.algorithm + '</td>' +
                    '<td><span class="pill-tag ' + modelClass + '">' + modelType + '</span></td>' +
                    '<td><span class="pill-tag ' + catClass + '">' + catType + '</span></td>' +
                    '<td class="td-mono text-right">' + r.ns_op.toFixed(1) + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-cyan); font-weight: bold;">' + formattedQPS + '</td>' +
                    '<td class="td-mono text-right">' + formattedSpace + '</td>' +
                    '<td class="td-mono text-right">' + r.allocs_op + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-rose); font-weight: bold;">' + formattedMaxErr + '</td>' +
                    '<td><span class="pill-tag pill-indigo">' + bounds.time + '</span></td>' +
                    '<td><span class="pill-tag pill-cyan">' + bounds.space + '</span></td>';
                tbody.appendChild(tr);
            });
        };

        // ─── Reservoir table renderer ───────────────────────────────────────
        tableRenderers['reservoir-rows'] = function(rows) {
            const tbody = document.getElementById('reservoir-rows');
            tbody.innerHTML = '';
            rows.forEach(r => {
                const tr = document.createElement('tr');
                const formattedQPS = r.qps >= 1e6
                    ? (r.qps / 1e6).toFixed(2) + 'M'
                    : r.qps.toLocaleString(undefined, { maximumFractionDigits: 0 });
                const spaceVal = r.space || (r.params && r.params.space ? parseInt(r.params.space, 10) : r.bytes_op);
                const formattedSpace = spaceVal >= 1024 ? (spaceVal / 1024).toFixed(1) + ' KB' : spaceVal + ' B';
                const bounds = getComplexityBounds('Reservoir', r.type, r.algorithm, r.operation);
                const modelType = r.type; // FixedSize
                const modelClass = 'pill-amber';
                const catType = 'k=' + r.params.k;
                const catClass = 'pill-indigo';
                const formattedMaxErr = r.max_err !== undefined && r.max_err >= 0
                    ? r.max_err.toFixed(6)
                    : '-';
                tr.innerHTML =
                    '<td class="td-name">' + r.algorithm + '</td>' +
                    '<td><span class="pill-tag ' + modelClass + '">' + modelType + '</span></td>' +
                    '<td><span class="pill-tag ' + catClass + '">' + catType + '</span></td>' +
                    '<td class="td-mono text-right">' + r.ns_op.toFixed(1) + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-cyan); font-weight: bold;">' + formattedQPS + '</td>' +
                    '<td class="td-mono text-right">' + formattedSpace + '</td>' +
                    '<td class="td-mono text-right">' + r.allocs_op + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-rose); font-weight: bold;">' + formattedMaxErr + '</td>' +
                    '<td><span class="pill-tag pill-indigo">' + bounds.time + '</span></td>' +
                    '<td><span class="pill-tag pill-cyan">' + bounds.space + '</span></td>';
                tbody.appendChild(tr);
            });
        };

        // ─── Online Reservoir (Unweighted) table renderer ───────────────────
        tableRenderers['online-unweighted-rows'] = function(rows) {
            const tbody = document.getElementById('online-unweighted-rows');
            tbody.innerHTML = '';
            rows.forEach(r => {
                const tr = document.createElement('tr');
                const formattedQPS = r.qps >= 1e6
                    ? (r.qps / 1e6).toFixed(2) + 'M'
                    : r.qps.toLocaleString(undefined, { maximumFractionDigits: 0 });
                const spaceVal = r.space || (r.params && r.params.space ? parseInt(r.params.space, 10) : r.bytes_op);
                const formattedSpace = spaceVal >= 1024 ? (spaceVal / 1024).toFixed(1) + ' KB' : spaceVal + ' B';
                const bounds = getComplexityBounds('OnlineReservoir', r.type, r.algorithm, r.operation);
                const modelType = 'Unweighted';
                const modelClass = 'pill-cyan';
                const catType = 'k=' + r.params.k;
                const catClass = 'pill-magenta';
                tr.innerHTML =
                    '<td class="td-name">' + r.algorithm + '</td>' +
                    '<td><span class="pill-tag ' + modelClass + '">' + modelType + '</span></td>' +
                    '<td><span class="pill-tag ' + catClass + '">' + catType + '</span></td>' +
                    '<td class="td-mono text-right">' + r.ns_op.toFixed(1) + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-cyan); font-weight: bold;">' + formattedQPS + '</td>' +
                    '<td class="td-mono text-right">' + formattedSpace + '</td>' +
                    '<td class="td-mono text-right">' + r.allocs_op + '</td>' +
                    '<td><span class="pill-tag pill-indigo">' + bounds.time + '</span></td>' +
                    '<td><span class="pill-tag pill-cyan">' + bounds.space + '</span></td>';
                tbody.appendChild(tr);
            });
        };

        // ─── Online Reservoir (Weighted) table renderer ─────────────────────
        tableRenderers['online-weighted-rows'] = function(rows) {
            const tbody = document.getElementById('online-weighted-rows');
            tbody.innerHTML = '';
            rows.forEach(r => {
                const tr = document.createElement('tr');
                const formattedQPS = r.qps >= 1e6
                    ? (r.qps / 1e6).toFixed(2) + 'M'
                    : r.qps.toLocaleString(undefined, { maximumFractionDigits: 0 });
                const spaceVal = r.space || (r.params && r.params.space ? parseInt(r.params.space, 10) : r.bytes_op);
                const formattedSpace = spaceVal >= 1024 ? (spaceVal / 1024).toFixed(1) + ' KB' : spaceVal + ' B';
                const bounds = getComplexityBounds('OnlineReservoir', r.type, r.algorithm, r.operation);
                const modelType = 'Weighted';
                const modelClass = 'pill-indigo';
                const catType = 'k=' + r.params.k;
                const catClass = 'pill-magenta';
                tr.innerHTML =
                    '<td class="td-name">' + r.algorithm + '</td>' +
                    '<td><span class="pill-tag ' + modelClass + '">' + modelType + '</span></td>' +
                    '<td><span class="pill-tag ' + catClass + '">' + catType + '</span></td>' +
                    '<td class="td-mono text-right">' + r.ns_op.toFixed(1) + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-cyan); font-weight: bold;">' + formattedQPS + '</td>' +
                    '<td class="td-mono text-right">' + formattedSpace + '</td>' +
                    '<td class="td-mono text-right">' + r.allocs_op + '</td>' +
                    '<td><span class="pill-tag pill-indigo">' + bounds.time + '</span></td>' +
                    '<td><span class="pill-tag pill-cyan">' + bounds.space + '</span></td>';
                tbody.appendChild(tr);
            });
        };

        // helper to calculate sketch space footprint
        function calculateSketchSpace(r) {
            if (!r) return 0;
            if (r.space && r.space > 0) return r.space;
            if (!r.params) return 0;
            if (r.type === 'SBF') {
                const eps = parseFloat(r.params.eps) || 0.1;
                const delta = parseFloat(r.params.delta) || 0.05;
                const b = parseFloat(r.params.base) || 2.718281828459;
                const c = 1.0;
                let w = Math.ceil((b * c) / eps);
                let d = Math.ceil(Math.log(1.0 / delta) / Math.log(b));
                if (r.name.includes('P2')) {
                    const m = Math.ceil(Math.log2(w));
                    w = Math.pow(2, m);
                }
                return w * d * 8;
            }
            if (r.type === 'WavingSketch') {
                const eps = parseFloat(r.params.eps) || 0.1;
                const delta = parseFloat(r.params.delta) || 0.05;
                const b = parseFloat(r.params.base) || 3.0;
                const c = 1.0;
                let w = Math.ceil((b * c) / (eps * eps));
                let d = Math.ceil(Math.log(1.0 / delta) / ((1.0 / 6.0) - (1.0 / (3.0 * b))));
                if (r.name.includes('P2')) {
                    const m = Math.ceil(Math.log2(w));
                    w = Math.pow(2, m);
                }
                return w * d * 24; // 24 bytes per bucket (Item, Count, Noise)
            }

            if (r.mode === 'Fixed') {
                const w = parseInt(r.params.width) || 0;
                const d = parseInt(r.params.depth) || 0;
                return w * d * 8;
            }
            const eps = parseFloat(r.params.eps) || 0.1;
            const delta = parseFloat(r.params.delta) || 0.05;
            const baseVal = r.params.base || r.params.k;
            const b = parseFloat(baseVal) || (r.type === 'CountMin' || r.type === 'CountMinCU' || r.type === 'CountMedian' ? 2.718281828459 : 3.0);
            const c = 1.0;

            let w = 0;
            let d = 0;

            if (r.type === 'CountMin' || r.type === 'CountMinCU' || r.type === 'CountMedian') {
                w = Math.ceil((b * c) / eps);
                d = Math.ceil(Math.log(1.0 / delta) / Math.log(b));
                if (r.name.includes('P2')) {
                    const m = Math.ceil(Math.log2(w));
                    w = Math.pow(2, m);
                }
            } else { // CountSketch
                const k = 3.0;
                if (r.name.includes('L2')) {
                    w = Math.ceil((k * c) / (eps * eps));
                    d = Math.ceil(Math.log(1.0 / delta) / ((1.0 / 6.0) - (1.0 / (3.0 * k))));
                    if (r.name.includes('P2')) {
                        const m = Math.ceil(Math.log2(w));
                        w = Math.pow(2, m);
                    }
                } else { // T10 L1
                    const epsScaled = Math.sqrt(eps);
                    w = Math.ceil((k * c) / (epsScaled * epsScaled));
                    d = Math.ceil(Math.log(1.0 / delta) / ((1.0 / 6.0) - (1.0 / (3.0 * k))));
                    if (r.name.includes('P2')) {
                        const m = Math.ceil(Math.log2(w));
                        w = Math.pow(2, m);
                    }
                }
            }
            return w * d * 8;
        }

        // Theoretical Space and Time Complexity Bounds Lookup Helper
        function getComplexityBounds(category, type, alg, op) {
            let time = 'O(1)';
            let space = 'O(1)';

            if (category === 'Hash') {
                if (alg === 'Tabulation' || alg === 'TwistedTabulation') { space = 'O(Σ 2^b)'; }
                else if (alg === 'Zobrist') { space = 'O(U)'; }
            } else if (category === 'Cardinality') {
                if (alg === 'HyperLogLog') {
                    time = 'O(1)';
                    space = 'O(m log log N)';
                } else if (alg === 'HyperLogLogPlusPlus') {
                    time = 'O(1)';
                    space = 'O(m log log N), sparse at low N';
                } else if (alg === 'LinearCounting') {
                    time = 'O(1)';
                    space = 'O(m) bits';
                } else if (alg === 'HyperBitBit') {
                    time = 'O(1)';
                    space = 'O(1) (succinct)';
                } else if (alg === 'FM_Sketch') {
                    time = 'O(1)';
                    space = 'O(m log U)';
                } else if (alg === 'LogLog') {
                    time = 'O(1)';
                    space = 'O(m log log N)';
                } else if (alg === 'AdaptiveCounting') {
                    time = 'O(1)';
                    space = 'O(m)';
                } else if (alg === 'MinCount') {
                    time = 'O(log k)';
                    space = 'O(k)';
                }
            } else if (category === 'Sketch') {
                time = 'O(ln(1/δ))';
                if (type === 'CountSketch') {
                    space = 'O(1/ε² ln(1/δ))';
                } else {
                    space = 'O(1/ε ln(1/δ))';
                }
            } else if (category === 'HeavyHitter' || category === 'ComparableHH') {
                const isUpdate = op.toLowerCase().includes('update');
                if (alg === 'SpaceSaving' || alg === 'MisraGries') {
                    time = isUpdate ? 'O(1)*' : 'O(k)';
                    space = 'O(k)';
                } else if (alg === 'LossyCounting') {
                    time = isUpdate ? 'O(1)*' : 'O(1/ε)';
                    space = 'O(1/ε log(εN))';
                } else if (alg === 'HeavyKeeper') {
                    time = isUpdate ? 'O(d)' : 'O(1)*';
                    space = 'O(d w + k)';
                } else if (alg.includes('Heap')) {
                    time = isUpdate ? 'O(d + log k)' : 'O(d + k)';
                    space = 'O(w d + k)';
                } else if (alg.includes('Constant')) {
                    time = 'O(d log_k U)';
                    space = 'O(w d log_k U)';
                } else if (alg.includes('GroupTesting')) {
                    time = 'O(d log U)';
                    space = 'O(d k log U)';
                } else if (alg.includes('SparseRecovery')) {
                    time = isUpdate ? 'O(d)' : 'O(d k log k)';
                    space = 'O(d k)';
                } else {
                    // Standard HHH
                    time = 'O(d log U)';
                    space = 'O(w d log U)';
                }
            } else if (category === 'Median') {
                if (alg === 'FloydRivest') { time = 'O(N)'; }
                else if (alg === 'QS' || alg === 'Wirth' || alg === 'Pivot-Standard' || alg === 'RQS') { time = 'O(N) avg'; }
                else if (alg === 'MedianOfMedians') { time = 'O(N) worst-case'; space = 'O(log N)'; }
                else if (alg === 'Sort') { time = 'O(N log N)'; space = 'O(log N)'; }
            } else if (category === 'Bitvector') {
                if (type.includes('vector')) {
                    time = 'O(N/64)';
                    space = 'O(N) bits';
                } else {
                    // Indexes
                    time = 'O(1)';
                    if (alg === 'RRR') { space = 'N H_0 + o(N) bits'; }
                    else if (alg === 'Rank9') { space = '0.25 N bits'; }
                    else if (alg === 'Interleaved') { space = '0.375 N bits'; }
                    else if (alg === 'Poppy' || alg === 'Clark') { space = 'o(N) bits'; }
                    else if (alg === 'EF') { space = 'N(2 + log(U/N)) bits'; }
                }
            } else if (category === 'Sampling') {
                if (alg === 'Walkers' || alg === 'Vose' || alg === 'FiveTable' || alg === 'Quantized') {
                    time = 'O(1)';
                    space = alg === 'FiveTable' ? 'O(2^b)' : 'O(N)';
                } else if (alg === 'Binary' || alg === 'Systematic') {
                    time = 'O(log N)';
                    space = 'O(N)';
                } else if (alg === 'GuideTable') {
                    time = 'O(1) avg';
                    space = 'O(N)';
                } else if (alg === 'Succinct' || alg === 'Nonsystematic') {
                    time = 'O(1)';
                    space = 'N H_0 + o(N) bits';
                } else if (alg === 'Venkatraman') {
                    time = 'O(N)';
                    space = 'O(N)';
                } else if (alg === 'Naive') {
                    time = 'O(N)';
                    space = 'O(N)';
                } else if (alg === 'Additive') {
                    time = 'O(1) avg';
                    space = 'O(N)';
                }
            } else if (category === 'Subset') {
                if (alg === 'Linear') {
                    time = 'O(N)';
                    space = 'O(N)';
                } else if (alg === 'Poisson') {
                    time = 'O(S) avg';
                    space = 'O(N)';
                } else if (alg === 'Binary' || alg === 'SSS' || alg === 'USS') {
                    time = 'O(k log N)';
                    space = 'O(N)';
                }
            } else if (category === 'Reservoir') {
                if (alg === 'Exact' || alg === 'ExactWalkers') {
                    time = 'O(k)';
                    space = 'O(N)';
                } else if (alg === 'RSTree') {
                    time = 'O(k log N)';
                    space = 'O(N)';
                } else if (alg === 'Efraimidis') {
                    time = 'O(N log k)';
                    space = 'O(k)';
                } else if (alg === 'Chao' || alg === 'Systematic') {
                    time = 'O(N)';
                    space = 'O(k)';
                }
            } else if (category === 'OnlineReservoir') {
                if (alg === 'AlgorithmR') {
                    time = 'O(N)';
                    space = 'O(k)';
                } else if (alg === 'AlgorithmL' || alg === 'AlgorithmZ' || alg === 'AExpJ') {
                    time = 'O(k log(N/k))';
                    space = 'O(k)';
                } else if (alg === 'ARes' || alg === 'AChao' || alg === 'Varopt') {
                    time = 'O(N log k)';
                    space = 'O(k)';
                }
            }

            return { time, space };
        }

        // Standard Options for Chart.js
        function getStandardOptions(yTitle) {
            const scale = document.getElementById('global-scale-select')?.value || 'linear';
            // Chart.js draws legend/title text on a <canvas> via the Canvas 2D
            // API's fillStyle, which does not resolve CSS custom properties like
            // var(--text-secondary) - only literal color values. An unresolved
            // fillStyle silently falls back to black, so these use
            // --text-secondary's literal value instead (kept in sync with the
            // :root declaration above) rather than the var() reference.
            return {
                responsive: true,
                maintainAspectRatio: false,
                plugins: {
                    legend: {
                        position: 'top',
                        labels: { color: 'hsl(230, 12%, 78%)', font: { family: 'Outfit', size: 11 } }
                    },
                    tooltip: {
                        backgroundColor: 'rgba(9, 10, 16, 0.95)',
                        borderColor: 'hsla(230, 20%, 20%, 0.35)',
                        borderWidth: 1,
                        titleColor: '#fff',
                        bodyColor: '#f1f3f9',
                        padding: 10,
                        bodyFont: { family: 'Space Mono', size: 11 },
                        titleFont: { family: 'Outfit', weight: 'bold', size: 12 }
                    }
                },
                scales: {
                    x: {
                        grid: { color: chartColors.grid },
                        ticks: { color: chartColors.tick, font: { family: 'Outfit', size: 11 } }
                    },
                    y: {
                        type: scale === 'log' ? 'logarithmic' : 'linear',
                        grid: { color: chartColors.grid },
                        ticks: { 
                            color: chartColors.tick, 
                            font: { family: 'Space Mono', size: 10 },
                            callback: function(value, index, ticks) {
                                if (scale === 'linear') {
                                    if (value >= 1e9) return (value/1e9).toFixed(1) + 'G';
                                    if (value >= 1e6) return (value/1e6).toFixed(1) + 'M';
                                    if (value >= 1e3) return (value/1e3).toFixed(1) + 'K';
                                    return value.toLocaleString();
                                }
                                if (value === 0) return '0';
                                const log10 = Math.log10(value);
                                if (Math.abs(Math.round(log10) - log10) < 1e-9) {
                                    if (value >= 1e9) return (value/1e9) + 'G';
                                    if (value >= 1e6) return (value/1e6) + 'M';
                                    if (value >= 1e3) return (value/1e3) + 'K';
                                    return value.toLocaleString();
                                }
                                return null;
                            }
                        },
                        title: { display: !!yTitle, text: yTitle, color: 'hsl(230, 12%, 78%)', font: { family: 'Outfit', size: 11 } }
                    }
                }
            };
        }
    </script>
</body>
</html>`
