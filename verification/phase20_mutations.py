#!/usr/bin/env python3
"""One-at-a-time Phase 20 production mutation campaign."""

import os
import pathlib
import shutil
import subprocess
import sys
import tempfile

ROOT = pathlib.Path(__file__).resolve().parents[1]

MUTANTS = [
    ("srcpos-offset-not-advanced", "srcpos/srcpos.go", "\t\tp.Offset++\n", "\t\tp.Offset += 0\n"),
    ("srcpos-newline-not-counted", "srcpos/srcpos.go", "if text[i] == '\\n' {", "if text[i] == 'x' {"),
    ("srcpos-column-restarts-at-two", "srcpos/srcpos.go", "\t\t\tp.Col = 1\n", "\t\t\tp.Col = 2\n"),
    ("srcpos-within-does-not-clamp-high", "srcpos/srcpos.go", "\tif off > len(text) {\n\t\toff = len(text)\n\t}\n", ""),
    ("parser-star-becomes-plus", "regex_ast/regex_ast.go", "n = &Node{Kind: Star, Kids: []*Node{n}, Pos: n.Pos}", "n = &Node{Kind: Plus, Kids: []*Node{n}, Pos: n.Pos}"),
    ("parser-escape-newline-literal", "regex_ast/regex_ast.go", "\tcase 'n':\n\t\treturn '\\n', nil\n", "\tcase 'n':\n\t\treturn 'n', nil\n"),
    ("parser-reversed-range-accepted", "regex_ast/regex_ast.go", "\t\t\tif hi < lo {\n\t\t\t\treturn nil, p.errf(\"reversed range %q-%q\", string(lo), string(hi))\n\t\t\t}\n", ""),
    ("parser-class-negation-lost", "regex_ast/regex_ast.go", "\t\tn.Negated = true\n", "\t\tn.Negated = false\n"),
    ("repeat-unbounded-becomes-optional", "regex_ast/regex_ast.go", "kids = append(kids, &Node{Kind: Star, Kids: []*Node{Clone(n)}, Pos: n.Pos})", "kids = append(kids, &Node{Kind: Quest, Kids: []*Node{Clone(n)}, Pos: n.Pos})"),
    ("nfa-dot-includes-newline", "nfa/nfa.go", "\t\ts.Bits['\\n'>>6] &^= 1 << ('\\n' & 63) // '.' excludes newline\n", ""),
    ("nfa-negated-class-includes-eof", "nfa/nfa.go", "\t\t\ts.EOF = false // classes never match $EOF\n", ""),
    ("nfa-bol-closure-disabled", "nfa/sim.go", "\t\tif bol {\n\t\t\tfor _, e := range st.BolEps {", "\t\tif false {\n\t\t\tfor _, e := range st.BolEps {"),
    ("nfa-latest-rule-wins", "nfa/sim.go", "st.Accept < *acc", "st.Accept > *acc"),
    ("nfa-match-end-off-by-one", "nfa/sim.go", "end, rule = i+1, s.acc", "end, rule = i, s.acc"),
    ("nfa-eof-never-fed", "nfa/sim.go", "if eof && len(s.cur.dense) > 0 {", "if false && len(s.cur.dense) > 0 {"),
    ("dfa-bol-closure-disabled", "dfa/dfa.go", "\t\t\tif bol {\n\t\t\t\tfor _, e := range st.BolEps {", "\t\t\tif false {\n\t\t\t\tfor _, e := range st.BolEps {"),
    ("dfa-latest-rule-wins", "dfa/dfa.go", "ns.Accept < st.Accept", "ns.Accept > st.Accept"),
    ("dfa-minimize-ignores-transition-targets", "dfa/dfa.go", "fmt.Fprintf(&b, \"%d,\", blockOf[t])", "fmt.Fprintf(&b, \"%d,\", 0)"),
    ("dfa-eof-never-fed", "dfa/run.go", "\tif eof {\n\t\tif s = d.States[s].Trans[d.EOFClass]; s >= 0 {\n\t\t\tif a := d.States[s].Accept; a >= 0 {\n\t\t\t\tend, rule = len(data), a\n", "\tif false {\n\t\tif s = d.States[s].Trans[d.EOFClass]; s >= 0 {\n\t\t\tif a := d.States[s].Accept; a >= 0 {\n\t\t\t\tend, rule = len(data), a\n"),
    ("dfa-longest-forgets-later-accept", "dfa/run.go", "\t\t\tend, rule = i+1, a\n", "\t\t\tend, rule = 0, a\n"),
]


def run(cmd, cwd, timeout):
    try:
        result = subprocess.run(cmd, cwd=cwd, stdout=subprocess.PIPE,
                                stderr=subprocess.STDOUT, text=True, timeout=timeout)
        return result.returncode, result.stdout
    except subprocess.TimeoutExpired as exc:
        return 124, (exc.stdout or "") if isinstance(exc.stdout, str) else ""


def main():
    failures = []
    with tempfile.TemporaryDirectory(prefix="pluto-phase20-mutations-") as tmp:
        work = pathlib.Path(tmp) / "repo"
        shutil.copytree(ROOT, work, ignore=shutil.ignore_patterns(".git"))
        start = int(os.environ.get("PHASE20_START", "0"))
        for index, (name, rel, old, new) in enumerate(MUTANTS):
            if index < start:
                continue
            path = work / rel
            original = path.read_text()
            count = original.count(old)
            if count != 1:
                print(f"HARNESS ERROR {name}: replacement count {count}", flush=True)
                failures.append(name)
                continue
            path.write_text(original.replace(old, new))
            killed = False
            evidence = ""
            commands = [
                (["go", "test", "./srcpos", "./regex_ast", "./nfa", "./dfa"], 90, "production tests"),
                (["go", "-C", "verification", "test", "-run", "Phase20", "-count=1", "."], 90, "Phase 20 regressions"),
                (["go", "-C", "verification/dafny", "test", "-run", "Phase20", "-count=1"], 240, "Phase 20 differential tests"),
            ]
            for cmd, timeout, label in commands:
                code, output = run(cmd, work, timeout)
                if code != 0:
                    killed = True
                    evidence = label + (" timeout" if code == 124 else "")
                    break
            if killed:
                print(f"KILL {name} ({evidence})", flush=True)
            else:
                print(f"SURVIVED {name}", flush=True)
                failures.append(name)
            path.write_text(original)
    print(f"Phase 20 mutation result: {len(MUTANTS)-len(failures)}/{len(MUTANTS)} killed")
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
