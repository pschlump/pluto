/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package greplib

import (
	"github.com/pschlump/pluto/regex_ast"
	"github.com/pschlump/pluto/srcpos"
)

type (
	astNode = regex_ast.Node
	pos     = srcpos.Pos
)

func originFor(string) srcpos.Pos { return srcpos.Pos{File: "test", Line: 1, Col: 1} }
