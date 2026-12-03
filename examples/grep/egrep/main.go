/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Command egrep is a egrep (grep -E, extended regular expressions) implementation on pluto's NFA/DFA packages.
// See ../README.adoc.
package main

import (
	"os"

	"github.com/pschlump/pluto/examples/grep/greplib"
)

func main() {
	os.Exit(greplib.Main("egrep", os.Args[1:], greplib.ERE, os.Stdin, os.Stdout, os.Stderr))
}
