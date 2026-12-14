// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 7 Dafny model for pluto/ranges (ranges/range.go, domain.go,
// contiguous.go): immutable open/closed/unbounded ranges over a
// comparator-ordered type, checked discrete domains, and lazy contiguous
// sets.  This is the int specialization; the comparator is any function
// satisfying PlutoSpecs.IsTotalOrder, and every function body keeps Go's
// control flow.
//
// Every bound of a range is a *cut* of the comparator's order — "[a" sits
// just before a, "(a" just after a, an absent bound at -/+infinity — and
// a value v belongs to a range exactly when the cut before v is at or
// after the range's lower cut and the cut after v at or before its upper
// cut.  The endpoint algebra then reduces to one total preorder on cuts,
// CutLe, which is where the comparator's transitivity is used.
//
// Proves:
//   - Contains is membership in the cut interval, and an empty range
//     contains nothing;
//   - Encloses is inclusion of both cuts, hence point-set inclusion;
//   - IsConnected holds exactly when the intersection is a valid range
//     ("overlap or touch at compatible endpoints");
//   - Intersection is the point-wise conjunction of its inputs and the
//     greatest range enclosed by both (the meet); Span is the least range
//     enclosing both (the join); Equal implies mutual enclosure and the
//     same members;
//   - every public constructor yields a valid range, and the empty forms
//     it accepts ([a, a) and (a, a]) hold no points; the reversed and
//     (a,a) endpoint forms Go rejects are preconditions;
//   - Canonical keeps every point of the domain and yields a closed-open
//     range, or an empty one;
//   - a ContiguousSet is exactly the domain points from lower to upper;
//     Len returns that size and reports false exactly when it does not
//     fit in uint64 (the 2^64 case); Rank is the position of a member;
//     All visits lower..upper in order and stops at the first refusal;
//   - total termination.

include "../specs/common.dfy"

module RangesModel {
  import opened PlutoSpecs

  // A range's endpoints; the comparator travels alongside (Go stores it in
  // the struct).  When hasLower, the lower endpoint is [lower or (lower
  // as lowerOpen says; likewise the upper.
  datatype R = R(lower: int, upper: int, hasLower: bool, hasUpper: bool, lowerOpen: bool, upperOpen: bool)

  // A cut of the order: -infinity, just before a value, just after it,
  // +infinity.
  datatype Cut = NegInf | At(value: int, plus: bool) | PosInf

  // The total preorder of cuts.
  ghost predicate CutLe(cmp: (int, int) -> int, x: Cut, y: Cut) {
    x == NegInf || y == PosInf ||
    (x.At? && y.At? &&
      (cmp(x.value, y.value) < 0 || (cmp(x.value, y.value) == 0 && (x.plus ==> y.plus))))
  }

  lemma CutLeRefl(cmp: (int, int) -> int, x: Cut)
    requires IsTotalOrder(cmp)
    ensures CutLe(cmp, x, x)
  {
  }

  lemma CutLeTrans(cmp: (int, int) -> int, x: Cut, y: Cut, z: Cut)
    requires IsTotalOrder(cmp)
    ensures CutLe(cmp, x, y) && CutLe(cmp, y, z) ==> CutLe(cmp, x, z)
  {
    if CutLe(cmp, x, y) && CutLe(cmp, y, z) && x.At? && y.At? && z.At? {
      var a, b, c := x.value, y.value, z.value;
      if !(cmp(a, b) < 0) {
        assert cmp(a, b) == 0 && (!x.plus || y.plus);
      }
      if !(cmp(b, c) < 0) {
        assert cmp(b, c) == 0 && (!y.plus || z.plus);
      }
      assert cmp(a, c) <= 0;
      if !(cmp(a, c) < 0) {
        assert cmp(b, a) == 0 && cmp(c, b) == 0;
        assert cmp(c, a) <= 0;
        assert cmp(a, c) == 0 && (!x.plus || z.plus);
      }
    }
  }

  lemma CutLeTotal(cmp: (int, int) -> int, x: Cut, y: Cut)
    requires IsTotalOrder(cmp)
    ensures CutLe(cmp, x, y) || CutLe(cmp, y, x)
  {
  }

  // The cuts a range spans: its lower cut is at or before every member,
  // its upper cut at or after.
  function LowCut(r: R): Cut {
    if r.hasLower then At(r.lower, r.lowerOpen) else NegInf
  }

  function UppCut(r: R): Cut {
    if r.hasUpper then At(r.upper, !r.upperOpen) else PosInf
  }

  // A valid range: its lower cut does not sit past its upper cut.  The
  // public constructors only produce valid ranges; internal ones may be
  // empty, which is still valid.
  ghost predicate BoundOK(r: R, cmp: (int, int) -> int) {
    CutLe(cmp, LowCut(r), UppCut(r))
  }

  // Membership in the cut interval.
  ghost predicate Member(r: R, cmp: (int, int) -> int, v: int) {
    CutLe(cmp, LowCut(r), At(v, false)) && CutLe(cmp, At(v, true), UppCut(r))
  }

  // Go's Contains: two early returns, written as negations.
  function RangeContains(r: R, cmp: (int, int) -> int, value: int): bool {
    !(r.hasLower && (cmp(value, r.lower) < 0 || (cmp(value, r.lower) == 0 && r.lowerOpen))) &&
    !(r.hasUpper && (cmp(value, r.upper) > 0 || (cmp(value, r.upper) == 0 && r.upperOpen)))
  }

  lemma ContainsIsMember(r: R, cmp: (int, int) -> int, v: int)
    requires IsTotalOrder(cmp)
    ensures RangeContains(r, cmp, v) <==> Member(r, cmp, v)
  {
  }

  function RangeIsEmpty(r: R, cmp: (int, int) -> int): bool {
    r.hasLower && r.hasUpper && cmp(r.lower, r.upper) == 0 && (r.lowerOpen || r.upperOpen)
  }

  lemma IsEmptyHasNoPoints(r: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp)
    ensures RangeIsEmpty(r, cmp) ==> forall v :: !RangeContains(r, cmp, v)
  {
    if RangeIsEmpty(r, cmp) {
      forall v | RangeContains(r, cmp, v)
        ensures false
      {
        ContainsIsMember(r, cmp, v);
        assert CutLe(cmp, At(r.lower, r.lowerOpen), At(v, false));
        assert CutLe(cmp, At(v, true), At(r.upper, !r.upperOpen));
      }
    }
  }

  // -------------------------------------------------------------------------
  // The bound comparisons, exactly as Go computes them.
  // -------------------------------------------------------------------------

  // Orders two lower bounds: none is least; at equal endpoints a closed
  // bound is below an open one.
  function compareLower(r: R, s: R, cmp: (int, int) -> int): int {
    if !r.hasLower then
      (if s.hasLower then -1 else 0)
    else if !s.hasLower then
      1
    else
      var order := cmp(r.lower, s.lower);
      if order == 0 && r.lowerOpen != s.lowerOpen then (if r.lowerOpen then 1 else -1) else order
  }

  // Orders two upper bounds: none is greatest; at equal endpoints an open
  // bound is below a closed one.
  function compareUpper(r: R, s: R, cmp: (int, int) -> int): int {
    if !r.hasUpper then
      (if s.hasUpper then 1 else 0)
    else if !s.hasUpper then
      -1
    else
      var order := cmp(r.upper, s.upper);
      if order == 0 && r.upperOpen != s.upperOpen then (if r.upperOpen then -1 else 1) else order
  }

