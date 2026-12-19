package tsp_test

import (
	"context"
	"fmt"

	"github.com/pschlump/pluto/g_lib"
	"github.com/pschlump/pluto/tsp"
)

func ExampleMatrix_Improve() {
	matrix, _ := tsp.FromPoints([]g_lib.Point2D{
		{},
		{X: 1},
		{X: 1, Y: 1},
		{Y: 1},
	})
	tour, _ := matrix.Improve(0)
	fmt.Println(tour.Route())
	fmt.Printf("%.0f\n", tour.Cost())
	// Output:
	// [0 1 2 3]
	// 4
}

func ExampleMatrix_Exact() {
	matrix, _ := tsp.NewMatrix([][]float64{
		{0, 2, 9, 10},
		{2, 0, 6, 4},
		{9, 6, 0, 8},
		{10, 4, 8, 0},
	})
	tour, _ := matrix.Exact(context.Background())
	fmt.Println(tour.Route())
	fmt.Printf("%.0f\n", tour.Cost())
	// Output:
	// [0 1 3 2]
	// 23
}
