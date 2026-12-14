#!/usr/bin/env python3
import pathlib
import subprocess
import sys

ROOT = pathlib.Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("deflate/huff.go", "reverse-bit-recurrence", "r = r<<1 | (v>>i)&1", "r = r<<1"),
    ("deflate/huff.go", "canonical-next-code", "nextCode[l] = c", "nextCode[l] = c+1"),
    ("deflate/tables.go", "fixed-literal-boundary", "case s <= 143:", "case s < 143:"),
    ("deflate/deflate.go", "stored-complement-emission", "e.w.writeBits(^uint(len(block)), 16)", "e.w.writeBits(uint(len(block)), 16)"),
    ("deflate/deflate.go", "dynamic-hlit", "e.w.writeBits(uint(nlen-257), 5)", "e.w.writeBits(uint(nlen-258), 5)"),
    ("deflate/deflate.go", "dynamic-hclen", "e.w.writeBits(uint(hcCount-4), 4)", "e.w.writeBits(uint(hcCount-5), 4)"),
    ("deflate/deflate.go", "fixed-btype", "e.w.writeBits(1, 2) // BTYPE 01: fixed", "e.w.writeBits(2, 2) // BTYPE 01: fixed"),
    ("deflate/deflate.go", "length-extra-value", "uint(int(t.length)-int(lengthBase[lc]))", "uint(int(t.length)-int(lengthBase[lc])+1)"),
    ("deflate/deflate.go", "distance-extra-value", "uint(int(t.dist)-int(distBase[dc]))", "uint(int(t.dist)-int(distBase[dc])+1)"),
    ("deflate/inflate.go", "stored-complement-check", "length != ^nlen&0xFFFF", "length != nlen&0xFFFF"),
    ("deflate/inflate.go", "stored-byte-alignment", "\tr.align()\n\tlength, ok", "\tlength, ok"),
    ("deflate/inflate.go", "end-of-block-symbol", "if sym == 256 {", "if sym == 257 {"),
    ("deflate/inflate.go", "reserved-literal-check", "if sym > 285 {", "if sym >= 285 {"),
    ("deflate/inflate.go", "distance-window-check", "if dsym > 29 {", "if dsym >= 29 {"),
    ("deflate/inflate.go", "overlap-copy", "*out = append(*out, (*out)[start+k])", "*out = append(*out, (*out)[start+k-1])"),
    ("deflate/stream.go", "stream-stored-complement", "length != ^nlen&0xFFFF", "length != nlen&0xFFFF"),
    ("gzip/gzip.go", "crc-trailer", "gz = le32(gz, crc.Checksum32(data, crc.IEEETable))", "gz = le32(gz, 0)"),
    ("gzip/gzip.go", "isize-trailer", "gz = le32(gz, uint32(len(data)))", "gz = le32(gz, 0)"),
    ("gzip/gzip.go", "reserved-header-flags", "flags&^(ftext|fhcrc|fextra|fname|fcomment) != 0", "flags&^(ftext|fhcrc|fextra|fname|fcomment|0x20) != 0"),
    ("gzip/gzip.go", "header-crc", "if want != uint16(crc.Checksum32(gz[:p], crc.IEEETable)&0xFFFF)", "if want == uint16(crc.Checksum32(gz[:p], crc.IEEETable)&0xFFFF)"),
    ("gzip/gzip.go", "multi-member-loop", "for len(gz) > 0 {", "for len(gz) > 8 {"),
    ("zlib/zlib.go", "header-fcheck", "flg += byte(31 - rem)", "flg += byte(30 - rem)"),
    ("zlib/zlib.go", "fdict-rejection", "if flg&0x20 != 0 {", "if flg&0x20 == 0 {"),
    ("zlib/zlib.go", "adler-word-order", "v := s2<<16 | s1\n\tif uint32(z[n+2])", "v := s1<<16 | s2\n\tif uint32(z[n+2])"),
]
COMMANDS = [
    ["go", "test", "-count=1", "./deflate", "./gzip", "./zlib"],
    ["go", "test", "-count=1", "-run", "Phase30", "."],
]

def run(cmd, cwd=ROOT, timeout=90):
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