  // Orders a lower bound against an upper bound: no lower bound is below
  // every upper bound, and no upper bound is above every lower bound.
  function compareLowerUpper(left: R, right: R, cmp: (int, int) -> int): int {
    if !left.hasLower || !right.hasUpper then
      -1
    else
      var order := cmp(left.lower, right.upper);
      if order == 0 && left.lowerOpen && right.upperOpen then 1 else order
  }

  // Each bound comparison is the cut order.
  lemma CompareLowerSpec(r: R, s: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp)
    ensures compareLower(r, s, cmp) <= 0 <==> CutLe(cmp, LowCut(r), LowCut(s))
    ensures compareLower(r, s, cmp) < 0 <==> !CutLe(cmp, LowCut(s), LowCut(r))
  {
    CutLeTotal(cmp, LowCut(r), LowCut(s));
    CutLeRefl(cmp, LowCut(r));
  }

  lemma CompareUpperSpec(r: R, s: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp)
    ensures compareUpper(r, s, cmp) >= 0 <==> CutLe(cmp, UppCut(s), UppCut(r))
    ensures compareUpper(r, s, cmp) > 0 <==> !CutLe(cmp, UppCut(r), UppCut(s))
  {
    CutLeTotal(cmp, UppCut(r), UppCut(s));
    CutLeRefl(cmp, UppCut(r));
  }

  lemma CompareLowerUpperSpec(left: R, right: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp)
    ensures compareLowerUpper(left, right, cmp) <= 0 <==> CutLe(cmp, LowCut(left), UppCut(right))
  {
  }

  function Encloses(r: R, s: R, cmp: (int, int) -> int): bool {
    compareLower(r, s, cmp) <= 0 && compareUpper(r, s, cmp) >= 0
  }

  function IsConnected(r: R, s: R, cmp: (int, int) -> int): bool {
    compareLowerUpper(r, s, cmp) <= 0 && compareLowerUpper(s, r, cmp) <= 0
  }

  // Encloses is inclusion of both cuts — and therefore inclusion of every
  // point.
  lemma EnclosesSpec(r: R, s: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp)
    ensures Encloses(r, s, cmp) <==>
            CutLe(cmp, LowCut(r), LowCut(s)) && CutLe(cmp, UppCut(s), UppCut(r))
    ensures Encloses(r, s, cmp) ==> forall v :: RangeContains(s, cmp, v) ==> RangeContains(r, cmp, v)
  {
    CompareLowerSpec(r, s, cmp);
    CompareUpperSpec(r, s, cmp);
    if Encloses(r, s, cmp) {
      forall v | RangeContains(s, cmp, v)
        ensures RangeContains(r, cmp, v)
      {
        ContainsIsMember(s, cmp, v);
        ContainsIsMember(r, cmp, v);
        CutLeTrans(cmp, LowCut(r), LowCut(s), At(v, false));
        CutLeTrans(cmp, At(v, true), UppCut(s), UppCut(r));
      }
    }
  }

  // -------------------------------------------------------------------------
  // Constructors.
  // -------------------------------------------------------------------------

  // The endpoint forms makeRange rejects when it validates: reversed
  // endpoints, and equal endpoints open on both sides.
  ghost predicate EndpointsAccepted(cmp: (int, int) -> int, lower: int, lowerOpen: bool, hasLower: bool, upper: int, upperOpen: bool, hasUpper: bool) {
    !(hasLower && hasUpper &&
      (cmp(lower, upper) > 0 || (cmp(lower, upper) == 0 && (lowerOpen && upperOpen))))
  }

  function MakeRange(cmp: (int, int) -> int, lower: int, lowerOpen: bool, hasLower: bool, upper: int, upperOpen: bool, hasUpper: bool): R
    requires EndpointsAccepted(cmp, lower, lowerOpen, hasLower, upper, upperOpen, hasUpper)
  {
    R(lower, upper, hasLower, hasUpper, lowerOpen, upperOpen)
  }

  // Every validated construction is a valid range.  (Go rejects reversed
  // endpoints and (a, a); the empty forms [a, a) and (a, a] are accepted
  // and reported by IsEmpty, which is why the theorem below is stated
  // through IsEmpty rather than as non-emptiness.)
  lemma MakeRangeSpec(cmp: (int, int) -> int, lower: int, lowerOpen: bool, hasLower: bool, upper: int, upperOpen: bool, hasUpper: bool)
    requires IsTotalOrder(cmp)
    requires EndpointsAccepted(cmp, lower, lowerOpen, hasLower, upper, upperOpen, hasUpper)
    ensures BoundOK(MakeRange(cmp, lower, lowerOpen, hasLower, upper, upperOpen, hasUpper), cmp)
    ensures !(RangeIsEmpty(MakeRange(cmp, lower, lowerOpen, hasLower, upper, upperOpen, hasUpper), cmp) && MakeRange(cmp, lower, lowerOpen, hasLower, upper, upperOpen, hasUpper).lowerOpen && MakeRange(cmp, lower, lowerOpen, hasLower, upper, upperOpen, hasUpper).upperOpen)
  {
    IsEmptyHasNoPoints(MakeRange(cmp, lower, lowerOpen, hasLower, upper, upperOpen, hasUpper), cmp);
  }

  function Open(cmp: (int, int) -> int, lower: int, upper: int): R
    requires EndpointsAccepted(cmp, lower, true, true, upper, true, true)
  {
    MakeRange(cmp, lower, true, true, upper, true, true)
  }

  function Closed(cmp: (int, int) -> int, lower: int, upper: int): R
    requires EndpointsAccepted(cmp, lower, false, true, upper, false, true)
  {
    MakeRange(cmp, lower, false, true, upper, false, true)
  }

  function ClosedOpen(cmp: (int, int) -> int, lower: int, upper: int): R
    requires EndpointsAccepted(cmp, lower, false, true, upper, true, true)
  {
    MakeRange(cmp, lower, false, true, upper, true, true)
  }

  function OpenClosed(cmp: (int, int) -> int, lower: int, upper: int): R
    requires EndpointsAccepted(cmp, lower, true, true, upper, false, true)
  {
    MakeRange(cmp, lower, true, true, upper, false, true)
  }

  // *new(T) is 0 in this specialization; an absent bound ignores its
  // endpoint.
  function GreaterThan(cmp: (int, int) -> int, value: int): R {
    MakeRange(cmp, value, true, true, 0, false, false)
  }

  function AtLeast(cmp: (int, int) -> int, value: int): R {
    MakeRange(cmp, value, false, true, 0, false, false)
  }

  function LessThan(cmp: (int, int) -> int, value: int): R {
    MakeRange(cmp, 0, false, false, value, true, true)
  }

  function AtMost(cmp: (int, int) -> int, value: int): R {
    MakeRange(cmp, 0, false, false, value, false, true)
  }

  function All(cmp: (int, int) -> int): R {
    MakeRange(cmp, 0, false, false, 0, false, false)
  }

  // -------------------------------------------------------------------------
  // Intersection: the meet.
  // -------------------------------------------------------------------------

