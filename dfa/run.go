/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package dfa

// startState picks the start state for a run beginning at bol.
func (d *DFA) startState(bol bool) int {
	if bol {
		return d.StartBOL
	}
	return d.Start
}

// Longest matches a prefix of data. bol says data[0] is the beginning
// of the input; eof says the end of data is the end of the input. It
// returns the end offset of the longest match and the lowest rule
// accepting there. One table lookup per byte, no allocation.
func (d *DFA) Longest(data []byte, bol, eof bool) (end, rule int, ok bool) {
	s := d.startState(bol)
	end, rule = -1, -1
	if a := d.States[s].Accept; a >= 0 {
		end, rule = 0, a
	}
	for i := 0; i < len(data); i++ {
		s = d.States[s].Trans[d.ClassOf[data[i]]]
		if s < 0 {
			return end, rule, end >= 0
		}
		if a := d.States[s].Accept; a >= 0 {
			end, rule = i+1, a
		}
	}
	if eof {
		if s = d.States[s].Trans[d.EOFClass]; s >= 0 {
			if a := d.States[s].Accept; a >= 0 {
				end, rule = len(data), a
			}
		}
	}
	return end, rule, end >= 0
}

// Contains reports whether the DFA reaches an accepting state at any
// point while reading data, stopping at the first. Built from
// regex_ast.Unanchored(pattern) it answers grep's "does the line
// match" in a single pass.
func (d *DFA) Contains(data []byte, bol, eof bool) (rule int, ok bool) {
	s := d.startState(bol)
	if a := d.States[s].Accept; a >= 0 {
		return a, true
	}
	for i := 0; i < len(data); i++ {
		s = d.States[s].Trans[d.ClassOf[data[i]]]
		if s < 0 {
			return -1, false
		}
		if a := d.States[s].Accept; a >= 0 {
			return a, true
		}
	}
	if eof {
		if s = d.States[s].Trans[d.EOFClass]; s >= 0 {
			if a := d.States[s].Accept; a >= 0 {
				return a, true
			}
		}
	}
	return -1, false
}

// Find returns the leftmost-longest match inside data (see nfa.Sim.Find).
func (d *DFA) Find(data []byte, bol, eof bool) (start, end, rule int, ok bool) {
	for i := 0; i <= len(data); i++ {
		if e, r, found := d.Longest(data[i:], bol && i == 0, eof); found {
			return i, i + e, r, true
		}
	}
	return -1, -1, -1, false
}
