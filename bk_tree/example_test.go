package bk_tree_test

import (
	"fmt"

	"github.com/pschlump/pluto/bk_tree"
	"github.com/pschlump/pluto/edit_distance"
)

func Example() {
	words := bk_tree.New[string](edit_distance.Runes)
	words.Add("kitten")
	words.Add("sitting")
	words.Add("mitten")
	for match := range words.Search("kitcen", 2) {
		fmt.Println(match.Value, match.Distance)
	}
	// Output:
	// kitten 1
	// mitten 2
}
