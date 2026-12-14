/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Command relevance runs the pinned BEIR NFCorpus relevance contract.
package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/pschlump/pluto/bm25"
	"github.com/pschlump/pluto/search"
)

const (
	corpusURL    = "https://public.ukp.informatik.tu-darmstadt.de/thakur/BEIR/datasets/nfcorpus.zip"
	corpusDigest = "efe5be03f8c5b86a5870102d0599d227c8c6e2484328e68c6522560385671b0b"
)

type record struct {
	ID    string `json:"_id"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

type relevanceResult struct {
	Source          string  `json:"source"`
	SHA256          string  `json:"sha256"`
	License         string  `json:"license"`
	Documents       int     `json:"documents"`
	Queries         int     `json:"queries"`
	NDCG10          float64 `json:"ndcg_at_10"`
	MRR             float64 `json:"mrr"`
	Recall10        float64 `json:"recall_at_10"`
	Recall100       float64 `json:"recall_at_100"`
	IndexingSeconds float64 `json:"indexing_seconds"`
	QueryMicros     float64 `json:"query_micros"`
	OracleChecked   bool    `json:"oracle_checked"`
}

type naiveDocument struct {
	id        string
	length    int
	frequency map[string]int
}

func main() {
	cache := flag.String("cache", "benchmarks/lucene/.cache/corpora/nfcorpus.zip", "pinned corpus archive")
	output := flag.String("output", "benchmarks/lucene/.cache/results/relevance.json", "result JSON")
	flag.Parse()
	if err := run(*cache, *output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(cache, output string) error {
	if err := downloadPinned(cache); err != nil {
		return err
	}
	archive, err := zip.OpenReader(cache)
	if err != nil {
		return err
	}
	defer archive.Close()
	corpusData, err := zipFile(archive, "nfcorpus/corpus.jsonl")
	if err != nil {
		return err
	}
	queryData, err := zipFile(archive, "nfcorpus/queries.jsonl")
	if err != nil {
		return err
	}
	qrelData, err := zipFile(archive, "nfcorpus/qrels/test.tsv")
	if err != nil {
		return err
	}
	documents, naive, err := parseCorpus(corpusData)
	if err != nil {
		return err
	}
	queries, err := parseQueries(queryData)
	if err != nil {
		return err
	}
	qrels, err := parseQrels(qrelData)
	if err != nil {
		return err
	}
	started := time.Now()
	index, err := search.New(documents)
	if err != nil {
		return err
	}
	indexing := time.Since(started)
	result := relevanceResult{
		Source: corpusURL, SHA256: corpusDigest, License: "BEIR distribution; original NFCorpus authors retain dataset licensing",
		Documents: len(documents), IndexingSeconds: indexing.Seconds(), OracleChecked: true,
	}
	var engineDuration time.Duration
	for _, query := range queries {
		relevant := qrels[query.ID]
		if len(relevant) == 0 {
			continue
		}
		queryStarted := time.Now()
		hits, err := index.Search(search.Match("body", query.Text), 100)
		engineDuration += time.Since(queryStarted)
		if err != nil {
			return err
		}
		expected := naiveSearch(naive, query.Text, 100)
		if !sameHits(hits, expected) {
			return fmt.Errorf("relevance oracle mismatch for query %s", query.ID)
		}
		result.NDCG10 += ndcg(hits, relevant, 10)
		result.MRR += reciprocalRank(hits, relevant)
		result.Recall10 += recall(hits, relevant, 10)
		result.Recall100 += recall(hits, relevant, 100)
		result.Queries++
	}
	if result.Queries == 0 {
		return fmt.Errorf("relevance: no judged queries")
	}
	result.NDCG10 /= float64(result.Queries)
	result.MRR /= float64(result.Queries)
	result.Recall10 /= float64(result.Queries)
	result.Recall100 /= float64(result.Queries)
	result.QueryMicros = engineDuration.Seconds() * 1e6 / float64(result.Queries)
	contents, _ := json.MarshalIndent(result, "", "  ")
	contents = append(contents, '\n')
	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(output, contents, 0o600); err != nil {
		return err
	}
	fmt.Printf("documents=%d queries=%d nDCG@10=%.4f MRR=%.4f recall@10=%.4f recall@100=%.4f indexing=%.3fs query=%.1fus\n",
		result.Documents, result.Queries, result.NDCG10, result.MRR, result.Recall10, result.Recall100, result.IndexingSeconds, result.QueryMicros)
	return nil
}

func downloadPinned(path string) error {
	if contents, err := os.ReadFile(path); err == nil {
		if fmt.Sprintf("%x", sha256.Sum256(contents)) == corpusDigest {
			return nil
		}
		return fmt.Errorf("relevance: cached corpus digest mismatch")
	}
	response, err := http.Get(corpusURL)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("relevance: download %s", response.Status)
	}
	contents, err := io.ReadAll(io.LimitReader(response.Body, 16<<20))
	if err != nil {
		return err
	}
	if fmt.Sprintf("%x", sha256.Sum256(contents)) != corpusDigest {
		return fmt.Errorf("relevance: downloaded corpus digest mismatch")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, contents, 0o600)
}

func zipFile(archive *zip.ReadCloser, name string) ([]byte, error) {
	for _, file := range archive.File {
		if file.Name == name {
			if file.UncompressedSize64 > 32<<20 {
				return nil, fmt.Errorf("relevance: oversized %s", name)
			}
			reader, err := file.Open()
			if err != nil {
				return nil, err
			}
			defer reader.Close()
			return io.ReadAll(reader)
		}
	}
	return nil, fmt.Errorf("relevance: missing %s", name)
}

func parseCorpus(contents []byte) ([]search.Document[string], []naiveDocument, error) {
	scanner := bufio.NewScanner(bytes.NewReader(contents))
	documents := make([]search.Document[string], 0)
	naive := make([]naiveDocument, 0)
	for scanner.Scan() {
		var entry record
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			return nil, nil, err
		}
		text := entry.Title + " " + entry.Text
		documents = append(documents, search.Document[string]{ID: entry.ID, Fields: []search.Field{search.Text("body", text, false)}})
		tokens := bm25.UnicodeWords(text)
		frequency := make(map[string]int)
		for _, token := range tokens {
			frequency[token]++
		}
		naive = append(naive, naiveDocument{id: entry.ID, length: len(tokens), frequency: frequency})
	}
	return documents, naive, scanner.Err()
}

func parseQueries(contents []byte) ([]record, error) {
	var queries []record
	scanner := bufio.NewScanner(bytes.NewReader(contents))
	for scanner.Scan() {
		var entry record
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			return nil, err
		}
		queries = append(queries, entry)
	}
	return queries, scanner.Err()
}

func parseQrels(contents []byte) (map[string]map[string]int, error) {
	result := make(map[string]map[string]int)
	scanner := bufio.NewScanner(bytes.NewReader(contents))
	for line := 0; scanner.Scan(); line++ {
		if line == 0 && strings.Contains(scanner.Text(), "query") {
			continue
		}
		fields := strings.Fields(scanner.Text())
		if len(fields) != 3 {
			return nil, fmt.Errorf("relevance: invalid qrel line %d", line+1)
		}
		score, err := strconv.Atoi(fields[2])
		if err != nil {
			return nil, err
		}
		if result[fields[0]] == nil {
			result[fields[0]] = make(map[string]int)
		}
		result[fields[0]][fields[1]] = score
	}
	return result, scanner.Err()
}

func naiveSearch(documents []naiveDocument, query string, limit int) []search.Hit[string] {
	terms := unique(bm25.UnicodeWords(query))
	average := 0.0
	documentFrequency := make(map[string]int)
	for _, document := range documents {
		average += float64(document.length)
		for _, term := range terms {
			if document.frequency[term] != 0 {
				documentFrequency[term]++
			}
		}
	}
	average /= float64(len(documents))
	hits := make([]search.Hit[string], 0)
	for _, document := range documents {
		score := 0.0
		for _, term := range terms {
			frequency := document.frequency[term]
			if frequency == 0 {
				continue
			}
			df := documentFrequency[term]
			idf := searchInverseDocumentFrequency(len(documents), df)
			normalization := 0.25 + 0.75*float64(document.length)/average
			score += idf * float64(frequency) * 2.2 / (float64(frequency) + 1.2*normalization)
		}
		if score != 0 {
			hits = append(hits, search.Hit[string]{ID: document.id, Score: score})
		}
	}
	slices.SortStableFunc(hits, func(a, b search.Hit[string]) int {
		if a.Score > b.Score {
			return -1
		}
		if a.Score < b.Score {
			return 1
		}
		return 0
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits
}

func searchInverseDocumentFrequency(documents, frequency int) float64 {
	return math.Log1p((float64(documents-frequency) + 0.5) / (float64(frequency) + 0.5))
}

func unique(values []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value != "" && !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return result
}

func sameHits(a, b []search.Hit[string]) bool {
	return slices.Equal(a, b)
}

func ndcg(hits []search.Hit[string], relevant map[string]int, limit int) float64 {
	dcg, ideal := 0.0, 0.0
	grades := make([]int, 0, len(relevant))
	for _, grade := range relevant {
		grades = append(grades, grade)
	}
	slices.Sort(grades)
	slices.Reverse(grades)
	for position := 0; position < limit; position++ {
		if position < len(hits) {
			dcg += (float64(int(1)<<relevant[hits[position].ID]) - 1) / log2(position+2)
		}
		if position < len(grades) {
			ideal += (float64(int(1)<<grades[position]) - 1) / log2(position+2)
		}
	}
	if ideal == 0 {
		return 0
	}
	return dcg / ideal
}

func reciprocalRank(hits []search.Hit[string], relevant map[string]int) float64 {
	for position, hit := range hits {
		if relevant[hit.ID] > 0 {
			return 1 / float64(position+1)
		}
	}
	return 0
}

func recall(hits []search.Hit[string], relevant map[string]int, limit int) float64 {
	found, total := 0, 0
	for _, grade := range relevant {
		if grade > 0 {
			total++
		}
	}
	for position, hit := range hits {
		if position < limit && relevant[hit.ID] > 0 {
			found++
		}
	}
	if total == 0 {
		return 0
	}
	return float64(found) / float64(total)
}

func log2(value int) float64 {
	return math.Log2(float64(value))
}
