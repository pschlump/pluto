package verification

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"slices"
	"testing"

	"github.com/pschlump/pluto/game_search"
	"github.com/pschlump/pluto/round_robin"
)

type phase58Node struct {
	eval     int
	children []phase58Node
}

type phase58Game struct {
	root    *phase58Node
	current *phase58Node
	history []*phase58Node
}

func (g *phase58Game) LegalMoves() []int {
	moves := make([]int, len(g.current.children))
	for i := range moves {
		moves[i] = i
	}
	return moves
}
func (g *phase58Game) Apply(move int) error {
	g.history = append(g.history, g.current)
	g.current = &g.current.children[move]
	return nil
}
func (g *phase58Game) Undo(move int) error {
	g.current = g.history[len(g.history)-1]
	g.history = g.history[:len(g.history)-1]
	return nil
}
func (g *phase58Game) Terminal() bool    { return len(g.current.children) == 0 }
func (g *phase58Game) Evaluate() float64 { return float64(g.current.eval) }

func phase58Reference(node *phase58Node, depth int, order []int) (score int, move int, hasMove bool, nodes uint64) {
	nodes = 1
	if depth == 0 || len(node.children) == 0 {
		return node.eval, 0, false, nodes
	}
	if order == nil {
		order = make([]int, len(node.children))
		for i := range order {
			order[i] = i
		}
	}
	score = math.MinInt
	for _, childIndex := range order {
		childScore, _, _, childNodes := phase58Reference(&node.children[childIndex], depth-1, nil)
		nodes += childNodes
		childScore = -childScore
		if !hasMove || childScore > score {
			score, move, hasMove = childScore, childIndex, true
		}
	}
	return
}

func phase58ReferenceOrdered(node *phase58Node, depth int, priorities []float64) (score int, move int, hasMove bool, nodes uint64) {
	nodes = 1
	if depth == 0 || len(node.children) == 0 {
		return node.eval, 0, false, nodes
	}
	score = math.MinInt
	for _, childIndex := range phase58Order(len(node.children), priorities) {
		childScore, _, _, childNodes := phase58ReferenceOrdered(&node.children[childIndex], depth-1, priorities)
		nodes += childNodes
		childScore = -childScore
		if !hasMove || childScore > score {
			score, move, hasMove = childScore, childIndex, true
		}
	}
	return
}

func phase58Order(n int, priorities []float64) []int {
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		if priorities[a] > priorities[b] {
			return -1
		}
		if priorities[a] < priorities[b] {
			return 1
		}
		return 0
	})
	return order
}

func phase58Tree(rng *rand.Rand, depth int) phase58Node {
	node := phase58Node{eval: rng.Intn(41) - 20}
	if depth > 0 {
		for range rng.Intn(4) {
			node.children = append(node.children, phase58Tree(rng, depth-1))
		}
	}
	return node
}

func TestPhase58GameSearchDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(58))
	sawPrune := false
	for trial := range 500 {
		root := phase58Tree(rng, rng.Intn(6))
		for depth := 0; depth <= 6; depth++ {
			game := &phase58Game{root: &root, current: &root}
			before := fmt.Sprint(root)
			wantScore, wantMove, wantHasMove, wantNodes := phase58Reference(&root, depth, nil)
			got, err := game_search.Minimax(context.Background(), game, depth)
			if err != nil {
				if errors.Is(err, game_search.ErrNoMoves) && len(root.children) == 0 && depth > 0 {
					t.Fatal("terminal root was rejected")
				}
				t.Fatalf("trial %d depth %d Minimax: %v", trial, depth, err)
			}
			if int(got.Score) != wantScore || got.Move != wantMove || got.HasMove != wantHasMove || got.Nodes != wantNodes {
				t.Fatalf("trial %d depth %d Minimax=%+v want score=%d move=%d has=%v nodes=%d", trial, depth, got, wantScore, wantMove, wantHasMove, wantNodes)
			}
			if fmt.Sprint(root) != before || game.current != &root || len(game.history) != 0 {
				t.Fatal("Minimax did not restore the position")
			}
			ab, err := game_search.AlphaBeta(context.Background(), game, depth, nil)
			if err != nil || ab.Score != got.Score || ab.Move != got.Move || ab.HasMove != got.HasMove || ab.Nodes > got.Nodes {
				t.Fatalf("trial %d depth %d AlphaBeta=%+v err=%v Minimax=%+v", trial, depth, ab, err, got)
			}
			if fmt.Sprint(root) != before || game.current != &root || len(game.history) != 0 {
				t.Fatal("AlphaBeta did not restore the position")
			}
			sawPrune = sawPrune || ab.Nodes < got.Nodes

			priorities := make([]float64, 4)
			for i := range priorities {
				priorities[i] = float64(rng.Intn(4))
			}
			wantOrderedScore, wantOrderedMove, wantOrderedHas, _ := phase58ReferenceOrdered(&root, depth, priorities)
			orderedAB, err := game_search.AlphaBeta(context.Background(), game, depth, func(move int) float64 { return priorities[move] })
			if err != nil || int(orderedAB.Score) != wantOrderedScore || orderedAB.Move != wantOrderedMove || orderedAB.HasMove != wantOrderedHas {
				t.Fatalf("ordered search=%+v err=%v want score=%d move=%d has=%v", orderedAB, err, wantOrderedScore, wantOrderedMove, wantOrderedHas)
			}
		}
	}
	if !sawPrune {
		t.Fatal("AlphaBeta never pruned a node")
	}
}