  // The body of Go's Intersection, without its connectivity guard.
  function Meet(r: R, s: R, cmp: (int, int) -> int): R {
    (
      var withLower :=
        if compareLower(r, s, cmp) < 0 then
          r.(lower := s.lower, hasLower := s.hasLower, lowerOpen := s.lowerOpen)
        else r;
      if compareUpper(r, s, cmp) > 0 then
        withLower.(upper := s.upper, hasUpper := s.hasUpper, upperOpen := s.upperOpen)
      else withLower
    )
  }

  function Intersection(r: R, s: R, cmp: (int, int) -> int): R
    requires IsConnected(r, s, cmp)
  {
    Meet(r, s, cmp)
  }

  // The meet takes the greater lower cut and the lesser upper cut: it is
  // the greatest range enclosed by both inputs.
  lemma MeetSpec(r: R, s: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp)
    ensures CutLe(cmp, LowCut(r), LowCut(Meet(r, s, cmp))) && CutLe(cmp, LowCut(s), LowCut(Meet(r, s, cmp)))
    ensures CutLe(cmp, UppCut(Meet(r, s, cmp)), UppCut(r)) && CutLe(cmp, UppCut(Meet(r, s, cmp)), UppCut(s))
    ensures compareLower(r, s, cmp) >= 0 ==> LowCut(Meet(r, s, cmp)) == LowCut(r)
    ensures compareLower(r, s, cmp) < 0 ==> LowCut(Meet(r, s, cmp)) == LowCut(s)
    ensures compareUpper(r, s, cmp) <= 0 ==> UppCut(Meet(r, s, cmp)) == UppCut(r)
    ensures compareUpper(r, s, cmp) > 0 ==> UppCut(Meet(r, s, cmp)) == UppCut(s)
    ensures forall lr: Cut :: CutLe(cmp, lr, LowCut(r)) && CutLe(cmp, lr, LowCut(s)) ==>
            CutLe(cmp, lr, LowCut(Meet(r, s, cmp)))
    ensures forall uu: Cut :: CutLe(cmp, UppCut(r), uu) && CutLe(cmp, UppCut(s), uu) ==>
            CutLe(cmp, UppCut(Meet(r, s, cmp)), uu)
    ensures forall v :: RangeContains(Meet(r, s, cmp), cmp, v) <==> RangeContains(r, cmp, v) && RangeContains(s, cmp, v)
  {
    CompareLowerSpec(r, s, cmp);
    CompareUpperSpec(r, s, cmp);
    CutLeTotal(cmp, LowCut(r), LowCut(s));
    CutLeTotal(cmp, UppCut(r), UppCut(s));
    CutLeRefl(cmp, LowCut(Meet(r, s, cmp)));
    CutLeRefl(cmp, UppCut(Meet(r, s, cmp)));
    var m := Meet(r, s, cmp);
    if compareLower(r, s, cmp) < 0 {
      assert m.hasLower == s.hasLower && m.lower == s.lower && m.lowerOpen == s.lowerOpen;
      assert LowCut(m) == LowCut(s);
    } else {
      assert m.hasLower == r.hasLower && m.lower == r.lower && m.lowerOpen == r.lowerOpen;
      assert LowCut(m) == LowCut(r);
    }
    if compareUpper(r, s, cmp) > 0 {
      assert m.hasUpper == s.hasUpper && m.upper == s.upper && m.upperOpen == s.upperOpen;
      assert UppCut(m) == UppCut(s);
    } else {
      assert m.hasUpper == r.hasUpper && m.upper == r.upper && m.upperOpen == r.upperOpen;
      assert UppCut(m) == UppCut(r);
    }
    forall v
      ensures RangeContains(Meet(r, s, cmp), cmp, v) <==> RangeContains(r, cmp, v) && RangeContains(s, cmp, v)
    {
      ContainsIsMember(Meet(r, s, cmp), cmp, v);
      ContainsIsMember(r, cmp, v);
      ContainsIsMember(s, cmp, v);
      if RangeContains(Meet(r, s, cmp), cmp, v) {
        CutLeTrans(cmp, LowCut(r), LowCut(Meet(r, s, cmp)), At(v, false));
        CutLeTrans(cmp, LowCut(s), LowCut(Meet(r, s, cmp)), At(v, false));
        CutLeTrans(cmp, At(v, true), UppCut(Meet(r, s, cmp)), UppCut(r));
        CutLeTrans(cmp, At(v, true), UppCut(Meet(r, s, cmp)), UppCut(s));
      }
    }
  }

  // For valid inputs, IsConnected holds exactly when the intersection is a
  // valid range.
  lemma ConnectedIffValidMeet(r: R, s: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp)
    requires BoundOK(r, cmp) && BoundOK(s, cmp)
    ensures IsConnected(r, s, cmp) <==> BoundOK(Meet(r, s, cmp), cmp)
  {
    var m := Meet(r, s, cmp);
    CompareLowerUpperSpec(r, s, cmp);
    CompareLowerUpperSpec(s, r, cmp);
    MeetSpec(r, s, cmp);
    if IsConnected(r, s, cmp) {
      // The meet's cuts are one input's lower cut and one input's upper
      // cut; each lower cut lies under each upper cut (both inputs are
      // valid, and they are connected), so the meet is valid.
      assert CutLe(cmp, LowCut(r), UppCut(s)) && CutLe(cmp, LowCut(s), UppCut(r));
      assert CutLe(cmp, LowCut(m), UppCut(m));
    } else if CutLe(cmp, LowCut(m), UppCut(m)) {
      CutLeTrans(cmp, LowCut(r), LowCut(m), UppCut(s));
      CutLeTrans(cmp, LowCut(s), LowCut(m), UppCut(r));
    }
  }

  // The intersection is valid, is enclosed by both inputs, holds exactly
  // the common points, and is the greatest such range.
  lemma IntersectionSpec(r: R, s: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp)
    requires BoundOK(r, cmp) && BoundOK(s, cmp)
    requires IsConnected(r, s, cmp)
    ensures BoundOK(Intersection(r, s, cmp), cmp)
    ensures Encloses(r, Intersection(r, s, cmp), cmp) && Encloses(s, Intersection(r, s, cmp), cmp)
    ensures forall v :: RangeContains(Intersection(r, s, cmp), cmp, v) <==> RangeContains(r, cmp, v) && RangeContains(s, cmp, v)
    ensures forall w :: Encloses(r, w, cmp) && Encloses(s, w, cmp) ==> Encloses(Intersection(r, s, cmp), w, cmp)
  {
    ConnectedIffValidMeet(r, s, cmp);
    MeetSpec(r, s, cmp);
    EnclosesSpec(r, Intersection(r, s, cmp), cmp);
    EnclosesSpec(s, Intersection(r, s, cmp), cmp);
    forall w | Encloses(r, w, cmp) && Encloses(s, w, cmp)
      ensures Encloses(Intersection(r, s, cmp), w, cmp)
    {
      EnclosesSpec(r, w, cmp);
      EnclosesSpec(s, w, cmp);
      var m := Intersection(r, s, cmp);
      assert CutLe(cmp, LowCut(m), LowCut(w));
      assert CutLe(cmp, UppCut(w), UppCut(m));
      EnclosesSpec(m, w, cmp);
    }
  }

  // -------------------------------------------------------------------------
  // Span: the join.
  // -------------------------------------------------------------------------

