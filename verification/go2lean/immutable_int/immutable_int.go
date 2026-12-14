/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package immutable_int provides concrete int wrappers for pluto/immutable.
package immutable_int

import "github.com/pschlump/pluto/immutable"

func ListIsolation(a, b int) (values, subvalues []int) {
	input := []int{a, b}
	list := immutable.NewList(input)
	input[0] = 999
	copy := list.Slice()
	copy[1] = 888
	sub := list.SubList(0, 2)
	return list.Slice(), sub.Slice()
}

// go2lean:spec ListIsolation
func SpecListIsolation(a, b int, values, subvalues []int) bool {
	return len(values) == 2 && len(subvalues) == 2 &&
		values[0] == a && values[1] == b && subvalues[0] == a && subvalues[1] == b
}

func BuilderIsolation(a, b, c int) (first []int, secondLen int) {
	builder := immutable.NewListBuilder[int]()
	builder.Add(a)
	builder.Add(b)
	one := builder.Build()
	builder.Add(c)
	two := builder.Build()
	first = one.Slice()
	if len(first) > 0 {
		first[0] = 999
	}
	return one.Slice(), two.Len()
}

// go2lean:spec BuilderIsolation
func SpecBuilderIsolation(a, b, c int, first []int, secondLen int) bool {
	return len(first) == 2 && first[0] == a && first[1] == b && secondLen == 3
}
