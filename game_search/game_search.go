/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package game_search provides depth-limited negamax and alpha-beta search for
// deterministic two-player zero-sum games.
package game_search

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
)

var (
	ErrInvalidDepth = errors.New("game_search: depth must be nonnegative")
	ErrNoMoves      = errors.New("game_search: nonterminal state has no legal moves")
)

// Game is a mutable game position. Evaluate returns a score from the point of
// view of the player to move. Apply and Undo must restore exactly the same
// position, including the player to move. Implementations may assume that moves
// passed to Apply came from LegalMoves for the current position.
type Game[M any] interface {
	LegalMoves() []M
	Apply(move M) error
	Undo(move M) error
	Terminal() bool
	Evaluate() float64
}

// OrderFunc assigns a move priority. AlphaBeta visits larger priorities first
// and retains LegalMoves order among equal priorities. It is called once per
// legal move at each visited internal position.
type OrderFunc[M any] func(move M) float64

// Result describes a completed search. Move is valid only when HasMove is true.
// Nodes includes the root and every visited descendant. Equal-scoring moves are
// resolved by visit order, so a move-ordering hook may choose a different
// optimal move without changing the score.
type Result[M any] struct {
	Score   float64
	Move    M
	HasMove bool
	Nodes   uint64
}

// Minimax performs exhaustive depth-limited negamax without pruning. Depth is
// the maximum number of plies to search; zero evaluates the current position.
func Minimax[M any](ctx context.Context, game Game[M], depth int) (Result[M], error) {
	return search(ctx, game, depth, false, nil)
}

// AlphaBeta performs depth-limited negamax with alpha-beta pruning. Its score
// is identical to Minimax at the same depth. A nil order uses LegalMoves order.
func AlphaBeta[M any](ctx context.Context, game Game[M], depth int, order OrderFunc[M]) (Result[M], error) {
	return search(ctx, game, depth, true, order)
}

func search[M any](ctx context.Context, game Game[M], depth int, prune bool, order OrderFunc[M]) (Result[M], error) {
	if depth < 0 {
		return Result[M]{}, ErrInvalidDepth
	}
	if game == nil {
		return Result[M]{}, errors.New("game_search: nil game")
	}
	s := searcher[M]{ctx: ctx, game: game, prune: prune, order: order}
	return s.search(depth, math.Inf(-1), math.Inf(1))
}

type searcher[M any] struct {
	ctx   context.Context
	game  Game[M]
	prune bool
	order OrderFunc[M]
}

func (s *searcher[M]) search(depth int, alpha, beta float64) (Result[M], error) {
	if err := s.ctx.Err(); err != nil {
		return Result[M]{}, err
	}
	if depth == 0 || s.game.Terminal() {
		return Result[M]{Score: s.game.Evaluate(), Nodes: 1}, nil
	}
	moves := s.game.LegalMoves()
	if len(moves) == 0 {
		return Result[M]{Nodes: 1}, ErrNoMoves
	}
	if s.order != nil {
		moves = orderedMoves(moves, s.order)
	}

	best := Result[M]{Score: math.Inf(-1), Nodes: 1}
	for _, move := range moves {
		if err := s.game.Apply(move); err != nil {
			return Result[M]{Nodes: best.Nodes}, fmt.Errorf("game_search: apply move: %w", err)
		}
		child, searchErr := s.search(depth-1, -beta, -alpha)
		undoErr := s.game.Undo(move)
		best.Nodes += child.Nodes
		if searchErr != nil || undoErr != nil {
			if undoErr != nil {
				undoErr = fmt.Errorf("game_search: undo move: %w", undoErr)
			}
			return Result[M]{Nodes: best.Nodes}, errors.Join(searchErr, undoErr)
		}

		score := -child.Score
		if !best.HasMove || score > best.Score {
			best.Score = score
			best.Move = move
			best.HasMove = true
		}
		if s.prune {
			if score > alpha {
				alpha = score
			}
			if alpha >= beta {
				break
			}
		}
	}
	return best, nil
}

func orderedMoves[M any](moves []M, order OrderFunc[M]) []M {
	type prioritized struct {
		move     M
		priority float64
	}
	ordered := make([]prioritized, len(moves))
	for i, move := range moves {
		ordered[i] = prioritized{move: move, priority: order(move)}
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		return ordered[i].priority > ordered[j].priority
	})
	result := make([]M, len(moves))
	for i := range ordered {
		result[i] = ordered[i].move
	}
	return result
}
