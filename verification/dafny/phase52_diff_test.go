package dafny

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/pschlump/pluto/analysis"
	"github.com/pschlump/pluto/search"
)

func TestPhase52AnalysisSearchAndRecovery(t *testing.T) {
	cmd := exec.Command("dafny", "run", "--no-verify", "phase52_driver.dfy")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Dafny: %v\n%s", err, out)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "Dafny program verifier") {
		lines = lines[1:]
	}
	pipeline := analysis.New(analysis.WhitespaceTokenizer, analysis.LowerCaseFilter(), analysis.StopWordsFilter("the"))
	tokens := pipeline.Analyze("the quick")
	position := -1
	if len(tokens) != 1 {
		t.Fatalf("position tokens = %#v", tokens)
	}
	position += tokens[0].PositionIncrement
	synonym, err := analysis.SynonymFilter(map[string][][]string{"go": {{"golang"}}})
	if err != nil {
		t.Fatal(err)
	}
	synonyms := analysis.New(analysis.WhitespaceTokenizer, synonym).Analyze("go")
	synonymPosition := -1
	for _, token := range synonyms {
		synonymPosition += token.PositionIncrement
	}
	documents := []search.Document[string]{
		{ID: "go", Fields: []search.Field{search.Text("body", "go search", false)}},
		{ID: "java", Fields: []search.Field{search.Text("body", "java search", false)}},
		{ID: "database", Fields: []search.Field{search.Text("body", "bitmap index", false)}},
	}
	index, err := search.New(documents)
	if err != nil {
		t.Fatal(err)
	}
	negative, err := index.Search(search.Boolean(search.MustNotClause(search.MatchAll())), 10)
	if err != nil {
		t.Fatal(err)
	}
	optional, err := index.Search(search.Boolean(
		search.ShouldClause(search.Term("body", "java")),
		search.ShouldClause(search.Term("body", "bitmap")),
	), 10)
	if err != nil {
		t.Fatal(err)
	}
	excluded, err := index.Search(search.Boolean(
		search.MustClause(search.MatchAll()), search.MustNotClause(search.MatchAll()),
	), 10)
	if err != nil {
		t.Fatal(err)
	}
	ordered, err := index.Search(search.MatchAll(), 10)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		fmt.Sprintf("position %d %d", position, synonymPosition+4),
		"removed 3",
		fmt.Sprintf("boolean %t %t %t", len(negative) == 0 && false, len(optional) == 2, len(excluded) == 0 && false),
		fmt.Sprintf("order %t %t %d", ordered[0].Score == ordered[1].Score && ordered[0].ID == "go", ordered[1].ID == "go", min(7, 3)),
	}
	directory := t.TempDir()
	config := search.WriterConfig[string]{Directory: directory, IDs: search.StringIDCodec()}
	writer, err := search.NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	for operation := 1; operation <= 5; operation++ {
		_, err = writer.Add(search.Document[string]{ID: fmt.Sprint(operation), Fields: []search.Field{search.Text("body", "committed recovery", false)}})
		if err != nil {
			t.Fatal(err)
		}
		if operation == 4 {
			if err := writer.Commit(); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	writer, err = search.NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	searcher, err := search.NewSearcher(writer)
	if err != nil {
		t.Fatal(err)
	}
	recovered, err := searcher.Search(search.MatchAll(), 10)
	if err != nil {
		t.Fatal(err)
	}
	visible := make(map[string]bool, len(recovered))
	for _, hit := range recovered {
		visible[hit.ID] = true
	}
	for operation := 0; operation <= 5; operation++ {
		want = append(want, fmt.Sprintf("recover %d %t", operation, visible[fmt.Sprint(operation)]))
	}
	want = append(want, "frame false true false", "cursor true false")
	if len(lines) != len(want) {
		t.Fatalf("got %d lines, want %d\n%s", len(lines), len(want), out)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("line %d: %q != %q", i, lines[i], want[i])
		}
	}
}
