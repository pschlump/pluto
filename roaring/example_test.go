/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package roaring_test

import (
	"fmt"

	"github.com/pschlump/pluto/roaring"
)

func Example() {
	active := roaring.New(7, 9_000_000)
	premium := roaring.New(7)
	both := active.Intersection(premium)
	fmt.Println(both.Cardinality())
	for id := range both.All() {
		fmt.Println(id)
	}
	// Output:
	// 1
	// 7
}

func ExampleBitmap_Rank() {
	bitmap := roaring.New(2, 5, 5, 65536, 1<<32-1)
	fmt.Println(bitmap.Rank(5), bitmap.Rank(65535))
	for index := uint64(0); index < bitmap.Cardinality(); index++ {
		value, _ := bitmap.Select(index)
		fmt.Println(value)
	}
	// Output:
	// 2 2
	// 2
	// 5
	// 65536
	// 4294967295
}

func ExampleBitmap_Freeze() {
	bitmap := roaring.New(1, 2)
	snapshot := bitmap.Freeze()
	bitmap.Add(3)
	fmt.Println(snapshot.ToSlice(), bitmap.ToSlice())
	mutable := snapshot.Thaw()
	mutable.Remove(1)
	fmt.Println(mutable.ToSlice(), snapshot.ToSlice())
	// Output:
	// [1 2] [1 2 3]
	// [2] [1 2]
}
