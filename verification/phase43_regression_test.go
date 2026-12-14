package verification

import (
	"reflect"
	"slices"
	"testing"

	"github.com/pschlump/pluto/aho_corasick"
	"github.com/pschlump/pluto/bm25"
	"github.com/pschlump/pluto/rank_fusion"
)

func TestPhase43ChunkStreamEquivalence(t *testing.T) {
	matcher, err := aho_corasick.Compile([]string{"he", "she", "hers", "e"})
	if err != nil {
		t.Fatal(err)
	}
	text := []byte("ushershe")
	want := slices.Collect(matcher.FindAll(text))
	stream := matcher.NewStream()
	var got []aho_corasick.Match
	for _, b := range text {
		got = append(got, stream.Write([]byte{b})...)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("stream matches %v != batch %v", got, want)
	}
}

func TestPhase43StableRankFusion(t *testing.T) {
	got, err := rank_fusion.FuseWeighted(60,
		rank_fusion.WeightedList[string]{IDs: []string{"a", "a", "b"}, Weight: 1},
		rank_fusion.WeightedList[string]{IDs: []string{"b", "c"}, Weight: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].ID != "b" || got[1].ID != "a" || got[2].ID != "c" {
		t.Fatalf("unexpected fusion order: %v", got)
	}
}

func TestPhase43BM25BoundedTopK(t *testing.T) {
	index, err := bm25.New([]bm25.Document[string]{{ID: "a", Text: "alpha alpha"}, {ID: "b", Text: "alpha beta"}, {ID: "c", Text: "gamma"}})
	if err != nil {
		t.Fatal(err)
	}
	hits := index.Search("alpha", 2)
	if len(hits) != 2 || hits[0].Score < hits[1].Score || hits[1].Score < 0 {
		t.Fatalf("invalid hits: %v", hits)
	}
}
