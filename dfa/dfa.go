/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package dfa converts an nfa.NFA to a deterministic automaton by
// subset construction, minimizes it, and can run it.
//
// The input alphabet is compressed into equivalence classes of bytes
// that behave identically on every NFA transition, plus one class for
// the distinguished EOF symbol, so a transition table is
// states x classes rather than states x 257.
//
// Accept states carry the lowest-index rule of any accept in the subset
// (longest match is inherent in DFA simulation; ties break to the
// earliest rule). Error annotations attach to DFA states: a state
// carries rule r's annotations when its subset holds a live
// (extensible, non-accept) NFA state of rule r, except on a start
// state, where no byte has been consumed yet.
//
// Source tracking: each state also records LiveRules, the rules that
// still have a partial match there, and LivePos, the source positions
// (file:line:col) of the pattern text those partial matches have
// reached. A scanner that gets stuck in such a state can therefore
// report "inside the pattern at file:line:col" for the rule it was
// part-way through.
//
// '^' support: the DFA has two start states, StartBOL (the beginning of
// the input; '^' edges are followed) and Start (anywhere else). They are
// the same state when the NFA has no '^'.
//
// Subset construction can blow up exponentially for patterns such as
// (a|b)*a(a|b){n}; Options.MaxStates turns that into ErrTooManyStates
// instead of exhausting memory. That is the main reason to run the NFA
// directly (see nfa.Sim).
//
// A DFA is immutable after construction and safe for concurrent use.
package dfa

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/pschlump/pluto/nfa"
	"github.com/pschlump/pluto/srcpos"
)

// ErrTooManyStates is returned by Build when subset construction
// exceeds Options.MaxStates.
var ErrTooManyStates = errors.New("dfa: too many states")

// Options controls Build.
type Options struct {
	// MaxStates bounds the number of DFA states created; zero means
	// no limit.
	MaxStates int
	// RuleErrs maps a rule index to its error annotations.
	RuleErrs map[int][]ErrAnnot
}

// ErrAnnot is an Error($EVENT, code) annotation attached to a DFA state.
type ErrAnnot struct {
	Event string // "$EOF" or "$EOL"
	Code  string // error constant name from $errors
}

// State is one DFA state.
type State struct {
	ID     int
	Trans  []int // per input class: target state ID, or -1 (dead)
	Accept int   // accepted rule index, or -1
	Errors []ErrAnnot
	// LiveRules lists the rules with a live partial match in this
	// state (ascending), and LivePos the source position each has
	// reached, in the same order. Informational: not part of state
	// equivalence, so after Minimize they come from one representative.
	LiveRules []int
	LivePos   []srcpos.Pos
}

// DFA is one machine's deterministic automaton over input classes.
type DFA struct {
	States   []*State
	Start    int            // start state when not at the beginning of input
	StartBOL int            // start state at the beginning of input
	NClasses int            // number of input classes, incl. the EOF class
	ClassOf  [nfa.NSyms]int // input symbol -> class
	Rep      []int          // class -> representative symbol
	EOFClass int            // class of the $EOF symbol
	NFA      *nfa.NFA       // source automaton (for dumps)
	sets     map[int][]int  // state ID -> sorted NFA state IDs (nil after minimize)
}

// FromNFA runs byte-class compression and subset construction over n.
// ruleErrs maps a rule index to its Error($EVENT, code) annotations.
func FromNFA(n *nfa.NFA, ruleErrs map[int][]ErrAnnot) *DFA {
	d, _ := Build(n, Options{RuleErrs: ruleErrs})
	return d
}

