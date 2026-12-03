/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package nfa

// Concurrency: an *NFA is read-only after Build, so it may be shared.
// A Sim owns all mutable matching state (two state sets and a stack) and
// must be used by one goroutine at a time; give each goroutine its own
// Sim over the same NFA. After NewSim, matching performs no allocation.

// sparseSet is the classic Briggs-Torczon sparse set: O(1) add,
// membership and clear, iteration in insertion order, no allocation
// after construction.
type sparseSet struct {
	dense  []int32
	sparse []int32
}

func newSparseSet(n int) *sparseSet {
	return &sparseSet{dense: make([]int32, 0, n), sparse: make([]int32, n)}
}

func (s *sparseSet) has(id int32) bool {
	i := s.sparse[id]
	return int(i) < len(s.dense) && s.dense[i] == id
}

func (s *sparseSet) add(id int32) {
	s.sparse[id] = int32(len(s.dense))
	s.dense = append(s.dense, id)
}

func (s *sparseSet) clear() { s.dense = s.dense[:0] }

// Sim runs an NFA directly by tracking the set of live states (Thompson
// simulation). It never builds a DFA, so its start-up cost is nil and its
// memory is O(states), at the price of O(states) work per input byte.
type Sim struct {
	n     *NFA
	cur   *sparseSet
	next  *sparseSet
	stack []int32
	acc   int // lowest accept rule in cur, or -1
}

// NewSim returns a simulator for n.
func NewSim(n *NFA) *Sim {
	k := len(n.States)
	return &Sim{n: n, cur: newSparseSet(k), next: newSparseSet(k), stack: make([]int32, 0, k)}
}

// addClosure adds state id and everything reachable through epsilon
// edges (and BOL edges when bol) to set, updating the accept rule.
func (s *Sim) addClosure(set *sparseSet, id int32, bol bool, acc *int) {
	s.stack = append(s.stack[:0], id)
	for len(s.stack) > 0 {
		id := s.stack[len(s.stack)-1]
		s.stack = s.stack[:len(s.stack)-1]
		if set.has(id) {
			continue
		}
		set.add(id)
		st := s.n.States[id]
		if st.Accept >= 0 && (*acc < 0 || st.Accept < *acc) {
			*acc = st.Accept
		}
		for _, e := range st.Eps {
			s.stack = append(s.stack, int32(e.ID))
		}
		if bol {
			for _, e := range st.BolEps {
				s.stack = append(s.stack, int32(e.ID))
			}
		}
	}
}

// step consumes symbol sym: cur becomes the closure of all targets.
func (s *Sim) step(sym int) {
	s.next.clear()
	acc := -1
	for _, id := range s.cur.dense {
		for _, t := range s.n.States[id].Trans {
			if t.Set.Contains(sym) {
				s.addClosure(s.next, int32(t.To.ID), false, &acc)
			}
		}
	}
	s.cur, s.next = s.next, s.cur
	s.acc = acc
}

// run is the shared driver. It starts at data[0], with bol saying the
// start is the beginning of the input, and finishes by feeding EOF when
// eof is set. It returns the longest accepting end offset and rule, or
// stops at the first accepting position when first is set.
func (s *Sim) run(data []byte, bol, eof, first bool) (end, rule int, ok bool) {
	s.cur.clear()
	s.acc = -1
	s.addClosure(s.cur, int32(s.n.Start.ID), bol, &s.acc)
	end, rule = -1, -1
	if s.acc >= 0 {
		end, rule = 0, s.acc
		if first {
			return end, rule, true
		}
	}
	for i := 0; i < len(data) && len(s.cur.dense) > 0; i++ {
		s.step(int(data[i]))
		if s.acc >= 0 {
			end, rule = i+1, s.acc
			if first {
				return end, rule, true
			}
		}
	}
	if eof && len(s.cur.dense) > 0 {
		s.step(EOF)
		if s.acc >= 0 {
			end, rule = len(data), s.acc
		}
	}
	return end, rule, end >= 0
}

// Longest matches a prefix of data. bol says data[0] is the beginning
// of the input (so '^' can match); eof says the end of data is the end
// of the input (so '$' can match). It returns the end offset of the
// longest match and the lowest-numbered rule accepting there.
func (s *Sim) Longest(data []byte, bol, eof bool) (end, rule int, ok bool) {
	return s.run(data, bol, eof, false)
}

// Contains reports whether the NFA reaches an accepting state at any
// point while reading data; it is the grep "does this line match"
// question when the NFA was built from regex_ast.Unanchored(pattern).
// It stops at the first accept.
func (s *Sim) Contains(data []byte, bol, eof bool) (rule int, ok bool) {
	_, rule, ok = s.run(data, bol, eof, true)
	return rule, ok
}

// Find returns the leftmost-longest match of the NFA inside data: the
// smallest start at which any rule matches, and the longest end for that
// start. It tries each start in turn, so it is O(len(data)^2) worst
// case; use Contains when only a yes/no answer is needed.
func (s *Sim) Find(data []byte, bol, eof bool) (start, end, rule int, ok bool) {
	for i := 0; i <= len(data); i++ {
		if e, r, found := s.run(data[i:], bol && i == 0, eof, false); found {
			return i, i + e, r, true
		}
	}
	return -1, -1, -1, false
}
