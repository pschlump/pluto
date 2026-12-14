/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
)

// Group contains top documents for one stored field value. Total counts all
// matching documents in the group, including those beyond the document limit.
type Group[ID comparable] struct {
	Value    string
	Hits     []Hit[ID]
	Total    int
	MaxScore float64
}

// GroupBy groups query matches by the first stored text, keyword, or float64 value.
// Documents without a stored value are omitted. Zero limits default to 10 groups
// and 10 documents per group. Groups sort by maximum score then value; documents
// sort by score then indexing order.
func (i *Index[ID]) GroupBy(query Query, field string, groupLimit, documentLimit int) ([]Group[ID], error) {
	if i == nil {
		return nil, nil
	}
	if field == "" || groupLimit < 0 || documentLimit < 0 {
		return nil, fmt.Errorf("%w: invalid grouping", ErrInvalidConfig)
	}
	if indexed := i.fields[field]; indexed != nil && (isVectorKind(indexed.kind) || isSpatialKind(indexed.kind)) {
		return nil, fmt.Errorf("%w: cannot group vector field %q", ErrInvalidField, field)
	}
	iterator, err := i.compile(query)
	if err != nil {
		return nil, err
	}
	byValue := make(map[string][]Hit[ID])
	for iterator.next() {
		document := i.documents[iterator.current]
		value, found := firstStoredValue(document.fields, field)
		if !found {
			continue
		}
		byValue[value] = append(byValue[value], Hit[ID]{ID: document.id, Score: iterator.score})
	}
	groups := make([]Group[ID], 0, len(byValue))
	for value, hits := range byValue {
		slices.SortStableFunc(hits, func(a, b Hit[ID]) int {
			if a.Score > b.Score {
				return -1
			}
			if a.Score < b.Score {
				return 1
			}
			return i.ids[a.ID] - i.ids[b.ID]
		})
		groups = append(groups, Group[ID]{Value: value, Total: len(hits), MaxScore: hits[0].Score, Hits: hits})
	}
	slices.SortStableFunc(groups, func(a, b Group[ID]) int {
		if a.MaxScore > b.MaxScore {
			return -1
		}
		if a.MaxScore < b.MaxScore {
			return 1
		}
		if a.Value < b.Value {
			return -1
		}
		if a.Value > b.Value {
			return 1
		}
		return 0
	})
	if groupLimit == 0 {
		groupLimit = 10
	}
	if documentLimit == 0 {
		documentLimit = 10
	}
	groups = groups[:min(groupLimit, len(groups))]
	for index := range groups {
		groups[index].Hits = groups[index].Hits[:min(documentLimit, len(groups[index].Hits))]
	}
	return groups, nil
}

func firstStoredValue(fields []Field, name string) (string, bool) {
	for _, field := range fields {
		if field.Name != name {
			continue
		}
		if field.Kind == Float64Kind {
			return strconv.FormatFloat(field.Number, 'g', -1, 64), true
		}
		return field.Text, true
	}
	return "", false
}

// JoinChildren evaluates parentQuery, collects stored parentKey values, and returns
// documents whose childKey matches any parent. The child query is an OR of exact
// terms and is scored independently of parent scores.
func (i *Index[ID]) JoinChildren(parentQuery Query, parentKey, childKey string, k int) ([]Hit[ID], error) {
	return i.join(parentQuery, parentKey, childKey, k)
}

// JoinParents evaluates childQuery, collects stored childKey values, and returns
// documents whose parentKey matches any child.
func (i *Index[ID]) JoinParents(childQuery Query, parentKey, childKey string, k int) ([]Hit[ID], error) {
	return i.join(childQuery, childKey, parentKey, k)
}

func (i *Index[ID]) join(query Query, sourceKey, targetKey string, k int) ([]Hit[ID], error) {
	if i == nil || k <= 0 {
		return nil, nil
	}
	hits, err := i.Search(query, i.Len())
	if err != nil {
		return nil, err
	}
	keys := make(map[string]struct{})
	for _, hit := range hits {
		document := i.documents[i.ids[hit.ID]]
		if key, found := firstStoredValue(document.fields, sourceKey); found {
			keys[key] = struct{}{}
		}
	}
	clauses := make([]Clause, 0, len(keys))
	for _, key := range slices.Sorted(maps.Keys(keys)) {
		clauses = append(clauses, ShouldClause(Term(targetKey, key)))
	}
	if len(clauses) == 0 {
		return nil, nil
	}
	clauses = append(clauses, MustNotClause(query))
	return i.Search(Boolean(clauses...), k)
}

// AddBlock atomically adds a parent/child document block. All IDs must be new.
// Search snapshots observe the block together after Refresh.
func (w *Writer[ID]) AddBlock(documents []Document[ID]) (uint64, error) {
	return w.ApplyBatch(Batch[ID]{Add: documents})
}