// Build runs byte-class compression and subset construction over n. It
// fails with ErrTooManyStates when opt.MaxStates is exceeded.
func Build(n *nfa.NFA, opt Options) (*DFA, error) {
	ruleErrs := opt.RuleErrs
	d := &DFA{NFA: n}
	d.computeClasses()
	tooMany := false

	closure := func(set map[int]bool, bol bool) []int {
		stack := make([]int, 0, len(set))
		for id := range set {
			stack = append(stack, id)
		}
		for len(stack) > 0 {
			id := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			st := n.States[id]
			for _, e := range st.Eps {
				if !set[e.ID] {
					set[e.ID] = true
					stack = append(stack, e.ID)
				}
			}
			if bol {
				for _, e := range st.BolEps {
					if !set[e.ID] {
						set[e.ID] = true
						stack = append(stack, e.ID)
					}
				}
			}
		}
		out := make([]int, 0, len(set))
		for id := range set {
			out = append(out, id)
		}
		sort.Ints(out)
		return out
	}
	keyOf := func(ids []int) string {
		parts := make([]string, len(ids))
		for i, id := range ids {
			parts[i] = fmt.Sprint(id)
		}
		return strings.Join(parts, ",")
	}

	d.sets = map[int][]int{}
	byKey := map[string]int{}
	var work []int
	addState := func(ids []int) int {
		key := keyOf(ids)
		if id, ok := byKey[key]; ok {
			return id
		}
		if opt.MaxStates > 0 && len(d.States) >= opt.MaxStates {
			tooMany = true
			return 0
		}
		st := &State{
			ID:     len(d.States),
			Trans:  make([]int, d.NClasses),
			Accept: -1,
		}
		for i := range st.Trans {
			st.Trans[i] = -1
		}
		d.States = append(d.States, st)
		d.sets[st.ID] = ids
		byKey[key] = st.ID
		work = append(work, st.ID)
		return st.ID
	}

	d.Start = addState(closure(map[int]bool{n.Start.ID: true}, false))
	d.StartBOL = addState(closure(map[int]bool{n.Start.ID: true}, true))

	for len(work) > 0 && !tooMany {
		id := work[len(work)-1]
		work = work[:len(work)-1]
		st := d.States[id]
		ids := d.sets[id]
		for c := 0; c < d.NClasses; c++ {
			rep := d.Rep[c]
			move := map[int]bool{}
			for _, nid := range ids {
				for _, t := range n.States[nid].Trans {
					if t.Set.Contains(rep) {
						move[t.To.ID] = true
					}
				}
			}
			if len(move) == 0 {
				continue
			}
			st.Trans[c] = addState(closure(move, false))
		}
	}

	if tooMany {
		return nil, fmt.Errorf("%w (limit %d)", ErrTooManyStates, opt.MaxStates)
	}

	// Accept and error annotations.
	for _, st := range d.States {
		ids := d.sets[st.ID]
		live := map[int]bool{} // rules with a live partial match here
		for _, nid := range ids {
			ns := n.States[nid]
			if ns.Accept >= 0 && (st.Accept < 0 || ns.Accept < st.Accept) {
				st.Accept = ns.Accept
			}
			r := n.RuleOf[nid]
			if r >= 0 && ns.Accept != r {
				live[r] = true
			}
		}
		if st.ID == d.Start || st.ID == d.StartBOL {
			continue // zero bytes consumed: not a partial match
		}
		for r := range live {
			st.LiveRules = append(st.LiveRules, r)
		}
		sort.Ints(st.LiveRules)
		for _, r := range st.LiveRules {
			st.LivePos = append(st.LivePos, d.livePos(ids, r))
		}
		for r := range live {
			for _, ann := range ruleErrs[r] {
				st.Errors = append(st.Errors, ann)
			}
		}
		sort.Slice(st.Errors, func(i, j int) bool {
			if st.Errors[i].Event != st.Errors[j].Event {
				return st.Errors[i].Event < st.Errors[j].Event
			}
			return st.Errors[i].Code < st.Errors[j].Code
		})
		st.Errors = dedupAnnots(st.Errors)
	}
	return d, nil
}

// livePos returns the furthest source position (largest offset) among
// the NFA states of rule r in the subset: how far into the rule's
// pattern the partial match has progressed.
func (d *DFA) livePos(ids []int, r int) srcpos.Pos {
	var best srcpos.Pos
	for _, nid := range ids {
		if d.NFA.RuleOf[nid] != r {
			continue
		}
		if p := d.NFA.States[nid].Pos; p.Offset >= best.Offset {
			best = p
		}
	}
	return best
}

