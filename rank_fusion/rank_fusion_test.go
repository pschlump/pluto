package rank_fusion_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/pschlump/pluto/rank_fusion"
)

func TestFuseScoresDuplicatesAndTies(t *testing.T) {
	got := rank_fusion.Fuse([]string{"a", "b", "a"}, []string{"b", "c"})
	if len(got) != 3 || got[0].ID != "b" || got[1].ID != "a" || got[2].ID != "c" {
		t.Fatalf("results=%v", got)
	}
	wantB := 1.0/62 + 1.0/61
	if math.Abs(got[0].Score-wantB) > 1e-15 {
		t.Fatalf("score=%g want=%g", got[0].Score, wantB)
	}
	if got[1].Score != 1.0/61 || got[2].Score != 1.0/62 {
		t.Fatal("duplicate ID counted twice")
	}
	tied := rank_fusion.Fuse([]string{"first"}, []string{"second"})
	if tied[0].ID != "first" || tied[1].ID != "second" {
		t.Fatal("first-appearance tie order")
	}
}

func TestWeightedAndInvalid(t *testing.T) {
	got, err := rank_fusion.FuseWeighted(0,
		rank_fusion.WeightedList[int]{IDs: []int{1, 2}, Weight: 2},
		rank_fusion.WeightedList[int]{IDs: []int{2, 1}, Weight: 1},
	)
	if err != nil || len(got) != 2 || got[0].ID != 1 || got[0].Score != 2.5 || got[1].Score != 2 {
		t.Fatalf("weighted=%v err=%v", got, err)
	}
	for _, k := range []float64{-1, math.NaN(), math.Inf(1)} {
		if _, err := rank_fusion.FuseWeighted(k, rank_fusion.WeightedList[int]{Weight: 1}); err == nil {
			t.Fatal("invalid k")
		}
	}
	if _, err := rank_fusion.FuseWeighted(60, rank_fusion.WeightedList[int]{IDs: []int{1}, Weight: -1}); err == nil {
		t.Fatal("negative weight")
	}
	empty := rank_fusion.Fuse[int]()
	if !reflect.DeepEqual(empty, []rank_fusion.Result[int]{}) {
		t.Fatalf("empty=%#v", empty)
	}
}
