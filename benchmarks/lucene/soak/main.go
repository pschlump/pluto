/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Command soak runs bounded, deterministic, checkpointed search model cases.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"time"
)

func main() {
	directory := flag.String("state", "benchmarks/lucene/.cache/soak", "campaign state directory")
	seed := flag.Uint64("seed", 0x504c55544f, "fixed campaign seed")
	cases := flag.Int("cases", 100, "maximum cases in this chunk")
	hours := flag.Float64("campaign-hours", 168, "deadline for a new campaign")
	replay := flag.Int64("replay-case", -1, "run one case without changing campaign state")
	flag.Parse()
	if *cases <= 0 || *hours <= 0 {
		fmt.Fprintln(os.Stderr, "soak: cases and campaign hours must be positive")
		os.Exit(2)
	}
	if *replay >= 0 {
		if err := executeCase(*seed, uint64(*replay)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("case %d passed\n", *replay)
		return
	}
	for _, subdirectory := range []string{"", "chunks", "findings"} {
		if err := os.MkdirAll(filepath.Join(*directory, subdirectory), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	revision := "unknown"
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" {
				revision = setting.Value
			}
		}
	}
	config, err := loadCampaign(*directory, *seed, *hours, revision)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	release, err := acquireLock(*directory)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer release()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	started := time.Now()
	saved, err := runChunk(ctx, *directory, config, *cases)
	fmt.Printf("next_case=%d completed=%d active_seconds=%.3f chunk_seconds=%.3f deadline=%s\n",
		saved.NextCase, saved.Completed, saved.ActiveTime, time.Since(started).Seconds(), config.Deadline.UTC().Format(time.RFC3339))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if time.Now().After(config.Deadline) {
		fmt.Println("campaign deadline reached")
		os.Exit(4)
	}
}
