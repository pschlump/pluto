package r_tree_test

import (
	"fmt"

	"github.com/pschlump/pluto/g_lib"
	"github.com/pschlump/pluto/r_tree"
)

func Example() {
	tree := r_tree.New[string]()
	if err := tree.Insert(g_lib.RectHV{Xmin: 0, Ymin: 0, Xmax: 10, Ymax: 8}, "depot"); err != nil {
		panic(err)
	}
	if err := tree.Insert(g_lib.RectHV{Xmin: 20, Ymin: 20, Xmax: 21, Ymax: 21}, "warehouse"); err != nil {
		panic(err)
	}
	viewport := g_lib.RectHV{Xmin: 5, Ymin: 5, Xmax: 15, Ymax: 15}
	for _, id := range tree.Overlaps(viewport) {
		fmt.Println(id)
	}
	// Output:
	// depot
}
