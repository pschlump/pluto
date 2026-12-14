/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/pschlump/pluto/bm25"
	"github.com/pschlump/pluto/search"
)

type campaign struct {
	Seed     uint64    `json:"seed"`
	Deadline time.Time `json:"deadline"`
	Revision string    `json:"revision"`
}

type progress struct {
	NextCase   uint64    `json:"next_case"`
	Completed  uint64    `json:"completed"`
	ActiveTime float64   `json:"active_seconds"`
	Updated    time.Time `json:"updated"`
}

type journalEntry struct {
	Case     uint64  `json:"case"`
	Duration float64 `json:"seconds"`
	OK       bool    `json:"ok"`
}

type finding struct {
	Seed       uint64    `json:"seed"`
	Signature  string    `json:"signature"`
	Cases      []uint64  `json:"cases"`
	Error      string    `json:"error"`
	Revision   string    `json:"revision"`
	Reproduce  string    `json:"reproduce"`
	FirstFound time.Time `json:"first_found"`
}

func acquireLock(directory string) (func(), error) {
	path := filepath.Join(directory, "lock")
	for range 2 {
		contents, err := os.ReadFile(path)
		if err == nil {
			pid, _ := strconv.Atoi(strings.TrimSpace(string(contents)))
			if pid > 0 && syscall.Kill(pid, 0) == nil {
				return nil, fmt.Errorf("soak: active runner owns %s (pid %d)", path, pid)
			}
			_ = os.Remove(path)
		}
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			if errors.Is(err, os.ErrExist) {
				continue
			}
			return nil, err
		}
		_, err = fmt.Fprintln(file, os.Getpid())
		closeErr := file.Close()
		if err != nil || closeErr != nil {
			_ = os.Remove(path)
			if err != nil {
				return nil, err
			}
			return nil, closeErr
		}
		return func() { _ = os.Remove(path) }, nil
	}
	return nil, fmt.Errorf("soak: could not acquire lock")
}

func loadCampaign(directory string, seed uint64, hours float64, revision string) (campaign, error) {
	path := filepath.Join(directory, "campaign.json")
	if contents, err := os.ReadFile(path); err == nil {
		var saved campaign
		if err := json.Unmarshal(contents, &saved); err != nil {
			return saved, err
		}
		if saved.Seed != seed || saved.Deadline.IsZero() {
			return saved, fmt.Errorf("soak: campaign seed/deadline mismatch")
		}
		return saved, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return campaign{}, err
	}
	created := campaign{Seed: seed, Deadline: time.Now().Add(time.Duration(hours * float64(time.Hour))), Revision: revision}
	return created, atomicJSON(path, created)
}

func loadProgress(directory string) (progress, error) {
	var saved progress
	contents, err := os.ReadFile(filepath.Join(directory, "soak.json"))
	if errors.Is(err, os.ErrNotExist) {
		return saved, nil
	}
	if err != nil {
		return saved, err
	}
	err = json.Unmarshal(contents, &saved)
	return saved, err
}

func replayJournals(directory string, saved progress) (progress, error) {
	paths, err := filepath.Glob(filepath.Join(directory, "chunks", "*.jsonl"))
	if err != nil {
		return saved, err
	}
	slices.Sort(paths)
	entries := make([]journalEntry, 0)
	for _, path := range paths {
		contents, err := os.ReadFile(path)
		if err != nil {
			return saved, err
		}
		valid := contents
		if len(valid) != 0 && !bytes.HasSuffix(valid, []byte{'\n'}) {
			if newline := bytes.LastIndexByte(valid, '\n'); newline >= 0 {
				valid = valid[:newline+1]
			} else {
				valid = nil
			}
			if err := os.Truncate(path, int64(len(valid))); err != nil {
				return saved, err
			}
		}
		scanner := bufio.NewScanner(bytes.NewReader(valid))
		for scanner.Scan() {
			var entry journalEntry
			if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
				return saved, fmt.Errorf("soak: invalid journal %s: %w", path, err)
			}
			entries = append(entries, entry)
		}
		if err := scanner.Err(); err != nil {
			return saved, err
		}
	}
	slices.SortStableFunc(entries, func(a, b journalEntry) int { return int(a.Case) - int(b.Case) })
	for _, entry := range entries {
		if entry.Case < saved.NextCase {
			continue
		}
		if entry.Case > saved.NextCase {
			continue
		}
		saved.NextCase++
		saved.Completed++
		saved.ActiveTime += entry.Duration
	}
	return saved, nil
}