// computeClasses partitions the input alphabet into equivalence classes
// of symbols that appear in exactly the same NFA transition sets.
func (d *DFA) computeClasses() {
	n := d.NFA
	// Start with one class of all bytes; EOF always gets its own class.
	initial := nfa.SymSet{}
	initial.AddRange(0, 255)
	classes := []nfa.SymSet{initial}
	// Refine by each distinct transition set: split every class into its
	// intersection with the set and its complement.
	seen := map[[4]uint64]bool{}
	var sets []*nfa.SymSet
	for _, s := range n.States {
		for _, t := range s.Trans {
			if t.Set.EOF || seen[t.Set.Bits] {
				continue
			}
			seen[t.Set.Bits] = true
			sets = append(sets, t.Set)
		}
	}
	for _, ts := range sets {
		var out []nfa.SymSet
		for _, c := range classes {
			var in, not nfa.SymSet
			for sym := 0; sym < 256; sym++ {
				if !c.Contains(sym) {
					continue
				}
				if ts.Contains(sym) {
					in.Add(sym)
				} else {
					not.Add(sym)
				}
			}
			if !in.IsEmpty() {
				out = append(out, in)
			}
			if !not.IsEmpty() {
				out = append(out, not)
			}
		}
		classes = out
	}

	// Order classes by smallest byte for determinism; EOF class last.
	sort.Slice(classes, func(i, j int) bool {
		return smallestByte(&classes[i]) < smallestByte(&classes[j])
	})
	d.EOFClass = len(classes)
	d.NClasses = len(classes) + 1
	for i := range d.ClassOf {
		d.ClassOf[i] = d.EOFClass
	}
	for ci, c := range classes {
		for sym := 0; sym < 256; sym++ {
			if c.Contains(sym) {
				d.ClassOf[sym] = ci
			}
		}
		d.Rep = append(d.Rep, smallestByte(&c))
	}
	d.Rep = append(d.Rep, nfa.EOF)
}

func smallestByte(s *nfa.SymSet) int {
	for sym := 0; sym < 256; sym++ {
		if s.Contains(sym) {
			return sym
		}
	}
	return -1
}

// dedupAnnots removes duplicate annotations (a sorted slice).
func dedupAnnots(in []ErrAnnot) []ErrAnnot {
	out := in[:0]
	for i, a := range in {
		if i > 0 && a == in[i-1] {
			continue
		}
		out = append(out, a)
	}
	return out
}

