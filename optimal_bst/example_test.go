package optimal_bst_test

import (
	"cmp"
	"fmt"

	"github.com/pschlump/pluto/optimal_bst"
)

func ExampleBuildOrdered() {
	result, err := optimal_bst.BuildOrdered(
		[]string{"a", "b", "c"},
		[]float64{1, 1, 1},
		nil,
	)
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Root().Key(), result.ExpectedCost())
	// Output:
	// b 5
}

func ExampleBuild() {
	result, err := optimal_bst.Build(
		[]int{10, 20},
		[]float64{3, 4},
		[]float64{1, 2, 3},
		cmp.Compare[int],
	)
	if err != nil {
		panic(err)
	}
	root, _ := result.RootIndex(0, result.Len())
	fmt.Println("root:", result.Root().Key(), "index:", root)
	fmt.Println("cost:", result.ExpectedCost())
	// Output:
	// root: 20 index: 1
	// cost: 19
}

func ExampleResult_BinaryTree() {
	result, err := optimal_bst.BuildOrdered(
		[]string{"a", "b", "c"},
		[]float64{1, 1, 1},
		nil,
	)
	if err != nil {
		panic(err)
	}
	tree, err := result.BinaryTree(cmp.Compare[string])
	if err != nil {
		panic(err)
	}
	tree.WalkPreOrder(func(_, _ int, key string) bool {
		fmt.Print(key, " ")
		return true
	})
	fmt.Println()
	// Output:
	// b a c
}
