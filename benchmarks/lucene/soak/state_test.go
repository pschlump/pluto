/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func testDirectories(t *testing.T) string {
	t.Helper()
	directory := t.TempDir()
	for _, name := range []string{"chunks", "findings"} {
		if err := os.MkdirAll(filepath.Join(directory, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return directory
}

func TestCheckpointRestartAndTornJournal(t *testing.T) {
	directory := testDirectories(t)
	config := campaign{Seed: 42, Deadline: time.Now().Add(time.Hour)}
	saved, err := runChunk(context.Background(), directory, config, 2)
	if err != nil || saved.NextCase != 2 {
		t.Fatalf("first chunk = %#v, %v", saved, err)
	}
	saved, err = runChunk(context.Background(), directory, config, 2)
	if err != nil || saved.NextCase != 4 {
		t.Fatalf("second chunk = %#v, %v", saved, err)
	}
	torn := filepath.Join(directory, "chunks", "torn.jsonl")
	contents := "{\"case\":4,\"seconds\":0.25,\"ok\":true}\n{\"case\":5"
	if err := os.WriteFile(torn, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	replayed, err := replayJournals(directory, saved)
	if err != nil || replayed.NextCase != 5 || replayed.Completed != 5 || replayed.ActiveTime != saved.ActiveTime+0.25 {
		t.Fatalf("replayed = %#v, %v", replayed, err)
	}
	again, err := replayJournals(directory, replayed)
	if err != nil || again != replayed {
		t.Fatalf("duplicate replay = %#v, want %#v, %v", again, replayed, err)
	}
	info, err := os.Stat(torn)
	if err != nil || info.Size() != int64(len("{\"case\":4,\"seconds\":0.25,\"ok\":true}\n")) {
		t.Fatalf("torn journal was not truncated: %v, %v", info, err)
	}
}

func TestStopFindingAndFixedDeadline(t *testing.T) {
	directory := testDirectories(t)
	first, err := loadCampaign(directory, 99, 1, "revision")
	if err != nil {
		t.Fatal(err)
	}
	second, err := loadCampaign(directory, 99, 100, "other")
	if err != nil || !second.Deadline.Equal(first.Deadline) || second.Revision != "revision" {
		t.Fatalf("campaign extended or replaced: %#v, %v", second, err)
	}
	if err := os.WriteFile(filepath.Join(directory, "stop"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	saved, err := runChunk(context.Background(), directory, first, 2)
	if err != nil || saved.Completed != 0 {
		t.Fatalf("stop file did not pause: %#v, %v", saved, err)
	}
	runErr := errors.New("deterministic failure")
	if err := saveFinding(directory, first, 7, runErr); err != nil {
		t.Fatal(err)
	}
	if err := saveFinding(directory, first, 8, runErr); err != nil {
		t.Fatal(err)
	}
	paths, err := filepath.Glob(filepath.Join(directory, "findings", "*.json"))
	if err != nil || len(paths) != 1 {
		t.Fatalf("findings = %v, %v", paths, err)
	}
	contents, _ := os.ReadFile(paths[0])
	var savedFinding finding
	if err := json.Unmarshal(contents, &savedFinding); err != nil || len(savedFinding.Cases) != 2 {
		t.Fatalf("finding = %#v, %v", savedFinding, err)
	}
}

func TestLockAndDeterministicCases(t *testing.T) {
	directory := testDirectories(t)
	release, err := acquireLock(directory)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := acquireLock(directory); err == nil {
		t.Fatal("live lock was acquired twice")
	}
	release()
	release, err = acquireLock(directory)
	if err != nil {
		t.Fatal(err)
	}
	release()
	for caseNumber := range uint64(9) {
		if err := executeCase(42, caseNumber); err != nil {
			t.Fatalf("case %d: %v", caseNumber, err)
		}
	}
}

func TestBatteryWatchdogPausesAndResumes(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash unavailable")
	}
	directory := testDirectories(t)
	helper := filepath.Join(t.TempDir(), "battery-check")
	script := `#!/bin/bash
count_file="$0.count"
count=0
[[ -f "$count_file" ]] && count=$(cat "$count_file")
count=$((count+1))
echo "$count" > "$count_file"
if [[ $count == 1 ]]; then exit 1; fi
exit 0
`
	if err := os.WriteFile(helper, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "../run-soak.sh")
	command.Dir = "."
	command.Env = append(os.Environ(), "SOAK_STATE="+directory, "SOAK_BATTERY_HELPER="+helper, "SOAK_POLL_SECONDS=1", "SOAK_CASES=1")
	var output strings.Builder
	command.Stdout, command.Stderr = &output, &output
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(5*time.Second, func() {
		_ = os.WriteFile(filepath.Join(directory, "stop"), nil, 0o600)
		if command.Process != nil {
			_ = command.Process.Signal(syscall.SIGTERM)
		}
	})
	if err := command.Wait(); err != nil {
		t.Fatalf("watchdog: %v\n%s", err, output.String())
	}
	if !strings.Contains(output.String(), "waiting for 60%") || !strings.Contains(output.String(), "next_case=") {
		t.Fatalf("battery pause/resume output:\n%s", output.String())
	}
}
