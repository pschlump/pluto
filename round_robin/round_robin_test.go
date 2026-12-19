package round_robin_test

import (
	"fmt"
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/pschlump/pluto/round_robin"
)

func TestRoundRobinEveryPairOnce(t *testing.T) {
	for n := 0; n <= 64; n++ {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			participants := make([]string, n)
			for i := range participants {
				participants[i] = fmt.Sprintf("p%d", i)
			}
			original := append([]string(nil), participants...)
			rounds := round_robin.Schedule(participants)
			if !slices.Equal(participants, original) {
				t.Fatal("input was modified")
			}
			wantRounds := 0
			if n >= 2 {
				wantRounds = n - 1
				if n%2 != 0 {
					wantRounds = n
				}
			}
			if len(rounds) != wantRounds {
				t.Fatalf("rounds=%d, want %d", len(rounds), wantRounds)
			}
			pairs := make(map[[2]int]int)
			byes := make(map[int]int)
			for roundIndex, round := range rounds {
				seen := make(map[int]bool)
				for _, match := range round.Matches {
					a, b := match.AIndex, match.BIndex
					if a < 0 || a >= n || b < 0 || b >= n || a == b {
						t.Fatalf("round %d invalid match: %#v", roundIndex, match)
					}
					if seen[a] || seen[b] {
						t.Fatalf("round %d repeated participant: %#v", roundIndex, match)
					}
					seen[a], seen[b] = true, true
					if match.A != participants[a] || match.B != participants[b] {
						t.Fatalf("round %d labels do not match indexes: %#v", roundIndex, match)
					}
					if a > b {
						a, b = b, a
					}
					pairs[[2]int{a, b}]++
				}
				if n%2 != 0 {
					if !round.HasBye || round.ByeIndex < 0 || round.ByeIndex >= n || seen[round.ByeIndex] {
						t.Fatalf("round %d invalid bye: %#v", roundIndex, round)
					}
					if round.Bye != participants[round.ByeIndex] {
						t.Fatalf("round %d bye label mismatch", roundIndex)
					}
					byes[round.ByeIndex]++
					if len(round.Matches) != (n-1)/2 {
						t.Fatalf("round %d matches=%d", roundIndex, len(round.Matches))
					}
				} else {
					if round.HasBye || round.ByeIndex != -1 || len(round.Matches) != n/2 {
						t.Fatalf("round %d unexpected bye/match count: %#v", roundIndex, round)
					}
				}
			}
			if len(pairs) != n*(n-1)/2 {
				t.Fatalf("pairs=%d, want %d", len(pairs), n*(n-1)/2)
			}
			for pair, count := range pairs {
				if count != 1 {
					t.Fatalf("pair %v occurs %d times", pair, count)
				}
			}
			if n%2 != 0 && n >= 3 {
				if len(byes) != n {
					t.Fatalf("byes=%d, want %d", len(byes), n)
				}
				for participant, count := range byes {
					if count != 1 {
						t.Fatalf("participant %d has %d byes", participant, count)
					}
				}
			}
		})
	}
}

func TestRoundRobinDeterministicCircleOrder(t *testing.T) {
	got := round_robin.Schedule([]string{"a", "b", "c", "d"})
	want := [][]string{{"a", "d", "b", "c"}, {"a", "c", "d", "b"}, {"a", "b", "c", "d"}}
	for roundIndex, round := range got {
		var values []string
		for _, match := range round.Matches {
			values = append(values, match.A, match.B)
		}
		if !reflect.DeepEqual(values, want[roundIndex]) {
			t.Fatalf("round %d=%v, want %v", roundIndex, values, want[roundIndex])
		}
	}
	second := round_robin.Schedule([]string{"a", "b", "c", "d"})
	if !reflect.DeepEqual(got, second) {
		t.Fatal("equal inputs produced different schedules")
	}
}

func TestRoundRobinEqualLabelsRemainDistinctPositions(t *testing.T) {
	rounds := round_robin.Schedule([]string{"x", "x", "x"})
	pairs := make(map[[2]int]bool)
	for _, round := range rounds {
		for _, match := range round.Matches {
			a, b := match.AIndex, match.BIndex
			if a > b {
				a, b = b, a
			}
			pairs[[2]int{a, b}] = true
		}
	}
	if len(pairs) != 3 {
		t.Fatalf("equal labels lost positional pairs: %v", pairs)
	}
}

func TestRoundRobinConcurrentIndependentCalls(t *testing.T) {
	participants := []int{0, 1, 2, 3, 4, 5, 6, 7, 8}
	want := round_robin.Schedule(participants)
	var wg sync.WaitGroup
	for worker := 0; worker < 12; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for iteration := 0; iteration < 50; iteration++ {
				if got := round_robin.Schedule(participants); !reflect.DeepEqual(got, want) {
					t.Error("concurrent schedule differs")
					return
				}
			}
		}()
	}
	wg.Wait()
}

func BenchmarkRoundRobin(b *testing.B) {
	for _, n := range []int{16, 128} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			participants := make([]int, n)
			for i := range participants {
				participants[i] = i
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = round_robin.Schedule(participants)
			}
		})
	}
}
