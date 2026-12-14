#!/usr/bin/env python3
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parent.parent
CASES = [
    (ROOT / "count_min/count_min.go", "estimate-minimum", "estimate = min(estimate, s.cells[position])", "estimate = max(estimate, s.cells[position])"),
    (ROOT / "count_min/count_min.go", "total-overflow", "if count > math.MaxUint64-s.total {", "if count >= math.MaxUint64-s.total {"),
    (ROOT / "count_min/count_min.go", "increment-overflow", "if increments[position] < count || increments[position] > math.MaxUint64-s.cells[position] {", "if increments[position] < count {"),
    (ROOT / "count_min/count_min.go", "merge-cells", "s.cells[index] += count", "s.cells[index] -= count"),
    (ROOT / "count_min/count_min.go", "clear-total", "\ts.total = 0\n", ""),
    (ROOT / "ddsketch/ddsketch.go", "nearest-rank", "rank := uint64(math.Floor(q * float64(s.total-1)))", "rank := uint64(math.Ceil(q * float64(s.total-1)))"),
    (ROOT / "ddsketch/ddsketch.go", "negative-order", "negative[left], negative[right] = negative[right], negative[left]", "negative[left], negative[right] = negative[left], negative[right]"),
    (ROOT / "ddsketch/ddsketch.go", "negative-value", "\t\tvalue = -value\n", ""),
    (ROOT / "ddsketch/ddsketch.go", "representative", "value := math.Exp(float64(index)*s.logGamma) * (2 / (s.gamma + 1))", "value := math.Exp(float64(index)*s.logGamma)"),
    (ROOT / "ddsketch/ddsketch.go", "merge-total", "\ts.total += other.total\n", ""),
    (ROOT / "ddsketch/ddsketch.go", "merge-compatibility", "if math.Float64bits(s.alpha) != math.Float64bits(other.alpha) {", "if math.Float64bits(s.alpha) == math.Float64bits(other.alpha) {"),
]

def run(case):
    source, name, original, replacement = case
    initial = source.read_bytes()
    if initial.count(original.encode()) != 1:
        raise RuntimeError(f"{name}: pattern count {initial.count(original.encode())}")
    source.write_bytes(initial.replace(original.encode(), replacement.encode(), 1))
    try:
        result = subprocess.run(["go", "test", "-count=1", "./count_min", "./ddsketch", "./verification"], cwd=ROOT, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=90)
        killed = result.returncode != 0
        output = result.stdout.decode(errors="replace")
    except subprocess.TimeoutExpired as exc:
        killed = True
        output = (exc.stdout or b"").decode(errors="replace")
    finally:
        source.write_bytes(initial)
    print(f"{name}: {'killed' if killed else 'SURVIVED'}")
    return killed, output

failures = 0
for case in CASES:
    killed, output = run(case)
    if not killed:
        failures += 1
        print(output[-4000:])
if failures:
    raise SystemExit(f"{failures} mutations survived")
