#!/usr/bin/env python3
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("stats/stats.go", "count-increment", "accumulator.count++", "accumulator.count += 2"),
    ("stats/stats.go", "mean-denominator", "accumulator.mean += delta / float64(accumulator.count)", "accumulator.mean += delta / float64(accumulator.count+1)"),
    ("stats/stats.go", "online-product-new-mean", "delta * (value - accumulator.mean)", "delta * delta"),
    ("stats/stats.go", "minimum-parity", "result := min(x, y)", "result := max(x, y)"),
    ("stats/stats.go", "maximum-parity", "result := max(x, y)", "result := min(x, y)"),
    ("stats/stats.go", "merge-count", "accumulator.count += other.count", "accumulator.count++"),
    ("stats/stats.go", "merge-mean-weight", "accumulator.mean += delta * float64(other.count) / float64(accumulator.count)", "accumulator.mean += delta/float64(accumulator.count)"),
    ("stats/stats.go", "merge-m2-weight", "accumulator.m2 += other.m2 + delta*(other.mean-accumulator.mean)*float64(other.count)", "accumulator.m2 += other.m2 + delta*(other.mean-accumulator.mean)"),
    ("stats/quantile.go", "nan-precheck", "if math.IsNaN(value) {", "if false {"),
    ("stats/quantile.go", "rank-minus-one", "uint64(len(values)-1)", "uint64(len(values))"),
    ("stats/quantile.go", "rank-denominator", "bits.Div64(high, low, uint64(scale))", "bits.Div64(high, low, uint64(scale+1))"),
    ("stats/quantile.go", "exact-rank-test", "if remainder == 0 {", "if remainder != 0 {"),
    ("stats/quantile.go", "interpolation-direction", "(upper-lower)*float64(remainder)", "(lower-upper)*float64(remainder)"),
    ("stats/quantile.go", "hoare-strict", "for values[i] < pivot {", "for values[i] <= pivot {"),
    ("stats/quantile.go", "three-way-less", "if value < pivot {", "if value > pivot {"),
    ("stats/quantile.go", "three-way-greater", "} else if value > pivot {", "} else if value < pivot {"),
    ("stats/quantile.go", "left-target-boundary", "targets[leftCount] < lower", "targets[leftCount] <= lower"),
    ("stats/quantile.go", "group-median-count", "medians++", "medians += 10"),
    ("stats/paired.go", "paired-online-sign", "(x - accumulator.x.mean) * (y - accumulator.y.mean)", "(x - accumulator.x.mean) * (accumulator.y.mean - y)"),
    ("stats/paired.go", "paired-merge-correction", "oldYMean := accumulator.y.mean\n\taccumulator.x.Merge(other.X)\n\taccumulator.product += other.product + (other.X.mean-accumulator.x.mean)*(other.Y.mean-oldYMean)*float64(other.X.count)", "oldXMean, oldYMean := accumulator.x.mean, accumulator.y.mean\n\taccumulator.x.Merge(other.X)\n\taccumulator.product += other.product + (other.X.mean-oldXMean)*(other.Y.mean-oldYMean)*float64(other.X.count)"),
    ("stats/paired.go", "regression-denominator", "stats.product / stats.X.m2", "stats.product / stats.Y.m2"),
    ("stats/paired.go", "inverse-slope", "slope:     1 / transformation.slope", "slope:     transformation.slope"),
]

COMMANDS = [
    ["go", "test", "-count=1", "./stats"],
    ["go", "test", "-count=1", ".", "-run", "Phase25"],
]


def run(cmd, cwd):
    return subprocess.run(cmd, cwd=cwd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, timeout=45)


def main():
    selected = sys.argv[1:]
    mutations = [m for m in MUTATIONS if not selected or m[1] in selected]
    for relative, name, old, _ in mutations:
        path = ROOT / relative
        text = path.read_text()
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
                cwd = ROOT / "verification" if command[-1] == "Phase25" else ROOT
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
            print(f"{index:02d}/{len(mutations)} KILLED {name} (timeout)", flush=True)
        finally:
            path.write_bytes(original)
    print(f"Phase 25 mutations: {len(mutations)-len(survivors)}/{len(mutations)} killed")
    return 1 if survivors else 0


if __name__ == "__main__":
    raise SystemExit(main())
