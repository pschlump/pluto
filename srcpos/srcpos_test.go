/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package srcpos

import (
	"errors"
	"fmt"
	"testing"
)

func TestPosString(t *testing.T) {
	cases := []struct {
		p    Pos
		want string
	}{
		{Pos{}, "-"},
		{Pos{Line: 3, Col: 4}, "3:4"},
		{Pos{File: "a.go", Line: 3, Col: 4}, "a.go:3:4"},
		{Pos{File: "a.go"}, "a.go"},
	}
	for _, c := range cases {
		if got := c.p.String(); got != c.want {
			t.Errorf("%+v = %q, want %q", c.p, got, c.want)
		}
	}
}

func TestAdvanceAndWithin(t *testing.T) {
	p := Pos{File: "f", Line: 1, Col: 1}
	q := p.Advance("ab\ncd")
	if q.Line != 2 || q.Col != 3 || q.Offset != 5 {
		t.Errorf("advance = %+v", q)
	}
	w := p.Within("ab\ncd", 4)
	if w.Line != 2 || w.Col != 2 {
		t.Errorf("within = %+v", w)
	}
	if p.Within("ab", 99).Offset != 2 || p.Within("ab", -1).Offset != 0 {
		t.Error("within must clamp")
	}
}

func TestErrorAndPosOf(t *testing.T) {
	base := errors.New("boom")
	e := &Error{Pos: Pos{File: "x", Line: 2, Col: 5}, Err: base}
	if e.Error() != "x:2:5: boom" || !errors.Is(e, base) {
		t.Errorf("error = %q", e)
	}
	wrapped := fmt.Errorf("ctx: %w", e)
	if p, ok := PosOf(wrapped); !ok || p.Line != 2 {
		t.Errorf("PosOf = %v %v", p, ok)
	}
	if _, ok := PosOf(base); ok {
		t.Error("plain error has no position")
	}
	if got := Errorf(Pos{}, "plain %d", 1).Error(); got != "plain 1" {
		t.Errorf("no-pos error = %q", got)
	}
}

func TestRelocate(t *testing.T) {
	origin := Pos{File: "f", Line: 10, Col: 4}
	inner := &Error{Pos: Pos{Offset: 2}, Err: errors.New("bad")}
	got := Relocate(inner, origin, "abcd")
	if got.Error() != "f:10:6: bad" {
		t.Errorf("relocate = %q", got)
	}
	if Relocate(nil, origin, "") != nil {
		t.Error("nil stays nil")
	}
	if Relocate(errors.New("x"), origin, "").Error() != "f:10:4: x" {
		t.Error("unlocated error wrapped at origin")
	}
}

func TestErrorList(t *testing.T) {
	var l ErrorList
	if l.Err() != nil {
		t.Error("empty list is nil error")
	}
	l.Add(nil)
	l.Addf(Pos{File: "a", Line: 1, Col: 1}, "one")
	l.Add(errors.New("two"))
	if l.Err() == nil || l.Error() != "a:1:1: one\ntwo" {
		t.Errorf("list = %q", l.Error())
	}
	if _, ok := PosOf(l.Err()); !ok {
		t.Error("PosOf should see into the list")
	}
}
