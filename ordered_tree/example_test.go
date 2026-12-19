/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package ordered_tree_test

import (
	"fmt"

	"github.com/pschlump/pluto/ordered_tree"
)

func ExampleTree() {
	tree := ordered_tree.NewWithRoot("document")
	body, err := tree.AppendChild(tree.Root(), "body")
	if err != nil {
		panic(err)
	}
	if _, err := tree.AppendChild(body, "title"); err != nil {
		panic(err)
	}
	if _, err := tree.AppendChild(body, "paragraph"); err != nil {
		panic(err)
	}

	for value := range tree.Preorder() {
		fmt.Println(value)
	}
	// Output:
	// document
	// body
	// title
	// paragraph
}

func ExampleTree_Detach() {
	tree := ordered_tree.NewWithRoot("root")
	left, _ := tree.AppendChild(tree.Root(), "left")
	_, _ = tree.AppendChild(left, "child")
	right, _ := tree.AppendChild(tree.Root(), "right")

	subtree, err := tree.Detach(left)
	if err != nil {
		panic(err)
	}
	if err := tree.Attach(right, 0, subtree); err != nil {
		panic(err)
	}
	for value := range tree.LevelOrder() {
		fmt.Println(value)
	}
	// Output:
	// root
	// right
	// left
	// child
}
