/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Command workloadbudget checks opt-in local Go workload regression budgets.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

type metric struct {
	Mean float64 `json:"mean"`
	P95  float64 `json:"p95"`
	P99  float64 `json:"p99"`
}

type report struct {
	Documents      int               `json:"documents"`
	Architecture   string            `json:"architecture"`
	SteadyRSSBytes uint64            `json:"steady_rss_bytes"`
	Metrics        map[string]metric `json:"metrics"`
}

type limit struct {
	MaxMeanMicros float64 `json:"max_mean_us"`
	MaxP95Micros  float64 `json:"max_p95_us"`
	MaxP99Micros  float64 `json:"max_p99_us"`
}

type budget struct {
	Host            string           `json:"host"`
	Architecture    string           `json:"architecture"`
	Documents       int              `json:"documents"`
	MaxSteadyRSSMiB float64          `json:"max_steady_rss_mib"`
	Metrics         map[string]limit `json:"metrics"`
}

func main() {
	results := flag.String("results", "", "workload result directory")
	config := flag.String("config", "", "budget JSON")
	flag.Parse()
	if err := check(*results, *config); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Workload budgets passed")
}

func check(directory, path string) error {
	if directory == "" || path == "" {
		return fmt.Errorf("workloadbudget: -results and -config are required")
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var limits budget
	if err := json.Unmarshal(contents, &limits); err != nil {
		return err
	}
	host, _ := os.Hostname()
	if limits.Host != "" && !strings.HasPrefix(host, limits.Host) {
		return fmt.Errorf("workloadbudget: host %q does not match %q", host, limits.Host)
	}
	paths, err := filepath.Glob(filepath.Join(directory, "go-*.json"))
	if err != nil || len(paths) == 0 {
		return fmt.Errorf("workloadbudget: no Go reports: %w", err)
	}
	slices.Sort(paths)
	values := make(map[string][]metric)
	rss := make([]float64, 0, len(paths))
	for _, path := range paths {
		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var current report
		if err := json.Unmarshal(contents, &current); err != nil {
			return err
		}
		if current.Documents != limits.Documents || current.Architecture != limits.Architecture || limits.Architecture != runtime.GOARCH {
			return fmt.Errorf("workloadbudget: report configuration mismatch in %s", path)
		}
		for name, value := range current.Metrics {
			values[name] = append(values[name], value)
		}
		rss = append(rss, float64(current.SteadyRSSBytes)/(1024*1024))
	}
	for name, allowed := range limits.Metrics {
		observed := values[name]
		if len(observed) != len(paths) {
			return fmt.Errorf("workloadbudget: metric %s missing from a trial", name)
		}
		mean := medianMetric(observed, func(value metric) float64 { return value.Mean })
		p95 := medianMetric(observed, func(value metric) float64 { return value.P95 })
		p99 := medianMetric(observed, func(value metric) float64 { return value.P99 })
		if allowed.MaxMeanMicros > 0 && mean > allowed.MaxMeanMicros || allowed.MaxP95Micros > 0 && p95 > allowed.MaxP95Micros || allowed.MaxP99Micros > 0 && p99 > allowed.MaxP99Micros {
			return fmt.Errorf("workloadbudget: %s mean/p95/p99 %.3f/%.3f/%.3f us exceeds %.3f/%.3f/%.3f", name, mean, p95, p99, allowed.MaxMeanMicros, allowed.MaxP95Micros, allowed.MaxP99Micros)
		}
	}
	if limits.MaxSteadyRSSMiB > 0 && median(rss) > limits.MaxSteadyRSSMiB {
		return fmt.Errorf("workloadbudget: query-workload RSS %.3f MiB exceeds %.3f", median(rss), limits.MaxSteadyRSSMiB)
	}
	return nil
}

func medianMetric(values []metric, selectValue func(metric) float64) float64 {
	selected := make([]float64, len(values))
	for position, value := range values {
		selected[position] = selectValue(value)
	}
	return median(selected)
}

func median(values []float64) float64 {
	ordered := slices.Clone(values)
	slices.Sort(ordered)
	middle := len(ordered) / 2
	if len(ordered)%2 == 1 {
		return ordered[middle]
	}
	return (ordered[middle-1] + ordered[middle]) / 2
}
