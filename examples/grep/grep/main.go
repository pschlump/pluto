/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Command grep is a grep (POSIX basic regular expressions) implementation on pluto's NFA/DFA packages.
// See ../README.adoc.
package main

import (
	"os"

	"github.com/pschlump/pluto/examples/grep/greplib"
)

func main() {
	os.Exit(greplib.Main("grep", os.Args[1:], greplib.BRE, os.Stdin, os.Stdout, os.Stderr))
}
