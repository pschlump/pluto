#!/usr/bin/env python3
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parent.parent
MUTATIONS = [
    ("fft/fft.go", "fft-even-input", "half[k] = x[2*k]", "half[k] = x[k]"),
    ("fft/fft.go", "fft-odd-input", "half[k] = x[2*k+1]", "half[k] = x[k]"),
    ("fft/fft.go", "fft-twiddle-sign", "theta := -2 * float64(k) * math.Pi / float64(n)", "theta := 2 * float64(k) * math.Pi / float64(n)"),
    ("fft/fft.go", "fft-upper-butterfly", "y[k+n/2] = evenFFT[k] - t", "y[k+n/2] = evenFFT[k] + t"),
    ("fft/fft.go", "ifft-scale", "scale := complex(1/float64(n), 0)", "scale := complex(1/float64(n+1), 0)"),
    ("fft/fft.go", "convolution-pointwise-divide", "c[i] = a[i] * b[i]", "c[i] = a[i] / b[i]"),
    ("fft/fft.go", "convolution-padding", "for pad < n1+n2-1 {", "for pad < n1+n2-2 {"),
    ("fft/fft.go", "convolution-trim", "return z[:n1+n2-1]", "return z[:n1+n2-2]"),
    ("gauss/gauss.go", "gauss-pivot-comparison", "if math.Abs(a[i][p]) > math.Abs(a[max][p]) {", "if math.Abs(a[i][p]) < math.Abs(a[max][p]) {"),
    ("gauss/gauss.go", "gauss-pivot-epsilon", "if math.Abs(a[p][p]) <= epsilon {", "if math.Abs(a[p][p]) < 0 {"),
    ("gauss/gauss.go", "gauss-elimination-sign", "a[i][j] -= alpha * a[p][j]", "a[i][j] += alpha * a[p][j]"),
    ("gauss/gauss.go", "gauss-back-substitution", "x[i] = (g.a[i][g.n] - sum) / g.a[i][i]", "x[i] = (g.a[i][g.n] + sum) / g.a[i][i]"),
    ("gauss/gauss_jordan.go", "jordan-identity-block", "a[i][n+i] = 1", "a[i][n+i] = 2"),
    ("gauss/gauss_jordan.go", "jordan-pivot-not-scaled", "a[p][j] /= a[p][q]", "a[p][j] *= a[p][q]"),
    ("gauss/gauss_jordan.go", "jordan-dual-column", "y[j] = g.a[i][n+j]", "y[j] = g.a[i][j]"),
    ("geometry/graham_scan.go", "hull-collinear-retained", "for len(g.hull) >= 2 && g_lib.CCW(g.hull[len(g.hull)-1], top, points[i]) <= 0 {", "for len(g.hull) >= 2 && g_lib.CCW(g.hull[len(g.hull)-1], top, points[i]) < 0 {"),
    ("geometry/graham_scan.go", "hull-base-guard", "len(g.hull) >= 2", "len(g.hull) >= 3"),
    ("geometry/closest_pair.go", "closest-strip-direction", "if math.Abs(pointsByY[i].X-median.X) < best {", "if math.Abs(pointsByY[i].X-median.X) > best {"),
    ("geometry/closest_pair.go", "closest-update-inverted", "if distance < best {", "if distance > best {"),
    ("geometry/farthest_pair.go", "farthest-update-inverted", "if d := a.DistanceSquaredTo(b); d > best {", "if d := a.DistanceSquaredTo(b); d < best {"),
    ("kd_tree/query.go", "kd-nearest-pruning-inverted", "rect.DistanceSquaredTo(q) > champD2", "rect.DistanceSquaredTo(q) < champD2"),
    ("kd_tree/query.go", "kd-nearest-k-pruning-inverted", "rect.DistanceSquaredTo(q) > worst.d2", "rect.DistanceSquaredTo(q) < worst.d2"),
    ("kd_tree/query.go", "kd-range-intersection-inverted", "n == nil || !r.Intersects(rect)", "n == nil || r.Intersects(rect)"),
    ("kd_tree/kd_tree.go", "kd-right-child-boundary", "if p.X < n.p.X {", "if p.X > n.p.X {"),
    ("geo/geohash.go", "geohash-interleave-planes", "return x | (y << 1)", "return y | (x << 1)"),
    ("geo/geohash.go", "geohash-deinterleave-planes", "return x | (y << 32)", "return y | (x << 32)"),
    ("geo/geohash.go", "geohash-longitude-step", "x += zz + 1", "x -= zz + 1"),
    ("geo/geohash.go", "geohash-latitude-step", "y += zz + 1", "y += zz + 2"),
    ("geo/ranges.go", "geo-range-disjoint-endpoint", "out = append(out, r)", "out = append(out, [2]uint64{r[0], r[0]})"),
    ("geo/ranges.go", "geo-range-full-fallback", "return [][2]uint64{{0, scoreSpaceTop}}", "return nil"),
]

COMMANDS = [
    ["go", "test", "-count=1", "./fft", "./gauss", "./geometry", "./kd_tree", "./geo"],
    ["go", "test", "-count=1", ".", "-run", "Phase26"],
    ["go", "test", "-count=1", "./dafny/", "-run", "Phase26"],
]


def run(cmd, cwd):
    return subprocess.run(cmd, cwd=cwd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, timeout=60)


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
                cwd = ROOT / "verification" if command[1] == "test" and (len(command) > 3 and command[3] in (".", "./dafny/")) else ROOT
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
    print(f"Phase 26 mutations: {len(mutations)-len(survivors)}/{len(mutations)} killed")
    return 1 if survivors else 0


if __name__ == "__main__":
    raise SystemExit(main())
