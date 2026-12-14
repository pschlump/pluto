package verification

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/pschlump/pluto/analysis"
	"github.com/pschlump/pluto/search"
)

func TestPhase52AnalysisSearchRegression(t *testing.T) {
	synonyms, err := analysis.SynonymFilter(map[string][][]string{"go": {{"golang"}}})
	if err != nil {
		t.Fatal(err)
	}
	pipeline := analysis.New(analysis.WhitespaceTokenizer, analysis.LowerCaseFilter(), analysis.StopWordsFilter("the"), synonyms)
	tokens := pipeline.Analyze("the Go language")
	if got, want := analysis.Terms(tokens), []string{"go", "golang", "language"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("terms = %v, want %v", got, want)
	}
	if tokens[0].PositionIncrement != 2 || tokens[1].PositionIncrement != 0 || tokens[2].PositionIncrement != 1 {
		t.Fatalf("position increments = %#v", tokens)
	}
	documents := make([]search.Document[int], 12)
	for number := range documents {
		documents[number] = search.Document[int]{ID: number, Fields: []search.Field{
			search.Text("body", "the go language", true),
		}}
	}
	index, err := search.New(documents)
	if err != nil {
		t.Fatal(err)
	}
	for range 10 {
		hits, err := index.Search(search.Phrase("body", "go language"), 5)
		if err != nil {
			t.Fatal(err)
		}
		if len(hits) != 5 {
			t.Fatalf("hits = %#v", hits)
		}
		for position, hit := range hits {
			if hit.ID != position {
				t.Fatalf("unstable hit order = %#v", hits)
			}
		}
	}
}

func TestPhase52CommittedVisibilityRegression(t *testing.T) {
	directory := t.TempDir()
	config := search.WriterConfig[string]{Directory: directory, IDs: search.StringIDCodec()}
	writer, err := search.NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	for number := range 5 {
		if _, err := writer.Add(search.Document[string]{ID: fmt.Sprint(number), Fields: []search.Field{
			search.Text("body", "durable committed text", false),
		}}); err != nil {
			t.Fatal(err)
		}
		if number == 2 {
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
	hits, err := searcher.Search(search.MatchAll(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(hits), 3; got != want {
		t.Fatalf("recovered %d documents, want %d: %#v", got, want, hits)
	}
	for _, hit := range hits {
		if hit.ID != "0" && hit.ID != "1" && hit.ID != "2" {
			t.Fatalf("uncommitted document recovered: %#v", hits)
		}
	}
}
