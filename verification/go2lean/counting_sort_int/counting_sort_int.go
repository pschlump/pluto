// Package counting_sort_int provides concrete int-key wrappers for go2lean.
package counting_sort_int

import "github.com/pschlump/pluto/counting_sort"

type Record struct {
	Key    int
	Serial int
}

func SortInt(keys []int) []Record {
	input := make([]Record, len(keys))
	for i, key := range keys {
		input[i] = Record{Key: key, Serial: i}
	}
	minKey, maxKey := -8, 8
	output, err := counting_sort.Sort(input, minKey, maxKey, func(record Record) int { return record.Key })
	if err != nil {
		return nil
	}
	return output
}

// go2lean:spec SortInt
func SpecSortInt(keys []int, got []Record) bool {
	for _, key := range keys {
		if key < -8 || key > 8 {
			return true
		}
	}
	if len(got) != len(keys) {
		return false
	}
	for i, record := range got {
		if record.Key < -8 || record.Key > 8 || record.Serial < 0 || record.Serial >= len(keys) || record.Key != keys[record.Serial] {
			return false
		}
		if i > 0 {
			previous := got[i-1]
			if previous.Key > record.Key || (previous.Key == record.Key && previous.Serial >= record.Serial) {
				return false
			}
		}
	}
	return true
}
