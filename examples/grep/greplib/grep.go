/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package greplib

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pschlump/pluto/regex_ast"
	"github.com/pschlump/pluto/srcpos"
)

// Options is the parsed command line.
type Options struct {
	Dialect                           Dialect
	Engine                            Engine
	Patterns                          []string // -e arguments and the positional pattern
	PatternOrigins                    []srcpos.Pos
	Files                             []string
	IgnoreCase, Invert, Word, Line    bool
	Count, FilesWith, FilesWithout    bool
	LineNumber, ByteOffset, OnlyMatch bool
	Quiet, NoMessages, Recursive      bool
	WithFilename, NoFilename, Stats   bool
	ShowPattern                       bool
	MaxCount, After, Before           int
	explicitFilename                  bool
}

const usageText = `usage: %s [OPTION]... PATTERNS [FILE]...
  -E -F -G       pattern syntax: extended, fixed strings, basic
  -e PATTERN     use PATTERN (repeatable);  -f FILE  read patterns from FILE
  -i  -v  -w  -x  ignore case, invert, whole words, whole lines
  -c  -l  -L  -q  count, list matching files, list non-matching files, quiet
  -n  -b  -o  -H  -h  line numbers, byte offsets, only matching part, file names
  -m NUM  -A NUM  -B NUM  -C NUM  max matches, context lines
  -r             recurse into directories;  -s  suppress file errors
  --engine=auto|nfa|dfa   how to run the automaton (default auto)
  --stats        print automaton sizes and engine used to stderr
  --show-pattern prefix each match with the pattern that matched (file:line)
`

