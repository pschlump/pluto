package polygon_triangulation_test

import (
	"fmt"

	"github.com/pschlump/pluto/g_lib"
	pt "github.com/pschlump/pluto/polygon_triangulation"
)

func ExampleMinPerimeter() {
	result, err := pt.MinPerimeter([]g_lib.Point2D{
		{X: 0, Y: 0},
		{X: 1, Y: 0},
		{X: 1, Y: 1},
		{X: 0, Y: 1},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Diagonals())
	fmt.Printf("%.4f\n", result.Cost())
	// Output:
	// [{1 3}]
	// 6.8284
}

func ExampleTriangulate() {
	result, err := pt.Triangulate([]int{0, 1, 2, 3, 4}, func(a, b, c int) float64 {
		return 1
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("cost:", result.Cost())
	fmt.Println("triangles:", result.Triangles())
	fmt.Println("diagonals:", result.Diagonals())
	// Output:
	// cost: 3
	// triangles: [{0 1 4} {1 2 4} {2 3 4}]
	// diagonals: [{1 4} {2 4}]
}