type phase58NoMoves struct{ phase58Game }

func (g *phase58NoMoves) Terminal() bool { return false }

func TestPhase58GameSearchDefensiveBehavior(t *testing.T) {
	root := phase58Node{eval: 7}
	game := &phase58Game{root: &root, current: &root}
	if _, err := game_search.Minimax(context.Background(), game, -1); !errors.Is(err, game_search.ErrInvalidDepth) {
		t.Fatalf("negative depth: %v", err)
	}
	if got, err := game_search.Minimax(context.Background(), game, 0); err != nil || got.Score != 7 || got.Nodes != 1 || got.HasMove {
		t.Fatalf("depth zero: %+v %v", got, err)
	}
	noMoves := &phase58NoMoves{phase58Game{root: &root, current: &root}}
	if got, err := game_search.Minimax(context.Background(), noMoves, 2); !errors.Is(err, game_search.ErrNoMoves) || got.Nodes != 1 {
		t.Fatalf("no moves: %+v %v", got, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := game_search.AlphaBeta(ctx, game, 3, nil); !errors.Is(err, context.Canceled) || game.current != &root || len(game.history) != 0 {
		t.Fatalf("cancellation: %v current=%p history=%d", err, game.current, len(game.history))
	}
}

func TestPhase58RoundRobinExhaustive(t *testing.T) {
	for n := 0; n <= 64; n++ {
		participants := make([]int, n)
		for i := range participants {
			participants[i] = i % 3
		}
		original := slices.Clone(participants)
		got := round_robin.Schedule(participants)
		wantRounds := 0
		if n >= 2 {
			wantRounds = n - 1
			if n%2 == 1 {
				wantRounds = n
			}
		}
		if len(got) != wantRounds || !reflect.DeepEqual(participants, original) {
			t.Fatalf("n=%d rounds=%d want=%d input modified=%v", n, len(got), wantRounds, !reflect.DeepEqual(participants, original))
		}
		pairs := make(map[[2]int]int)
		byes := make(map[int]int)
		for _, round := range got {
			seen := make(map[int]bool)
			for _, match := range round.Matches {
				a, b := match.AIndex, match.BIndex
				if a == b || a < 0 || a >= n || b < 0 || b >= n || seen[a] || seen[b] || match.A != participants[a] || match.B != participants[b] {
					t.Fatalf("n=%d invalid match %+v", n, match)
				}
				seen[a], seen[b] = true, true
				if a > b {
					a, b = b, a
				}
				pairs[[2]int{a, b}]++
			}
			if round.HasBye {
				if n%2 == 0 || round.ByeIndex < 0 || round.ByeIndex >= n || seen[round.ByeIndex] || round.Bye != participants[round.ByeIndex] {
					t.Fatalf("n=%d invalid bye %+v", n, round)
				}
				seen[round.ByeIndex] = true
				byes[round.ByeIndex]++
			} else if n%2 == 1 || round.ByeIndex != -1 {
				t.Fatalf("n=%d missing bye", n)
			}
			if len(seen) != n {
				t.Fatalf("n=%d round has %d participants", n, len(seen))
			}
		}
		for a := 0; a < n; a++ {
			for b := a + 1; b < n; b++ {
				if pairs[[2]int{a, b}] != 1 {
					t.Fatalf("n=%d pair %d,%d count=%d", n, a, b, pairs[[2]int{a, b}])
				}
			}
			if n >= 2 && n%2 == 1 && byes[a] != 1 {
				t.Fatalf("n=%d participant %d byes=%d", n, a, byes[a])
			}
		}
		if len(pairs) != n*(n-1)/2 || !reflect.DeepEqual(got, round_robin.Schedule(participants)) {
			t.Fatalf("n=%d pair coverage/determinism failed", n)
		}
		if len(got) > 0 && len(got[0].Matches) > 0 {
			got[0].Matches[0].AIndex = -99
			fresh := round_robin.Schedule(participants)
			if fresh[0].Matches[0].AIndex == -99 {
				t.Fatal("schedules share match storage")
			}
		}
		if n > 0 {
			participants[0] = 1000
			fresh := round_robin.Schedule(original)
			if len(fresh) > 0 && len(fresh[0].Matches) > 0 && fresh[0].Matches[0].A == 1000 {
				t.Fatal("schedule retained input")
			}
		}
	}
}
