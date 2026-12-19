/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package b_tree_test

import (
	"fmt"

	"github.com/pschlump/pluto/b_tree"
)

func printSplitJoinValues(tree *b_tree.BTree[int]) {
	first := true
	for _, value := range tree.All() {
		if !first {
			fmt.Print(" ")
		}
		fmt.Print(value)
		first = false
	}
	fmt.Println()
}

func ExampleBTree_Split() {
	tree := b_tree.NewBTree[int](4)
	tree.InsertSlice([]int{7, 1, 9, 5, 3, 6})

	left, right, err := tree.Split(6)
	if err != nil {
		panic(err)
	}
	fmt.Print("left: ")
	printSplitJoinValues(left)
	fmt.Print("right: ")
	printSplitJoinValues(right)
	fmt.Println("original length:", tree.Length())

	// Output:
	// left: 1 3 5
	// right: 6 7 9
	// original length: 0
}

func ExampleJoin() {
	left := b_tree.NewBTree[int](4)
	left.InsertSlice([]int{5, 1, 3})
	right := b_tree.NewBTree[int](4)
	right.InsertSlice([]int{11, 7, 9})

	joined, err := b_tree.Join(left, right)
	if err != nil {
		panic(err)
	}
	printSplitJoinValues(joined)
	fmt.Println("input lengths:", left.Length(), right.Length())

	// Output:
	// 1 3 5 7 9 11
	// input lengths: 0 0
}
