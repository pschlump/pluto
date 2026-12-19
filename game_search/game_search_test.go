/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package game_search_test

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
	"testing"

	"github.com/pschlump/pluto/game_search"
)

type treeNode struct {
	value    float64
	children []*treeNode
}

type treeGame struct {
	current *treeNode
	nodes   []*treeNode
	moves   []int
}

func newTreeGame(root *treeNode) *treeGame { return &treeGame{current: root} }

func (g *treeGame) LegalMoves() []int {
	moves := make([]int, len(g.current.children))
	for i := range moves {
		moves[i] = i
	}
	return moves
}

func (g *treeGame) Apply(move int) error {
	if move < 0 || move >= len(g.current.children) {
		return fmt.Errorf("invalid move %d", move)
	}
	g.nodes = append(g.nodes, g.current)
	g.moves = append(g.moves, move)
	g.current = g.current.children[move]
	return nil
}

func (g *treeGame) Undo(move int) error {
	if len(g.moves) == 0 || g.moves[len(g.moves)-1] != move {
		return fmt.Errorf("invalid undo %d", move)
	}
	g.current = g.nodes[len(g.nodes)-1]
	g.nodes = g.nodes[:len(g.nodes)-1]
	g.moves = g.moves[:len(g.moves)-1]
	return nil
}

func (g *treeGame) Terminal() bool    { return len(g.current.children) == 0 }
func (g *treeGame) Evaluate() float64 { return g.current.value }
func (g *treeGame) restored(root *treeNode) bool {
	return g.current == root && len(g.nodes) == 0 && len(g.moves) == 0
}

func leaf(value float64) *treeNode { return &treeNode{value: value} }

