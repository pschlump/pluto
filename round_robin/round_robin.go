/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package round_robin constructs deterministic round-robin tournament
// schedules using the circle method.
package round_robin

// Match pairs two participant values. AIndex and BIndex are their positions in
// the original input and distinguish equal labels.
type Match[T any] struct {
	A, B           T
	AIndex, BIndex int
}

// Round contains the matches for one round. HasBye reports whether Bye and
// ByeIndex identify the unpaired participant in an odd-sized schedule.
type Round[T any] struct {
	Matches  []Match[T]
	Bye      T
	ByeIndex int
	HasBye   bool
}

// Schedule returns a complete round-robin schedule. Every pair of input
// positions meets exactly once and no participant appears twice in a round.
// Even n produces n-1 rounds; odd n produces n rounds with one bye per round.
// Zero and one participant produce no rounds.
//
// Participants are distinguished by position, so equal labels are permitted.
// The input is not modified or retained. Returned rounds and matches are
// independently mutable.
func Schedule[T any](participants []T) []Round[T] {
	n := len(participants)
	if n < 2 {
		return []Round[T]{}
	}
	size := n
	odd := n%2 != 0
	if odd {
		size++
	}
	const bye = -1
	rotation := make([]int, size)
	for i := range rotation {
		rotation[i] = i
	}
	if odd {
		rotation[size-1] = bye
	}
	rounds := make([]Round[T], size-1)
	for roundIndex := range rounds {
		round := Round[T]{ByeIndex: -1}
		if odd {
			round.Matches = make([]Match[T], 0, (n-1)/2)
		} else {
			round.Matches = make([]Match[T], 0, n/2)
		}
		for i := 0; i < size/2; i++ {
			a := rotation[i]
			b := rotation[size-1-i]
			if a == bye {
				round.HasBye = true
				round.Bye = participants[b]
				round.ByeIndex = b
				continue
			}
			if b == bye {
				round.HasBye = true
				round.Bye = participants[a]
				round.ByeIndex = a
				continue
			}
			round.Matches = append(round.Matches, Match[T]{
				A: participants[a], B: participants[b],
				AIndex: a, BIndex: b,
			})
		}
		rounds[roundIndex] = round

		last := rotation[size-1]
		copy(rotation[2:], rotation[1:size-1])
		rotation[1] = last
	}
	return rounds
}
