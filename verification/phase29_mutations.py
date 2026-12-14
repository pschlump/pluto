#!/usr/bin/env python3
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("run_length/run_length.go", "rle-initial-polarity", "if data[0]&0x80 != 0 {", "if data[0]&0x80 == 0 {"),
    ("run_length/run_length.go", "rle-split-boundary", "for run > maxRun {", "for run >= maxRun {"),
    ("run_length/run_length.go", "rle-split-zero", "out = append(out, maxRun, 0)", "out = append(out, maxRun)"),
    ("run_length/run_length.go", "rle-run-increment", "run++", "run += 2"),
    ("run_length/run_length.go", "rle-whole-byte", "if total%8 != 0 {", "if total%7 != 0 {"),
    ("run_length/run_length.go", "rle-zero-blob", "if total == 0 {", "if total < 0 {"),
    ("run_length/run_length.go", "rle-alternation", "cur = !cur", "cur = cur"),
    ("huffman/huffman.go", "huffman-frequency", "freq[b]++", "freq[b] += 1 + int64(b&1)"),
    ("huffman/huffman.go", "huffman-tie-order", "return cmp.Compare(a.seq, b.seq)", "return cmp.Compare(b.seq, a.seq)"),
    ("huffman/huffman.go", "huffman-parent-frequency", "freq: left.freq + right.freq", "freq: left.freq * right.freq"),
    ("huffman/huffman.go", "huffman-child-order", "left, _ := h.Pop()\n\t\tright, _ := h.Pop()", "right, _ := h.Pop()\n\t\tleft, _ := h.Pop()"),
    ("huffman/huffman.go", "huffman-leaf-tag", "w.writeBit(1)\n\t\tw.writeBits(int(n.ch), 8)", "w.writeBit(0)\n\t\tw.writeBits(int(n.ch), 8)"),
    ("huffman/huffman.go", "huffman-count-width", "w.writeBits(len(data), 64)", "w.writeBits(len(data), 63)"),
    ("huffman/expand.go", "huffman-node-cap", "const maxTrieNodes = 2*alphabet - 1", "const maxTrieNodes = 2*alphabet - 2"),
    ("huffman/expand.go", "huffman-leaf-symbol-width", "ch, ok := r.readBits(8)", "ch, ok := r.readBits(7)"),
    ("huffman/expand.go", "huffman-branch-bit", "if bit == 0 {", "if bit != 0 {"),
    ("huffman/expand.go", "huffman-honest-count", "if !root.isLeaf() && n > int64(len(r.data)*8-r.pos) {", "if !root.isLeaf() && n >= int64(len(r.data)*8-r.pos) {"),
    ("lzw/lzw.go", "lzw-encoder-width-boundary", "if code == (1<<width) && width < maxWidth {", "if code+1 == (1<<width) && width < maxWidth {"),
    ("lzw/lzw.go", "lzw-live-table-boundary", "if codeword > i {", "if codeword >= i {"),
    ("lzw/lzw.go", "lzw-kwkwk", "s = val + val[:1]", "s = val + val"),
    ("lzw/lzw.go", "lzw-dictionary-entry", "st = append(st, val+s[:1])", "st = append(st, s+val[:1])"),
    ("lzw/lzw.go", "lzw-decoder-width-boundary", "if i == (1<<width)-1 && width < maxWidth {", "if i == (1<<width) && width < maxWidth {"),
    ("lzw/lzw.go", "lzw-missing-eof", "return nil // truncated stream / missing EOF", "return out"),
    ("lzw/lzw.go", "lzw-max-width", "maxWidth  = 16", "maxWidth  = 15"),
    ("lzw/lzw.go", "lzw-eof-width", "w.writeBits(eofCode, width)", "w.writeBits(eofCode, minWidth)"),
    ("compress_z/compress_z.go", "z-encoder-width-boundary", "if free > maxcode {", "if free >= maxcode {"),
    ("compress_z/expand.go", "z-decoder-width-boundary", "if d.free > d.maxcode {", "if d.free >= d.maxcode {"),
    ("compress_z/compress_z.go", "z-encoder-maxcode-clamp", "maxcode = maxmax", "maxcode = maxmax-1"),
    ("compress_z/expand.go", "z-decoder-maxcode-clamp", "d.maxcode = d.maxmax", "d.maxcode = d.maxmax-1"),
    ("compress_z/expand.go", "z-clear-width", "d.nBits = initBits", "d.nBits = initBits+1"),
    ("compress_z/expand.go", "z-clear-free", "d.free = firstEntry", "d.free = firstEntry+1"),
    ("compress_z/expand.go", "z-live-table-boundary", "if code >= d.free {", "if code > d.free {"),
    ("compress_z/expand.go", "z-suffix-entry", "d.suffix[d.free] = d.finchar", "d.suffix[d.free] = byte(d.oldcode)"),
    ("compress_z/bits.go", "z-writer-realignment", "rel := w.totalBits() - w.base\n\tm := 8 * int(n)", "rel := w.totalBits() - w.base\n\tm := 7 * int(n)"),
    ("compress_z/bits.go", "z-reader-code-mask", "code := r.acc & (1<<n - 1)", "code := r.acc & (1<<n - 2)"),
    ("compress_z/stream.go", "z-stream-dictionary-key", "key := uint64(w.ent)<<8 | uint64(c)", "key := uint64(w.ent)<<7 | uint64(c)"),
    ("compress_z/stream.go", "z-stream-magic", "r.head[1] != magic1", "r.head[1] != magic0"),
    ("compress_z/stream.go", "z-stream-maxbits", "if maxBits < 9 || maxBits > 16 {\n\t\t\t\tr.err = fmt.Errorf", "if maxBits < 9 || maxBits > 15 {\n\t\t\t\tr.err = fmt.Errorf"),
    ("compress_z/stream.go", "z-stream-absolute-position", "w.bw.drained += len(out)", "w.bw.drained += 0"),
]

COMMANDS = [
    (["go", "test", "-count=1", "./run_length", "./huffman", "./lzw", "./compress_z"], ROOT),
    (["go", "test", "-count=1", ".", "-run", "Phase29"], ROOT / "verification"),
]


def main():
    selected = sys.argv[1:]
    mutations = [m for m in MUTATIONS if not selected or m[1] in selected]
    for relative, name, old, _ in mutations:
        text = (ROOT / relative).read_text()
        if text.count(old) != 1:
            print(f"HARNESS ERROR {name}: pattern count {text.count(old)} in {relative}")
            return 2
    survivors = []
    for index, (relative, name, old, new) in enumerate(mutations, 1):
        path = ROOT / relative
        original = path.read_bytes()
        try:
            path.write_text(original.decode().replace(old, new, 1))
            outputs = []
            killed = False
            for command, cwd in COMMANDS:
                result = subprocess.run(command, cwd=cwd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, timeout=90)
                outputs.append(result.stdout)
                if result.returncode != 0:
                    killed = True
                    break
            print(f"{index:02d}/{len(mutations)} {'KILLED' if killed else 'SURVIVED'} {name}", flush=True)
            if not killed:
                survivors.append(name)
                print("\n".join(outputs))
        except subprocess.TimeoutExpired:
            killed = True
            print(f"{index:02d}/{len(mutations)} KILLED (timeout) {name}", flush=True)
        finally:
            path.write_bytes(original)
    print(f"Killed {len(mutations)-len(survivors)}/{len(mutations)}")
    return 1 if survivors else 0


if __name__ == "__main__":
    raise SystemExit(main())
