/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Command workloadsummary aggregates interleaved Go and JMH workload trials.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type metric struct {
	Unit       string  `json:"unit"`
	Operations int     `json:"operations"`
	Mean       float64 `json:"mean"`
	P50        float64 `json:"p50"`
	P95        float64 `json:"p95"`
	P99        float64 `json:"p99"`
	Min        float64 `json:"min"`
	Max        float64 `json:"max"`
}

type report struct {
	Implementation string            `json:"implementation"`
	Documents      int               `json:"documents"`
	HeapAllocBytes uint64            `json:"heap_alloc_bytes"`
	SteadyRSSBytes uint64            `json:"steady_rss_bytes"`
	Metrics        map[string]metric `json:"metrics"`
}

type aggregate struct {
	values []metric
}

type jmhResult struct {
	Benchmark        string               `json:"benchmark"`
	PrimaryMetric    jmhMetric            `json:"primaryMetric"`
	SecondaryMetrics map[string]jmhMetric `json:"secondaryMetrics"`
}

type jmhMetric struct {
	Score            float64            `json:"score"`
	ScoreUnit        string             `json:"scoreUnit"`
	ScorePercentiles map[string]float64 `json:"scorePercentiles"`
}

func main() {
	results := flag.String("results", "", "directory containing interleaved trial output")
	flag.Parse()
	if *results == "" {
		fmt.Fprintln(os.Stderr, "workloadsummary: -results is required")
		os.Exit(2)
	}
	if err := summarize(*results); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func summarize(directory string) error {
	goReports, err := readReports(directory, "go-*.json", readGoReport)
	if err != nil {
		return err
	}
	javaReports, err := readReports(directory, "java-*.json", readJavaReport)
	if err != nil {
		return err
	}
	if len(goReports) == 0 || len(javaReports) == 0 {
		return fmt.Errorf("workloadsummary: need at least one Go and one Java trial in %s", directory)
	}
	goMetrics := aggregateReports(goReports)
	javaMetrics := aggregateReports(javaReports)
	names := metricNames(goMetrics, javaMetrics)
	fmt.Printf("# Interleaved workload summary\n\n")
	fmt.Printf("%d Go and %d Lucene trials; %d base documents. Values are medians of per-trial statistics.\n\n", len(goReports), len(javaReports), goReports[0].Documents)
	fmt.Println("| Workload | Go mean | Go p95 / p99 | Lucene mean | Lucene p95 / p99 |")
	fmt.Println("|---|---:|---:|---:|---:|")
	for _, name := range names {
		goValues, javaValues := goMetrics[name], javaMetrics[name]
		unit := displayUnit(goValues, javaValues)
		fmt.Printf("| %s | %s | %s | %s | %s |\n", name,
			formatAggregate(goValues, unit), formatPair(goValues, unit),
			formatAggregate(javaValues, unit), formatPair(javaValues, unit))
	}
	fmt.Println("\nMean ranges across trials are shown in parentheses. Percentiles are within-trial operation percentiles, then medianed across trials; single-shot workloads have no meaningful tail statistic. Go concurrent-reader tails use bounded per-reader reservoirs; means and operation counts include every read.")
	fmt.Println("\n## Process resources")
	fmt.Println("| Implementation | Trials | Peak RSS MiB, median (range) | Query-workload RSS MiB | Final Go heap MiB |")
	fmt.Println("|---|---:|---:|---:|---:|")
	if err := printResourceRow("Go", directory, "go", len(goReports), finalHeap(goReports), steadyGoRSS(goReports)); err != nil {
		return err
	}
	javaSteady, err := steadyJavaRSS(directory, len(javaReports))
	if err != nil {
		return err
	}
	if err := printResourceRow("Lucene", directory, "java", len(javaReports), nil, javaSteady); err != nil {
		return err
	}
	fmt.Println("\nPeak RSS covers each complete benchmark process, including corpus setup and all selected workloads. It is not a steady-state index-size measurement.")
	return nil
}

func readReports(directory, pattern string, read func(string) (report, error)) ([]report, error) {
	paths, err := filepath.Glob(filepath.Join(directory, pattern))
	if err != nil {
		return nil, err
	}
	slices.Sort(paths)
	reports := make([]report, 0, len(paths))
	for _, path := range paths {
		entry, err := read(path)
		if err != nil {
			return nil, err
		}
		reports = append(reports, entry)
	}
	return reports, nil
}

func readGoReport(path string) (report, error) {
	var result report
	contents, err := os.ReadFile(path)
	if err != nil {
		return result, err
	}
	if err := json.Unmarshal(contents, &result); err != nil {
		return result, fmt.Errorf("parse %s: %w", path, err)
	}
	if result.Implementation != "go" || len(result.Metrics) == 0 {
		return result, fmt.Errorf("parse %s: invalid Go workload report", path)
	}
	return result, nil
}

func readJavaReport(path string) (report, error) {
	result := report{Implementation: "lucene", Metrics: make(map[string]metric)}
	contents, err := os.ReadFile(path)
	if err != nil {
		return result, err
	}
	var entries []jmhResult
	if err := json.Unmarshal(contents, &entries); err != nil {
		return result, fmt.Errorf("parse %s: %w", path, err)
	}
	for _, entry := range entries {
		name := canonicalName(entry.Benchmark)
		converted, err := convertJMH(entry.PrimaryMetric)
		if err != nil {
			return result, fmt.Errorf("%s %s: %w", path, entry.Benchmark, err)
		}
		if !strings.HasSuffix(entry.Benchmark, ".concurrent") {
			result.Metrics[name] = converted
		}
		for name, value := range entry.SecondaryMetrics {
			if strings.Contains(name, ":") || strings.HasPrefix(name, "p0.") || name == "p1.00" {
				continue
			}
			converted, err := convertJMH(value)
			if err != nil {
				return result, fmt.Errorf("%s %s: %w", path, name, err)
			}
			result.Metrics[canonicalName(name)] = converted
		}
	}
	if len(result.Metrics) == 0 {
		return result, fmt.Errorf("parse %s: no JMH metrics", path)
	}
	return result, nil
}

func canonicalName(name string) string {
	name = strings.TrimPrefix(name, "search.bench.LuceneWorkloadBenchmark.")
	name = strings.TrimPrefix(name, "LuceneWorkloadBenchmark.")
	names := map[string]string{
		"queryCommon": "query.common", "queryBoolean": "query.boolean",
		"queryPhrase": "query.phrase", "queryVector": "query.vector",
		"queryVectorExact":  "query.vector_exact",
		"durableIndexBuild": "index.durable.build", "durableCommit": "index.durable.commit",
		"durableRefresh": "index.durable.refresh", "coldOpen": "index.durable.cold_open",
		"concurrentReader": "concurrent.reader", "concurrentWriter": "concurrent.writer",
	}
	if mapped, exists := names[name]; exists {
		return mapped
	}
	return name
}

func convertJMH(value jmhMetric) (metric, error) {
	factors := map[string]float64{"ns/op": 0.001, "us/op": 1, "µs/op": 1, "ms/op": 1000, "s/op": 1000000}
	factor, exists := factors[value.ScoreUnit]
	if !exists {
		return metric{}, fmt.Errorf("unsupported JMH score unit %q", value.ScoreUnit)
	}
	return metric{
		Unit: "us/op", Mean: value.Score * factor,
		P50: value.ScorePercentiles["50.0"] * factor,
		P95: value.ScorePercentiles["95.0"] * factor,
		P99: value.ScorePercentiles["99.0"] * factor,
		Min: value.ScorePercentiles["0.0"] * factor,
		Max: value.ScorePercentiles["100.0"] * factor,
	}, nil
}

func aggregateReports(reports []report) map[string]aggregate {
	result := make(map[string]aggregate)
	for _, report := range reports {
		for name, value := range report.Metrics {
			entry := result[name]
			entry.values = append(entry.values, value)
			result[name] = entry
		}
	}
	return result
}

func metricNames(goMetrics, javaMetrics map[string]aggregate) []string {
	unique := make(map[string]struct{}, len(goMetrics)+len(javaMetrics))
	for name := range goMetrics {
		unique[name] = struct{}{}
	}
	for name := range javaMetrics {
		unique[name] = struct{}{}
	}
	names := make([]string, 0, len(unique))
	for name := range unique {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func medianMetric(values []metric, selectValue func(metric) float64) float64 {
	selected := make([]float64, len(values))
	for position, value := range values {
		selected[position] = selectValue(value)
	}
	return median(selected)
}

func median(values []float64) float64 {
	if len(values) == 0 {
		return math.NaN()
	}
	ordered := slices.Clone(values)
	slices.Sort(ordered)
	middle := len(ordered) / 2
	if len(ordered)%2 == 1 {
		return ordered[middle]
	}
	return (ordered[middle-1] + ordered[middle]) / 2
}

func displayUnit(groups ...aggregate) string {
	maximum := 0.0
	for _, group := range groups {
		for _, value := range group.values {
			maximum = max(maximum, value.Mean)
		}
	}
	if maximum >= 1000000 {
		return "s"
	}
	if maximum >= 1000 {
		return "ms"
	}
	return "µs"
}

func formatAggregate(group aggregate, unit string) string {
	if len(group.values) == 0 {
		return "—"
	}
	medianValue := medianMetric(group.values, func(value metric) float64 { return value.Mean })
	minimum := slices.Min(mapMetrics(group.values, func(value metric) float64 { return value.Mean }))
	maximum := slices.Max(mapMetrics(group.values, func(value metric) float64 { return value.Mean }))
	return fmt.Sprintf("%s (%s–%s)", formatDuration(medianValue, unit), formatDuration(minimum, unit), formatDuration(maximum, unit))
}

func formatPair(group aggregate, unit string) string {
	if len(group.values) == 0 {
		return "—"
	}
	p95 := medianMetric(group.values, func(value metric) float64 { return value.P95 })
	p99 := medianMetric(group.values, func(value metric) float64 { return value.P99 })
	return formatDuration(p95, unit) + " / " + formatDuration(p99, unit)
}

func mapMetrics(values []metric, convert func(metric) float64) []float64 {
	result := make([]float64, len(values))
	for position, value := range values {
		result[position] = convert(value)
	}
	return result
}

func formatDuration(microseconds float64, unit string) string {
	switch unit {
	case "s":
		return fmt.Sprintf("%.3f s", microseconds/1000000)
	case "ms":
		return fmt.Sprintf("%.3f ms", microseconds/1000)
	default:
		return fmt.Sprintf("%.3f µs", microseconds)
	}
}

var (
	macRSS   = regexp.MustCompile(`(?m)^\s*([0-9]+)\s+maximum resident set size\s*$`)
	linuxRSS = regexp.MustCompile(`(?m)^\s*Maximum resident set size \(kbytes\):\s*([0-9]+)\s*$`)
)

func peakRSS(path string) (float64, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	if match := macRSS.FindSubmatch(contents); match != nil {
		return strconv.ParseFloat(string(match[1]), 64)
	}
	if match := linuxRSS.FindSubmatch(contents); match != nil {
		kib, err := strconv.ParseFloat(string(match[1]), 64)
		return kib * 1024, err
	}
	return 0, fmt.Errorf("peak RSS not found in %s", path)
}

func printResourceRow(implementation, directory, prefix string, trials int, heap, steady []float64) error {
	values := make([]float64, 0, trials)
	for trial := 1; trial <= trials; trial++ {
		value, err := peakRSS(filepath.Join(directory, fmt.Sprintf("%s-%d.time", prefix, trial)))
		if err != nil {
			return err
		}
		values = append(values, value/(1024*1024))
	}
	heapText := "—"
	if len(heap) != 0 {
		heapText = fmt.Sprintf("%.3f", median(heap))
	}
	steadyText := "—"
	if len(steady) != 0 {
		steadyText = fmt.Sprintf("%.3f", median(steady))
	}
	fmt.Printf("| %s | %d | %.3f (%.3f–%.3f) | %s | %s |\n", implementation, len(values), median(values), slices.Min(values), slices.Max(values), steadyText, heapText)
	return nil
}

func finalHeap(reports []report) []float64 {
	values := make([]float64, len(reports))
	for position, report := range reports {
		values[position] = float64(report.HeapAllocBytes) / (1024 * 1024)
	}
	return values
}

func steadyGoRSS(reports []report) []float64 {
	values := make([]float64, 0, len(reports))
	for _, report := range reports {
		if report.SteadyRSSBytes != 0 {
			values = append(values, float64(report.SteadyRSSBytes)/(1024*1024))
		}
	}
	return values
}

func steadyJavaRSS(directory string, trials int) ([]float64, error) {
	values := make([]float64, 0, trials)
	for trial := 1; trial <= trials; trial++ {
		contents, err := os.ReadFile(filepath.Join(directory, fmt.Sprintf("java-%d.rss", trial)))
		if err != nil {
			return nil, err
		}
		bytes, err := strconv.ParseFloat(strings.TrimSpace(string(contents)), 64)
		if err != nil {
			return nil, err
		}
		values = append(values, bytes/(1024*1024))
	}
	return values, nil
}
