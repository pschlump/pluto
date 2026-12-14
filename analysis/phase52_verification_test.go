package analysis

import (
	"reflect"
	"sync"
	"testing"
)

func TestPhase52UnicodeOffsetsAndRemovedPositionGaps(t *testing.T) {
	pipeline := New(UnicodeWordsTokenizer, LowerCaseFilter(), ASCIIFoldFilter(), StopWordsFilter("the"))
	tokens := pipeline.Analyze("Café the naïve")
	if got, want := Terms(tokens), []string{"cafe", "naive"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("terms = %v, want %v", got, want)
	}
	if tokens[0].StartOffset != 0 || tokens[0].EndOffset != 5 || tokens[0].PositionIncrement != 1 {
		t.Fatalf("first token = %#v", tokens[0])
	}
	if tokens[1].StartOffset != 10 || tokens[1].EndOffset != 16 || tokens[1].PositionIncrement != 2 {
		t.Fatalf("second token = %#v", tokens[1])
	}
	tokens = New(WhitespaceTokenizer, StopWordsFilter("the", "and")).Analyze("the and quick")
	if len(tokens) != 1 || tokens[0].PositionIncrement != 3 {
		t.Fatalf("consecutive removed-token gap = %#v, want increment 3", tokens)
	}
}

func TestPhase52StructuredFiltersRespectGapsAndUTF8(t *testing.T) {
	shingle, err := ShingleFilter(2, " ", true)
	if err != nil {
		t.Fatal(err)
	}
	tokens := New(WhitespaceTokenizer, StopWordsFilter("the"), shingle).Analyze("a the b")
	if got, want := Terms(tokens), []string{"a", "b"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("gap-crossing shingles = %v, want %v", got, want)
	}
	ngram, err := NGramFilter(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	tokens = New(WhitespaceTokenizer, ngram).Analyze("é abc")
	if got, want := Terms(tokens), []string{"ab", "bc"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ngrams = %v, want %v", got, want)
	}
	if tokens[0].StartOffset != 3 || tokens[0].EndOffset != 5 || tokens[0].PositionIncrement != 2 {
		t.Fatalf("first retained ngram = %#v", tokens[0])
	}
	if tokens[1].StartOffset != 4 || tokens[1].EndOffset != 6 || tokens[1].PositionIncrement != 0 {
		t.Fatalf("second retained ngram = %#v", tokens[1])
	}
}

func TestPhase52PipelineCopiesFiltersAndSupportsConcurrentAnalysis(t *testing.T) {
	filters := []TokenFilter{LowerCaseFilter()}
	pipeline := New(UnicodeWordsTokenizer, filters...)
	filters[0] = func(tokens []Token) []Token { return nil }
	if got, want := Terms(pipeline.Analyze("Go SEARCH")), []string{"go", "search"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("terms after caller mutation = %v, want %v", got, want)
	}
	var wait sync.WaitGroup
	for range 16 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for range 100 {
				tokens := pipeline.Analyze("Go SEARCH")
				if got := Terms(tokens); !reflect.DeepEqual(got, []string{"go", "search"}) {
					t.Errorf("concurrent terms = %v", got)
					return
				}
			}
		}()
	}
	wait.Wait()
}
