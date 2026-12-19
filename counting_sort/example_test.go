/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package counting_sort_test

import (
	"fmt"

	"github.com/pschlump/pluto/counting_sort"
)

func ExampleSort() {
	type event struct {
		priority int
		name     string
	}
	events := []event{
		{priority: 2, name: "later"},
		{priority: -1, name: "first"},
		{priority: 2, name: "last"},
		{priority: 0, name: "middle"},
	}

	sorted, err := counting_sort.Sort(events, -1, 2, func(value event) int { return value.priority })
	if err != nil {
		panic(err)
	}
	for _, event := range sorted {
		fmt.Println(event.name)
	}
	// Output:
	// first
	// middle
	// later
	// last
}

func ExampleSort_byte() {
	input := []byte{3, 1, 2, 1}
	sorted, err := counting_sort.Sort(input, 0, 255, func(value byte) int { return int(value) })
	if err != nil {
		panic(err)
	}
	fmt.Println(sorted)
	// Output:
	// [1 1 2 3]
}

func ExampleSort_rune() {
	input := []rune("δβαβ")
	sorted, err := counting_sort.Sort(input, 0, int(0x10FFFF), func(value rune) int { return int(value) })
	if err != nil {
		panic(err)
	}
	fmt.Println(string(sorted))
	// Output:
	// αββδ
}

func ExampleSort_enumeration() {
	type color uint8
	const (
		red color = iota
		green
		blue
	)
	input := []color{blue, red, green, red}
	sorted, err := counting_sort.Sort(input, int(red), int(blue), func(value color) int { return int(value) })
	if err != nil {
		panic(err)
	}
	fmt.Println(sorted)
	// Output:
	// [0 0 1 2]
}