// ParseArgs parses command-line arguments (without the program name).
// prog and dialect give the defaults of grep, egrep or fgrep.
func ParseArgs(args []string, dialect Dialect) (*Options, error) {
	o := &Options{Dialect: dialect, MaxCount: -1}
	var patFiles []string
	havePat := false
	var rest []string
	addPat := func(text string, origin srcpos.Pos) {
		for i, line := range strings.Split(text, "\n") {
			o.Patterns = append(o.Patterns, line)
			po := origin
			po.Line += i
			o.PatternOrigins = append(o.PatternOrigins, po)
		}
		havePat = true
	}
	argN := 0
	needArg := func(i *int, flag string, val string, inline bool) (string, error) {
		if inline {
			return val, nil
		}
		*i++
		if *i >= len(args) {
			return "", fmt.Errorf("option requires an argument -- '%s'", flag)
		}
		return args[*i], nil
	}
	num := func(s, flag string) (int, error) {
		v, err := strconv.Atoi(s)
		if err != nil || v < 0 {
			return 0, fmt.Errorf("invalid argument %q for -%s", s, flag)
		}
		return v, nil
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			rest = append(rest, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "--") {
			name, val, hasVal := strings.Cut(a[2:], "=")
			switch name {
			case "engine":
				switch val {
				case "auto":
					o.Engine = EngineAuto
				case "nfa":
					o.Engine = EngineNFA
				case "dfa":
					o.Engine = EngineDFA
				default:
					return nil, fmt.Errorf("--engine must be auto, nfa or dfa")
				}
			case "stats":
				o.Stats = true
			case "show-pattern":
				o.ShowPattern = true
			case "extended-regexp":
				o.Dialect = ERE
			case "fixed-strings":
				o.Dialect = Fixed
			case "basic-regexp":
				o.Dialect = BRE
			case "ignore-case":
				o.IgnoreCase = true
			case "invert-match":
				o.Invert = true
			case "count":
				o.Count = true
			case "line-number":
				o.LineNumber = true
			case "recursive":
				o.Recursive = true
			case "word-regexp":
				o.Word = true
			case "line-regexp":
				o.Line = true
			case "only-matching":
				o.OnlyMatch = true
			case "quiet", "silent":
				o.Quiet = true
			case "files-with-matches":
				o.FilesWith = true
			case "files-without-match":
				o.FilesWithout = true
			case "with-filename":
				o.WithFilename = true
			case "no-filename":
				o.NoFilename = true
			case "help":
				return nil, fmt.Errorf("help")
			default:
				_ = hasVal
				return nil, fmt.Errorf("unrecognized option '--%s'", name)
			}
			continue
		}
		if len(a) < 2 || a[0] != '-' {
			rest = append(rest, a)
			continue
		}
		for j := 1; j < len(a); j++ {
			c := a[j]
			inline := j+1 < len(a)
			val := ""
			if inline {
				val = a[j+1:]
			}
			switch c {
			case 'E':
				o.Dialect = ERE
			case 'F':
				o.Dialect = Fixed
			case 'G':
				o.Dialect = BRE
			case 'i', 'y':
				o.IgnoreCase = true
			case 'v':
				o.Invert = true
			case 'w':
				o.Word = true
			case 'x':
				o.Line = true
			case 'c':
				o.Count = true
			case 'l':
				o.FilesWith = true
			case 'L':
				o.FilesWithout = true
			case 'n':
				o.LineNumber = true
			case 'b':
				o.ByteOffset = true
			case 'o':
				o.OnlyMatch = true
			case 'q':
				o.Quiet = true
			case 's':
				o.NoMessages = true
			case 'r', 'R':
				o.Recursive = true
			case 'H':
				o.WithFilename = true
			case 'h':
				o.NoFilename = true
			case 'e', 'f', 'm', 'A', 'B', 'C':
				v, err := needArg(&i, string(c), val, inline)
				if err != nil {
					return nil, err
				}
				switch c {
				case 'e':
					argN++
					addPat(v, srcpos.Pos{File: fmt.Sprintf("<-e argument %d>", argN), Line: 1, Col: 1})
				case 'f':
					patFiles = append(patFiles, v)
					havePat = true
				case 'm':
					if o.MaxCount, err = num(v, "m"); err != nil {
						return nil, err
					}
				case 'A':
					if o.After, err = num(v, "A"); err != nil {
						return nil, err
					}
				case 'B':
					if o.Before, err = num(v, "B"); err != nil {
						return nil, err
					}
				case 'C':
					n, err := num(v, "C")
					if err != nil {
						return nil, err
					}
					o.After, o.Before = n, n
				}
				j = len(a) // the rest of this argument was the value
			default:
				return nil, fmt.Errorf("invalid option -- '%c'", c)
			}
		}
	}
	for _, pf := range patFiles {
		data, err := os.ReadFile(pf)
		if err != nil {
			return nil, err
		}
		text := strings.TrimSuffix(string(data), "\n")
		if len(data) > 0 {
			addPat(text, srcpos.Pos{File: pf, Line: 1, Col: 1})
		}
	}
	if !havePat {
		if len(rest) == 0 {
			return nil, fmt.Errorf("no pattern given")
		}
		argN++
		addPat(rest[0], srcpos.Pos{File: "<pattern argument>", Line: 1, Col: 1})
		rest = rest[1:]
	}
	o.Files = rest
	return o, nil
}

// Compile parses every pattern, applies -i/-x, and builds a Matcher. All
// pattern errors are collected and returned together, each located at
// its file:line:col.
func (o *Options) Compile() (*Matcher, error) {
	var errs srcpos.ErrorList
	var asts []*regex_ast.Node
	var origins []srcpos.Pos
	for i, p := range o.Patterns {
		ast, err := ParsePattern(p, o.Dialect, o.PatternOrigins[i])
		if err != nil {
			errs.Add(err)
			continue
		}
		if o.IgnoreCase {
			foldCase(ast)
		}
		if o.Line {
			ast = wholeLine(ast)
		}
		asts = append(asts, ast)
		origins = append(origins, o.PatternOrigins[i])
	}
	if err := errs.Err(); err != nil {
		return nil, err
	}
	return NewMatcher(asts, origins, o.Engine)
}