  // Go's Span, in its two steps: start from r and take the lesser lower
  // bound (closed beats open at the same endpoint)...
  function WithLower(r: R, s: R, cmp: (int, int) -> int): R {
    if compareLower(r, s, cmp) > 0 then
      r.(lower := s.lower, hasLower := s.hasLower, lowerOpen := s.lowerOpen)
    else if r.hasLower && s.hasLower && cmp(r.lower, s.lower) == 0 then
      r.(lowerOpen := r.lowerOpen && s.lowerOpen)
    else
      r
  }

  // ...then the greater upper bound (closed beats open again).
  function WithUpper(w: R, r: R, s: R, cmp: (int, int) -> int): R {
    if compareUpper(r, s, cmp) < 0 then
      w.(upper := s.upper, hasUpper := s.hasUpper, upperOpen := s.upperOpen)
    else if r.hasUpper && s.hasUpper && cmp(r.upper, s.upper) == 0 then
      w.(upperOpen := r.upperOpen && s.upperOpen)
    else
      w
  }

  function Join(r: R, s: R, cmp: (int, int) -> int): R {
    WithUpper(WithLower(r, s, cmp), r, s, cmp)
  }

  function Span(r: R, s: R, cmp: (int, int) -> int): R {
    Join(r, s, cmp)
  }

  lemma JoinSpec(r: R, s: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp)
    ensures CutLe(cmp, LowCut(Join(r, s, cmp)), LowCut(r)) && CutLe(cmp, LowCut(Join(r, s, cmp)), LowCut(s))
    ensures CutLe(cmp, UppCut(r), UppCut(Join(r, s, cmp))) && CutLe(cmp, UppCut(s), UppCut(Join(r, s, cmp)))
    ensures compareLower(r, s, cmp) <= 0 ==> LowCut(Join(r, s, cmp)) == LowCut(r)
    ensures compareLower(r, s, cmp) > 0 ==> LowCut(Join(r, s, cmp)) == LowCut(s)
    ensures compareUpper(r, s, cmp) >= 0 ==> UppCut(Join(r, s, cmp)) == UppCut(r)
    ensures compareUpper(r, s, cmp) < 0 ==> UppCut(Join(r, s, cmp)) == UppCut(s)
    // (The other direction is the first two ensures, by transitivity.)
    ensures forall lr: Cut :: CutLe(cmp, lr, LowCut(Join(r, s, cmp))) ==>
            CutLe(cmp, lr, LowCut(r)) && CutLe(cmp, lr, LowCut(s))
    ensures forall uu: Cut :: CutLe(cmp, UppCut(Join(r, s, cmp)), uu) ==>
            CutLe(cmp, UppCut(r), uu) && CutLe(cmp, UppCut(s), uu)
  {
    CompareLowerSpec(r, s, cmp);
    CompareUpperSpec(r, s, cmp);
    CutLeTotal(cmp, LowCut(r), LowCut(s));
    CutLeTotal(cmp, UppCut(r), UppCut(s));
    var takenLower := compareLower(r, s, cmp) > 0;
    var takenUpper := compareUpper(r, s, cmp) < 0;
    var equalLower := r.hasLower && s.hasLower && cmp(r.lower, s.lower) == 0;
    var equalUpper := r.hasUpper && s.hasUpper && cmp(r.upper, s.upper) == 0;
    // Step 1: the lower part.
    var wl := WithLower(r, s, cmp);
    var j := WithUpper(wl, r, s, cmp);
    assert j == Join(r, s, cmp);
    if takenLower {
      assert wl == r.(lower := s.lower, hasLower := s.hasLower, lowerOpen := s.lowerOpen);
      assert LowCut(wl) == LowCut(s);
    } else {
      assert wl.lower == r.lower && wl.hasLower == r.hasLower;
      if equalLower && r.lowerOpen && !s.lowerOpen {
        // Equal endpoints, r open and s closed: r orders after s.
        assert compareLower(r, s, cmp) > 0;
      }
      assert wl.lowerOpen == r.lowerOpen;
      assert LowCut(wl) == LowCut(r);
    }
    // Step 2: the upper part; the lower part carries over untouched.
    assert j.lower == wl.lower && j.hasLower == wl.hasLower && j.lowerOpen == wl.lowerOpen;
    if takenUpper {
      assert j == wl.(upper := s.upper, hasUpper := s.hasUpper, upperOpen := s.upperOpen);
      assert UppCut(j) == UppCut(s);
    } else {
      assert j.upper == r.upper && j.hasUpper == r.hasUpper;
      if equalUpper && r.upperOpen && !s.upperOpen {
        // Equal endpoints, r open and s closed: r orders before s.
        assert compareUpper(r, s, cmp) < 0;
      }
      assert j.upperOpen == r.upperOpen;
      assert UppCut(j) == UppCut(r);
    }
    assert LowCut(j) == LowCut(wl);
    // The branch equalities for the postconditions.
    if takenLower {
      assert LowCut(Join(r, s, cmp)) == LowCut(s);
    } else {
      assert LowCut(Join(r, s, cmp)) == LowCut(r);
    }
    CutLeRefl(cmp, LowCut(j));
    CutLeRefl(cmp, UppCut(j));
    if takenUpper {
      assert UppCut(Join(r, s, cmp)) == UppCut(s);
    } else {
      assert UppCut(Join(r, s, cmp)) == UppCut(r);
    }
    if takenLower {
      CutLeTrans(cmp, LowCut(r), LowCut(s), LowCut(j));
    } else {
      CutLeTrans(cmp, LowCut(s), LowCut(r), LowCut(j));
    }
    if takenUpper {
      CutLeTrans(cmp, UppCut(j), UppCut(s), UppCut(r));
    } else {
      CutLeTrans(cmp, UppCut(j), UppCut(r), UppCut(s));
    }
    // Any cut below the hull's lower cut is below both inputs'.
    forall lr | CutLe(cmp, lr, LowCut(j))
      ensures CutLe(cmp, lr, LowCut(r)) && CutLe(cmp, lr, LowCut(s))
    {
      if takenLower {
        CutLeTrans(cmp, lr, LowCut(j), LowCut(r));
      } else {
        CutLeTrans(cmp, LowCut(j), LowCut(r), LowCut(s));
        CutLeTrans(cmp, lr, LowCut(j), LowCut(s));
      }
    }
    // Any cut above the hull's upper cut is above both inputs'.
    forall uu | CutLe(cmp, UppCut(j), uu)
      ensures CutLe(cmp, UppCut(r), uu) && CutLe(cmp, UppCut(s), uu)
    {
      if takenUpper {
        CutLeTrans(cmp, UppCut(r), UppCut(j), uu);
      } else {
        CutLeTrans(cmp, UppCut(s), UppCut(r), UppCut(j));
        CutLeTrans(cmp, UppCut(s), UppCut(j), uu);
      }
    }
  }

