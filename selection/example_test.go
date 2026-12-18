/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package selection_test

import (
	"cmp"
	"fmt"

	"github.com/pschlump/pluto/selection"
)

func ExampleSelect() {
	data := []int{42, 7, 13, 7, 1}
	median, err := selection.Select(data, len(data)/2)
	fmt.Println(median, err)
	fmt.Println(data)
	// Output:
	// 7 <nil>
	// [1 7 7 13 42]
}

func ExampleSelectFunc() {
	type item struct {
		name   string
		weight int
	}
	items := []item{{"anchor", 7}, {"oar", 2}, {"plank", 5}}
	second, err := selection.SelectFunc(items, 1, func(a, b item) int {
		return cmp.Compare(a.weight, b.weight)
	})
	fmt.Println(second.name, err)
	// Output:
	// plank <nil>
}

func ExampleSelectBFPRT() {
	data := []int{8, 3, 5, 1, 9}
	third, err := selection.SelectBFPRT(data, 2)
	fmt.Println(third, err)
	// Output:
	// 5 <nil>
}

func ExampleSelectIntro() {
	data := []int{8, 3, 5, 1, 9}
	second, err := selection.SelectIntro(data, 1)
	fmt.Println(second, err)
	// Output:
	// 3 <nil>
}
