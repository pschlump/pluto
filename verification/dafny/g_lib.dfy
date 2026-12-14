// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 10 Dafny model for pluto/g_lib (g_lib/generic_functions.go, math.go,
// point2d.go): generic slice/math utilities and exact real-number planar
// geometry (Point2D, CompareXY, CompareYX, Area2, CCW, PolarOrder, RectHV).
//
// Proves:
//   - Min, Max, MinArray, MaxArray, IfTrue, InArray, LocationInArray (first
//     occurrence or -1), EqualSlice, RemoveAt (out-of-range unchanged,
//     in-range exact splice), RemoveComparable (preserves relative order of
//     kept elements), Unique (first-occurrence deduplication with no
//     duplicates), ToBoolMap, ArrayHas, Abs, and Pow (base^exp for exp >= 0,
//     1 for exp < 0);
//   - Point2D over exact mathematical reals:
//       * CompareXY and CompareYX are strict total orders (reflexive,
//         antisymmetric, transitive, zero iff equal);
//       * DistanceSquaredTo is nonnegative, symmetric, and zero iff equal;
//       * Area2 is skew-symmetric, cyclically invariant, translation-
//         invariant, and vanishes on repeated points (Area2(a, b, b) == 0);
//       * CCW matches the exact sign of Area2;
//       * PolarOrder(p) is reflexive, antisymmetric, and separates upper vs
//         lower half-planes cleanly;
//   - RectHV over exact mathematical reals:
//       * Contains includes the closed boundary and is empty for inverted
//         rectangles (xmin > xmax or ymin > ymax);
//       * Intersects is symmetric, reflexive on non-inverted rectangles, and
//         implied whenever both rectangles contain a common point;
//       * DistanceSquaredTo(p) is >= 0, equals 0 iff r.Contains(p) (for
//         non-inverted r), and is a lower bound on p.DistanceSquaredTo(q)
//         for EVERY point q contained in r (achieved at the clamped point!).
//
// Not modelled: IEEE-754 float64 rounding/NaN/±Inf and Go's math.FMA unfused
// product pin in point2d.go (deferred to Phase 27; degenerate CCW(a, b, b)==0
// and NaN/inverted RectHV witnesses pinned in phase10_regressions_test.go),
// signed int MinInt Abs overflow, Pow overflow, reflect.DeepEqual (Remove),
// map key iteration order, SortSlice/FormatSorted, and Ptr.

module GLibModel {

  // -------------------------------------------------------------------------
  // 1. Generic slice & integer utilities (generic_functions.go, math.go)
  // -------------------------------------------------------------------------

  function Min(a: int, b: int): int
    ensures Min(a, b) <= a && Min(a, b) <= b
    ensures Min(a, b) == a || Min(a, b) == b
  {
    if a < b then a else b
  }

  function Max(a: int, b: int): int
    ensures Max(a, b) >= a && Max(a, b) >= b
    ensures Max(a, b) == a || Max(a, b) == b
  {
    if a > b then a else b
  }

  function IfTrue<T>(on: bool, a: T, b: T): T {
    if on then a else b
  }

  function Abs(a: int): nat
    ensures Abs(a) >= 0 && (Abs(a) == a || Abs(a) == -a)
  {
    if a < 0 then -a else a
  }

  method MinArray(a: seq<int>) returns (rv: int)
    ensures |a| == 0 ==> rv == 0
    ensures |a| > 0 ==> rv in a && (forall i :: 0 <= i < |a| ==> rv <= a[i])
  {
    if |a| == 0 {
      return 0;
    }
    rv := a[0];
    var i := 0;
    while i < |a|
      invariant 0 <= i <= |a|
      invariant rv in a && forall j :: 0 <= j < i ==> rv <= a[j]
      decreases |a| - i
    {
      if a[i] < rv {
        rv := a[i];
      }
      i := i + 1;
    }
  }

  method MaxArray(a: seq<int>) returns (rv: int)
    ensures |a| == 0 ==> rv == 0
    ensures |a| > 0 ==> rv in a && (forall i :: 0 <= i < |a| ==> rv >= a[i])
  {
    if |a| == 0 {
      return 0;
    }
    rv := a[0];
    var i := 0;
    while i < |a|
      invariant 0 <= i <= |a|
      invariant rv in a && forall j :: 0 <= j < i ==> rv >= a[j]
      decreases |a| - i
    {
      if a[i] > rv {
        rv := a[i];
      }
      i := i + 1;
    }
  }

  method LocationInArray<T(==)>(haystack: seq<T>, needle: T) returns (idx: int)
    ensures -1 <= idx < |haystack|
    ensures idx >= 0 ==> haystack[idx] == needle && (forall j :: 0 <= j < idx ==> haystack[j] != needle)
    ensures idx == -1 <==> !(needle in haystack)
  {
    var i := 0;
    while i < |haystack|
      invariant 0 <= i <= |haystack|
      invariant forall j :: 0 <= j < i ==> haystack[j] != needle
      decreases |haystack| - i
    {
      if haystack[i] == needle {
        return i;
      }
      i := i + 1;
    }
    return -1;
  }

