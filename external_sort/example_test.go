/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package external_sort_test

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"

	"github.com/pschlump/pluto/external_sort"
)

type exampleInt64Codec struct{}

func (exampleInt64Codec) Encode(w io.Writer, value int64) error {
	return binary.Write(w, binary.LittleEndian, value)
}

func (exampleInt64Codec) Decode(r io.Reader) (int64, error) {
	var value int64
	err := binary.Read(r, binary.LittleEndian, &value)
	return value, err
}

func ExampleSort() {
	values := []int64{42, 7, 13, 7, 1}
	next := 0
	input := external_sort.IteratorFunc[int64](func() (int64, bool, error) {
		if next == len(values) {
			return 0, true, nil
		}
		value := values[next]
		next++
		return value, false, nil
	})

	err := external_sort.Sort(context.Background(), input, func(value int64) error {
		fmt.Println(value)
		return nil
	}, external_sort.Config[int64]{
		RunRecords: 2,
		MergeFanIn: 2,
		Codec:      exampleInt64Codec{},
	})
	fmt.Println("error:", err)
	// Output:
	// 1
	// 7
	// 7
	// 13
	// 42
	// error: <nil>
}

func ExampleSortFunc() {
	values := []int64{1, 4, 2, 8, 5}
	next := 0
	input := external_sort.IteratorFunc[int64](func() (int64, bool, error) {
		if next == len(values) {
			return 0, true, nil
		}
		value := values[next]
		next++
		return value, false, nil
	})

	err := external_sort.SortFunc(context.Background(), input, func(value int64) error {
		fmt.Println(value)
		return nil
	}, external_sort.Config[int64]{
		Codec: exampleInt64Codec{},
		Compare: func(a, b int64) (int, error) {
			switch {
			case a > b:
				return -1, nil
			case a < b:
				return 1, nil
			default:
				return 0, nil
			}
		},
	})
	fmt.Println("error:", err)
	// Output:
	// 8
	// 5
	// 4
	// 2
	// 1
	// error: <nil>
}