// Main runs a grep command and returns its exit status: 0 if a line
// was selected, 1 if none was, 2 on error.
func Main(prog string, args []string, dialect Dialect, stdin io.Reader, stdout, stderr io.Writer) int {
	o, err := ParseArgs(args, dialect)
	if err != nil {
		if err.Error() != "help" {
			fmt.Fprintf(stderr, "%s: %v\n", prog, err)
		}
		fmt.Fprintf(stderr, usageText, prog)
		return 2
	}
	m, err := o.Compile()
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", prog, err)
		return 2
	}
	if o.Stats {
		fmt.Fprintf(stderr, "%s: engine=%s nfa-states=%d dfa-states=%d %s\n", prog, m.Engine, m.NFAStates, m.DFAStates, m.Note)
	}
	g := &runner{o: o, m: m, prog: prog, out: bufio.NewWriter(stdout), err: stderr}
	defer g.out.Flush()
	files := o.Files
	if len(files) == 0 {
		if o.Recursive {
			files = []string{"."}
		} else {
			files = []string{"-"}
		}
	}
	multi := len(files) > 1 || o.Recursive
	g.showName = (multi || o.WithFilename) && !o.NoFilename
	matched, failed := false, false
	for _, f := range files {
		ok, bad := g.path(f, stdin)
		matched = matched || ok
		failed = failed || bad
		if o.Quiet && matched {
			break
		}
	}
	switch {
	case failed && !(o.Quiet && matched):
		return 2
	case matched:
		return 0
	}
	return 1
}

type runner struct {
	o        *Options
	m        *Matcher
	prog     string
	out      *bufio.Writer
	err      io.Writer
	showName bool
}

func (g *runner) warn(format string, args ...any) {
	if !g.o.NoMessages {
		g.out.Flush()
		fmt.Fprintf(g.err, g.prog+": "+format+"\n", args...)
	}
}

// path searches a file, or a directory tree when -r is set.
func (g *runner) path(name string, stdin io.Reader) (matched, failed bool) {
	if name == "-" {
		return g.search("(standard input)", stdin), false
	}
	st, err := os.Stat(name)
	if err != nil {
		g.warn("%s: %v", name, unwrap(err))
		return false, true
	}
	if !st.IsDir() {
		return g.file(name)
	}
	if !g.o.Recursive {
		g.warn("%s: Is a directory", name)
		return false, false
	}
	filepath.WalkDir(name, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			g.warn("%s: %v", p, unwrap(err))
			failed = true
			return nil
		}
		if d.IsDir() {
			return nil
		}
		ok, bad := g.file(p)
		matched = matched || ok
		failed = failed || bad
		return nil
	})
	return matched, failed
}

func unwrap(err error) error {
	if pe, ok := err.(*fs.PathError); ok {
		return pe.Err
	}
	return err
}

func (g *runner) file(name string) (matched, failed bool) {
	f, err := os.Open(name)
	if err != nil {
		g.warn("%s: %v", name, unwrap(err))
		return false, true
	}
	defer f.Close()
	return g.search(name, f), false
}

