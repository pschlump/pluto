/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"fmt"
	"hash/fnv"
	"slices"
	"strings"
)

// SortField sorts by the first stored value of a text, keyword, or float64 field.
// Missing values sort last. Vector fields are not sortable.
type SortField struct {
	Field      string
	Descending bool
}

func sortFingerprint(fields []SortField) uint64 {
	hash := fnv.New64a()
	for _, field := range fields {
		hash.Write([]byte(field.Field))
		if field.Descending {
			hash.Write([]byte{1})
		}
		hash.Write([]byte{0})
	}
	return hash.Sum64()
}

func sortSearchHits[ID comparable](index *Index[ID], hits []Hit[ID], fields []SortField) error {
	for _, field := range fields {
		if indexed := index.fields[field.Field]; indexed != nil && (isVectorKind(indexed.kind) || isSpatialKind(indexed.kind)) {
			return fmt.Errorf("%w: cannot sort vector field %q", ErrInvalidField, field.Field)
		}
	}
	slices.SortStableFunc(hits, func(a, b Hit[ID]) int {
		for _, sortField := range fields {
			_, _, _, aFound := storedSortValue(index.documents[index.ids[a.ID]].fields, sortField.Field)
			_, _, _, bFound := storedSortValue(index.documents[index.ids[b.ID]].fields, sortField.Field)
			if aFound != bFound {
				if aFound {
					return -1
				}
				return 1
			}
			comparison := compareStoredField(index, index.ids[a.ID], index.ids[b.ID], sortField.Field)
			if sortField.Descending {
				comparison = -comparison
			}
			if comparison != 0 {
				return comparison
			}
		}
		if a.Score > b.Score {
			return -1
		}
		if a.Score < b.Score {
			return 1
		}
		return index.ids[a.ID] - index.ids[b.ID]
	})
	return nil
}

func compareStoredField[ID comparable](index *Index[ID], a, b int, name string) int {
	aText, aNumber, aKind, aFound := storedSortValue(index.documents[a].fields, name)
	bText, bNumber, bKind, bFound := storedSortValue(index.documents[b].fields, name)
	if aFound != bFound {
		if aFound {
			return -1
		}
		return 1
	}
	if !aFound || aKind != bKind {
		return 0
	}
	if aKind == Float64Kind {
		if aNumber < bNumber {
			return -1
		}
		if aNumber > bNumber {
			return 1
		}
		return 0
	}
	return strings.Compare(aText, bText)
}

func storedSortValue(fields []Field, name string) (string, float64, FieldKind, bool) {
	for _, field := range fields {
		if field.Name == name {
			return field.Text, field.Number, field.Kind, true
		}
	}
	return "", 0, 0, false
}