  // The span encloses both inputs, is the least such range, and is valid
  // whenever either input is.
  lemma SpanSpec(r: R, s: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp)
    requires BoundOK(r, cmp) || BoundOK(s, cmp)
    ensures BoundOK(Span(r, s, cmp), cmp)
    ensures Encloses(Span(r, s, cmp), r, cmp) && Encloses(Span(r, s, cmp), s, cmp)
    ensures forall w :: Encloses(w, r, cmp) && Encloses(w, s, cmp) ==> Encloses(w, Span(r, s, cmp), cmp)
  {
    var j := Span(r, s, cmp);
    JoinSpec(r, s, cmp);
    CutLeTotal(cmp, LowCut(r), LowCut(s));
    CutLeTotal(cmp, UppCut(r), UppCut(s));
    if BoundOK(r, cmp) {
      CutLeTrans(cmp, LowCut(j), LowCut(r), UppCut(r));
      CutLeTrans(cmp, LowCut(j), UppCut(r), UppCut(j));
    } else {
      CutLeTrans(cmp, LowCut(j), LowCut(s), UppCut(s));
      CutLeTrans(cmp, LowCut(j), UppCut(s), UppCut(j));
    }
    EnclosesSpec(j, r, cmp);
    EnclosesSpec(j, s, cmp);
    forall w | Encloses(w, r, cmp) && Encloses(w, s, cmp)
      ensures Encloses(w, j, cmp)
    {
      EnclosesSpec(w, r, cmp);
      EnclosesSpec(w, s, cmp);
      assert CutLe(cmp, LowCut(w), LowCut(j));
      assert CutLe(cmp, UppCut(j), UppCut(w));
      EnclosesSpec(w, j, cmp);
    }
  }

  // -------------------------------------------------------------------------
  // Equal.
  // -------------------------------------------------------------------------

  function Equal(r: R, s: R, cmp: (int, int) -> int): bool {
    !(r.hasLower != s.hasLower || r.hasUpper != s.hasUpper) &&
    !(r.hasLower && (r.lowerOpen != s.lowerOpen || cmp(r.lower, s.lower) != 0)) &&
    (!r.hasUpper || (r.upperOpen == s.upperOpen && cmp(r.upper, s.upper) == 0))
  }

  // Equal is symmetric, means the same members, and implies mutual
  // enclosure.
  lemma EqualSpec(r: R, s: R, cmp: (int, int) -> int)
    requires IsTotalOrder(cmp)
    ensures Equal(r, s, cmp) <==> Equal(s, r, cmp)
    ensures Equal(r, s, cmp) ==>
            CutLe(cmp, LowCut(r), LowCut(s)) && CutLe(cmp, LowCut(s), LowCut(r)) &&
            CutLe(cmp, UppCut(r), UppCut(s)) && CutLe(cmp, UppCut(s), UppCut(r))
    ensures Equal(r, s, cmp) ==> forall v :: RangeContains(r, cmp, v) <==> RangeContains(s, cmp, v)
    ensures Equal(r, s, cmp) ==> Encloses(r, s, cmp) && Encloses(s, r, cmp)
  {
    if Equal(r, s, cmp) {
      forall v
        ensures RangeContains(r, cmp, v) <==> RangeContains(s, cmp, v)
      {
      }
    }
  }

  // -------------------------------------------------------------------------
  // Checked discrete domains.
  // -------------------------------------------------------------------------

  const TWO64: int := 18446744073709551616
  const MAXU64: int := 18446744073709551615

  // A checked discrete domain of a fixed-width integer type: the values
  // min..max, successor and predecessor by one, and none past the ends.
  // SignedDomain and UnsignedDomain of every width are instances — for
  // example Dom(-2^63, 2^63 - 1) is the domain of int and int64.  (The
  // library's Distance results are modelled as the integers their uint64
  // values denote.)
  datatype Dom = Dom(min: int, max: int)

  ghost predicate InDom(dm: Dom, v: int) {
    dm.min <= v <= dm.max
  }

  // Every Go integer type's range holds 0 and spans at most 2^64 values.
  ghost predicate DomOK(dm: Dom) {
    dm.min <= 0 && 0 <= dm.max && dm.max - dm.min <= MAXU64
  }

  // Go returns the zero value with false at the ends; that is 0 here.
  function Next(dm: Dom, v: int): (int, bool)
    requires InDom(dm, v)
  {
    if v == dm.max then (0, false) else (v + 1, true)
  }

  function Prev(dm: Dom, v: int): (int, bool)
    requires InDom(dm, v)
  {
    if v == dm.min then (0, false) else (v - 1, true)
  }

  // SignedDomain's Distance: uint64(int64(end)) - uint64(int64(start)).
  function Distance(dm: Dom, start: int, stop: int): (int, bool)
    requires DomOK(dm) && InDom(dm, start) && InDom(dm, stop)
  {
    if start > stop then (0, false) else (stop - start, true)
  }

  // Go's Distance computes uint64(end) - uint64(start) in wrapping uint64
  // arithmetic; for start <= end inside a 64-bit signed type that is
  // exactly end - start.  (Unsigned types are the start >= 0 case, where
  // both operands are already their own residues.)
  lemma WrappingSubIsDiff(start: int, stop: int)
    requires -TWO64 / 2 <= start <= stop <= TWO64 / 2 - 1
    ensures (stop % TWO64 - start % TWO64) % TWO64 == stop - start
  {
    assert 0 <= stop - start < TWO64;
    if stop < 0 {
      assert start < 0;
      assert stop % TWO64 == stop + TWO64 && start % TWO64 == start + TWO64;
    }
  }

  // The domain agrees with the comparator: each value and its successor
  // are adjacent in cmp-order (the successor is the next value and nothing
  // lies between), and the domain's ends are extremal.  This is what
  // Canonical needs — stepping by one is stepping to the next value in the
  // range's own order.  It holds for the natural ordering of every domain
  // (NaturalDomMatchesCmp).
  ghost predicate DomMatchesCmp(dm: Dom, cmp: (int, int) -> int) {
    IsTotalOrder(cmp) &&
    (forall v {:trigger cmp(v, v + 1)} :: dm.min <= v < dm.max ==> cmp(v, v + 1) < 0) &&
    (forall v, w :: dm.min <= v < dm.max && InDom(dm, w) && cmp(v, w) < 0 && cmp(w, v + 1) < 0 ==>
      false) &&
    (forall w :: InDom(dm, w) ==> !(cmp(dm.max, w) < 0)) &&
    (forall w :: InDom(dm, w) ==> !(cmp(w, dm.min) < 0))
  }

  lemma NaturalDomMatchesCmp(dm: Dom)
    requires DomOK(dm)
    ensures DomMatchesCmp(dm, CmpInt)
  {
    CmpIntIsTotalOrder();
  }

  // The same for that ordering as an object: the comparator form the
  // models that need it as a trigger take.
  lemma NaturalOrderMatchesDom(dm: Dom, o: NaturalOrder)
    requires DomOK(dm)
    ensures DomMatchesCmp(dm, o.Compare)
  {
    NaturalOrderIsTotalOrder(o);
    NaturalOrderIsCmpInt(o);
    NaturalDomMatchesCmp(dm);
  }

  // k successor steps strictly increase the value in cmp-order.
  lemma UnitSteps(dm: Dom, cmp: (int, int) -> int, a: int, k: int)
    requires DomMatchesCmp(dm, cmp)
    requires InDom(dm, a) && InDom(dm, a + k)
    ensures 0 < k ==> cmp(a, a + k) < 0
    decreases k
  {
    if k == 1 {
      assert dm.min <= a < dm.max;
      assert cmp(a, a + 1) < 0;
    } else if k > 1 {
      UnitSteps(dm, cmp, a + 1, k - 1);
      assert cmp(a, a + 1) < 0;
    }
  }

