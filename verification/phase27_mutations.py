#!/usr/bin/env python3
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("g_lib/point2d.go", "pinned-product-rounding", "return math.FMA(x, y, 0)", "return x * y"),
    ("g_lib/point2d.go", "area-product-order", "return prod(b.X-a.X, c.Y-a.Y) - prod(b.Y-a.Y, c.X-a.X)", "return prod(b.Y-a.Y, c.X-a.X) - prod(b.X-a.X, c.Y-a.Y)"),
    ("g_lib/point2d.go", "ccw-positive-boundary", "case area2 > 0:", "case area2 >= 0:"),
    ("g_lib/point2d.go", "ccw-negative-boundary", "case area2 < 0:", "case area2 <= 0:"),
    ("g_lib/point2d.go", "rectangle-xmin", "p.X >= r.Xmin && p.X <= r.Xmax", "p.X > r.Xmin && p.X <= r.Xmax"),
    ("g_lib/point2d.go", "rectangle-intersection", "r.Xmin <= o.Xmax && o.Xmin <= r.Xmax", "r.Xmin < o.Xmax && o.Xmin < r.Xmax"),
    ("geometry/geometry.go", "nan-rejection", "if math.IsNaN(p.X) || math.IsNaN(p.Y) {", "if false {"),
    ("stats/stats.go", "first-nonfinite-variance", "if math.IsNaN(value) || math.IsInf(value, 0) {", "if false {"),
    ("stats/stats.go", "finite-classification", "return value-value == 0", "return value == value"),
    ("stats/stats.go", "minimum-negative-infinity", "if x < -math.MaxFloat64 { // x is -Inf", "if false { // x is -Inf"),
    ("stats/stats.go", "maximum-positive-infinity", "if x > math.MaxFloat64 { // x is +Inf", "if false { // x is +Inf"),
    ("stats/stats.go", "opposite-infinity-mean", "if finite(value) || previous == value {", "if finite(value) {"),
]

COMMANDS = [
    ["go", "test", "-count=1", "./g_lib", "./geometry", "./stats"],
    ["go", "test", "-count=1", ".", "-run", "Phase27"],
]


def run(cmd, cwd):
    return subprocess.run(cmd, cwd=cwd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, timeout=45)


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
                cwd = ROOT / "verification" if command[-1] == "Phase27" else ROOT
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
