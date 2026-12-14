#!/usr/bin/env python3
import pathlib
import subprocess
import sys

ROOT = pathlib.Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("lz4/lz4.go", "literal-length-extension", "r := litLen - 15\n\t\t\tfor r >= 255 {\n\t\t\t\tout = append(out, 255)\n\t\t\t\tr -= 255\n\t\t\t}\n\t\t\tout = append(out, byte(r))\n\t\t} else {\n\t\t\tout[token] |= byte(litLen) << 4\n\t\t}\n\t\tout = append(out, src[anchor:i]...)", "r := litLen - 14\n\t\t\tfor r >= 255 {\n\t\t\t\tout = append(out, 255)\n\t\t\t\tr -= 255\n\t\t\t}\n\t\t\tout = append(out, byte(r))\n\t\t} else {\n\t\t\tout[token] |= byte(litLen) << 4\n\t\t}\n\t\tout = append(out, src[anchor:i]...)"),
    ("lz4/lz4.go", "final-literal-length-extension", "r := litLen - 15\n\t\tfor r >= 255 {\n\t\t\tout = append(out, 255)\n\t\t\tr -= 255\n\t\t}\n\t\tout = append(out, byte(r))\n\t} else {\n\t\tout[token] |= byte(litLen) << 4\n\t}\n\tout = append(out, src[anchor:]...)", "r := litLen - 14\n\t\tfor r >= 255 {\n\t\t\tout = append(out, 255)\n\t\t\tr -= 255\n\t\t}\n\t\tout = append(out, byte(r))\n\t} else {\n\t\tout[token] |= byte(litLen) << 4\n\t}\n\tout = append(out, src[anchor:]...)"),
    ("lz4/lz4.go", "match-length-extension", "r := matchLen - 15", "r := matchLen - 14"),
    ("lz4/lz4.go", "offset-emission", "out = append(out, byte(bestOff), byte(bestOff>>8))", "out = append(out, byte(bestOff>>8), byte(bestOff))"),
    ("lz4/lz4.go", "end-mark", "out = appendLE32(out, 0) // EndMark", "out = appendLE32(out, 1) // EndMark"),
    ("lz4/lz4.go", "content-checksum", "out = appendLE32(out, xxh32(data))", "out = appendLE32(out, 0)"),
    ("lz4/expand.go", "literal-extension-threshold", "if litLen == 15 {", "if litLen == 14 {"),
    ("lz4/expand.go", "literal-extension-step", "litLen += int(c)", "litLen += int(c) + 1"),
    ("lz4/expand.go", "offset-lower-bound", "offset < 1 || offset > len(out) || offset > maxOffset", "offset < 0 || offset > len(out) || offset > maxOffset"),
    ("lz4/expand.go", "offset-history-bound", "offset < 1 || offset > len(out) || offset > maxOffset", "offset < 1 || offset >= len(out) || offset > maxOffset"),
    ("lz4/expand.go", "offset-window-bound", "offset < 1 || offset > len(out) || offset > maxOffset", "offset < 1 || offset > len(out) || offset > maxOffset-1"),
    ("lz4/expand.go", "match-extension-step", "matchLen += int(c)", "matchLen += int(c) + 1"),
    ("lz4/expand.go", "overlap-copy", "out = append(out, out[start+i])", "out = append(out, out[start])"),
    ("lz4/expand.go", "content-size-check", "contentSize >= 0 && contentSize != int64(len(member))", "contentSize >= 0 && contentSize == int64(len(member))"),
    ("bzip2/bzip2.go", "rle1-chunk-limit", "chunk := min(run, 259)", "chunk := min(run, 260)"),
    ("bzip2/bzip2.go", "rle1-count", "byte(chunk-4)", "byte(chunk-3)"),
    ("bzip2/bzip2.go", "bwt-predecessor", "last[i] = s[(int(start)+n-1)%n]", "last[i] = s[int(start)]"),
    ("bzip2/bzip2.go", "rotation-rank-order", "return cmp.Compare(rank[a], rank[b])", "return cmp.Compare(rank[b], rank[a])"),
    ("bzip2/bzip2.go", "mtf-symbol-bias", "syms = append(syms, uint16(pos+1))", "syms = append(syms, uint16(pos))"),
    ("bzip2/bzip2.go", "mtf-front-update", "copy(list[1:pos+1], list[:pos])\n\t\tlist[0] = b", "copy(list[1:pos+1], list[:pos])\n\t\tlist[0] = list[1]"),
    ("bzip2/bzip2.go", "zero-run-runa", "n = (n - 1) >> 1", "n = (n - 2) >> 1"),
    ("bzip2/bzip2.go", "zero-run-runb", "n = (n - 2) >> 1", "n = n >> 1"),
    ("bzip2/bzip2.go", "eob-symbol", "syms = append(syms, uint16(nUsed+1)) // EOB", "syms = append(syms, uint16(nUsed)) // EOB"),
    ("bzip2/bzip2.go", "selector-count", "nSelectors := (len(syms) + maxSymsPerSelector - 1) / maxSymsPerSelector", "nSelectors := len(syms) / maxSymsPerSelector"),
    ("bzip2/expand.go", "tree-count-lower-bound", "nGroups < 2 || nGroups > 6", "nGroups < 3 || nGroups > 6"),
    ("bzip2/expand.go", "zero-run-value", "repeat += power << v", "repeat += power << (v + 1)"),
    ("bzip2/expand.go", "zero-run-power", "power <<= 1", "power <<= 2"),
    ("bzip2/expand.go", "eob-value", "if int(v) == alpha-1 {", "if int(v) == alpha-2 {"),
    ("bzip2/expand.go", "inverse-bwt-start", "tPos := tt[origPtr] >> 8", "tPos := tt[(origPtr+1)%len(tt)] >> 8"),
    ("bzip2/expand.go", "rle1-fourth-byte", "if byteRepeats == 3 {", "if byteRepeats == 2 {"),
    ("bzip2/expand.go", "rle1-repeat-count", "repeats = int(b)", "repeats = int(b) + 1"),
]
COMMANDS = [
    ["go", "test", "-count=1", "./lz4", "./bzip2"],
    ["go", "test", "-count=1", "-run", "Phase31", "."],
]