  // In a domain that matches its comparator, cmp-order is integer order.
  lemma CmpOrderIsNumeric(dm: Dom, cmp: (int, int) -> int, a: int, b: int)
    requires DomMatchesCmp(dm, cmp)
    requires InDom(dm, a) && InDom(dm, b)
    ensures cmp(a, b) <= 0 <==> a <= b
    ensures cmp(a, b) < 0 <==> a < b
  {
    if a <= b {
      UnitSteps(dm, cmp, a, b - a);
    }
    if b < a {
      UnitSteps(dm, cmp, b, a - b);
      assert !(cmp(a, b) < 0);
    }
  }

  // In a domain that matches its comparator, "between lo and hi in
  // cmp-order" is "between lo and hi as integers".
  lemma MembersAreInterval(dm: Dom, cmp: (int, int) -> int, lo: int, hi: int, v: int)
    requires DomMatchesCmp(dm, cmp)
    requires InDom(dm, lo) && InDom(dm, hi) && lo <= hi && InDom(dm, v)
    ensures (cmp(lo, v) <= 0 && cmp(v, hi) <= 0) <==> lo <= v <= hi
  {
    CmpOrderIsNumeric(dm, cmp, lo, v);
    CmpOrderIsNumeric(dm, cmp, v, hi);
  }

  // Just below the domain's maximum, a value's successor starts where the
  // value ends: (a, ..) and [a + 1, ..) hold the same domain points.
  lemma SuccLowerIff(dm: Dom, cmp: (int, int) -> int, a: int, v: int)
    requires DomMatchesCmp(dm, cmp) && dm.min <= a < dm.max && InDom(dm, v)
    ensures cmp(a, v) < 0 <==> cmp(a + 1, v) <= 0
  {
    assert IsTotalOrder(cmp);
    assert cmp(a, a + 1) < 0;
    if cmp(a, v) < 0 {
      assert !(cmp(v, a + 1) < 0) by {
        if cmp(v, a + 1) < 0 {
          assert false;
        }
      }
    }
  }

  // .. and a closed upper end b] becomes b + 1): the same domain points.
  lemma SuccUpperIff(dm: Dom, cmp: (int, int) -> int, b: int, v: int)
    requires DomMatchesCmp(dm, cmp) && dm.min <= b < dm.max && InDom(dm, v)
    ensures cmp(v, b) <= 0 <==> cmp(v, b + 1) < 0
  {
    assert IsTotalOrder(cmp);
    assert cmp(b, b + 1) < 0;
    if cmp(v, b) <= 0 {
      if !(cmp(v, b + 1) < 0) {
        assert cmp(b + 1, v) <= 0;
        assert cmp(b, v) < 0;
        assert false;
      }
    }
    if cmp(v, b + 1) < 0 {
      if !(cmp(v, b) <= 0) {
        assert cmp(b, v) < 0;
        assert false;
      }
    }
  }

  // -------------------------------------------------------------------------
  // Canonical: the closed-open form on a discrete domain.
  // -------------------------------------------------------------------------

  ghost predicate EndpointsInDom(r: R, dm: Dom) {
    (!r.hasLower || InDom(dm, r.lower)) && (!r.hasUpper || InDom(dm, r.upper))
  }

  // Go's emptyAt: the empty range (value, value).
  function EmptyAt(r: R, value: int): R {
    R(value, value, true, true, true, true)
  }

  // Go's Canonical, step for step: an open lower endpoint advances by one
  // (an exhausted one empties the range), a closed upper endpoint advances
  // by one and opens (an exhausted maximum stays closed), and a range
  // whose endpoints crossed on the way is empty.
  function Canonical(r: R, dm: Dom, cmp: (int, int) -> int): R
    requires IsTotalOrder(cmp) && EndpointsInDom(r, dm)
  {
    if RangeIsEmpty(r, cmp) then
      r
    else if r.hasLower && r.lowerOpen && r.lower == dm.max then
      EmptyAt(r, r.lower)
    else
      (
        var advanced :=
          if r.hasLower && r.lowerOpen then r.(lower := r.lower + 1, lowerOpen := false) else r;
        var widened :=
          if r.hasUpper && !r.upperOpen && r.upper < dm.max then
            advanced.(upper := r.upper + 1, upperOpen := true)
          else advanced;
        if widened.hasLower && widened.hasUpper && cmp(widened.lower, widened.upper) > 0 then
          EmptyAt(widened, widened.lower)
        else widened
      )
  }

  // Go's emptyAt form: the empty open range (a, a), whose lower cut sits
  // past its upper cut — the one shape makeRange's validation rejects.
  ghost predicate OpenEmpty(r: R, cmp: (int, int) -> int) {
    r.hasLower && r.hasUpper && r.lowerOpen && r.upperOpen && cmp(r.lower, r.upper) == 0
  }

  // Canonical keeps every point of the domain and leaves an empty range
  // alone.  Its result is either a valid range that is closed-open, or an
  // empty one: an empty input, or Go's (a, a) form (OpenEmpty), which is
  // the only shape that is not also valid.
  lemma {:vcs_split_on_every_assert} CanonicalSpec(r: R, dm: Dom, cmp: (int, int) -> int)
    requires DomOK(dm) && DomMatchesCmp(dm, cmp)
    requires BoundOK(r, cmp) && EndpointsInDom(r, dm)
    ensures IsTotalOrder(cmp)
    ensures BoundOK(Canonical(r, dm, cmp), cmp) || OpenEmpty(Canonical(r, dm, cmp), cmp)
    ensures forall v :: InDom(dm, v) ==> (RangeContains(Canonical(r, dm, cmp), cmp, v) <==> RangeContains(r, cmp, v))
    ensures RangeIsEmpty(Canonical(r, dm, cmp), cmp) ||
            ((!Canonical(r, dm, cmp).hasLower || !Canonical(r, dm, cmp).lowerOpen) &&
             (!Canonical(r, dm, cmp).hasUpper || Canonical(r, dm, cmp).upperOpen ||
              Canonical(r, dm, cmp).upper == dm.max))
    ensures RangeIsEmpty(r, cmp) ==> Canonical(r, dm, cmp) == r
    ensures EndpointsInDom(Canonical(r, dm, cmp), dm)
  {
    assert IsTotalOrder(cmp);
    CutLeRefl(cmp, At(r.lower, true));
    CutLeRefl(cmp, At(r.lower, false));
    CutLeRefl(cmp, At(r.upper, true));
    if !RangeIsEmpty(r, cmp) {
      if r.hasLower && r.lowerOpen && r.lower == dm.max {
        // The open lower endpoint is the last value: nothing is above it.
        assert Canonical(r, dm, cmp) == EmptyAt(r, r.lower);
        assert RangeIsEmpty(Canonical(r, dm, cmp), cmp);
        CutLeRefl(cmp, At(r.lower, true));
        var exhausted := Canonical(r, dm, cmp);
        assert exhausted == R(r.lower, r.lower, true, true, true, true);
        assert OpenEmpty(Canonical(r, dm, cmp), cmp);
        assert EndpointsInDom(Canonical(r, dm, cmp), dm);
        forall v | InDom(dm, v)
          ensures !RangeContains(r, cmp, v)
        {
          assert !(cmp(dm.max, v) < 0);
        }
      } else {
        var advanced :=
          if r.hasLower && r.lowerOpen then r.(lower := r.lower + 1, lowerOpen := false) else r;
        var widened :=
          if r.hasUpper && !r.upperOpen && r.upper < dm.max then
            advanced.(upper := r.upper + 1, upperOpen := true)
          else advanced;
        // Advancing the endpoints by one step keeps the domain points.
        forall v | InDom(dm, v)
          ensures RangeContains(widened, cmp, v) <==> RangeContains(r, cmp, v)
        {
          if r.hasLower && r.lowerOpen {
            SuccLowerIff(dm, cmp, r.lower, v);
          }
          if r.hasUpper && !r.upperOpen && r.upper < dm.max {
            SuccUpperIff(dm, cmp, r.upper, v);
          }
        }
        if widened.hasLower && widened.hasUpper && cmp(widened.lower, widened.upper) > 0 {
          // The endpoints crossed: no domain point is left.
          assert Canonical(r, dm, cmp) == EmptyAt(widened, widened.lower);
          assert !widened.lowerOpen;
          forall v | InDom(dm, v)
            ensures !RangeContains(r, cmp, v)
          {
            if widened.upperOpen {
              assert !(cmp(v, widened.upper) < 0);
            } else {
              assert !(cmp(v, widened.upper) <= 0);
            }
          }
        } else {
          assert Canonical(r, dm, cmp) == widened;
          assert !widened.hasLower || !widened.lowerOpen;
          assert !widened.hasUpper || widened.upperOpen || widened.upper == dm.max;
        }
      }
    } else {
      assert Canonical(r, dm, cmp) == r;
    }
  }