// Minimize returns an equivalent DFA with the fewest states, preserving
// accept and error annotations (states are only merged when annotations
// are identical).
func (d *DFA) Minimize() *DFA {
	// Initial partition keyed by (accept, error annotations).
	blockOf := make([]int, len(d.States))
	blockKey := map[string]int{}
	var keys []string
	for _, st := range d.States {
		var b strings.Builder
		fmt.Fprintf(&b, "A%d", st.Accept)
		for _, e := range st.Errors {
			fmt.Fprintf(&b, "|E%s:%s", e.Event, e.Code)
		}
		k := b.String()
		if _, ok := blockKey[k]; !ok {
			blockKey[k] = len(keys)
			keys = append(keys, k)
		}
		blockOf[st.ID] = blockKey[k]
	}

	// Refine until fixpoint: split blocks whose members' transitions
	// land in different blocks. Each iteration assigns new block IDs in
	// state-ID order keyed by (old block, transition signature), so the
	// numbering is stable exactly when the partition stops changing.
	for {
		type key struct {
			old int
			sig string
		}
		newBlocks := map[key]int{}
		next := make([]int, len(d.States))
		nblocks := 0
		for _, st := range d.States {
			var b strings.Builder
			for _, t := range st.Trans {
				if t < 0 {
					b.WriteString("-,")
				} else {
					fmt.Fprintf(&b, "%d,", blockOf[t])
				}
			}
			k := key{blockOf[st.ID], b.String()}
			id, ok := newBlocks[k]
			if !ok {
				id = nblocks
				newBlocks[k] = id
				nblocks++
			}
			next[st.ID] = id
		}
		same := true
		for i := range next {
			if next[i] != blockOf[i] {
				same = false
				break
			}
		}
		blockOf = next
		if same {
			break
		}
	}

	// Rebuild: one state per block, BFS order from the start block.
	nblocks := 0
	for _, b := range blockOf {
		if b+1 > nblocks {
			nblocks = b + 1
		}
	}
	rep := make([]*State, nblocks)
	for _, st := range d.States {
		if rep[blockOf[st.ID]] == nil {
			rep[blockOf[st.ID]] = st
		}
	}
	out := &DFA{
		NClasses: d.NClasses,
		ClassOf:  d.ClassOf,
		Rep:      d.Rep,
		EOFClass: d.EOFClass,
		NFA:      d.NFA,
	}
	newID := map[int]int{}
	queue := []int{blockOf[d.Start]}
	out.Start = 0
	newID[blockOf[d.Start]] = 0
	out.StartBOL = 0
	if bb := blockOf[d.StartBOL]; bb != blockOf[d.Start] {
		queue = append(queue, bb)
		newID[bb] = 1
		out.StartBOL = 1
	}
	for len(queue) > 0 {
		ob := queue[0]
		queue = queue[1:]
		rs := rep[ob]
		st := &State{
			ID:        newID[ob],
			Trans:     make([]int, d.NClasses),
			Accept:    rs.Accept,
			Errors:    rs.Errors,
			LiveRules: rs.LiveRules,
			LivePos:   rs.LivePos,
		}
		out.States = append(out.States, st)
		for c, t := range rs.Trans {
			if t < 0 {
				st.Trans[c] = -1
				continue
			}
			tb := blockOf[t]
			if _, ok := newID[tb]; !ok {
				newID[tb] = len(out.States) + len(queue)
				queue = append(queue, tb)
			}
			st.Trans[c] = newID[tb]
		}
	}
	return out
}

// Text renders the DFA as a readable transition listing (dump.dfa /
// dump.dfa-min output).
func (d *DFA) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "classes: %d (EOF class %d)\n", d.NClasses, d.EOFClass)
	for _, st := range d.States {
		fmt.Fprintf(&b, "s%d", st.ID)
		if st.ID == d.Start {
			b.WriteString(" start")
		}
		if st.Accept >= 0 {
			fmt.Fprintf(&b, " accept(rule %d)", st.Accept)
		}
		for _, e := range st.Errors {
			fmt.Fprintf(&b, " error(%s,%s)", e.Event, e.Code)
		}
		b.WriteByte('\n')
		for c, t := range st.Trans {
			if t < 0 {
				continue
			}
			fmt.Fprintf(&b, "  class %d (%s) -> s%d\n", c, repString(d.Rep[c]), t)
		}
	}
	return b.String()
}

// Dot renders the DFA as a graphviz dot graph (dot.dfa output).
func (d *DFA) Dot(name string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "digraph %s {\n  rankdir=LR;\n  node [shape=circle];\n", name)
	fmt.Fprintf(&b, "  start [shape=point];\n  start -> s%d;\n", d.Start)
	for _, st := range d.States {
		if st.Accept >= 0 {
			fmt.Fprintf(&b, "  s%d [shape=doublecircle, label=\"s%d\\nrule %d\"];\n", st.ID, st.ID, st.Accept)
		}
		for c, t := range st.Trans {
			if t < 0 {
				continue
			}
			fmt.Fprintf(&b, "  s%d -> s%d [label=%q];\n", st.ID, t, repString(d.Rep[c]))
		}
	}
	b.WriteString("}\n")
	return b.String()
}

// repString renders a representative symbol readably.
func repString(sym int) string {
	if sym == nfa.EOF {
		return "$EOF"
	}
	c := byte(sym)
	switch {
	case c == '\n':
		return `\n`
	case c == '\t':
		return `\t`
	case c < 0x20 || c > 0x7e:
		return fmt.Sprintf(`\x%02x`, c)
	default:
		return string(c)
	}
}
