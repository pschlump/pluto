#!/usr/bin/env python3
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("bloom/bloom.go", "classic-bit-set", "if b.bits[w]&mask == 0 {\n\t\t\tb.bits[w] |= mask\n\t\t\tb.set++\n\t\t\tchanged = true", "if b.bits[w]&mask == 0 {\n\t\t\tb.bits[w] &= mask\n\t\t\tb.set++\n\t\t\tchanged = true"),
    ("bloom/bloom.go", "classic-membership-bit", "if b.bits[p>>6]&(uint64(1)<<(p&63)) == 0 {\n\t\t\treturn false", "if b.bits[p>>6]&(uint64(1)<<(p&63)) != 0 {\n\t\t\treturn false"),
    ("bloom/bloom.go", "classic-added-count", "b.added++\n\treturn changed", "b.added += 2\n\treturn changed"),
    ("bloom/bloom.go", "classic-reset-bits", "clear(b.bits)", "clear(b.bits[:0])"),
    ("bloom/bloom.go", "classic-merge-or", "nw := b.bits[i] | w", "nw := b.bits[i] & w"),
    ("bloom/bloom.go", "classic-wire-size", "binary.LittleEndian.PutUint64(out[0:], b.m)", "binary.LittleEndian.PutUint64(out[0:], uint64(b.k))"),
    ("bloom/bloom.go", "classic-padding-rejection", "if rem := m & 63; rem != 0 && b.bits[words-1]>>(rem) != 0 {", "if rem := m & 63; rem != 0 && b.bits[words-1]>>(rem) == 0 {"),
    ("bloom/hash.go", "classic-zero-step", "if step == 0 {\n\t\tstep = 1", "if step == 0 {\n\t\tstep = 2"),
    ("bloom/hash.go", "classic-probe-advance", "p += step", "p++"),
    ("bloom/hash.go", "classic-signed-byte", "h += uint32(int32(int8(v[0])))", "h += uint32(v[0])"),
    ("bloom/hash.go", "classic-murmur-finalize", "h ^= h >> 15\n\treturn h", "h ^= h >> 14\n\treturn h"),
    ("bloom_filter/bloom_filter.go", "generic-probe-sign", "position := (combined & math.MaxInt64) % b.bitSize\n\t\tcombined += hash2\n\t\tword, mask", "position := combined % b.bitSize\n\t\tcombined += hash2\n\t\tword, mask"),
    ("bloom_filter/bloom_filter.go", "generic-probe-advance", "position := (combined & math.MaxInt64) % b.bitSize\n\t\tcombined += hash2\n\t\tword, mask", "position := (combined & math.MaxInt64) % b.bitSize\n\t\tcombined++\n\t\tword, mask"),
    ("bloom_filter/bloom_filter.go", "generic-bit-set", "b.words[word] |= mask", "b.words[word] &= mask"),
    ("bloom_filter/bloom_filter.go", "generic-merge-or", "combined := b.words[i] | word", "combined := b.words[i] & word"),
    ("bloom_filter/bloom_filter.go", "pbf-hash-count", "binary.LittleEndian.PutUint32(out[12:], uint32(b.hashCount))", "binary.LittleEndian.PutUint32(out[12:], uint32(b.hashCount)+1)"),
    ("bloom_filter/bloom_filter.go", "pbf-padding-rejection", "if remainder := bitSize & 63; remainder != 0 && filter.words[len(filter.words)-1]>>remainder != 0 {", "if remainder := bitSize & 63; remainder != 0 && filter.words[len(filter.words)-1]>>remainder == 0 {"),
    ("bloom_filter/guava_codec.go", "guava-word-byte-order", "binary.BigEndian.AppendUint32(buffer, uint32(len(b.words)))", "binary.LittleEndian.AppendUint32(buffer, uint32(len(b.words)))"),
    ("bloom_filter/probe_sink.go", "probe-sink-uint64", "s.data = binary.LittleEndian.AppendUint64(s.data, value)", "s.data = binary.BigEndian.AppendUint64(s.data, value)"),
    ("hyperloglog/hyperloglog.go", "hll-register-update", "if rank > getRegister(&h.dense, int(idx)) {", "if rank < getRegister(&h.dense, int(idx)) {"),
    ("hyperloglog/hyperloglog.go", "hll-count-cache", "if h.valid.Load() {", "if !h.valid.Load() {"),
    ("hyperloglog/hyperloglog.go", "hll-max-merge", "if v := getRegister(&o.dense, i); v > getRegister(&h.dense, i) {", "if v := getRegister(&o.dense, i); v < getRegister(&h.dense, i) {"),
    ("hyperloglog/hyperloglog.go", "hll-register-unpack", "v |= p[b+1] << (8 - fb)", "v |= p[b+1] << (7 - fb)"),
    ("hyperloglog/estimate.go", "hll-small-range", "if zeros := reghisto[0]; zeros > 0 && e <= lcThreshold {", "if zeros := reghisto[0]; zeros == 0 && e <= lcThreshold {"),
]

COMMANDS = [
    ["go", "test", "-count=1", "./bloom", "./bloom_filter", "./hyperloglog"],
    ["go", "test", "-count=1", ".", "-run", "Phase28"],
    ["go", "test", "-count=1", "./dafny", "-run", "Phase28"],
]


def run(cmd, cwd):
    return subprocess.run(cmd, cwd=cwd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, timeout=60)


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
            for command in COMMANDS:
                cwd = ROOT / "verification" if command[0] == "go" and command[-1] == "Phase28" or (len(command) > 2 and command[-2] == "Phase28") else ROOT
                result = run(command, cwd)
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