  // -------------------------------------------------------------------------
  // ContiguousSet.
  // -------------------------------------------------------------------------

  // How NewContiguousSet resolves the bounds of a canonical range: the
  // first value (the domain's minimum when unbounded below), and the last
  // one — the exclusive end's predecessor, or the inclusive end, or the
  // domain's maximum — with false when there is no predecessor.
  function SetLower(dm: Dom, c: R): int {
    if c.hasLower then c.lower else dm.min
  }

  function SetUpper(dm: Dom, c: R): (int, bool)
    requires EndpointsInDom(c, dm)
  {
    if !c.hasUpper then
      (dm.max, true)
    else if c.upperOpen then
      Prev(dm, c.upper)
    else
      (c.upper, true)
  }

  // For a canonical range c the resolved bounds describe the range
  // exactly: while the last value exists and does not precede the first,
  // the range holds exactly the domain points from lo to up; once the
  // range is empty, the last value does not exist, or the bounds cross,
  // it holds none.
  lemma {:vcs_split_on_every_assert} CanonicalSetMembers(r: R, dm: Dom, cmp: (int, int) -> int, c: R, lo: int, up: int, upok: bool)
    requires DomOK(dm) && DomMatchesCmp(dm, cmp)
    requires BoundOK(r, cmp) && EndpointsInDom(r, dm)
    requires c == Canonical(r, dm, cmp) && lo == SetLower(dm, c)
    requires up == SetUpper(dm, c).0 && upok == SetUpper(dm, c).1
    ensures IsTotalOrder(cmp)
    ensures InDom(dm, lo)
    ensures upok ==> InDom(dm, up)
    ensures upok && !RangeIsEmpty(c, cmp) ==> lo <= up
    ensures upok && !RangeIsEmpty(c, cmp) ==>
            forall v :: InDom(dm, v) ==> (RangeContains(r, cmp, v) <==> lo <= v <= up)
    ensures RangeIsEmpty(c, cmp) || !upok || up < lo ==>
            forall v :: InDom(dm, v) ==> !RangeContains(r, cmp, v)
  {
    assert IsTotalOrder(cmp);
    CanonicalSpec(r, dm, cmp);
    assert !c.hasLower || InDom(dm, c.lower);
    assert !c.hasUpper || InDom(dm, c.upper);
    if !RangeIsEmpty(c, cmp) {
      assert !c.hasLower || !c.lowerOpen;
      assert !c.hasUpper || c.upperOpen || c.upper == dm.max;
      if upok {
        if c.hasUpper && c.upperOpen {
          // The predecessor exists: the exclusive end is above the minimum.
          assert dm.min <= up && up < dm.max && up + 1 == c.upper;
        }
        // The first value does not come after the last one.
        if c.hasUpper && c.upperOpen && c.hasLower {
          // lo <= c.upper by validity, and lo != c.upper (c is not empty).
          CutLeRefl(cmp, At(c.upper, false));
          assert cmp(lo, c.upper) <= 0;
          CmpOrderIsNumeric(dm, cmp, lo, c.upper);
          assert lo <= up;
        }
        assert lo <= up;
        forall v | InDom(dm, v)
          ensures RangeContains(r, cmp, v) <==> lo <= v <= up
        {
          CmpOrderIsNumeric(dm, cmp, lo, v);
          if c.hasUpper && c.upperOpen {
            CmpOrderIsNumeric(dm, cmp, v, up);
            SuccUpperIff(dm, cmp, up, v);
          }
          if c.hasUpper && !c.upperOpen {
            assert up == c.upper;
          }
          if !c.hasUpper {
            assert v <= dm.max;
          }
          assert cmp(dm.min, v) <= 0;
        }
      } else {
        assert c.hasUpper && c.upperOpen && c.upper == dm.min;
        assert forall v | InDom(dm, v) :: !(cmp(v, dm.min) < 0);
      }
    } else {
      IsEmptyHasNoPoints(c, cmp);
    }
    if upok && !RangeIsEmpty(c, cmp) && up < lo {
      forall v | RangeContains(r, cmp, v)
        ensures false
      {
        if c.hasUpper && c.upperOpen {
          SuccUpperIff(dm, cmp, up, v);
        }
        assert !c.hasLower || !c.lowerOpen;
        assert (c.hasLower ==> cmp(lo, v) <= 0);
        assert (c.hasUpper ==> cmp(v, up) <= 0);
        assert cmp(lo, v) <= 0 && cmp(v, up) <= 0;
        assert cmp(lo, up) <= 0;
        CmpOrderIsNumeric(dm, cmp, lo, up);
      }
    }
  }

  // The integers in [a, b], built up one value at a time.
  ghost function IntervalSet(a: int, b: int): set<int>
    decreases b - a
  {
    if a > b then {} else {a} + IntervalSet(a + 1, b)
  }

  lemma IntervalSetMembers(a: int, b: int)
    ensures forall v :: v in IntervalSet(a, b) <==> a <= v <= b
    decreases b - a
  {
    if a <= b {
      IntervalSetMembers(a + 1, b);
    }
  }

  lemma IntervalSetCard(a: int, b: int)
    requires a <= b
    ensures |IntervalSet(a, b)| == b - a + 1
    decreases b - a
  {
    if a < b {
      IntervalSetCard(a + 1, b);
      assert a !in IntervalSet(a + 1, b) by {
        IntervalSetMembers(a + 1, b);
      }
    }
  }

  // A client of ContiguousSet.All: Visit says whether to go on.  It must
  // not change while the iteration runs (the iteration never modifies it).
  trait ValueVisitor {
    function Visit(v: int): bool
      reads this
  }

  // A visitor for clients of ContiguousSet.All: go on while the value is
  // at most a limit.
  class ValueAtMost extends ValueVisitor {
    const limit: int

    constructor(l: int) {
      limit := l;
    }

    function Visit(v: int): bool
      reads this
    {
      v <= limit
    }
  }

  // The lazy finite set of the domain points lower..upper.  `value` is the
  // range it was built from (the model's reference point; Go keeps only
  // the canonical form).
  class ContiguousSet {
    const dm: Dom
    const ord: ThreeWayOrder
    ghost const value: R
    var canonical: R
    var lower: int
    var upper: int
    var empty: bool