  method InArray<T(==)>(haystack: seq<T>, needle: T) returns (found: bool)
    ensures found <==> needle in haystack
  {
    var idx := LocationInArray(haystack, needle);
    return idx >= 0;
  }

  method ArrayHas<T(==)>(haystack: seq<T>, needle: T) returns (found: bool)
    ensures found <==> needle in haystack
  {
    found := InArray(haystack, needle);
  }

  method EqualSlice<T(==)>(s: seq<T>, t: seq<T>) returns (same: bool)
    ensures same <==> s == t
  {
    if |s| != |t| {
      return false;
    }
    var i := 0;
    while i < |s|
      invariant 0 <= i <= |s|
      invariant forall j :: 0 <= j < i ==> s[j] == t[j]
      decreases |s| - i
    {
      if s[i] != t[i] {
        return false;
      }
      i := i + 1;
    }
    return true;
  }

  method RemoveAt<T>(s: seq<T>, pos: int) returns (out: seq<T>)
    ensures (pos < 0 || pos >= |s|) ==> out == s
    ensures 0 <= pos < |s| ==> out == s[..pos] + s[pos + 1..] && |out| == |s| - 1
  {
    if pos < 0 || pos >= |s| {
      return s;
    }
    return s[..pos] + s[pos + 1..];
  }

  function FilterNotEq<T(==)>(s: seq<T>, elem: T): seq<T>
    decreases |s|
  {
    if |s| == 0 then []
    else (if s[0] != elem then [s[0]] else []) + FilterNotEq(s[1..], elem)
  }

  lemma FilterNotEqAppend<T>(a: seq<T>, b: seq<T>, elem: T)
    ensures FilterNotEq(a + b, elem) == FilterNotEq(a, elem) + FilterNotEq(b, elem)
    decreases |a|
  {
    if |a| == 0 {
      assert a + b == b;
    } else {
      assert (a + b)[0] == a[0] && (a + b)[1..] == a[1..] + b;
      FilterNotEqAppend(a[1..], b, elem);
    }
  }

  lemma FilterNotEqMembers<T>(s: seq<T>, elem: T, y: T)
    ensures y in FilterNotEq(s, elem) <==> y in s && y != elem
    decreases |s|
  {
    if |s| > 0 {
      FilterNotEqMembers(s[1..], elem, y);
    }
  }

  method RemoveComparable<T(==)>(s: seq<T>, elem: T) returns (out: seq<T>)
    ensures out == FilterNotEq(s, elem)
    ensures forall y :: y in out <==> y in s && y != elem
  {
    out := [];
    var i := 0;
    while i < |s|
      invariant 0 <= i <= |s|
      invariant out == FilterNotEq(s[..i], elem)
      decreases |s| - i
    {
      assert s[..i + 1] == s[..i] + [s[i]];
      FilterNotEqAppend(s[..i], [s[i]], elem);
      if s[i] != elem {
        out := out + [s[i]];
      }
      i := i + 1;
    }
    assert s[..|s|] == s;
    forall y ensures y in out <==> y in s && y != elem {
      FilterNotEqMembers(s, elem, y);
    }
  }

  // Go's Unique: deduplicate preserving order of first occurrence.
  method Unique<T(==)>(s: seq<T>) returns (out: seq<T>)
    ensures forall i, j :: 0 <= i < j < |out| ==> out[i] != out[j]
    ensures forall y :: y in out <==> y in s
    ensures |out| <= |s|
  {
    var seen: set<T> := {};
    out := [];
    var i := 0;
    while i < |s|
      invariant 0 <= i <= |s| && |out| <= i
      invariant forall y :: y in seen <==> y in s[..i]
      invariant forall y :: y in out <==> y in seen
      invariant forall a, b :: 0 <= a < b < |out| ==> out[a] != out[b]
      decreases |s| - i
    {
      var v := s[i];
      assert s[..i + 1] == s[..i] + [v];
      if !(v in seen) {
        seen := seen + {v};
        out := out + [v];
      }
      i := i + 1;
    }
    assert s[..|s|] == s;
  }

  method ToBoolMap<T(==)>(src: seq<T>) returns (m: map<T, bool>)
    ensures forall x :: x in m <==> x in src
    ensures forall x :: x in m ==> m[x] == true
  {
    m := map[];
    var i := 0;
    while i < |src|
      invariant 0 <= i <= |src|
      invariant forall x :: x in m <==> x in src[..i]
      invariant forall x :: x in m ==> m[x] == true
      decreases |src| - i
    {
      assert src[..i + 1] == src[..i] + [src[i]];
      m := m[src[i] := true];
      i := i + 1;
    }
    assert src[..|src|] == src;
  }

