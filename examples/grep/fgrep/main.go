/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Command fgrep is a fgrep (grep -F, fixed strings) implementation on pluto's NFA/DFA packages.
// See ../README.adoc.
package main

import (
	"os"

	"github.com/pschlump/pluto/examples/grep/greplib"
)

func main() {
	os.Exit(greplib.Main("fgrep", os.Args[1:], greplib.Fixed, os.Stdin, os.Stdout, os.Stderr))
}