func atomicJSON(path string, value any) error {
	contents, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	contents = append(contents, '\n')
	temporary := path + ".tmp"
	file, err := os.OpenFile(temporary, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err = file.Write(contents); err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = os.Rename(temporary, path); err != nil {
		return err
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func saveFinding(directory string, config campaign, caseNumber uint64, runErr error) error {
	digest := sha256.Sum256([]byte(runErr.Error()))
	signature := fmt.Sprintf("%x", digest[:8])
	path := filepath.Join(directory, "findings", signature+".json")
	var saved finding
	contents, err := os.ReadFile(path)
	if err == nil && json.Unmarshal(contents, &saved) == nil {
		if !slices.Contains(saved.Cases, caseNumber) {
			saved.Cases = append(saved.Cases, caseNumber)
			slices.Sort(saved.Cases)
		}
	} else {
		saved = finding{
			Seed: config.Seed, Signature: signature, Cases: []uint64{caseNumber}, Error: runErr.Error(), Revision: config.Revision,
			Reproduce:  fmt.Sprintf("go run ./benchmarks/lucene/soak -state %s -seed %d -replay-case %d", directory, config.Seed, caseNumber),
			FirstFound: time.Now().UTC(),
		}
	}
	return atomicJSON(path, saved)
}

func executeCase(seed, caseNumber uint64) (runErr error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			runErr = fmt.Errorf("panic: %v", recovered)
		}
	}()
	random := rand.New(rand.NewPCG(seed, caseNumber))
	if caseNumber%3 == 0 {
		input := randomText(random)
		_ = bm25.UnicodeWords(input)
		_, _ = search.ParseQuery("body", input)
		return nil
	}
	directory, err := os.MkdirTemp("", "pluto-soak-case-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(directory)
	config := search.WriterConfig[string]{Directory: directory, IDs: search.StringIDCodec()}
	writer, err := search.NewWriter(config)
	if err != nil {
		return err
	}
	defer writer.Close()
	model := make(map[string]string)
	for operation := range 24 {
		id := strconv.Itoa(random.IntN(12))
		body := fmt.Sprintf("document %d case %d operation %d", random.IntN(100), caseNumber, operation)
		switch random.IntN(4) {
		case 0:
			if _, exists := model[id]; exists {
				_, err = writer.Update(search.Document[string]{ID: id, Fields: []search.Field{search.Text("body", body, true)}})
			} else {
				_, err = writer.Add(search.Document[string]{ID: id, Fields: []search.Field{search.Text("body", body, true)}})
			}
			if err == nil {
				model[id] = body
			}
		case 1:
			_, err = writer.Update(search.Document[string]{ID: id, Fields: []search.Field{search.Text("body", body, true)}})
			if err == nil {
				model[id] = body
			}
		case 2:
			_, _, err = writer.Delete(id)
			if err == nil {
				delete(model, id)
			}
		case 3:
			var searcher *search.Searcher[string]
			searcher, err = search.NewSearcher(writer)
			if err == nil {
				var count int
				count, err = searcher.Count(search.MatchAll())
				if err == nil && count != len(model) {
					err = fmt.Errorf("model count %d, search count %d", len(model), count)
				}
			}
		}
		if err != nil {
			return err
		}
		if operation%8 == 7 {
			if err := writer.Commit(); err != nil {
				return err
			}
		}
	}
	if err := writer.Commit(); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	writer = nil
	_, err = search.InspectIndex(directory, search.StringIDCodec(), search.DefaultConfig())
	return err
}

func randomText(random *rand.Rand) string {
	alphabet := []rune("abc search:*?()[]\\\"'+\t\né")
	length := random.IntN(80)
	var builder strings.Builder
	for range length {
		builder.WriteRune(alphabet[random.IntN(len(alphabet))])
	}
	return builder.String()
}

func runChunk(ctx context.Context, directory string, config campaign, cases int) (progress, error) {
	saved, err := loadProgress(directory)
	if err != nil {
		return saved, err
	}
	saved, err = replayJournals(directory, saved)
	if err != nil {
		return saved, err
	}
	journalPath := filepath.Join(directory, "chunks", fmt.Sprintf("s%06d-%d.jsonl", os.Getpid(), time.Now().UnixNano()))
	journal, err := os.OpenFile(journalPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return saved, err
	}
	defer journal.Close()
	start := saved.NextCase
	lastCheckpoint := time.Now()
	for saved.NextCase-start < uint64(cases) && time.Now().Before(config.Deadline) {
		if ctx.Err() != nil {
			break
		}
		if _, err := os.Stat(filepath.Join(directory, "stop")); err == nil {
			break
		}
		caseNumber := saved.NextCase
		started := time.Now()
		runErr := executeCase(config.Seed, caseNumber)
		duration := time.Since(started).Seconds()
		if runErr != nil {
			if err := saveFinding(directory, config, caseNumber, runErr); err != nil {
				return saved, errors.Join(runErr, err)
			}
			return saved, runErr
		}
		entry := journalEntry{Case: caseNumber, Duration: duration, OK: true}
		contents, _ := json.Marshal(entry)
		if _, err := journal.Write(append(contents, '\n')); err != nil {
			return saved, err
		}
		saved.NextCase++
		saved.Completed++
		saved.ActiveTime += duration
		if time.Since(lastCheckpoint) >= time.Second {
			if err := journal.Sync(); err != nil {
				return saved, err
			}
			saved.Updated = time.Now().UTC()
			if err := atomicJSON(filepath.Join(directory, "soak.json"), saved); err != nil {
				return saved, err
			}
			lastCheckpoint = time.Now()
		}
	}
	if err := journal.Sync(); err != nil {
		return saved, err
	}
	saved.Updated = time.Now().UTC()
	return saved, atomicJSON(filepath.Join(directory, "soak.json"), saved)
}
