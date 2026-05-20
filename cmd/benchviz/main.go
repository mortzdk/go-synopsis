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

	// Parsed fields for filtering and graphing
	Category  string  `json:"category"`  // "Sketch", "Hash", "Collection", "Median", "Other"
	Type      string  `json:"type"`      // e.g., "CountMin", "CountMedian", "List", "Queue", "Median"
	Algorithm string  `json:"algorithm"` // e.g., "CW1Uni", "CLHASH", "Zobrist", "Wirth", "QS"
	Operation string  `json:"operation"` // e.g., "Update", "Query", "Hash", "Sign", "Gen", "PushBack"
	Mode      string  `json:"mode"`      // "Fixed", "Dynamic", "Standard"
	QPS       float64 `json:"qps"`       // Throughput: operations per second (1,000,000,000 / NsOp)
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
	flag.Parse()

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
		fmt.Println("Running benchmark suite live using 'go test -benchmem -bench . ./...'...")
		rawLines, err = runLiveBenchmarks()
		if err != nil {
			fmt.Printf("Error running benchmarks: %v\n", err)
			fmt.Println("Attempting to continue parsing what was collected...")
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

func runLiveBenchmarks() ([]string, error) {
	cmd := exec.Command("go", "test", "-benchmem", "-run=^$", "-bench=.", "./...")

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
	// Example: BenchmarkCountMedianSketchUpdateCW1Uni-8      535099      2205 ns/op      16 B/op      1 allocs/op
	benchRe := regexp.MustCompile(`^(Benchmark[A-Za-z0-9_/-]+)\s+(\d+)\s+([\d.]+)\s+ns/op(?:\s+(\d+)\s+B/op\s+(\d+)\s+allocs/op)?`)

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
			if m[4] != "" {
				bytesOp, _ = strconv.ParseUint(m[4], 10, 64)
			}
			if m[5] != "" {
				allocsOp, _ = strconv.ParseUint(m[5], 10, 64)
			}

			qps := 0.0
			if nsOp > 0 {
				qps = 1000000000.0 / nsOp
			}

			res := BenchmarkResult{
				Name:       name,
				Iterations: iterations,
				NsOp:       nsOp,
				BytesOp:    bytesOp,
				AllocsOp:   allocsOp,
				QPS:        qps,
			}

			// Parse metadata from benchmark name
			parseBenchmarkMetadata(&res)
			results = append(results, res)
		}
	}

	return results
}