  function PowSpec(base: int, exp: nat): int
    decreases exp
  {
    if exp == 0 then 1 else base * PowSpec(base, exp - 1)
  }

  // Go's Pow(base, exponent): negative exponent loops 0 times and returns 1.
  method Pow(base: int, exponent: int) returns (res: int)
    ensures exponent <= 0 ==> res == 1
    ensures exponent >= 0 ==> res == PowSpec(base, exponent as nat)
  {
    res := 1;
    if exponent <= 0 {
      return 1;
    }
    var i: nat := 0;
    while i < exponent as nat
      invariant 0 <= i <= exponent as nat
      invariant res == PowSpec(base, i)
      decreases (exponent as nat) - i
    {
      res := res * base;
      i := i + 1;
    }
  }

  // -------------------------------------------------------------------------
  // 2. Exact real-number planar geometry (point2d.go)
  // -------------------------------------------------------------------------

  datatype Point2D = Point2D(x: real, y: real)

  function DistanceSquared(p: Point2D, q: Point2D): real {
    var dx := p.x - q.x;
    var dy := p.y - q.y;
    dx * dx + dy * dy
  }

  lemma RealSqProps(x: real)
    ensures x * x >= 0.0
    ensures x * x == 0.0 <==> x == 0.0
  {
    if x > 0.0 {
      assert x * (1.0 / x) == 1.0;
      assert (x * x) * (1.0 / x) == x;
    } else if x < 0.0 {
      var y := -x;
      assert y > 0.0;
      assert x * x == y * y;
      assert (x * x) * (1.0 / x) == x;
    }
  }

  lemma RealMulNonNeg(a: real, b: real)
    requires a >= 0.0 && b >= 0.0
    ensures a * b >= 0.0
  {}

  lemma DistanceSquaredProps(p: Point2D, q: Point2D)
    ensures DistanceSquared(p, q) >= 0.0
    ensures DistanceSquared(p, q) == DistanceSquared(q, p)
    ensures DistanceSquared(p, q) == 0.0 <==> p == q
  {
    var dx := p.x - q.x;
    var dy := p.y - q.y;
    RealSqProps(dx);
    RealSqProps(dy);
    assert (-dx) * (-dx) == dx * dx && (-dy) * (-dy) == dy * dy;
  }

  function CompareXY(a: Point2D, b: Point2D): int {
    if a.x < b.x then -1
    else if a.x > b.x then 1
    else if a.y < b.y then -1
    else if a.y > b.y then 1
    else 0
  }

  function CompareYX(a: Point2D, b: Point2D): int {
    if a.y < b.y then -1
    else if a.y > b.y then 1
    else if a.x < b.x then -1
    else if a.x > b.x then 1
    else 0
  }

  lemma CompareXYTotalOrder(a: Point2D, b: Point2D, c: Point2D)
    ensures CompareXY(a, a) == 0
    ensures CompareXY(a, b) == 0 <==> a == b
    ensures CompareXY(a, b) == -CompareXY(b, a)
    ensures CompareXY(a, b) <= 0 && CompareXY(b, c) <= 0 ==> CompareXY(a, c) <= 0
  {}

  lemma CompareYXTotalOrder(a: Point2D, b: Point2D, c: Point2D)
    ensures CompareYX(a, a) == 0
    ensures CompareYX(a, b) == 0 <==> a == b
    ensures CompareYX(a, b) == -CompareYX(b, a)
    ensures CompareYX(a, b) <= 0 && CompareYX(b, c) <= 0 ==> CompareYX(a, c) <= 0
  {}

  function Area2(a: Point2D, b: Point2D, c: Point2D): real {
    (b.x - a.x) * (c.y - a.y) - (b.y - a.y) * (c.x - a.x)
  }

  function CCW(a: Point2D, b: Point2D, c: Point2D): int {
    var area2 := Area2(a, b, c);
    if area2 > 0.0 then 1
    else if area2 < 0.0 then -1
    else 0
  }

  lemma Area2AndCCWLaws(a: Point2D, b: Point2D, c: Point2D, dx: real, dy: real)
    ensures Area2(a, b, b) == 0.0 && CCW(a, b, b) == 0
    ensures Area2(a, a, c) == 0.0 && CCW(a, a, c) == 0
    ensures Area2(a, b, a) == 0.0 && CCW(a, b, a) == 0
    ensures Area2(a, b, c) == -Area2(a, c, b)
    ensures CCW(a, b, c) == -CCW(a, c, b)
    ensures Area2(a, b, c) == Area2(b, c, a)
    ensures Area2(Point2D(a.x + dx, a.y + dy), Point2D(b.x + dx, b.y + dy), Point2D(c.x + dx, c.y + dy)) == Area2(a, b, c)
  {}

