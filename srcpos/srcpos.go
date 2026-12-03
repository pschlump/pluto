/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package srcpos carries source locations (file, line, column) through
// a compiler pipeline: from the parser, through regex ASTs, NFA states
// and DFA states, to the error a user finally sees.
//
// Pos is a small comparable value, so it can be stored on every AST
// node and NFA state at no cost beyond its size. Error pairs a Pos with
// a cause and renders as "file:line:col: message"; ErrorList collects
// several of them.
//
// Nothing in this package is shared mutable state; all values are safe
// to copy and to read from many goroutines.
package srcpos

import (
	"errors"
	"fmt"
	"strings"
)

// Pos is a source position. Line and Col are 1-based; Offset is a
// 0-based byte offset into File (or into the pattern, for positions
// produced inside a pattern parser). The zero Pos means "unknown".
type Pos struct {
	File   string
	Line   int
	Col    int
	Offset int
}

// IsValid reports whether p carries a line number.
func (p Pos) IsValid() bool { return p.Line > 0 }

// String renders p as "file:line:col", "line:col" when there is no file
// name, or "-" when the position is unknown.
func (p Pos) String() string {
	if !p.IsValid() {
		if p.File != "" {
			return p.File
		}
		return "-"
	}
	if p.File == "" {
		return fmt.Sprintf("%d:%d", p.Line, p.Col)
	}
	return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Col)
}

// Advance returns the position reached after reading text starting at
// p: the offset moves by len(text), the line increments on each '\n'
// and the column restarts at 1 after one.
func (p Pos) Advance(text string) Pos {
	for i := 0; i < len(text); i++ {
		p.Offset++
		if text[i] == '\n' {
			p.Line++
			p.Col = 1
		} else {
			p.Col++
		}
	}
	return p
}

// Within returns the position of byte offset off inside a text that
// begins at p. It is how a pattern-relative offset (from a regex
// parser) is mapped back to a file position.
func (p Pos) Within(text string, off int) Pos {
	if off > len(text) {
		off = len(text)
	}
	if off < 0 {
		off = 0
	}
	return p.Advance(text[:off])
}

// Error is an error attached to a source position.
type Error struct {
	Pos Pos
	Err error
}

// Errorf returns an *Error at pos with a formatted message. A %w verb
// wraps its operand as with fmt.Errorf.
func Errorf(pos Pos, format string, args ...any) *Error {
	return &Error{Pos: pos, Err: fmt.Errorf(format, args...)}
}

// Error implements the error interface: "position: message".
func (e *Error) Error() string {
	if e.Err == nil {
		return e.Pos.String()
	}
	if !e.Pos.IsValid() && e.Pos.File == "" {
		return e.Err.Error()
	}
	return e.Pos.String() + ": " + e.Err.Error()
}

// Unwrap returns the underlying cause.
func (e *Error) Unwrap() error { return e.Err }

// PosOf extracts the position of the first *Error in err's chain. The
// boolean is false when err carries no position.
func PosOf(err error) (Pos, bool) {
	var se *Error
	if errors.As(err, &se) {
		return se.Pos, true
	}
	return Pos{}, false
}

// Relocate translates a pattern-relative error into a file position.
// If err is (or wraps) an *Error, its Pos.Offset is taken as an offset
// into text, which begins at origin, and the result is located at
// origin.Within(text, offset). An error with no position is located at
// origin. nil stays nil.
func Relocate(err error, origin Pos, text string) error {
	if err == nil {
		return nil
	}
	var se *Error
	if errors.As(err, &se) {
		return &Error{Pos: origin.Within(text, se.Pos.Offset), Err: se.Err}
	}
	return &Error{Pos: origin, Err: err}
}

// ErrorList is an ordered collection of errors, usually *Error values.
type ErrorList []error

// Add appends err (ignored when nil).
func (l *ErrorList) Add(err error) {
	if err != nil {
		*l = append(*l, err)
	}
}

// Addf appends a formatted error at pos.
func (l *ErrorList) Addf(pos Pos, format string, args ...any) {
	*l = append(*l, Errorf(pos, format, args...))
}

// Err returns nil for an empty list, or the list itself as an error.
func (l ErrorList) Err() error {
	if len(l) == 0 {
		return nil
	}
	return l
}

// Error joins the messages one per line.
func (l ErrorList) Error() string {
	parts := make([]string, len(l))
	for i, e := range l {
		parts[i] = e.Error()
	}
	return strings.Join(parts, "\n")
}

// Unwrap lets errors.Is and errors.As see every member.
func (l ErrorList) Unwrap() []error { return l }
