#!/usr/bin/env python3
from pathlib import Path
import os
import subprocess

ROOT = Path(__file__).resolve().parent.parent
CASES = [
    ("analysis/analysis.go", "analysis-filter-copy", "filters: append([]TokenFilter(nil), filters...),", "filters: filters,", "./analysis"),
    ("analysis/filters.go", "analysis-removed-gaps", "removedIncrement += token.PositionIncrement", "removedIncrement = token.PositionIncrement", "./analysis"),
    ("analysis/structured_filters.go", "analysis-shingle-adjacency", "if offset != 0 && part.PositionIncrement != 1 {", "if offset != 0 && part.PositionIncrement != 0 {", "./analysis"),
    ("analysis/structured_filters.go", "analysis-ngram-end-offset", "EndOffset:         original.StartOffset + offsets[start+length],", "EndOffset:         original.StartOffset + offsets[start],", "./analysis"),
    ("analysis/structured_filters.go", "analysis-synonym-position", "token.PositionIncrement = 0", "token.PositionIncrement = 1", "./analysis"),
    ("search/eval.go", "search-pure-negative", "if !required && result.minimumShould == 0 {\n\t\t\tresult.minimumShould = 1\n\t\t}\n\t\tif !required && shouldCount == 0 {\n\t\t\tresult.minimumShould = 1\n\t\t}", "", "./search"),
    ("search/eval.go", "search-stable-ties", "return a.document - b.document", "return b.document - a.document", "./search"),
    ("search/eval.go", "search-phrase-position", "target := position + q.phrasePositions[offset] - q.phrasePositions[q.phraseBase]", "target := position", "./search"),
    ("search/search.go", "search-stored-vector-copy", "fields[position] = cloneField(field)", "fields[position] = field", "./search"),
    ("search/results.go", "search-cursor-generation", "if options.After != nil && (options.After.Generation != i.generation || options.After.Position < 0) {", "if options.After != nil && options.After.Position < 0 {", "./search"),
    ("search/results.go", "search-key-cursor-generation", "if options.AfterKey != nil && (options.AfterKey.Generation != i.generation || options.AfterKey.SortFingerprint != fingerprint) {", "if options.AfterKey != nil && options.AfterKey.SortFingerprint != fingerprint {", "./search"),
    ("search/persist.go", "search-wal-checksum", "if crc32.ChecksumIEEE(payload) != expected {\n\t\t\treturn fmt.Errorf(\"%w: WAL checksum mismatch\", ErrCorruptIndex)", "if false {\n\t\t\treturn fmt.Errorf(\"%w: WAL checksum mismatch\", ErrCorruptIndex)", "./search"),
    ("search/persist.go", "search-wal-commit-bound", "operation.sequence <= recoveryBase || operation.sequence > lastCommit", "operation.sequence <= recoveryBase || operation.sequence >= lastCommit", "./search"),
    ("search/persist.go", "search-wal-trailing-frame", "if uint64(len(contents)-offset-8) < uint64(length) {\n\t\t\tbreak", "if uint64(len(contents)-offset-8) < uint64(length) {\n\t\t\treturn fmt.Errorf(\"%w: incomplete trailing WAL frame\", ErrCorruptIndex)", "./search"),
    ("search/vector_filtered.go", "search-filtered-vector-membership", "accept = func(document int) bool { return allowed[document] }", "accept = func(document int) bool { return true }", "./search"),
]


def run(case):
    relative, name, original, replacement, package = case
    source = ROOT / relative
    initial = source.read_bytes()
    if initial.count(original.encode()) != 1:
        raise RuntimeError(f"{name}: pattern count {initial.count(original.encode())}")
    source.write_bytes(initial.replace(original.encode(), replacement.encode(), 1))
    try:
        env = os.environ.copy()
        if name == "search-filtered-vector-fallback":
            env["GOMAXPROCS"] = "2"
        result = subprocess.run(["go", "test", "-race", "-count=1", package], cwd=ROOT, env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=120)
        killed = result.returncode != 0
        output = result.stdout.decode(errors="replace")
    except subprocess.TimeoutExpired as exc:
        killed = True
        output = (exc.stdout or b"").decode(errors="replace")
    finally:
        source.write_bytes(initial)
    print(f"{name}: {'killed' if killed else 'SURVIVED'}", flush=True)
    return killed, output


failures = 0
only = os.environ.get("PHASE52_ONLY")
for case in CASES:
    if only and case[1] != only:
        continue
    killed, output = run(case)
    if not killed:
        failures += 1
        print(output[-4000:])
if failures:
    raise SystemExit(f"{failures} mutations survived")