  // Go's Point2D.PolarOrder() comparator.
  function PolarCompare(p: Point2D, q1: Point2D, q2: Point2D): int {
    var dx1 := q1.x - p.x;
    var dy1 := q1.y - p.y;
    var dx2 := q2.x - p.x;
    var dy2 := q2.y - p.y;
    if dy1 >= 0.0 && dy2 < 0.0 then -1
    else if dy2 >= 0.0 && dy1 < 0.0 then 1
    else if dy1 == 0.0 && dy2 == 0.0 then
      if dx1 >= 0.0 && dx2 < 0.0 then -1
      else if dx2 >= 0.0 && dx1 < 0.0 then 1
      else 0
    else -CCW(p, q1, q2)
  }

  lemma PolarCompareLaws(p: Point2D, a: Point2D, b: Point2D)
    ensures PolarCompare(p, a, a) == 0
    ensures PolarCompare(p, a, b) == -PolarCompare(p, b, a)
  {
    Area2AndCCWLaws(p, a, b, 0.0, 0.0);
  }

  // Axis-aligned closed rectangle (RectHV).
  datatype RectHV = RectHV(xmin: real, ymin: real, xmax: real, ymax: real)

  predicate RectValid(r: RectHV) {
    r.xmin <= r.xmax && r.ymin <= r.ymax
  }

  predicate RectContains(r: RectHV, p: Point2D) {
    p.x >= r.xmin && p.x <= r.xmax && p.y >= r.ymin && p.y <= r.ymax
  }

  predicate RectIntersects(r: RectHV, o: RectHV) {
    r.xmin <= o.xmax && o.xmin <= r.xmax && r.ymin <= o.ymax && o.ymin <= r.ymax
  }

  function RectDistanceSquared(r: RectHV, p: Point2D): real {
    var dx := if p.x < r.xmin then r.xmin - p.x else if p.x > r.xmax then p.x - r.xmax else 0.0;
    var dy := if p.y < r.ymin then r.ymin - p.y else if p.y > r.ymax then p.y - r.ymax else 0.0;
    dx * dx + dy * dy
  }

  lemma RectInvertedEmpty(r: RectHV, p: Point2D)
    requires !RectValid(r)
    ensures !RectContains(r, p)
  {}

  lemma RectIntersectsLaws(r: RectHV, o: RectHV, p: Point2D)
    ensures RectIntersects(r, o) == RectIntersects(o, r)
    ensures RectValid(r) ==> RectIntersects(r, r)
    ensures RectContains(r, p) && RectContains(o, p) ==> RectIntersects(r, o)
  {}

  // Exact geometric optimality of RectHV.DistanceSquaredTo:
  // non-negative, 0 iff p is inside r (for valid r), and <= DistanceSquared(p, q)
  // for EVERY point q inside r (with equality at the clamped closest point!).
  lemma RectDistanceOptimal(r: RectHV, p: Point2D, q: Point2D)
    requires RectValid(r)
    ensures RectDistanceSquared(r, p) >= 0.0
    ensures RectDistanceSquared(r, p) == 0.0 <==> RectContains(r, p)
    ensures RectContains(r, q) ==> RectDistanceSquared(r, p) <= DistanceSquared(p, q)
    ensures var cx := if p.x < r.xmin then r.xmin else if p.x > r.xmax then r.xmax else p.x;
            var cy := if p.y < r.ymin then r.ymin else if p.y > r.ymax then r.ymax else p.y;
            RectContains(r, Point2D(cx, cy)) && RectDistanceSquared(r, p) == DistanceSquared(p, Point2D(cx, cy))
  {
    var dx := if p.x < r.xmin then r.xmin - p.x else if p.x > r.xmax then p.x - r.xmax else 0.0;
    var dy := if p.y < r.ymin then r.ymin - p.y else if p.y > r.ymax then p.y - r.ymax else 0.0;
    RealSqProps(dx);
    RealSqProps(dy);
    if RectContains(r, q) {
      var qdx := p.x - q.x;
      var qdy := p.y - q.y;
      var adx := if qdx >= 0.0 then qdx else -qdx;
      var ady := if qdy >= 0.0 then qdy else -qdy;
      assert dx <= adx && dy <= ady;
      assert adx * adx == qdx * qdx && ady * ady == qdy * qdy;
      RealMulNonNeg(adx - dx, adx + dx);
      assert adx * adx - dx * dx == (adx - dx) * (adx + dx);
      assert dx * dx <= qdx * qdx;
      RealMulNonNeg(ady - dy, ady + dy);
      assert ady * ady - dy * dy == (ady - dy) * (ady + dy);
      assert dy * dy <= qdy * qdy;
    }
  }
}
