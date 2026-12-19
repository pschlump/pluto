/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package game_search_test

import (
	"context"
	"fmt"

	"github.com/pschlump/pluto/game_search"
)

func ExampleAlphaBeta() {
	root := &treeNode{children: []*treeNode{
		{children: []*treeNode{leaf(-3), leaf(-2)}},
		{children: []*treeNode{leaf(-4), leaf(-1)}},
		{children: []*treeNode{leaf(-5), leaf(-2)}},
	}}
	result, err := game_search.AlphaBeta(context.Background(), newTreeGame(root), 2, nil)
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Score, result.Move, result.HasMove)
	// Output: -3 0 true
}

func ExampleMinimax() {
	root := &treeNode{children: []*treeNode{leaf(2), leaf(5), leaf(3)}}
	result, err := game_search.Minimax(context.Background(), newTreeGame(root), 1)
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Score, result.Move)
	// Output: -2 0
}