func parseBenchmarkMetadata(res *BenchmarkResult) {
	cleanName := res.Name
	// Strip "Benchmark" prefix
	cleanName = strings.TrimPrefix(cleanName, "Benchmark")

	// Strip CPU suffix (e.g. "-8")
	if idx := strings.Index(cleanName, "-"); idx != -1 {
		cleanName = cleanName[:idx]
	}

	res.Mode = "Standard"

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
		if strings.HasPrefix(cleanName, "HierarchicalConstantMin") {
			res.Type = "HierarchicalConstantMin"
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

	} else if strings.HasPrefix(cleanName, "Median") {
		res.Category = "Median"
		res.Type = "Median"
		res.Operation = "Find"

		// Median algorithms: MedianSmall, MedianWirthSmall, MedianQSSmall, MedianSortSmall, MedianRQSSmall, MedianFloydRivestSmall
		// Let's strip Median prefix and Small/Large suffix
		alg := strings.TrimPrefix(cleanName, "Median")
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
    <title>Synopsis Quantum Performance Analytics</title>
    <!-- Premium Google Fonts Pairing -->
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Outfit:wght@300;400;600;800&family=Space+Mono:ital,wght@0,400;0,700;1,400&display=swap" rel="stylesheet">
    <!-- Chart.js -->
    <script src="https://cdn.jsdelivr.net/npm/chart.js"></script>
    <style>
        :root {
            --bg-deep: hsl(230, 25%, 7%);
            --bg-card: hsla(230, 20%, 12%, 0.65);
            --bg-card-hover: hsla(230, 20%, 16%, 0.85);
            --border-glow: hsla(230, 20%, 22%, 0.45);
            --border-glow-active: hsla(180, 100%, 50%, 0.4);
            --text-primary: hsl(230, 100%, 98%);
            --text-secondary: hsl(230, 10%, 75%);
            --text-muted: hsl(230, 10%, 50%);
            --accent-cyan: hsl(180, 100%, 50%);
            --accent-emerald: hsl(150, 100%, 50%);
            --accent-magenta: hsl(330, 100%, 50%);
            --accent-amber: hsl(40, 100%, 50%);
            --accent-indigo: hsl(250, 100%, 65%);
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
            overflow-x: hidden;
            line-height: 1.6;
            background-image:
                radial-gradient(at 0% 0%, hsla(243, 75%, 15%, 0.4) 0px, transparent 50%),
                radial-gradient(at 100% 0%, hsla(180, 75%, 15%, 0.3) 0px, transparent 50%),
                radial-gradient(at 50% 100%, hsla(320, 75%, 15%, 0.3) 0px, transparent 50%),
                linear-gradient(rgba(255, 255, 255, 0.007) 1px, transparent 1px),
                linear-gradient(90deg, rgba(255, 255, 255, 0.007) 1px, transparent 1px);
            background-size: 100% 100%, 100% 100%, 100% 100%, 30px 30px, 30px 30px;
        }

        /* Custom Scrollbar */
        ::-webkit-scrollbar {
            width: 10px;
            height: 10px;
        }
        ::-webkit-scrollbar-track {
            background: var(--bg-deep);
        }
        ::-webkit-scrollbar-thumb {
            background: hsla(180, 100%, 50%, 0.2);
            border-radius: 5px;
            border: 2px solid var(--bg-deep);
        }
        ::-webkit-scrollbar-thumb:hover {
            background: var(--accent-cyan);
        }

        /* Layout & Wrapper */
        .container {
            max-width: 1400px;
            margin: 0 auto;
            padding: 2.5rem 1.5rem;
        }

        /* Animations */
        @keyframes fadeIn {
            from { opacity: 0; }
            to { opacity: 1; }
        }
        @keyframes slideUp {
            from { opacity: 0; transform: translateY(20px); }
            to { opacity: 1; transform: translateY(0); }
        }
        @keyframes borderPulse {
            0%, 100% { border-color: var(--border-glow); }
            50% { border-color: hsla(180, 100%, 50%, 0.25); }
        }

        .animate-fade {
            animation: fadeIn 0.8s ease-out forwards;
        }
        .animate-slide {
            animation: slideUp 0.6s cubic-bezier(0.16, 1, 0.3, 1) forwards;
            opacity: 0;
        }
        .stagger-1 { animation-delay: 0.1s; }
        .stagger-2 { animation-delay: 0.2s; }
        .stagger-3 { animation-delay: 0.3s; }
        .stagger-4 { animation-delay: 0.4s; }

        /* Premium Header Styling */
        header {
            margin-bottom: 3rem;
            border-bottom: 1px solid var(--border-glow);
            padding-bottom: 2rem;
            position: relative;
        }
        .logo-area {
            display: flex;
            align-items: center;
            justify-content: space-between;
            flex-wrap: wrap;
            gap: 1.5rem;
        }
        .brand {
            display: flex;
            flex-direction: column;
        }
        .brand-pill {
            background: linear-gradient(90deg, var(--accent-indigo), var(--accent-cyan));
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            font-size: 0.75rem;
            font-weight: 800;
            text-transform: uppercase;
            letter-spacing: 0.2em;
            margin-bottom: 0.5rem;
        }
        h1 {
            font-size: 2.5rem;
            font-weight: 800;
            letter-spacing: -0.03em;
            background: linear-gradient(135deg, var(--text-primary) 30%, hsl(230, 20%, 75%));
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
        }
        .sys-specs {
            display: flex;
            gap: 1.5rem;
            flex-wrap: wrap;
        }
        .spec-item {
            background: var(--bg-card);
            border: 1px solid var(--border-glow);
            border-radius: 8px;
            padding: 0.5rem 1rem;
            font-family: 'Space Mono', monospace;
            font-size: 0.8rem;
            display: flex;
            align-items: center;
            gap: 0.5rem;
            box-shadow: 0 4px 12px rgba(0,0,0,0.15);
        }
        .spec-label {
            color: var(--text-muted);
            text-transform: uppercase;
            font-size: 0.7rem;
            letter-spacing: 0.05em;
        }
        .spec-value {
            color: var(--accent-cyan);
            font-weight: bold;
        }

        /* Summary Dashboard Grid */
        .summary-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
            gap: 1.5rem;
            margin-bottom: 3rem;
        }
        .card {
            background: var(--bg-card);
            backdrop-filter: blur(12px);
            border: 1px solid var(--border-glow);
            border-radius: 16px;
            padding: 1.75rem;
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
            transform: translateY(-5px);
            background: var(--bg-card-hover);
            border-color: hsla(230, 20%, 32%, 0.6);
            box-shadow: 0 12px 40px 0 rgba(0, 0, 0, 0.45);
        }
        .card:hover.card-cyan { border-color: hsla(180, 100%, 50%, 0.2); }
        .card:hover.card-emerald { border-color: hsla(150, 100%, 50%, 0.2); }
        .card:hover.card-magenta { border-color: hsla(330, 100%, 50%, 0.2); }
        .card:hover.card-amber { border-color: hsla(40, 100%, 50%, 0.2); }

        .card-title {
            font-size: 0.85rem;
            text-transform: uppercase;
            letter-spacing: 0.1em;
            color: var(--text-secondary);
            margin-bottom: 1rem;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .card-metric {
            font-family: 'Space Mono', monospace;
            font-size: 1.8rem;
            font-weight: 700;
            margin-bottom: 0.5rem;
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

        /* Main Grid: Charts & Analytics */
        .analytics-section {
            display: grid;
            grid-template-columns: 1fr;
            gap: 2rem;
            margin-bottom: 3rem;
        }
        @media(min-width: 1024px) {
            .analytics-section {
                grid-template-columns: 2fr 1fr;
            }
        }

        .chart-box {
            display: flex;
            flex-direction: column;
            height: 520px;
        }
        .chart-container {
            position: relative;
            flex-grow: 1;
            width: 100%;
            height: 100%;
        }
        .chart-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 1.5rem;
            flex-wrap: wrap;
            gap: 1rem;
        }
        .chart-title-area {
            display: flex;
            flex-direction: column;
        }
        .chart-title-area h2 {
            font-size: 1.3rem;
            font-weight: 700;
            letter-spacing: -0.01em;
        }
        .chart-subtitle {
            font-size: 0.8rem;
            color: var(--text-muted);
        }

        /* Custom Interactive Tabs */
        .tab-bar {
            display: flex;
            background: hsla(230, 20%, 8%, 0.6);
            border: 1px solid var(--border-glow);
            padding: 0.25rem;
            border-radius: 8px;
            gap: 0.25rem;
        }
        .tab-btn {
            background: transparent;
            border: none;
            color: var(--text-secondary);
            padding: 0.4rem 1rem;
            border-radius: 6px;
            font-size: 0.8rem;
            font-weight: 600;
            cursor: pointer;
            transition: all 0.3s ease;
        }
        .tab-btn.active {
            background: var(--bg-deep);
            color: var(--accent-cyan);
            box-shadow: 0 4px 12px rgba(0,0,0,0.2), inset 0 0 8px rgba(0, 240, 255, 0.1);
            border: 1px solid hsla(180, 100%, 50%, 0.2);
        }

        /* Controls & Filter Bar */
        .controls-bar {
            background: var(--bg-card);
            border: 1px solid var(--border-glow);
            border-radius: 16px;
            padding: 1.5rem;
            display: flex;
            flex-wrap: wrap;
            gap: 1.5rem;
            margin-bottom: 2rem;
            align-items: center;
            justify-content: space-between;
            box-shadow: 0 8px 32px 0 rgba(0, 0, 0, 0.2);
        }
        .filters-group {
            display: flex;
            flex-wrap: wrap;
            gap: 0.75rem;
            align-items: center;
        }
        .filter-label {
            font-size: 0.8rem;
            text-transform: uppercase;
            letter-spacing: 0.05em;
            color: var(--text-muted);
            font-weight: 600;
        }
        .search-input {
            background: hsla(230, 20%, 8%, 0.8);
            border: 1px solid var(--border-glow);
            border-radius: 8px;
            color: var(--text-primary);
            padding: 0.5rem 1rem;
            font-family: 'Outfit', sans-serif;
            font-size: 0.9rem;
            min-width: 250px;
            transition: all 0.3s ease;
        }
        .search-input:focus {
            outline: none;
            border-color: var(--accent-cyan);
            box-shadow: 0 0 10px rgba(0, 240, 255, 0.15);
        }
        .select-input {
            background: hsla(230, 20%, 8%, 0.8);
            border: 1px solid var(--border-glow);
            border-radius: 8px;
            color: var(--text-primary);
            padding: 0.5rem 1rem;
            font-family: 'Outfit', sans-serif;
            font-size: 0.9rem;
            cursor: pointer;
            transition: all 0.3s ease;
        }
        .select-input:focus {
            outline: none;
            border-color: var(--accent-cyan);
        }

        /* Beautiful Data Grid / Table */
        .table-card {
            padding: 0;
            overflow: hidden;
            margin-bottom: 3rem;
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
            background: hsla(230, 20%, 8%, 0.5);
            color: var(--text-secondary);
            font-size: 0.8rem;
            font-weight: 600;
            text-transform: uppercase;
            letter-spacing: 0.05em;
            padding: 1rem 1.5rem;
            border-bottom: 1px solid var(--border-glow);
            cursor: pointer;
            user-select: none;
            transition: background 0.3s ease;
        }
        th:hover {
            background: hsla(230, 20%, 6%, 0.7);
            color: var(--text-primary);
        }
        th.sort-active {
            color: var(--accent-cyan);
        }
        td {
            padding: 1rem 1.5rem;
            border-bottom: 1px solid var(--border-glow);
            font-size: 0.9rem;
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
            font-size: 0.85rem;
        }
        .text-right {
            text-align: right;
        }

        /* Raw Terminal Output Section */
        .terminal-card {
            background: hsl(230, 25%, 4%);
            border: 1px solid var(--border-glow);
            border-radius: 16px;
            padding: 0;
            overflow: hidden;
        }
        .terminal-header {
            background: hsla(230, 20%, 8%, 0.9);
            border-bottom: 1px solid var(--border-glow);
            padding: 0.75rem 1.5rem;
            display: flex;
            align-items: center;
            justify-content: space-between;
        }
        .terminal-actions {
            display: flex;
            gap: 0.5rem;
        }
        .dot {
            width: 12px;
            height: 12px;
            border-radius: 50%;
            display: inline-block;
        }
        .dot-red { background: hsl(0, 100%, 60%); }
        .dot-yellow { background: hsl(45, 100%, 55%); }
        .dot-green { background: hsl(145, 100%, 50%); }
        .terminal-title {
            font-family: 'Space Mono', monospace;
            font-size: 0.75rem;
            color: var(--text-muted);
        }
        .terminal-collapse-btn {
            background: transparent;
            border: 1px solid var(--border-glow);
            border-radius: 4px;
            color: var(--text-secondary);
            font-size: 0.75rem;
            padding: 0.25rem 0.5rem;
            cursor: pointer;
            font-family: 'Space Mono', monospace;
            transition: all 0.3s ease;
        }
        .terminal-collapse-btn:hover {
            color: var(--accent-cyan);
            border-color: var(--accent-cyan);
        }
        .terminal-body {
            max-height: 400px;
            overflow-y: auto;
            padding: 1.5rem;
            font-family: 'Space Mono', monospace;
            font-size: 0.8rem;
            color: hsl(150, 100%, 75%);
            background-color: #05060b;
            position: relative;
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
    <div class="container animate-fade">
        <!-- Dashboard Header -->
        <header>
            <div class="logo-area">
                <div class="brand">
                    <span class="brand-pill">Synopsis Probabilistic Lab</span>
                    <h1>Quantum Performance Analytics</h1>
                </div>
                <div class="sys-specs">
                    <div class="spec-item">
                        <span class="spec-label">OS</span>
                        <span class="spec-value">{{.Suite.Goos}} ({{.Suite.Goarch}})</span>
                    </div>
                    <div class="spec-item">
                        <span class="spec-label">CPU</span>
                        <span class="spec-value" style="color: var(--accent-magenta);">{{.Suite.CPU}}</span>
                    </div>
                    <div class="spec-item">
                        <span class="spec-label">Captured</span>
                        <span class="spec-value" style="color: var(--accent-emerald);">{{.Suite.Date}}</span>
                    </div>
                </div>
            </div>
        </header>

        <!-- Summary Metrics -->
        <div class="summary-grid">
            <div class="card card-cyan animate-slide stagger-1" id="fastest-hash-card">
                <div class="card-title">
                    <span>Fastest Hash Engine</span>
                    <span class="pill-tag pill-cyan">uhash</span>
                </div>
                <div class="card-metric" id="fastest-hash-val">-</div>
                <div class="card-sub" id="fastest-hash-sub">Scanning benchmarks...</div>
            </div>
            
            <div class="card card-emerald animate-slide stagger-2" id="fastest-sketch-card">
                <div class="card-title">
                    <span>Peak Sketch Update</span>
                    <span class="pill-tag pill-emerald">hot path</span>
                </div>
                <div class="card-metric" id="fastest-sketch-val">-</div>
                <div class="card-sub" id="fastest-sketch-sub">Scanning benchmarks...</div>
            </div>

            <div class="card card-magenta animate-slide stagger-3" id="max-throughput-card">
                <div class="card-title">
                    <span>Highest Query Rate</span>
                    <span class="pill-tag pill-magenta">latency</span>
                </div>
                <div class="card-metric" id="max-throughput-val">-</div>
                <div class="card-sub" id="max-throughput-sub">Scanning benchmarks...</div>
            </div>

            <div class="card card-amber animate-slide stagger-4" id="alloc-efficiency-card">
                <div class="card-title">
                    <span>Zero Allocation Score</span>
                    <span class="pill-tag pill-amber">hot-path memory</span>
                </div>
                <div class="card-metric" id="alloc-efficiency-val">-</div>
                <div class="card-sub" id="alloc-efficiency-sub">Allocation optimization check</div>
            </div>
        </div>

        <!-- Main Charting Area -->
        <div class="analytics-section">
            <div class="card chart-box animate-slide stagger-2">
                <div class="chart-header">
                    <div class="chart-title-area">
                        <h2 id="main-chart-title">Universal Hash Throughput</h2>
                        <span class="chart-subtitle" id="main-chart-subtitle">Operations per second (higher is better)</span>
                    </div>
                    <div class="tab-bar">
                        <button class="tab-btn active" onclick="switchChartTab('hash')">Hash Engines</button>
                        <button class="tab-btn" onclick="switchChartTab('sketch-ops')">Sketches ns/op</button>
                        <button class="tab-btn" onclick="switchChartTab('sketch-fixed-dyn')">Fixed vs Dynamic</button>
                        <button class="tab-btn" onclick="switchChartTab('heavyhitters')">Heavy Hitters</button>
                        <button class="tab-btn" onclick="switchChartTab('medians')">Median Search</button>
                    </div>
                </div>
                <div class="chart-container">
                    <canvas id="mainChart"></canvas>
                </div>
            </div>

            <div class="card chart-box animate-slide stagger-3">
                <div class="chart-header">
                    <div class="chart-title-area">
                        <h2>Hot Path Allocations</h2>
                        <span class="chart-subtitle">Bytes and allocs per op</span>
                    </div>
                </div>
                <div class="chart-container">
                    <canvas id="sideChart"></canvas>
                </div>
            </div>
        </div>

        <!-- Controls Bar -->
        <div class="controls-bar animate-slide stagger-3">
            <div class="filters-group">
                <span class="filter-label">Filter Category:</span>
                <div class="tab-bar">
                    <button class="tab-btn active" onclick="setCategoryFilter('All', this)">All</button>
                    <button class="tab-btn" onclick="setCategoryFilter('Sketch', this)">Sketches</button>
                    <button class="tab-btn" onclick="setCategoryFilter('HeavyHitter', this)">HeavyHitters</button>
                    <button class="tab-btn" onclick="setCategoryFilter('Hash', this)">Hashes</button>
                    <button class="tab-btn" onclick="setCategoryFilter('Collection', this)">Collections</button>
                    <button class="tab-btn" onclick="setCategoryFilter('Median', this)">Medians</button>
                </div>
            </div>
            <div class="filters-group">
                <select id="modeFilter" class="select-input" onchange="applyFilters()">
                    <option value="All">All Modes</option>
                    <option value="Fixed">Fixed-Size Sketches</option>
                    <option value="Dynamic">Dynamic-Size Sketches</option>
                    <option value="Standard">Standard / Other</option>
                </select>
                <input type="text" id="searchInput" class="search-input" placeholder="Search benchmark names..." oninput="applyFilters()">
            </div>
        </div>

        <!-- Data Grid -->
        <div class="card table-card animate-slide stagger-4">
            <div class="table-scroll">
                <table>
                    <thead>
                        <tr>
                            <th onclick="handleSort('name')" id="th-name">Benchmark Name</th>
                            <th onclick="handleSort('iterations')" id="th-iterations" class="text-right">Iterations</th>
                            <th onclick="handleSort('ns_op')" id="th-ns_op" class="text-right">Speed (ns/op)</th>
                            <th onclick="handleSort('qps')" id="th-qps" class="text-right">Throughput (ops/sec)</th>
                            <th onclick="handleSort('bytes_op')" id="th-bytes_op" class="text-right">Bytes/Op</th>
                            <th onclick="handleSort('allocs_op')" id="th-allocs_op" class="text-right">Allocs/Op</th>
                        </tr>
                    </thead>
                    <tbody id="benchmark-rows">
                        <!-- Populated by JS -->
                    </tbody>
                </table>
            </div>
        </div>

        <!-- Raw Logs Terminal View -->
        <div class="card terminal-card animate-slide stagger-4">
            <div class="terminal-header">
                <div class="terminal-actions">
                    <span class="dot dot-red"></span>
                    <span class="dot dot-yellow"></span>
                    <span class="dot dot-green"></span>
                </div>
                <span class="terminal-title">synopsis_bench_stream.log</span>
                <button class="terminal-collapse-btn" onclick="toggleTerminal()">[Collapse / Expand]</button>
            </div>
            <div class="terminal-body" id="terminal-body">
                <pre>{{.Suite.RawOutput}}</pre>
            </div>
        </div>
    </div>

    <!-- Data Injection -->
    <script>
        const BENCHMARK_DATA = JSON.parse('{{.ResultsJSON}}');
        
        let filteredData = [...BENCHMARK_DATA];
        let currentCategory = 'All';
        let currentSortColumn = 'qps';
        let currentSortDirection = 'desc';
        let mainChartInstance = null;
        let sideChartInstance = null;

        // Custom HSL Colors mapping to JS variables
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
            grid: 'rgba(255, 255, 255, 0.035)',
            tick: '#8e96aa'
        };

        window.onload = function() {
            computeDashboardMetrics();
            applyFilters();
            renderMainChart('hash');
            renderSideChart();
        };

        function computeDashboardMetrics() {
            // 1. Fastest Hash Engine
            const hashes = BENCHMARK_DATA.filter(r => r.category === 'Hash' && r.operation === 'Hash');
            if (hashes.length > 0) {
                const fastest = hashes.reduce((min, cur) => cur.ns_op < min.ns_op ? cur : min, hashes[0]);
                document.getElementById('fastest-hash-val').innerText = (fastest.qps / 1e6).toFixed(1) + 'M';
                document.getElementById('fastest-hash-sub').innerText = fastest.algorithm + ' (' + fastest.ns_op.toFixed(1) + ' ns/op)';
            }

            // 2. Fastest Sketch Update
            const sketchUpdates = BENCHMARK_DATA.filter(r => r.category === 'Sketch' && r.operation === 'Update');
            if (sketchUpdates.length > 0) {
                const fastest = sketchUpdates.reduce((min, cur) => cur.ns_op < min.ns_op ? cur : min, sketchUpdates[0]);
                document.getElementById('fastest-sketch-val').innerText = (fastest.qps / 1e6).toFixed(2) + 'M';
                document.getElementById('fastest-sketch-sub').innerText = fastest.type + ' + ' + fastest.algorithm + ' (' + fastest.mode + ')';
            }

            // 3. Fastest Sketch Query
            const sketchQueries = BENCHMARK_DATA.filter(r => r.category === 'Sketch' && r.operation === 'Query');
            if (sketchQueries.length > 0) {
                const fastest = sketchQueries.reduce((min, cur) => cur.ns_op < min.ns_op ? cur : min, sketchQueries[0]);
                document.getElementById('max-throughput-val').innerText = (fastest.qps / 1e6).toFixed(2) + 'M';
                document.getElementById('max-throughput-sub').innerText = fastest.type + ' + ' + fastest.algorithm + ' (' + fastest.mode + ')';
            }

            // 4. Memory score (Zero Allocation Ratio)
            const sketchAndHashAll = BENCHMARK_DATA.filter(r => r.category === 'Sketch' || r.category === 'Hash');
            const zeroAllocList = sketchAndHashAll.filter(r => r.allocs_op === 0);
            const efficiency = sketchAndHashAll.length > 0 ? (zeroAllocList.length / sketchAndHashAll.length) * 100 : 100.0;
            document.getElementById('alloc-efficiency-val').innerText = efficiency.toFixed(0) + '%';
            document.getElementById('alloc-efficiency-sub').innerText = zeroAllocList.length + ' / ' + sketchAndHashAll.length + ' allocation-free paths';
        }

        function setCategoryFilter(category, btn) {
            currentCategory = category;
            
            // Toggle active class
            const btns = btn.parentNode.querySelectorAll('.tab-btn');
            btns.forEach(b => b.classList.remove('active'));
            btn.classList.add('active');

            applyFilters();
        }

        function applyFilters() {
            const searchVal = document.getElementById('searchInput').value.toLowerCase();
            const modeVal = document.getElementById('modeFilter').value;

            filteredData = BENCHMARK_DATA.filter(r => {
                const matchesSearch = r.name.toLowerCase().includes(searchVal) || 
                                     r.algorithm.toLowerCase().includes(searchVal) ||
                                     r.type.toLowerCase().includes(searchVal);
                
                const matchesCategory = currentCategory === 'All' || r.category === currentCategory;
                
                const matchesMode = modeVal === 'All' || r.mode === modeVal;

                return matchesSearch && matchesCategory && matchesMode;
            });

            sortData();
            renderTable();
        }

        function handleSort(column) {
            if (currentSortColumn === column) {
                currentSortDirection = currentSortDirection === 'asc' ? 'desc' : 'asc';
            } else {
                currentSortColumn = column;
                currentSortDirection = 'desc';
            }

            // Update UI th header active states
            const thIds = ['th-name', 'th-iterations', 'th-ns_op', 'th-qps', 'th-bytes_op', 'th-allocs_op'];
            thIds.forEach(id => {
                const el = document.getElementById(id);
                el.classList.remove('sort-active');
                if (el.innerText.includes(' ▲') || el.innerText.includes(' ▼')) {
                    el.innerText = el.innerText.replace(' ▲', '').replace(' ▼', '');
                }
            });

            const activeTh = document.getElementById('th-' + column);
            activeTh.classList.add('sort-active');
            activeTh.innerText += currentSortDirection === 'asc' ? ' ▲' : ' ▼';

            sortData();
            renderTable();
        }

        function sortData() {
            filteredData.sort((a, b) => {
                let valA = a[currentSortColumn];
                let valB = b[currentSortColumn];

                if (typeof valA === 'string') {
                    valA = valA.toLowerCase();
                    valB = valB.toLowerCase();
                }

                if (valA < valB) return currentSortDirection === 'asc' ? -1 : 1;
                if (valA > valB) return currentSortDirection === 'asc' ? 1 : -1;
                return 0;
            });
        }

        function renderTable() {
            const tbody = document.getElementById('benchmark-rows');
            tbody.innerHTML = '';

            filteredData.forEach(r => {
                const tr = document.createElement('tr');
                
                const formattedQPS = r.qps >= 1e6 
                    ? (r.qps / 1e6).toFixed(2) + 'M' 
                    : r.qps.toLocaleString(undefined, { maximumFractionDigits: 0 });

                tr.innerHTML = 
                    '<td class="td-name">' + r.name + '</td>' +
                    '<td class="td-mono text-right">' + r.iterations.toLocaleString() + '</td>' +
                    '<td class="td-mono text-right">' + r.ns_op.toFixed(2) + '</td>' +
                    '<td class="td-mono text-right" style="color: var(--accent-cyan); font-weight: bold;">' + formattedQPS + '</td>' +
                    '<td class="td-mono text-right" style="' + (r.bytes_op > 0 ? 'color: var(--accent-amber);' : 'color: var(--accent-emerald);') + '">' + r.bytes_op.toLocaleString() + '</td>' +
                    '<td class="td-mono text-right" style="' + (r.allocs_op > 0 ? 'color: var(--accent-amber);' : 'color: var(--accent-emerald);') + '">' + r.allocs_op.toLocaleString() + '</td>';
                
                tbody.appendChild(tr);
            });
        }

        function toggleTerminal() {
            const body = document.getElementById('terminal-body');
            if (body.style.display === 'none') {
                body.style.display = 'block';
            } else {
                body.style.display = 'none';
            }
        }

        function switchChartTab(tab) {
            // update tabs UI
            const header = document.querySelector('.chart-header');
            const btns = header.querySelectorAll('.tab-btn');
            btns.forEach(b => {
                if (b.innerText.toLowerCase().includes(tab.replace('sketch-', '').replace('-ops', '')) || 
                    (tab === 'hash' && b.innerText.toLowerCase().includes('hash')) ||
                    (tab === 'sketch-ops' && b.innerText.toLowerCase().includes('ns/op')) ||
                    (tab === 'sketch-fixed-dyn' && b.innerText.toLowerCase().includes('fixed'))) {
                    b.classList.add('active');
                } else {
                    b.classList.remove('active');
                }
            });

            renderMainChart(tab);
        }

        function renderMainChart(tab) {
            if (mainChartInstance) {
                mainChartInstance.destroy();
            }

            const ctx = document.getElementById('mainChart').getContext('2d');
            const chartTitle = document.getElementById('main-chart-title');
            const chartSubtitle = document.getElementById('main-chart-subtitle');

            let chartData = { labels: [], datasets: [] };
            let options = {
                responsive: true,
                maintainAspectRatio: false,
                plugins: {
                    legend: {
                        position: 'top',
                        labels: { color: 'var(--text-secondary)', font: { family: 'Outfit' } }
                    },
                    tooltip: {
                        backgroundColor: 'rgba(11, 13, 25, 0.95)',
                        titleColor: '#fff',
                        bodyColor: '#f1f3f9',
                        borderColor: 'var(--border-glow)',
                        borderWidth: 1,
                        padding: 12,
                        bodyFont: { family: 'Space Mono' },
                        titleFont: { family: 'Outfit', weight: 'bold' }
                    }
                },
                scales: {
                    x: {
                        grid: { color: chartColors.grid },
                        ticks: { color: chartColors.tick, font: { family: 'Outfit' } }
                    },
                    y: {
                        grid: { color: chartColors.grid },
                        ticks: { color: chartColors.tick, font: { family: 'Space Mono' } }
                    }
                }
            };

            if (tab === 'hash') {
                chartTitle.innerText = "Universal Hash Throughput";
                chartSubtitle.innerText = "Operations per second (higher is better)";
                
                const hashBenches = BENCHMARK_DATA.filter(r => r.category === 'Hash');
                const algorithms = [...new Set(hashBenches.map(r => r.algorithm))];

                const hashData = [];
                const signData = [];
                const genData = [];

                algorithms.forEach(alg => {
                    const hashOp = hashBenches.find(r => r.algorithm === alg && r.operation === 'Hash');
                    const signOp = hashBenches.find(r => r.algorithm === alg && r.operation === 'Sign');
                    const genOp = hashBenches.find(r => r.algorithm === alg && r.operation === 'Gen');

                    hashData.push(hashOp ? hashOp.qps / 1e6 : 0);
                    signData.push(signOp ? signOp.qps / 1e6 : 0);
                    genData.push(genOp ? genOp.qps / 1e6 : 0);
                });

                chartData.labels = algorithms;
                chartData.datasets = [
                    {
                        label: 'Hash (M ops/sec)',
                        data: hashData,
                        backgroundColor: chartColors.cyan,
                        borderRadius: 6
                    },
                    {
                        label: 'Sign (M ops/sec)',
                        data: signData,
                        backgroundColor: chartColors.magenta,
                        borderRadius: 6
                    },
                    {
                        label: 'Gen (M ops/sec)',
                        data: genData,
                        backgroundColor: chartColors.amber,
                        borderRadius: 6
                    }
                ];

                options.scales.y.title = {
                    display: true,
                    text: 'Million operations/sec',
                    color: 'var(--text-secondary)',
                    font: { family: 'Outfit' }
                };

            } else if (tab === 'sketch-ops') {
                chartTitle.innerText = "Sketch Latency Profile";
                chartSubtitle.innerText = "Nanoseconds per operation (lower is better)";

                const sketchBenches = BENCHMARK_DATA.filter(r => r.category === 'Sketch' && r.mode === 'Standard');
                const algorithms = [...new Set(sketchBenches.map(r => r.algorithm))];

                const cmUpdate = [];
                const cmQuery = [];
                const cmdUpdate = [];
                const cmdQuery = [];

                algorithms.forEach(alg => {
                    const cmu = sketchBenches.find(r => r.type === 'CountMin' && r.algorithm === alg && r.operation === 'Update');
                    const cmq = sketchBenches.find(r => r.type === 'CountMin' && r.algorithm === alg && r.operation === 'Query');
                    const cmdu = sketchBenches.find(r => r.type === 'CountMedian' && r.algorithm === alg && r.operation === 'Update');
                    const cmdq = sketchBenches.find(r => r.type === 'CountMedian' && r.algorithm === alg && r.operation === 'Query');

                    cmUpdate.push(cmu ? cmu.ns_op : 0);
                    cmQuery.push(cmq ? cmq.ns_op : 0);
                    cmdUpdate.push(cmdu ? cmdu.ns_op : 0);
                    cmdQuery.push(cmdq ? cmdq.ns_op : 0);
                });

                chartData.labels = algorithms;
                chartData.datasets = [
                    {
                        label: 'Count-Min Update',
                        data: cmUpdate,
                        backgroundColor: chartColors.cyan,
                        borderRadius: 4
                    },
                    {
                        label: 'Count-Min Query',
                        data: cmQuery,
                        backgroundColor: 'rgba(0, 240, 255, 0.45)',
                        borderRadius: 4
                    },
                    {
                        label: 'Count-Median Update',
                        data: cmdUpdate,
                        backgroundColor: chartColors.magenta,
                        borderRadius: 4
                    },
                    {
                        label: 'Count-Median Query',
                        data: cmdQuery,
                        backgroundColor: 'rgba(255, 0, 127, 0.45)',
                        borderRadius: 4
                    }
                ];

                options.scales.y.title = {
                    display: true,
                    text: 'Nanoseconds / Op',
                    color: 'var(--text-secondary)',
                    font: { family: 'Outfit' }
                };

            } else if (tab === 'sketch-fixed-dyn') {
                chartTitle.innerText = "Fixed vs Dynamic Size Performance";
                chartSubtitle.innerText = "Count-Median Sketch Update Speed (ns/op, lower is better)";

                const sketchBenches = BENCHMARK_DATA.filter(r => r.category === 'Sketch' && r.type === 'CountMedian' && r.operation === 'Update');
                const algorithms = [...new Set(sketchBenches.map(r => r.algorithm))];

                const dynamicData = [];
                const fixedData = [];

                algorithms.forEach(alg => {
                    const dyn = sketchBenches.find(r => r.algorithm === alg && r.mode === 'Standard');
                    const fix = sketchBenches.find(r => r.algorithm === alg && r.mode === 'Fixed');

                    dynamicData.push(dyn ? dyn.ns_op : 0);
                    fixedData.push(fix ? fix.ns_op : 0);
                });

                chartData.labels = algorithms;
                chartData.datasets = [
                    {
                        label: 'Dynamic-sized (Epsilon calculated)',
                        data: dynamicData,
                        borderColor: chartColors.magenta,
                        backgroundColor: chartColors.magentaFill,
                        fill: true,
                        tension: 0.2,
                        borderWidth: 3,
                        pointBackgroundColor: chartColors.magenta
                    },
                    {
                        label: 'Fixed-sized (Exact buffer size)',
                        data: fixedData,
                        borderColor: chartColors.cyan,
                        backgroundColor: chartColors.cyanFill,
                        fill: true,
                        tension: 0.2,
                        borderWidth: 3,
                        pointBackgroundColor: chartColors.cyan
                    }
                ];
                
                options.scales.y.title = {
                    display: true,
                    text: 'Speed (ns/op)',
                    color: 'var(--text-secondary)',
                    font: { family: 'Outfit' }
                };

            } else if (tab === 'heavyhitters') {
                chartTitle.innerText = "Heavy Hitter Performance";
                chartSubtitle.innerText = "Hierarchical Algorithms Comparison (ns/op, lower is better)";

                const hhBenches = BENCHMARK_DATA.filter(r => r.category === 'HeavyHitter');
                const algorithms = [...new Set(hhBenches.map(r => r.algorithm))];

                chartData.labels = [
                    'Hierarchical Update', 
                    'Hierarchical Query', 
                    'Const-Min Update', 
                    'Const-Min Query'
                ];
                
                const palette = [
                    'rgba(0, 240, 255, 0.85)',  // Cyan
                    'rgba(255, 0, 127, 0.85)',  // Magenta
                    'rgba(255, 170, 0, 0.85)',  // Amber
                    'rgba(99, 102, 241, 0.85)', // Indigo
                    'rgba(0, 255, 136, 0.85)',  // Emerald
                    'rgba(255, 99, 132, 0.85)', // Rose
                    'rgba(54, 162, 235, 0.85)', // Blue
                    'rgba(255, 206, 86, 0.85)'  // Yellow
                ];

                chartData.datasets = algorithms.map((alg, index) => {
                    const hu = hhBenches.find(r => r.type === 'Hierarchical' && r.algorithm === alg && r.operation === 'Update');
                    const hq = hhBenches.find(r => r.type === 'Hierarchical' && r.algorithm === alg && r.operation === 'Query');
                    const hcmu = hhBenches.find(r => r.type === 'HierarchicalConstantMin' && r.algorithm === alg && r.operation === 'Update');
                    const hcmq = hhBenches.find(r => r.type === 'HierarchicalConstantMin' && r.algorithm === alg && r.operation === 'Query');

                    return {
                        label: alg,
                        data: [
                            hu ? hu.ns_op : 0,
                            hq ? hq.ns_op : 0,
                            hcmu ? hcmu.ns_op : 0,
                            hcmq ? hcmq.ns_op : 0
                        ],
                        backgroundColor: palette[index % palette.length],
                        borderRadius: 4
                    };
                });

                options.scales.y.title = {
                    display: true,
                    text: 'Nanoseconds / Op',
                    color: 'var(--text-secondary)',
                    font: { family: 'Outfit' }
                };

            } else if (tab === 'medians') {
                chartTitle.innerText = "Median Finding Performance";
                chartSubtitle.innerText = "Algorithm Latency Profile (ns/op, lower is better)";

                const medianBenches = BENCHMARK_DATA.filter(r => r.category === 'Median');
                const algorithms = [...new Set(medianBenches.map(r => r.algorithm))];

                const smallData = [];
                const largeData = [];

                algorithms.forEach(alg => {
                    const small = medianBenches.find(r => r.algorithm === alg && r.mode === 'Small Input');
                    const large = medianBenches.find(r => r.algorithm === alg && r.mode === 'Large Input');

                    smallData.push(small ? small.ns_op : 0);
                    largeData.push(large ? large.ns_op / 1000.0 : 0); // Convert large to microseconds
                });

                chartData.labels = algorithms;
                chartData.datasets = [
                    {
                        label: 'Small Array (ns/op)',
                        data: smallData,
                        backgroundColor: chartColors.indigo,
                        borderRadius: 6,
                        yAxisID: 'y'
                    },
                    {
                        label: 'Large Array (µs/op)',
                        data: largeData,
                        backgroundColor: chartColors.amber,
                        borderRadius: 6,
                        yAxisID: 'y1'
                    }
                ];

                options.scales = {
                    x: {
                        grid: { color: chartColors.grid },
                        ticks: { color: chartColors.tick, font: { family: 'Outfit' } }
                    },
                    y: {
                        type: 'linear',
                        display: true,
                        position: 'left',
                        grid: { color: chartColors.grid },
                        ticks: { color: chartColors.tick },
                        title: { display: true, text: 'Small Array (ns/op)', color: chartColors.indigo }
                    },
                    y1: {
                        type: 'linear',
                        display: true,
                        position: 'right',
                        grid: { drawOnChartArea: false },
                        ticks: { color: chartColors.tick },
                        title: { display: true, text: 'Large Array (microseconds/op)', color: chartColors.amber }
                    }
                };
            }

            mainChartInstance = new Chart(ctx, {
                type: tab === 'sketch-fixed-dyn' ? 'line' : 'bar',
                data: chartData,
                options: options
            });
        }

        function renderSideChart() {
            if (sideChartInstance) {
                sideChartInstance.destroy();
            }

            const ctx = document.getElementById('sideChart').getContext('2d');
            
            // Get data for hot paths (we check Sketches standard vs fixed memory B/op)
            const cmBenches = BENCHMARK_DATA.filter(r => r.category === 'Sketch' && r.operation === 'Update');
            const labels = [...new Set(cmBenches.map(r => r.algorithm))];

            const cminAlloc = [];
            const cmedAlloc = [];

            labels.forEach(alg => {
                const cmin = cmBenches.find(r => r.type === 'CountMin' && r.algorithm === alg && r.mode === 'Standard');
                const cmed = cmBenches.find(r => r.type === 'CountMedian' && r.algorithm === alg && r.mode === 'Standard');

                cminAlloc.push(cmin ? cmin.bytes_op : 0);
                cmedAlloc.push(cmed ? cmed.bytes_op : 0);
            });

            const chartData = {
                labels: labels,
                datasets: [
                    {
                        label: 'Count-Min Sketch (Bytes)',
                        data: cminAlloc,
                        backgroundColor: chartColors.cyanFill,
                        borderColor: chartColors.cyan,
                        borderWidth: 2,
                        pointBackgroundColor: chartColors.cyan
                    },
                    {
                        label: 'Count-Median Sketch (Bytes)',
                        data: cmedAlloc,
                        backgroundColor: chartColors.magentaFill,
                        borderColor: chartColors.magenta,
                        borderWidth: 2,
                        pointBackgroundColor: chartColors.magenta
                    }
                ]
            };

            sideChartInstance = new Chart(ctx, {
                type: 'radar',
                data: chartData,
                options: {
                    responsive: true,
                    maintainAspectRatio: false,
                    plugins: {
                        legend: {
                            position: 'bottom',
                            labels: { color: 'var(--text-secondary)', font: { family: 'Outfit', size: 10 } }
                        }
                    },
                    scales: {
                        r: {
                            angleLines: { color: chartColors.grid },
                            grid: { color: chartColors.grid },
                            pointLabels: { color: varSecondaryColor(), font: { family: 'Outfit', size: 10 } },
                            ticks: { display: false }
                        }
                    }
                }
            });
        }

        function varSecondaryColor() {
            return '#8e96aa';
        }
    </script>
</body>
</html>
`
