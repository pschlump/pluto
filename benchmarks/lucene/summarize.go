/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Command summarize aggregates raw Pluto/Lucene benchmark output.
package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type measurement struct {
	name      string
	micros    float64
	allocByte float64
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "usage: %s go.txt jmh.txt\n", os.Args[0])
		os.Exit(2)
	}
	goResults, err := parseGo(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	javaResults, err := parseJMH(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	printSummary("Go fresh-process runs", goResults)
	printSummary("Lucene JMH fork runs", javaResults)
}

func parseGo(path string) (map[string][]measurement, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	results := make(map[string][]measurement)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 || !strings.HasPrefix(fields[0], "Benchmark") || fields[3] != "ns/op" {
			continue
		}
		nanoseconds, err := strconv.ParseFloat(fields[2], 64)
		if err != nil {
			return nil, fmt.Errorf("parse Go benchmark %q: %w", scanner.Text(), err)
		}
		name := fields[0]
		if dash := strings.LastIndexByte(name, '-'); dash >= 0 {
			name = name[:dash]
		}
		entry := measurement{name: name, micros: nanoseconds / 1000}
		if len(fields) >= 6 && fields[5] == "B/op" {
			entry.allocByte, _ = strconv.ParseFloat(fields[4], 64)
		}
		results[name] = append(results[name], entry)
	}
	return results, scanner.Err()
}

func parseJMH(path string) (map[string][]measurement, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	results := make(map[string][]measurement)
	name := ""
	var fork []float64
	flush := func() {
		if name == "" || len(fork) == 0 {
			return
		}
		total := 0.0
		for _, throughput := range fork {
			total += throughput
		}
		mean := total / float64(len(fork))
		results[name] = append(results[name], measurement{name: name, micros: 1000 / mean})
		fork = nil
	}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "# Benchmark: search.bench.LuceneBenchmark.") {
			flush()
			name = strings.TrimPrefix(line, "# Benchmark: search.bench.")
			continue
		}
		if strings.HasPrefix(line, "# Fork: ") {
			flush()
			continue
		}
		if name == "" || !strings.HasPrefix(line, "Iteration ") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 4 || fields[3] != "ops/ms" {
			continue
		}
		throughput, err := strconv.ParseFloat(fields[2], 64)
		if err != nil || throughput <= 0 {
			return nil, fmt.Errorf("parse JMH iteration %q: %w", line, err)
		}
		fork = append(fork, throughput)
	}
	flush()
	return results, scanner.Err()
}

func printSummary(title string, results map[string][]measurement) {
	fmt.Printf("\n## %s\n\n", title)
	fmt.Println("| Benchmark | Runs | Median µs/op | Min µs/op | Max µs/op | Median B/op (Go) |")
	fmt.Println("|---|---:|---:|---:|---:|---:|")
	names := make([]string, 0, len(results))
	for name := range results {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		values := append([]measurement(nil), results[name]...)
		sort.Slice(values, func(i, j int) bool { return values[i].micros < values[j].micros })
		middle := len(values) / 2
		median := values[middle].micros
		if len(values)%2 == 0 {
			median = (values[middle-1].micros + values[middle].micros) / 2
		}
		allocations := medianAllocations(results[name])
		fmt.Printf("| %s | %d | %.3f | %.3f | %.3f | %s |\n", name, len(values), median, values[0].micros, values[len(values)-1].micros, allocations)
	}
}

func medianAllocations(values []measurement) string {
	if values[0].allocByte == 0 {
		return ""
	}
	ordered := append([]measurement(nil), values...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].allocByte < ordered[j].allocByte })
	return strconv.FormatFloat(ordered[len(ordered)/2].allocByte, 'f', 0, 64)
}