    // The set is exactly the domain points lower..upper — or nothing when
    // it is empty, in which case the range it was built from holds no
    // domain point either.
    ghost predicate Inv() reads this {
      DomOK(dm) && DomMatchesCmp(dm, ord.Compare) &&
      BoundOK(value, ord.Compare) && EndpointsInDom(value, dm) &&
      canonical == Canonical(value, dm, ord.Compare) &&
      (empty ==> forall v :: InDom(dm, v) ==> !RangeContains(value, ord.Compare, v)) &&
      (!empty ==>
        InDom(dm, lower) && InDom(dm, upper) && lower <= upper &&
        forall v :: InDom(dm, v) ==>
          (RangeContains(value, ord.Compare, v) <==> lower <= v <= upper))
    }

    // NewContiguousSet: canonicalize, then resolve the ends (an unbounded
    // end takes the domain's extremum; Go panics when a domain lacks one —
    // the library's own domains always have both), and empty the set when
    // the exclusive end has no predecessor or the ends cross.
    constructor {:vcs_split_on_every_assert} (range: R, domain: Dom, o: ThreeWayOrder)
      requires DomOK(domain) && DomMatchesCmp(domain, o.Compare)
      requires BoundOK(range, o.Compare) && EndpointsInDom(range, domain)
      ensures dm == domain && ord == o && value == range && canonical == Canonical(range, domain, o.Compare)
      ensures lower == SetLower(domain, Canonical(range, domain, o.Compare))
      ensures upper == SetUpper(domain, Canonical(range, domain, o.Compare)).0
      ensures empty <==>
        RangeIsEmpty(canonical, o.Compare) || !SetUpper(domain, canonical).1 ||
        o.Compare(lower, upper) > 0
      ensures Inv()
    {
      var c := Canonical(range, domain, o.Compare);
      var emp := RangeIsEmpty(c, o.Compare);
      var lo := SetLower(domain, c);
      var up := SetUpper(domain, c).0;
      var upok := SetUpper(domain, c).1;
      if !emp {
        if !upok {
          emp := true;
        } else if o.Compare(lo, up) > 0 {
          emp := true;
        }
      }
      dm := domain;
      ord := o;
      value := range;
      canonical := c;
      lower := lo;
      upper := up;
      empty := emp;
      new;
      assert IsTotalOrder(o.Compare);
      CanonicalSetMembers(range, domain, o.Compare, c, lo, up, upok);
      if upok {
        CmpOrderIsNumeric(domain, o.Compare, lo, up);
      }
      assert emp ==> (RangeIsEmpty(c, o.Compare) || !upok || up < lo);
      assert !emp ==> (upok && lo <= up);
      if !emp {
        forall v | InDom(dm, v)
          ensures RangeContains(value, ord.Compare, v) <==> lower <= v <= upper
        {
        }
      }
      if emp {
        forall v | InDom(dm, v)
          ensures !RangeContains(value, ord.Compare, v)
        {
          assert RangeIsEmpty(c, o.Compare) || !upok || up < lo;
        }
      }
    }

    function IsEmpty(): bool reads this {
      empty
    }

    // The number of domain points in the set.
    ghost function Size(): int reads this {
      if empty then 0 else upper - lower + 1
    }

    // Contains: the range's membership test, gated on non-emptiness.
    method Contains(v: int) returns (rv: bool)
      requires Inv()
      ensures rv ==> !empty
      ensures InDom(dm, v) ==> (rv <==> (!empty && lower <= v <= upper))
    {
      rv := !empty && RangeContains(canonical, ord.Compare, v);
      if InDom(dm, v) && !empty {
        assert RangeContains(canonical, ord.Compare, v) <==> RangeContains(value, ord.Compare, v);
      }
    }

    // Len: the exact size — or false when it does not fit in uint64.  Go
    // computes Distance(lower, upper) + 1 and reports false on a failed
    // distance or on a distance of ^uint64(0), which is exactly a size of
    // 2^64 or more.
    method Len() returns (n: int, ok: bool)
      requires Inv()
      ensures ok ==> n == Size() && n <= MAXU64
      ensures !ok ==> n == 0 && MAXU64 < Size()
      ensures empty ==> n == 0 && ok
    {
      if empty {
        n, ok := 0, true;
      } else {
        var distance := Distance(dm, lower, upper).0;
var dok := Distance(dm, lower, upper).1;
        if !dok || distance == MAXU64 {
          n, ok := 0, false;
        } else {
          n, ok := distance + 1, true;
        }
      }
    }

    // Rank: the zero-based position of a member.
    method Rank(v: int) returns (rank: int, ok: bool)
      requires Inv() && InDom(dm, v)
      ensures InDom(dm, v) ==> (ok <==> (!empty && lower <= v <= upper))
      ensures ok ==> rank == v - lower && rank == |IntervalSet(lower, v - 1)|
      ensures !ok ==> rank == 0
    {
      var has := Contains(v);
      if has {
        var d := Distance(dm, lower, v).0;
var dok := Distance(dm, lower, v).1;
        rank, ok := d, dok;
        if lower < v {
          IntervalSetCard(lower, v - 1);
        }
      } else {
        rank, ok := 0, false;
      }
    }

    // All: visits lower, lower + 1, ..., upper (each the domain's
    // successor of the last) until `visit` refuses one.  Go detects the
    // last value by compare(value, upper) == 0, which under
    // DomMatchesCmp is value == upper; its "exceeded domain" panic is
    // unreachable because upper is in the domain.
    method All(visit: ValueVisitor) returns (completed: bool, count: int)
      requires Inv()
      ensures completed ==> count == Size()
      ensures forall w :: lower <= w < lower + count - 1 ==> visit.Visit(w)
      ensures completed ==> forall w :: lower <= w < lower + count ==> visit.Visit(w)
      ensures !completed ==> 1 <= count && count <= Size() && !visit.Visit(lower + count - 1)
    {
      count := 0;
      completed := true;
      if !empty {
        var refused := false;
        var cur := lower;
        // The values lower..cur-1 have been visited, all accepted, and cur
        // is next; on completion cur has stepped one past upper.
        while cur <= upper && !refused
          invariant lower <= cur <= upper + 1
          invariant count == cur - lower
          invariant !refused ==> forall w :: lower <= w < cur ==> visit.Visit(w)
          invariant forall w :: lower <= w < cur - 1 ==> visit.Visit(w)
          invariant refused <==> !completed
          invariant refused ==> lower < cur
          invariant refused ==> !visit.Visit(cur - 1)
          decreases upper - cur
        {
          if visit.Visit(cur) {
          } else {
            completed := false;
            refused := true;
          }
          // Every exit of Go's loop comes right after a visit, so the
          // position always moves on: to the domain's successor, or one
          // past the last value.
          count := count + 1;
          cur := cur + 1;
        }
      }
    }
  }

  // A non-empty ContiguousSet's size is the number of integers — hence of
  // domain points — from its first to its last value.
  lemma SizeIsMemberCount(cs: ContiguousSet)
    requires cs.Inv() && !cs.empty
    ensures cs.Size() == |IntervalSet(cs.lower, cs.upper)|
  {
    IntervalSetCard(cs.lower, cs.upper);
  }
}