func TestHandComputedTrees(t *testing.T) {
	root := &treeNode{children: []*treeNode{
		{children: []*treeNode{leaf(-3), leaf(-2)}},
		{children: []*treeNode{leaf(-4), leaf(-1)}},
		{children: []*treeNode{leaf(-5), leaf(-2)}},
	}}
	game := newTreeGame(root)
	result, err := game_search.Minimax(context.Background(), game, 2)
	if err != nil {
		t.Fatal(err)
	}
	if result.Score != -3 || !result.HasMove || result.Move != 0 || result.Nodes != 10 {
		t.Fatalf("unexpected minimax result: %+v", result)
	}
	pruned, err := game_search.AlphaBeta(context.Background(), game, 2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if pruned.Score != result.Score || pruned.Move != result.Move || pruned.Nodes >= result.Nodes {
		t.Fatalf("alpha-beta %+v, minimax %+v", pruned, result)
	}
	if !game.restored(root) {
		t.Fatal("search did not restore the root")
	}
}

func TestDepthTerminalAndErrors(t *testing.T) {
	root := &treeNode{value: 7, children: []*treeNode{leaf(3)}}
	game := newTreeGame(root)
	result, err := game_search.Minimax(context.Background(), game, 0)
	if err != nil || result.Score != 7 || result.HasMove || result.Nodes != 1 {
		t.Fatalf("depth zero: %+v, %v", result, err)
	}
	if _, err := game_search.Minimax(context.Background(), game, -1); !errors.Is(err, game_search.ErrInvalidDepth) {
		t.Fatalf("negative depth error = %v", err)
	}
	terminal, err := game_search.AlphaBeta(context.Background(), newTreeGame(leaf(4)), 10, nil)
	if err != nil || terminal.Score != 4 || terminal.HasMove {
		t.Fatalf("terminal: %+v, %v", terminal, err)
	}
	if _, err := game_search.Minimax(context.Background(), game, 1); err != nil {
		t.Fatal(err)
	}
	empty := &noMoveGame{}
	if _, err := game_search.Minimax(context.Background(), empty, 1); !errors.Is(err, game_search.ErrNoMoves) {
		t.Fatalf("no-move error = %v", err)
	}
}

type noMoveGame struct{}

func (*noMoveGame) LegalMoves() []int { return nil }
func (*noMoveGame) Apply(int) error   { return nil }
func (*noMoveGame) Undo(int) error    { return nil }
func (*noMoveGame) Terminal() bool    { return false }
func (*noMoveGame) Evaluate() float64 { return 0 }

func TestRandomizedPruningEquivalenceAndOrdering(t *testing.T) {
	rng := rand.New(rand.NewPCG(9, 27))
	for trial := 0; trial < 300; trial++ {
		depth := 1 + rng.IntN(5)
		root := randomTree(rng, depth)
		plain, err := game_search.Minimax(context.Background(), newTreeGame(root), depth)
		if err != nil {
			t.Fatal(err)
		}
		if want := referenceScore(root, depth); plain.Score != want {
			t.Fatalf("trial %d: score %v, want %v", trial, plain.Score, want)
		}
		game := newTreeGame(root)
		pruned, err := game_search.AlphaBeta(context.Background(), game, depth, func(move int) float64 {
			return -referenceScore(game.current.children[move], depth-1)
		})
		if err != nil {
			t.Fatal(err)
		}
		if pruned.Score != plain.Score {
			t.Fatalf("trial %d: alpha-beta %v, minimax %v", trial, pruned.Score, plain.Score)
		}
		if pruned.Nodes > plain.Nodes || !game.restored(root) {
			t.Fatalf("trial %d: pruned nodes %d > %d or state not restored", trial, pruned.Nodes, plain.Nodes)
		}
	}
}

func randomTree(rng *rand.Rand, depth int) *treeNode {
	n := &treeNode{value: float64(rng.IntN(7) - 3)}
	if depth > 0 {
		for range 1 + rng.IntN(4) {
			n.children = append(n.children, randomTree(rng, depth-1))
		}
	}
	return n
}

func referenceScore(n *treeNode, depth int) float64 {
	if depth == 0 || len(n.children) == 0 {
		return n.value
	}
	best := -1e9
	for _, child := range n.children {
		score := -referenceScore(child, depth-1)
		if score > best {
			best = score
		}
	}
	return best
}

func TestDepthLimitedEquivalence(t *testing.T) {
	root := randomTree(rand.New(rand.NewPCG(41, 9)), 5)
	for depth := 0; depth <= 5; depth++ {
		plain, err := game_search.Minimax(context.Background(), newTreeGame(root), depth)
		if err != nil {
			t.Fatal(err)
		}
		pruned, err := game_search.AlphaBeta(context.Background(), newTreeGame(root), depth, func(move int) float64 { return float64(move) })
		if err != nil {
			t.Fatal(err)
		}
		if plain.Score != referenceScore(root, depth) || pruned.Score != plain.Score {
			t.Fatalf("depth %d: minimax %+v, alpha-beta %+v", depth, plain, pruned)
		}
	}
}

func TestCancellationAndMutationErrors(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := game_search.AlphaBeta(ctx, newTreeGame(leaf(0)), 1, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation error = %v", err)
	}

	applyErr := errors.New("apply failed")
	g := &failingGame{treeGame: newTreeGame(&treeNode{children: []*treeNode{leaf(1)}}), applyErr: applyErr}
	if _, err := game_search.Minimax(context.Background(), g, 1); !errors.Is(err, applyErr) {
		t.Fatalf("apply error = %v", err)
	}

	undoErr := errors.New("undo failed")
	g = &failingGame{treeGame: newTreeGame(&treeNode{children: []*treeNode{leaf(1)}}), undoErr: undoErr}
	if _, err := game_search.Minimax(context.Background(), g, 1); !errors.Is(err, undoErr) {
		t.Fatalf("undo error = %v", err)
	}

	ctx, cancel = context.WithCancel(context.Background())
	g = &failingGame{treeGame: newTreeGame(&treeNode{children: []*treeNode{leaf(1)}}), cancel: cancel}
	if _, err := game_search.Minimax(ctx, g, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("mid-search cancellation = %v", err)
	}
	if len(g.moves) != 0 {
		t.Fatal("canceled search did not undo its move")
	}
}

type failingGame struct {
	*treeGame
	applyErr error
	undoErr  error
	cancel   context.CancelFunc
}

func (g *failingGame) Apply(move int) error {
	if g.applyErr != nil {
		return g.applyErr
	}
	if err := g.treeGame.Apply(move); err != nil {
		return err
	}
	if g.cancel != nil {
		g.cancel()
	}
	return nil
}

func (g *failingGame) Undo(move int) error {
	err := g.treeGame.Undo(move)
	return errors.Join(err, g.undoErr)
}

func TestTicTacToe(t *testing.T) {
	empty := newTicTacToe()
	result, err := game_search.AlphaBeta(context.Background(), empty, 9, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Score != 0 || !result.HasMove || len(empty.moves) != 0 {
		t.Fatalf("empty game: %+v", result)
	}

	win := &ticTacToe{board: [9]int{1, 1, 0, -1, -1, 0, 0, 0, 0}, player: 1}
	result, err = game_search.AlphaBeta(context.Background(), win, 9, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Score != 1 || result.Move != 2 {
		t.Fatalf("winning position: %+v", result)
	}

	plain, err := game_search.Minimax(context.Background(), newTicTacToe(), 9)
	if err != nil || plain.Score != 0 {
		t.Fatalf("complete minimax game: %+v, %v", plain, err)
	}
}

type ticTacToe struct {
	board  [9]int
	player int
	moves  []int
}

func newTicTacToe() *ticTacToe { return &ticTacToe{player: 1} }

func (g *ticTacToe) LegalMoves() []int {
	var moves []int
	for i, cell := range g.board {
		if cell == 0 {
			moves = append(moves, i)
		}
	}
	return moves
}

func (g *ticTacToe) Apply(move int) error {
	if move < 0 || move >= len(g.board) || g.board[move] != 0 {
		return fmt.Errorf("illegal move %d", move)
	}
	g.board[move] = g.player
	g.player = -g.player
	g.moves = append(g.moves, move)
	return nil
}

func (g *ticTacToe) Undo(move int) error {
	if len(g.moves) == 0 || g.moves[len(g.moves)-1] != move {
		return fmt.Errorf("illegal undo %d", move)
	}
	g.player = -g.player
	g.board[move] = 0
	g.moves = g.moves[:len(g.moves)-1]
	return nil
}

func (g *ticTacToe) Terminal() bool {
	if ticTacToeWinner(g.board) != 0 {
		return true
	}
	for _, cell := range g.board {
		if cell == 0 {
			return false
		}
	}
	return true
}

func (g *ticTacToe) Evaluate() float64 {
	if ticTacToeWinner(g.board) != 0 {
		return -1
	}
	return 0
}

func ticTacToeWinner(b [9]int) int {
	lines := [][3]int{{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, {0, 3, 6}, {1, 4, 7}, {2, 5, 8}, {0, 4, 8}, {2, 4, 6}}
	for _, line := range lines {
		if b[line[0]] != 0 && b[line[0]] == b[line[1]] && b[line[1]] == b[line[2]] {
			return b[line[0]]
		}
	}
	return 0
}

func TestIndependentSearches(t *testing.T) {
	root := randomTree(rand.New(rand.NewPCG(1, 2)), 5)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := game_search.AlphaBeta(context.Background(), newTreeGame(root), 5, nil)
			if err != nil || !result.HasMove {
				t.Errorf("independent search: %+v, %v", result, err)
			}
		}()
	}
	wg.Wait()
}

func BenchmarkMinimax(b *testing.B) {
	benchmarkSearch(b, false)
}

func BenchmarkAlphaBeta(b *testing.B) {
	benchmarkSearch(b, true)
}

func benchmarkSearch(b *testing.B, prune bool) {
	root := benchmarkTree(6, 4)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		game := newTreeGame(root)
		var err error
		if prune {
			_, err = game_search.AlphaBeta(context.Background(), game, 6, nil)
		} else {
			_, err = game_search.Minimax(context.Background(), game, 6)
		}
		if err != nil {
			b.Fatal(err)
		}
	}
}

func benchmarkTree(depth, width int) *treeNode {
	if depth == 0 {
		return leaf(float64((depth*31 + width*17) % 11))
	}
	n := &treeNode{children: make([]*treeNode, width)}
	for i := range n.children {
		n.children[i] = benchmarkTree(depth-1, width+i%3)
	}
	return n
}
