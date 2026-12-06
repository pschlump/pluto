/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Command workload measures Pluto Search lifecycle and latency distributions.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pschlump/pluto/search"
)

var (
	benchmarkTopics    = []string{"database", "search", "vector", "graph", "storage", "index", "ranking", "retrieval"}
	benchmarkModifiers = []string{"fast", "embedded", "reliable", "compressed", "concurrent", "generic"}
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
	Readers        int               `json:"readers"`
	GoVersion      string            `json:"go_version,omitempty"`
	OS             string            `json:"os"`
	Architecture   string            `json:"architecture"`
	HeapAllocBytes uint64            `json:"heap_alloc_bytes"`
	HeapSysBytes   uint64            `json:"heap_sys_bytes"`
	SteadyRSSBytes uint64            `json:"steady_rss_bytes,omitempty"`
	DurableBytes   int64             `json:"durable_bytes,omitempty"`
	Metrics        map[string]metric `json:"metrics"`
}

type options struct {
	docs          int
	querySamples  int
	warmup        int
	lifecycleOps  int
	concurrentOps int
	readers       int
	output        string
}

func main() {
	var config options
	flag.IntVar(&config.docs, "docs", 10000, "number of base documents")
	flag.IntVar(&config.querySamples, "query-samples", 10000, "samples per query workload")
	flag.IntVar(&config.warmup, "warmup", 1000, "warmup operations per query workload")
	flag.IntVar(&config.lifecycleOps, "lifecycle-ops", 20, "commit and refresh samples")
	flag.IntVar(&config.concurrentOps, "concurrent-ops", 200, "operations per concurrent worker")
	flag.IntVar(&config.readers, "readers", 4, "concurrent readers")
	flag.StringVar(&config.output, "output", "", "JSON output path")
	flag.Parse()
	if err := run(config); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(config options) error {
	if config.docs <= 0 || config.querySamples <= 0 || config.warmup < 0 || config.lifecycleOps <= 0 || config.concurrentOps <= 0 || config.readers != 4 {
		return fmt.Errorf("workload: positive sizes and exactly four readers are required")
	}
	if config.output == "" {
		return errors.New("workload: -output is required")
	}
	result := report{
		Implementation: "go", Documents: config.docs, Readers: config.readers,
		GoVersion: runtime.Version(), OS: runtime.GOOS, Architecture: runtime.GOARCH,
		Metrics: make(map[string]metric),
	}
	documents := benchmarkDocuments(config.docs)
	if err := measureDurableBuild(&result, documents); err != nil {
		return err
	}
	if err := measureDurableCommit(&result, documents, config.lifecycleOps); err != nil {
		return err
	}
	if err := measureDurableRefresh(&result, documents, config.lifecycleOps); err != nil {
		return err
	}
	if err := measureColdOpen(&result, documents); err != nil {
		return err
	}
	if err := measureQueries(&result, documents, config.querySamples, config.warmup); err != nil {
		return err
	}
	if err := measureConcurrent(&result, documents, config.concurrentOps, config.readers); err != nil {
		return err
	}
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	result.HeapAllocBytes, result.HeapSysBytes = memory.HeapAlloc, memory.HeapSys
	contents, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	contents = append(contents, '\n')
	if err := os.MkdirAll(filepath.Dir(config.output), 0o755); err != nil {
		return err
	}
	return os.WriteFile(config.output, contents, 0o600)
}

func searchConfig() search.Config {
	return search.Config{K1: 1.2, B: 0.75, Fields: map[string]search.FieldConfig{
		"embedding": {M: 16, EfConstruction: 100, Seed: 42},
	}}
}

func writerConfig(directory string) search.WriterConfig[int] {
	return search.WriterConfig[int]{
		Directory: directory,
		IDs: search.IDCodec[int]{
			Encode: func(id int) ([]byte, error) { return []byte(strconv.Itoa(id)), nil },
			Decode: func(encoded []byte) (int, error) { return strconv.Atoi(string(encoded)) },
		},
		Config: searchConfig(), Mode: search.Create, SyncMode: search.SyncCommit,
	}
}

func buildDurable(directory string, documents []search.Document[int]) error {
	config := writerConfig(directory)
	writer, err := search.NewWriter(config)
	if err != nil {
		return err
	}
	for _, document := range documents {
		if _, err := writer.Add(document); err != nil {
			writer.Close()
			return err
		}
	}
	if err := writer.Compact(); err != nil {
		writer.Close()
		return err
	}
	if err := writer.Commit(); err != nil {
		writer.Close()
		return err
	}
	searcher, err := search.NewSearcher(writer)
	if err != nil {
		writer.Close()
		return err
	}
	count, err := searcher.Count(search.Term("body", "search"))
	if err == nil && count != expectedCommonTerms(len(documents)) {
		err = fmt.Errorf("durable-build common-term count %d, want %d", count, expectedCommonTerms(len(documents)))
	}
	if err != nil {
		writer.Close()
		return err
	}
	return writer.Close()
}

func measureDurableBuild(result *report, documents []search.Document[int]) error {
	directory, err := os.MkdirTemp("", "pluto-go-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(directory)
	started := time.Now()
	err = buildDurable(directory, documents)
	elapsed := time.Since(started)
	if err != nil {
		return err
	}
	result.Metrics["index.durable.build"] = durationMetric([]time.Duration{elapsed})
	result.DurableBytes, err = directorySize(directory)
	return err
}

func openDurable(directory string) (*search.Writer[int], error) {
	config := writerConfig(directory)
	config.Mode = search.CreateOrAppend
	return search.NewWriter(config)
}

func measureDurableCommit(result *report, documents []search.Document[int], operations int) error {
	directory, err := os.MkdirTemp("", "pluto-go-commit-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(directory)
	if err := buildDurable(directory, documents); err != nil {
		return err
	}
	writer, err := openDurable(directory)
	if err != nil {
		return err
	}
	defer writer.Close()
	durations := make([]time.Duration, operations)
	for position := range durations {
		started := time.Now()
		_, addErr := writer.Add(benchmarkDocument(len(documents) + position))
		commitErr := writer.Commit()
		durations[position] = time.Since(started)
		if addErr != nil {
			return addErr
		}
		if commitErr != nil {
			return commitErr
		}
	}
	result.Metrics["index.durable.commit"] = durationMetric(durations)
	return nil
}

func measureDurableRefresh(result *report, documents []search.Document[int], operations int) error {
	directory, err := os.MkdirTemp("", "pluto-go-refresh-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(directory)
	if err := buildDurable(directory, documents); err != nil {
		return err
	}
	writer, err := openDurable(directory)
	if err != nil {
		return err
	}
	defer writer.Close()
	searcher, err := search.NewSearcher(writer)
	if err != nil {
		return err
	}
	durations := make([]time.Duration, operations)
	for position := range durations {
		started := time.Now()
		_, addErr := writer.Add(benchmarkDocument(len(documents) + position))
		refreshErr := searcher.Refresh()
		durations[position] = time.Since(started)
		if addErr != nil {
			return addErr
		}
		if refreshErr != nil {
			return refreshErr
		}
	}
	result.Metrics["index.durable.refresh"] = durationMetric(durations)
	return nil
}

func measureColdOpen(result *report, documents []search.Document[int]) error {
	directory, err := os.MkdirTemp("", "pluto-go-cold-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(directory)
	if err := buildDurable(directory, documents); err != nil {
		return err
	}
	expected := expectedCommonTerms(len(documents))
	started := time.Now()
	writer, err := openDurable(directory)
	if err != nil {
		return err
	}
	searcher, err := search.NewSearcher(writer)
	if err == nil {
		var count int
		count, err = searcher.Count(search.Term("body", "search"))
		if err == nil && count != expected {
			err = fmt.Errorf("cold-open common-term count %d, want %d", count, expected)
		}
	}
	closeErr := writer.Close()
	elapsed := time.Since(started)
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	result.Metrics["index.durable.cold_open"] = durationMetric([]time.Duration{elapsed})
	return nil
}

func measureQueries(result *report, documents []search.Document[int], samples, warmup int) error {
	index, err := search.New(documents, searchConfig())
	if err != nil {
		return err
	}
	result.SteadyRSSBytes = currentRSS()
	vector := benchmarkVector(17)
	queries := []struct {
		name string
		call func() error
	}{
		{name: "query.common", call: func() error {
			hits, err := index.Search(search.Term("body", "search"), 10)
			if err == nil && len(hits) != 10 {
				return fmt.Errorf("common query returned %d hits", len(hits))
			}
			return err
		}},
		{name: "query.boolean", call: func() error {
			hits, err := index.Search(search.Boolean(
				search.MustClause(search.Term("body", "search")),
				search.FilterClause(search.Term("category", "even"))), 10)
			if err == nil && len(hits) != 10 {
				return fmt.Errorf("Boolean query returned %d hits", len(hits))
			}
			return err
		}},
		{name: "query.phrase", call: func() error {
			hits, err := index.Search(search.Phrase("body", "embedded search"), 10)
			if err == nil && len(hits) != 10 {
				return fmt.Errorf("phrase query returned %d hits", len(hits))
			}
			return err
		}},
		{name: "query.vector", call: func() error {
			hits, err := index.VectorSearch("embedding", vector, 10, 10)
			if err == nil && (len(hits) != 10 || hits[0].ID != 17) {
				return fmt.Errorf("vector query contract failed: %#v", hits)
			}
			return err
		}},
		{name: "query.vector_exact", call: func() error {
			hits, err := index.ExactVectorSearch("embedding", vector, 10)
			if err == nil && (len(hits) != 10 || hits[0].ID != 17) {
				return fmt.Errorf("exact vector query contract failed: %#v", hits)
			}
			return err
		}},
	}
	for _, query := range queries {
		for range warmup {
			if err := query.call(); err != nil {
				return err
			}
		}
		durations := make([]time.Duration, samples)
		for position := range durations {
			started := time.Now()
			err := query.call()
			durations[position] = time.Since(started)
			if err != nil {
				return err
			}
		}
		result.Metrics[query.name] = durationMetric(durations)
	}
	return nil
}

func measureConcurrent(result *report, documents []search.Document[int], operations, readers int) error {
	config := writerConfig("")
	writer, err := search.NewWriter(config)
	if err != nil {
		return err
	}
	defer writer.Close()
	for _, document := range documents {
		if _, err := writer.Add(document); err != nil {
			return err
		}
	}
	searcher, err := search.NewSearcher(writer)
	if err != nil {
		return err
	}
	start := make(chan struct{})
	done := make(chan struct{})
	collectors := make([]*latencyCollector, readers)
	errorsByReader := make([]error, readers)
	var wait sync.WaitGroup
	for reader := range readers {
		collectors[reader] = newLatencyCollector(100000, int64(reader+1))
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			for {
				select {
				case <-done:
					return
				default:
				}
				started := time.Now()
				hits, err := searcher.Search(search.Term("body", "search"), 10)
				collectors[reader].add(time.Since(started))
				if err != nil {
					errorsByReader[reader] = err
					return
				}
				if len(hits) != 10 {
					errorsByReader[reader] = fmt.Errorf("concurrent reader returned %d hits", len(hits))
					return
				}
			}
		}()
	}
	writerDurations := make([]time.Duration, operations)
	close(start)
	var writerErr error
	for position := range operations {
		started := time.Now()
		_, addErr := writer.Add(benchmarkDocument(len(documents) + position))
		refreshErr := searcher.Refresh()
		writerDurations[position] = time.Since(started)
		if addErr != nil {
			writerErr = addErr
			break
		}
		if refreshErr != nil {
			writerErr = refreshErr
			break
		}
	}
	close(done)
	wait.Wait()
	if writerErr != nil {
		return writerErr
	}
	for _, err := range errorsByReader {
		if err != nil {
			return err
		}
	}
	result.Metrics["concurrent.reader"] = combineLatencyCollectors(collectors)
	result.Metrics["concurrent.writer"] = durationMetric(writerDurations)
	return nil
}

type latencyCollector struct {
	random  *rand.Rand
	samples []float64
	limit   int
	count   int64
	total   float64
	minimum float64
	maximum float64
}

func newLatencyCollector(limit int, seed int64) *latencyCollector {
	return &latencyCollector{random: rand.New(rand.NewSource(seed)), samples: make([]float64, 0, limit), limit: limit}
}

func (c *latencyCollector) add(duration time.Duration) {
	value := float64(duration.Nanoseconds()) / 1000
	c.count++
	c.total += value
	if c.count == 1 {
		c.minimum, c.maximum = value, value
	} else {
		c.minimum = min(c.minimum, value)
		c.maximum = max(c.maximum, value)
	}
	if len(c.samples) < c.limit {
		c.samples = append(c.samples, value)
		return
	}
	if position := c.random.Int63n(c.count); position < int64(c.limit) {
		c.samples[position] = value
	}
}

func combineLatencyCollectors(collectors []*latencyCollector) metric {
	samples := make([]float64, 0)
	var count int64
	total, minimum, maximum := 0.0, 0.0, 0.0
	for position, collector := range collectors {
		samples = append(samples, collector.samples...)
		count += collector.count
		total += collector.total
		if position == 0 {
			minimum, maximum = collector.minimum, collector.maximum
		} else {
			minimum = min(minimum, collector.minimum)
			maximum = max(maximum, collector.maximum)
		}
	}
	result := sampleMetric(samples)
	result.Operations = int(count)
	result.Mean = total / float64(count)
	result.Min, result.Max = minimum, maximum
	return result
}

func durationMetric(durations []time.Duration) metric {
	values := make([]float64, len(durations))
	for position, duration := range durations {
		values[position] = float64(duration.Nanoseconds()) / 1000
	}
	return sampleMetric(values)
}

func sampleMetric(values []float64) metric {
	ordered := slices.Clone(values)
	slices.Sort(ordered)
	total := 0.0
	for _, value := range ordered {
		total += value
	}
	return metric{
		Unit: "us/op", Operations: len(ordered), Mean: total / float64(len(ordered)),
		P50: percentile(ordered, 50), P95: percentile(ordered, 95), P99: percentile(ordered, 99),
		Min: ordered[0], Max: ordered[len(ordered)-1],
	}
}

func percentile(ordered []float64, percentile float64) float64 {
	if len(ordered) == 0 || math.IsNaN(percentile) || percentile < 0 || percentile > 100 {
		return math.NaN()
	}
	position := max(0, int(math.Ceil(percentile/100*float64(len(ordered))))-1)
	return ordered[position]
}

func currentRSS() uint64 {
	output, err := exec.Command("ps", "-o", "rss=", "-p", strconv.Itoa(os.Getpid())).Output()
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(output))
	if len(fields) == 0 {
		return 0
	}
	kib, err := strconv.ParseUint(fields[0], 10, 64)
	if err != nil {
		return 0
	}
	return kib * 1024
}

func directorySize(directory string) (int64, error) {
	var size int64
	err := filepath.WalkDir(directory, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type().IsRegular() {
			info, err := entry.Info()
			if err != nil {
				return err
			}
			size += info.Size()
		}
		return nil
	})
	return size, err
}

func expectedCommonTerms(documents int) int {
	count := 0
	for number := range documents {
		if number%8 == 1 || number%8 == 5 || number%3 == 0 {
			count++
		}
	}
	return count
}

func benchmarkDocument(number int) search.Document[int] {
	ending := "embedded retrieval"
	if number%3 == 0 {
		ending = "embedded search"
	}
	body := fmt.Sprintf("%s %s %s document %d with %s %s",
		benchmarkModifiers[(number/8)%len(benchmarkModifiers)],
		benchmarkTopics[number%len(benchmarkTopics)], ending, number,
		benchmarkTopics[(number*3+2)%len(benchmarkTopics)],
		benchmarkModifiers[(number*5+1)%len(benchmarkModifiers)],
	)
	category := "odd"
	if number%2 == 0 {
		category = "even"
	}
	return search.Document[int]{ID: number, Fields: []search.Field{
		search.Text("body", body, false), search.Keyword("category", category, false),
		search.Vector("embedding", benchmarkVector(number), false),
	}}
}

func benchmarkVector(number int) []float64 {
	vector := make([]float64, 16)
	for dimension := range vector {
		vector[dimension] = float64(float32(math.Sin(float64(number*16+dimension) * 0.017)))
	}
	return vector
}

func benchmarkDocuments(count int) []search.Document[int] {
	documents := make([]search.Document[int], count)
	for number := range documents {
		documents[number] = benchmarkDocument(number)
	}
	return documents
}