// search runs the matcher over every line of r and prints results
// according to the options. It reports whether any line was selected.
func (g *runner) search(name string, r io.Reader) bool {
	o := g.o
	br := bufio.NewReaderSize(r, 64<<10)
	if head, _ := br.Peek(8 << 10); bytes.IndexByte(head, 0) >= 0 && !o.Count && !o.FilesWith && !o.FilesWithout && !o.Quiet {
		return g.binary(name, br)
	}
	var (
		lineNo, count, offset int
		afterLeft             int
		lastPrinted           = 0
		before                [][]byte // ring of pending before-context lines
		beforeNo              []int
	)
	prefix := func(n, off int, sep byte) string {
		var b strings.Builder
		if g.showName {
			b.WriteString(name)
			b.WriteByte(sep)
		}
		if o.LineNumber {
			b.WriteString(strconv.Itoa(n))
			b.WriteByte(sep)
		}
		if o.ByteOffset {
			b.WriteString(strconv.Itoa(off))
			b.WriteByte(sep)
		}
		return b.String()
	}
	for {
		line, err := br.ReadBytes('\n')
		if len(line) == 0 && err != nil {
			break
		}
		lineOff := offset
		offset += len(line)
		lineNo++
		line = bytes.TrimSuffix(line, []byte("\n"))
		pat, hit := g.selects(line)
		if hit != o.Invert {
			count++
			if o.Quiet || o.FilesWith || o.FilesWithout {
				switch {
				case o.Quiet:
					return true
				case o.FilesWithout:
					return false // has a match, so -L does not list it
				}
				return g.listed(name)
			}
			if !o.Count {
				if (o.After > 0 || o.Before > 0) && lastPrinted != 0 && lineNo-len(before) > lastPrinted+1 {
					g.out.WriteString("--\n")
				}
				for i, b := range before {
					g.out.WriteString(prefix(beforeNo[i], 0, '-'))
					g.out.Write(b)
					g.out.WriteByte('\n')
				}
				before, beforeNo = before[:0], beforeNo[:0]
				if o.OnlyMatch && !o.Invert {
					g.onlyMatching(line, prefix(lineNo, lineOff, ':'), pat)
				} else {
					g.out.WriteString(prefix(lineNo, lineOff, ':'))
					if o.ShowPattern && !o.Invert {
						fmt.Fprintf(g.out, "[%s] ", g.m.Patterns[pat])
					}
					g.out.Write(line)
					g.out.WriteByte('\n')
				}
				lastPrinted, afterLeft = lineNo, o.After
			}
			if o.MaxCount >= 0 && count >= o.MaxCount {
				break
			}
		} else if !o.Count && !o.Quiet {
			if afterLeft > 0 {
				g.out.WriteString(prefix(lineNo, lineOff, '-'))
				g.out.Write(line)
				g.out.WriteByte('\n')
				afterLeft--
				lastPrinted = lineNo
			} else if o.Before > 0 {
				before = append(before, append([]byte(nil), line...))
				beforeNo = append(beforeNo, lineNo)
				if len(before) > o.Before {
					before, beforeNo = before[1:], beforeNo[1:]
				}
			}
		}
		if err != nil {
			break
		}
	}
	if o.FilesWithout && count == 0 {
		g.listed(name)
		return true
	}
	if o.Count {
		if g.showName {
			fmt.Fprintf(g.out, "%s:", name)
		}
		fmt.Fprintf(g.out, "%d\n", count)
	}
	return count > 0 && !o.FilesWithout
}

// listed prints a file name for -l/-L.
func (g *runner) listed(name string) bool {
	if !g.o.Quiet {
		fmt.Fprintln(g.out, name)
	}
	return true
}

// selects reports whether line matches (before -v inversion).
func (g *runner) selects(line []byte) (pattern int, ok bool) {
	if g.o.Word {
		_, _, p, ok := g.m.FindWord(line, 0)
		return p, ok
	}
	return g.m.Contains(line)
}

// onlyMatching prints each non-empty match on its own line (-o).
func (g *runner) onlyMatching(line []byte, prefix string, _ int) {
	from := 0
	for from <= len(line) {
		var s, e, p int
		var ok bool
		if g.o.Word {
			s, e, p, ok = g.m.FindWord(line, from)
		} else {
			s, e, p, ok = g.m.Find(line, from)
		}
		if !ok {
			return
		}
		if e == s { // empty match: skip a byte, print nothing
			from = s + 1
			continue
		}
		g.out.WriteString(prefix)
		if g.o.ShowPattern {
			fmt.Fprintf(g.out, "[%s] ", g.m.Patterns[p])
		}
		g.out.Write(line[s:e])
		g.out.WriteByte('\n')
		from = e
	}
}

// binary handles a file with NUL bytes: report once if it matches.
func (g *runner) binary(name string, br *bufio.Reader) bool {
	for {
		line, err := br.ReadBytes('\n')
		if len(line) > 0 {
			line = bytes.TrimSuffix(line, []byte("\n"))
			if _, hit := g.selects(line); hit != g.o.Invert {
				fmt.Fprintf(g.out, "Binary file %s matches\n", name)
				return true
			}
		}
		if err != nil {
			return false
		}
	}
}