def run(cmd, cwd=ROOT, timeout=120):
    try:
        result = subprocess.run(cmd, cwd=cwd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=timeout)
        return result.returncode == 0, result.stdout.decode(errors="replace")
    except subprocess.TimeoutExpired:
        return False, "timeout"

def main():
    for path, name, old, _ in MUTATIONS:
        text = (ROOT / path).read_text()
        if text.count(old) != 1:
            print(f"PATTERN ERROR {name}: {path}: {text.count(old)} occurrences", file=sys.stderr)
            return 2
    ok, output = run(COMMANDS[0])
    if not ok:
        print("baseline failed\n" + output)
        return 2
    killed = 0
    for index, (path, name, old, new) in enumerate(MUTATIONS, 1):
        target = ROOT / path
        original = target.read_bytes()
        try:
            target.write_bytes(original.replace(old.encode(), new.encode(), 1))
            failures = []
            for cmd in COMMANDS:
                passed, output = run(cmd, cwd=ROOT if cmd[-1] != "." else ROOT / "verification")
                if not passed:
                    failures.append(output[-2000:])
            if failures:
                killed += 1
                print(f"{index:02}/{len(MUTATIONS)} KILLED {name}", flush=True)
            else:
                print(f"{index:02}/{len(MUTATIONS)} SURVIVED {name}", flush=True)
        finally:
            target.write_bytes(original)
    print(f"Killed {killed}/{len(MUTATIONS)}")
    return 0 if killed == len(MUTATIONS) else 1

if __name__ == "__main__":
    sys.exit(main())
