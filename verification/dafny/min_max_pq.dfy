// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 5 Dafny model for pluto/min_max_pq (min_max_pq/min_max_pq.go):
// a single-array double-ended priority queue (Atkinson-Sack-Santoro-Strothotte
// min-max heap) with optional bounded retention of the least `maximumSize`
// elements.
//
// Proves:
//   - equivalence of recursive level parity IsMinLevel(i) and (BitLen(i+1)-1)%2 == 0;
//   - the full min-max heap invariant (every min-level node <= all descendants,
//     every max-level node >= all descendants) preserved by Push (unbounded and
//     bounded), PopMin, PopMax, and Clear;
//   - PeekMin / PopMin return a global minimum and PeekMax / PopMax return a
//     global maximum;
//   - exact multiset refinement for unbounded Push, PopMin, PopMax, and Clear;
//   - bounded Push preserves |data| <= maximumSize and retains the least
//     maximumSize elements (evicting the maximum of old contents U {value});
//   - total termination.

include "../specs/common.dfy"

module MinMaxPQModel {
  import opened PlutoSpecs

  function BitLen(n: int): int
    requires n >= 0
    decreases n
  {
    if n == 0 then 0 else 1 + BitLen(n / 2)
  }

  function IsMinLevel(i: int): bool
    requires i >= 0
    decreases i
  {
    if i == 0 then true else !IsMinLevel(Parent(i))
  }

  // Matches min_max_pq.go:isMinLevel: (bits.Len(uint(i+1)) - 1) % 2 == 0.
  lemma IsMinLevelMatchesBitLen(i: int)
    requires i >= 0
    ensures IsMinLevel(i) <==> (BitLen(i + 1) - 1) % 2 == 0
    decreases i
  {
    if i > 0 {
      var p := Parent(i);
      assert p + 1 == (i + 1) / 2;
      IsMinLevelMatchesBitLen(p);
      assert BitLen(i + 1) == 1 + BitLen(p + 1);
    }
  }

  // Strict ancestor relation in the implicit binary tree.
  ghost predicate IsAnc(a: int, d: int)
    requires a >= 0 && d >= 0
    decreases d
  {
    a < d && (Parent(d) == a || IsAnc(a, Parent(d)))
  }

  lemma AncTrans(a: int, b: int, c: int)
    requires 0 <= a && 0 <= b && 0 <= c
    requires IsAnc(a, b) && IsAnc(b, c)
    ensures IsAnc(a, c)
    decreases c
  {
    if Parent(c) != b {
      AncTrans(a, b, Parent(c));
    }
  }

  lemma AncZero(d: int)
    requires d > 0
    ensures IsAnc(0, d)
    decreases d
  {
    if Parent(d) > 0 {
      AncZero(Parent(d));
    }
  }

  lemma AncChildOfRoot(d: int)
    requires d >= 3
    ensures IsAnc(1, d) || IsAnc(2, d)
    decreases d
  {
    var p := Parent(d);
    if p == 1 || p == 2 {
    } else {
      assert p >= 3;
      AncChildOfRoot(p);
    }
  }

  // Every strict descendant of i is either a child of i, a grandchild of i,
  // or a strict descendant of some grandchild of i.
  lemma DescendantShape(i: int, d: int)
    requires 0 <= i && 0 <= d && IsAnc(i, d)
    ensures Parent(d) == i ||
            (Parent(d) > 0 && Parent(Parent(d)) == i) ||
            (exists gc :: 2 < gc < d && Parent(gc) > 0 && Parent(Parent(gc)) == i && IsAnc(gc, d))
    decreases d
  {
    var p := Parent(d);
    if p == i {
    } else if Parent(p) == i {
    } else {
      DescendantShape(i, p);
      if Parent(p) == i {
      } else if Parent(Parent(p)) == i {
        assert p > 2;
        assert IsAnc(p, d);
      } else {
        var gc :| 2 < gc < p && Parent(gc) > 0 && Parent(Parent(gc)) == i && IsAnc(gc, p);
        AncTrans(gc, p, d);
      }
    }
  }

  lemma ChildBounds(i: int, c: int)
    requires 0 <= i && c > 0
    ensures Parent(c) == i <==> (2 * i + 1 <= c < 2 * i + 3)
  {
  }

  lemma GrandchildBounds(i: int, gc: int)
    requires 0 <= i && gc > 2
    ensures (Parent(gc) > 0 && Parent(Parent(gc)) == i) <==> (4 * i + 3 <= gc < 4 * i + 7)
  {
  }

  // Pairwise min-max relation between ancestor a and descendant d.
  ghost predicate MMRel(s: seq<int>, a: int, d: int)
    requires 0 <= a < |s| && 0 <= d < |s|
  {
    (IsMinLevel(a) ==> s[a] <= s[d]) && (!IsMinLevel(a) ==> s[a] >= s[d])
  }

  // Full min-max heap invariant.
  ghost predicate IsMinMaxHeap(s: seq<int>) {
    forall a, d :: 0 <= a < d < |s| && IsAnc(a, d) ==> MMRel(s, a, d)
  }

  // Every ancestor-descendant pair not touching `bad` satisfies MMRel.
  ghost predicate MMExcept(s: seq<int>, bad: int)
    requires 0 <= bad < |s|
  {
    forall a, d :: 0 <= a < d < |s| && IsAnc(a, d) && a != bad && d != bad ==> MMRel(s, a, d)
  }

  // Only pairs (bad, d) with bad an ancestor of d may fail; all ancestors of
  // bad already satisfy MMRel with bad, and every other pair holds.
  ghost predicate MMDown(s: seq<int>, bad: int)
    requires 0 <= bad < |s|
  {
    forall a, d :: 0 <= a < d < |s| && IsAnc(a, d) && a != bad ==> MMRel(s, a, d)
  }

  // Only pairs (a, bad) where a is a min-level ancestor of bad (and possibly
  // (bad, d) when bad's own subtree is still broken) may fail.
  // Specifically for bubbleUpMin at min-level `bad` with original hole `hole`
  // (either hole == bad or hole is a strict descendant of bad):
  //   - every pair (a, d) with a != hole && d != bad holds, EXCEPT:
  //   - if bad != hole, hole itself already satisfies all its ancestors;
  //   - for bad: every max-level ancestor a satisfies s[a] >= s[bad], and if
  //     bad != hole then bad also satisfies all its descendants!
  ghost predicate MMUpMin(s: seq<int>, cur: int, hole: int)
    requires 0 <= cur <= hole < |s| && IsMinLevel(cur)
  {
    (cur == hole || IsAnc(cur, hole)) &&
    (forall a, d :: 0 <= a < d < |s| && IsAnc(a, d) && a != hole && d != cur ==> MMRel(s, a, d)) &&
    (forall a :: 0 <= a < cur && IsAnc(a, cur) && !IsMinLevel(a) ==> s[a] >= s[cur]) &&
    (cur != hole ==> forall d :: cur < d < |s| && IsAnc(cur, d) ==> s[cur] <= s[d])
  }

  // Dual predicate for bubbleUpMax at max-level `cur` with original hole `hole`.
  ghost predicate MMUpMax(s: seq<int>, cur: int, hole: int)
    requires 0 <= cur <= hole < |s| && !IsMinLevel(cur)
  {
    (cur == hole || IsAnc(cur, hole)) &&
    (forall a, d :: 0 <= a < d < |s| && IsAnc(a, d) && a != hole && d != cur ==> MMRel(s, a, d)) &&
    (forall a :: 0 <= a < cur && IsAnc(a, cur) && IsMinLevel(a) ==> s[a] <= s[cur]) &&
    (cur != hole ==> forall d :: cur < d < |s| && IsAnc(cur, d) ==> s[cur] >= s[d])
  }

  lemma RootIsMin(s: seq<int>)
    requires IsMinMaxHeap(s) && |s| > 0
    ensures forall y :: y in multiset(s) ==> s[0] <= y
  {
    forall y | y in multiset(s)
      ensures s[0] <= y
    {
      var k :| 0 <= k < |s| && s[k] == y;
      if k > 0 {
        AncZero(k);
        assert MMRel(s, 0, k);
      }
    }
  }

  lemma MaxIdxIsMax(s: seq<int>, m: int)
    requires IsMinMaxHeap(s) && |s| > 0
    requires |s| < 3 ==> m == |s| - 1
    requires |s| >= 3 ==> (m == 1 && s[1] >= s[2]) || (m == 2 && s[1] < s[2])
    ensures 0 <= m < |s|
    ensures forall y :: y in multiset(s) ==> y <= s[m]
  {
    forall y | y in multiset(s)
      ensures y <= s[m]
    {
      var k :| 0 <= k < |s| && s[k] == y;
      if |s| == 1 {
        assert k == 0;
      } else if |s| == 2 {
        assert m == 1;
        if k == 0 {
          assert IsAnc(0, 1);
          assert MMRel(s, 0, 1);
        }
      } else {
        if k == 0 {
          assert IsAnc(0, m);
          assert MMRel(s, 0, m);
        } else if k == 1 || k == 2 {
          assert s[k] <= s[m];
        } else {
          AncChildOfRoot(k);
          if IsAnc(1, k) {
            assert !IsMinLevel(1) && MMRel(s, 1, k);
            assert s[k] <= s[1] <= s[m];
          } else {
            assert !IsMinLevel(2) && MMRel(s, 2, k);
            assert s[k] <= s[2] <= s[m];
          }
        }
      }
    }
  }

  // One step of bubbleUpMin: cur > 2, IsMinLevel(cur), s[cur] < s[gp].
  lemma {:isolate_assertions} BubbleUpMinStep(s: seq<int>, cur: int, hole: int)
    requires 2 < cur <= hole < |s| && IsMinLevel(cur)
    requires MMUpMin(s, cur, hole)
    requires s[cur] < s[Parent(Parent(cur))]
    ensures var gp := Parent(Parent(cur));
            0 <= gp < cur && IsMinLevel(gp) &&
            MMUpMin(s[cur := s[gp]][gp := s[cur]], gp, hole)
  {
    var p := Parent(cur);
    var gp := Parent(p);
    assert gp < p < cur;
    assert IsAnc(gp, p) && IsAnc(p, cur);
    AncTrans(gp, p, cur);
    assert IsAnc(gp, cur);
    assert IsMinLevel(gp);
    if cur != hole {
      AncTrans(gp, cur, hole);
    }
    var s' := s[cur := s[gp]][gp := s[cur]];

    // Show every pair (a, d) with a != hole && d != gp holds in s'.
    forall a, d | 0 <= a < d < |s'| && IsAnc(a, d) && a != hole && d != gp
      ensures MMRel(s', a, d)
    {
      if a == gp {
        // s'[gp] == s[cur] < s[gp] <= s[d] (for d != cur); for d == cur, s'[cur] == s[gp] > s[cur].
        if d == cur {
          assert s'[gp] == s[cur] < s[gp] == s'[cur];
        } else {
          assert MMRel(s, gp, d);
          assert s'[gp] == s[cur] < s[gp] <= s[d] == s'[d];
        }
      } else if a == cur {
        // a != hole so cur != hole; gp is an ancestor of d (gp -> cur -> d), so s[gp] <= s[d].
        AncTrans(gp, cur, d);
        assert MMRel(s, gp, d);
        assert s'[cur] == s[gp] <= s[d] == s'[d];
      } else if d == cur {
        // a != gp and a != cur and IsAnc(a, cur).
        if IsAnc(a, gp) {
          assert MMRel(s, a, gp);
          assert s'[a] == s[a] && s'[cur] == s[gp];
        } else {
          // Only ancestor of cur strictly between gp and cur is p (max-level)!
          assert a == p by {
            if Parent(cur) != a {
              assert IsAnc(a, p);
              if Parent(p) != a {
                assert IsAnc(a, gp);
              }
            }
          }
          assert !IsMinLevel(p);
          assert MMRel(s, gp, p);
          assert s'[p] == s[p] >= s[gp] == s'[cur];
        }
      } else {
        assert a != gp && a != cur && d != gp && d != cur;
        assert MMRel(s, a, d);
      }
    }

    // Every max-level ancestor a of gp has s'[a] == s[a] >= s[gp] > s[cur] == s'[gp].
    forall a | 0 <= a < gp && IsAnc(a, gp) && !IsMinLevel(a)
      ensures s'[a] >= s'[gp]
    {
      assert MMRel(s, a, gp);
    }

    // gp != hole, so show gp <= all its descendants in s'.
    forall d | gp < d < |s'| && IsAnc(gp, d)
      ensures s'[gp] <= s'[d]
    {
      if d == cur {
        assert s'[gp] == s[cur] < s[gp] == s'[cur];
      } else {
        assert MMRel(s, gp, d);
      }
    }
  }

  // Dual step for bubbleUpMax: cur > 2, !IsMinLevel(cur), s[cur] > s[gp].
  lemma {:isolate_assertions} BubbleUpMaxStep(s: seq<int>, cur: int, hole: int)
    requires 2 < cur <= hole < |s| && !IsMinLevel(cur)
    requires MMUpMax(s, cur, hole)
    requires s[cur] > s[Parent(Parent(cur))]
    ensures var gp := Parent(Parent(cur));
            0 <= gp < cur && !IsMinLevel(gp) &&
            MMUpMax(s[cur := s[gp]][gp := s[cur]], gp, hole)
  {
    var p := Parent(cur);
    var gp := Parent(p);
    assert gp < p < cur;
    assert IsAnc(gp, p) && IsAnc(p, cur);
    AncTrans(gp, p, cur);
    assert IsAnc(gp, cur);
    assert !IsMinLevel(gp);
    if cur != hole {
      AncTrans(gp, cur, hole);
    }
    var s' := s[cur := s[gp]][gp := s[cur]];

    forall a, d | 0 <= a < d < |s'| && IsAnc(a, d) && a != hole && d != gp
      ensures MMRel(s', a, d)
    {
      if a == gp {
        if d == cur {
          assert s'[gp] == s[cur] > s[gp] == s'[cur];
        } else {
          assert MMRel(s, gp, d);
          assert s'[gp] == s[cur] > s[gp] >= s[d] == s'[d];
        }
      } else if a == cur {
        AncTrans(gp, cur, d);
        assert MMRel(s, gp, d);
        assert s'[cur] == s[gp] >= s[d] == s'[d];
      } else if d == cur {
        if IsAnc(a, gp) {
          assert MMRel(s, a, gp);
        } else {
          assert a == p by {
            if Parent(cur) != a {
              assert IsAnc(a, p);
              if Parent(p) != a {
                assert IsAnc(a, gp);
              }
            }
          }
          assert IsMinLevel(p);
          assert MMRel(s, gp, p);
          assert s'[p] == s[p] <= s[gp] == s'[cur];
        }
      } else {
        assert MMRel(s, a, d);
      }
    }

    forall a | 0 <= a < gp && IsAnc(a, gp) && IsMinLevel(a)
      ensures s'[a] <= s'[gp]
    {
      assert MMRel(s, a, gp);
    }

    forall d | gp < d < |s'| && IsAnc(gp, d)
      ensures s'[gp] >= s'[d]
    {
      if d == cur {
        assert s'[gp] == s[cur] > s[gp] == s'[cur];
      } else {
        assert MMRel(s, gp, d);
      }
    }
  }

  // When bubbleUpMin stops (cur <= 2 or s[cur] >= s[gp]), MMDown(s, hole) holds!
  lemma BubbleUpMinDone(s: seq<int>, cur: int, hole: int)
    requires 0 <= cur <= hole < |s| && IsMinLevel(cur)
    requires MMUpMin(s, cur, hole)
    requires cur <= 2 || s[cur] >= s[Parent(Parent(cur))]
    ensures MMDown(s, hole)
  {
    forall a, d | 0 <= a < d < |s| && IsAnc(a, d) && a != hole
      ensures MMRel(s, a, d)
    {
      if d == cur && IsMinLevel(a) {
        assert cur > 0;
        var p := Parent(cur);
        assert !IsMinLevel(p);
        assert a != p;
        assert IsAnc(a, p);
        assert p > 0;
        var gp := Parent(p);
        assert cur > 2;
        if a == gp {
          assert s[gp] <= s[cur];
        } else {
          assert IsAnc(a, gp);
          assert MMRel(s, a, gp);
          assert s[a] <= s[gp] <= s[cur];
        }
      }
    }
  }

  lemma BubbleUpMaxDone(s: seq<int>, cur: int, hole: int)
    requires 0 <= cur <= hole < |s| && !IsMinLevel(cur)
    requires MMUpMax(s, cur, hole)
    requires cur <= 2 || s[cur] <= s[Parent(Parent(cur))]
    ensures MMDown(s, hole)
  {
    forall a, d | 0 <= a < d < |s| && IsAnc(a, d) && a != hole
      ensures MMRel(s, a, d)
    {
      if d == cur && !IsMinLevel(a) {
        assert cur > 0;
        var p := Parent(cur);
        assert IsMinLevel(p);
        assert a != p;
        assert IsAnc(a, p);
        assert p > 0;
        var gp := Parent(p);
        assert cur > 2;
        if a == gp {
          assert s[gp] >= s[cur];
        } else {
          assert IsAnc(a, gp);
          assert MMRel(s, a, gp);
          assert s[a] >= s[gp] >= s[cur];
        }
      }
    }
  }

  // Fact A for min-levels: if best minimizes all children and grandchildren of i,
  // then s[best] <= s[d] for EVERY strict descendant d of i.
  lemma BestMinCoversAllDescendants(s: seq<int>, i: int, best: int)
    requires 0 <= i < best < |s| && IsMinLevel(i) && MMDown(s, i)
    requires forall c :: 2 * i + 1 <= c < 2 * i + 3 && c < |s| ==> s[best] <= s[c]
    requires forall gc :: 4 * i + 3 <= gc < 4 * i + 7 && gc < |s| ==> s[best] <= s[gc]
    ensures forall d :: i < d < |s| && IsAnc(i, d) ==> s[best] <= s[d]
  {
    forall d | i < d < |s| && IsAnc(i, d)
      ensures s[best] <= s[d]
    {
      DescendantShape(i, d);
      if Parent(d) == i {
        ChildBounds(i, d);
      } else if Parent(d) > 0 && Parent(Parent(d)) == i {
        GrandchildBounds(i, d);
      } else {
        var gc :| 2 < gc < d && Parent(gc) > 0 && Parent(Parent(gc)) == i && IsAnc(gc, d);
        GrandchildBounds(i, gc);
        assert IsMinLevel(gc);
        assert gc != i;
        assert MMRel(s, gc, d);
        assert s[best] <= s[gc] <= s[d];
      }
    }
  }

  lemma BestMaxCoversAllDescendants(s: seq<int>, i: int, best: int)
    requires 0 <= i < best < |s| && !IsMinLevel(i) && MMDown(s, i)
    requires forall c :: 2 * i + 1 <= c < 2 * i + 3 && c < |s| ==> s[best] >= s[c]
    requires forall gc :: 4 * i + 3 <= gc < 4 * i + 7 && gc < |s| ==> s[best] >= s[gc]
    ensures forall d :: i < d < |s| && IsAnc(i, d) ==> s[best] >= s[d]
  {
    forall d | i < d < |s| && IsAnc(i, d)
      ensures s[best] >= s[d]
    {
      DescendantShape(i, d);
      if Parent(d) == i {
        ChildBounds(i, d);
      } else if Parent(d) > 0 && Parent(Parent(d)) == i {
        GrandchildBounds(i, d);
      } else {
        var gc :| 2 < gc < d && Parent(gc) > 0 && Parent(Parent(gc)) == i && IsAnc(gc, d);
        GrandchildBounds(i, gc);
        assert !IsMinLevel(gc);
        assert gc != i;
        assert MMRel(s, gc, d);
        assert s[best] >= s[gc] >= s[d];
      }
    }
  }

  // TrickleDownMin child-swap lemma: swapping i with child best finishes the heap.
  lemma {:isolate_assertions} TrickleMinChildSwap(s: seq<int>, i: int, best: int)
    requires 0 <= i < best < |s| && IsMinLevel(i) && MMDown(s, i)
    requires Parent(best) == i && s[best] < s[i]
    requires forall d :: i < d < |s| && IsAnc(i, d) ==> s[best] <= s[d]
    ensures IsMinMaxHeap(s[i := s[best]][best := s[i]])
  {
    var s' := s[i := s[best]][best := s[i]];
    forall a, d | 0 <= a < d < |s'| && IsAnc(a, d)
      ensures MMRel(s', a, d)
    {
      if a == i {
        if d == best {
          assert s'[i] == s[best] < s[i] == s'[best];
        } else {
          assert s'[i] == s[best] <= s[d] == s'[d];
        }
      } else if a == best {
        assert !IsMinLevel(best);
        assert MMRel(s, best, d);
        assert s'[best] == s[i] > s[best] >= s[d] == s'[d];
      } else if d == i {
        assert IsAnc(a, i);
        AncTrans(a, i, best);
        assert MMRel(s, a, best) && MMRel(s, a, i);
      } else if d == best {
        assert a != i;
        assert IsAnc(a, i);
        assert MMRel(s, a, i);
      } else {
        assert MMRel(s, a, d);
      }
    }
  }

  // TrickleDownMax child-swap lemma (dual).
  lemma {:isolate_assertions} TrickleMaxChildSwap(s: seq<int>, i: int, best: int)
    requires 0 <= i < best < |s| && !IsMinLevel(i) && MMDown(s, i)
    requires Parent(best) == i && s[best] > s[i]
    requires forall d :: i < d < |s| && IsAnc(i, d) ==> s[best] >= s[d]
    ensures IsMinMaxHeap(s[i := s[best]][best := s[i]])
  {
    var s' := s[i := s[best]][best := s[i]];
    forall a, d | 0 <= a < d < |s'| && IsAnc(a, d)
      ensures MMRel(s', a, d)
    {
      if a == i {
        if d == best {
          assert s'[i] == s[best] > s[i] == s'[best];
        } else {
          assert s'[i] == s[best] >= s[d] == s'[d];
        }
      } else if a == best {
        assert IsMinLevel(best);
        assert MMRel(s, best, d);
        assert s'[best] == s[i] < s[best] <= s[d] == s'[d];
      } else if d == i {
        AncTrans(a, i, best);
        assert MMRel(s, a, best) && MMRel(s, a, i);
      } else if d == best {
        assert IsAnc(a, i);
        assert MMRel(s, a, i);
      } else {
        assert MMRel(s, a, d);
      }
    }
  }

  // TrickleDownMin grandchild-swap lemma: swap i with grandchild best, then if
  // s'[best] > s'[p] swap best with p = Parent(best). Leaves MMDown(s'', best).
  lemma {:isolate_assertions} TrickleMinGrandchildStep(s: seq<int>, i: int, best: int)
    requires 0 <= i < best < |s| && IsMinLevel(i) && MMDown(s, i)
    requires Parent(best) > 0 && Parent(Parent(best)) == i && s[best] < s[i]
    requires forall d :: i < d < |s| && IsAnc(i, d) ==> s[best] <= s[d]
    ensures var p := Parent(best);
            var s1 := s[i := s[best]][best := s[i]];
            var s2 := if s1[best] > s1[p] then s1[best := s1[p]][p := s1[best]] else s1;
            IsMinLevel(best) && MMDown(s2, best)
  {
    var p := Parent(best);
    assert i < p < best;
    assert !IsMinLevel(p) && IsMinLevel(best);
    assert IsAnc(i, p) && IsAnc(p, best);
    AncTrans(i, p, best);
    var s1 := s[i := s[best]][best := s[i]];
    var s2 := if s1[best] > s1[p] then s1[best := s1[p]][p := s1[best]] else s1;

    forall a, d | 0 <= a < d < |s2| && IsAnc(a, d) && a != best
      ensures MMRel(s2, a, d)
    {
      if s1[best] > s1[p] {
        // s2[i] == s[best], s2[p] == s[i] > s[p], s2[best] == s[p].
        assert s2[i] == s[best] && s2[p] == s[i] && s2[best] == s[p];
        if a == i {
          if d == p {
            assert s2[i] == s[best] < s[i] == s2[p];
          } else if d == best {
            assert s2[i] == s[best] <= s[p] == s2[best];
          } else {
            assert s2[i] == s[best] <= s[d] == s2[d];
          }
        } else if a == p {
          if d == best {
            assert s2[p] == s[i] > s[p] == s2[best];
          } else {
            assert MMRel(s, p, d);
            assert s2[p] == s[i] > s[p] >= s[d] == s2[d];
          }
        } else if d == i {
          AncTrans(a, i, best);
          assert MMRel(s, a, best) && MMRel(s, a, i);
        } else if d == p {
          assert IsAnc(a, i);
          assert MMRel(s, a, i);
        } else if d == best {
          assert a != p && a != i;
          assert IsAnc(a, p) by {
            if Parent(best) != a {
              assert IsAnc(a, p);
            }
          }
          assert MMRel(s, a, p);
        } else {
          assert MMRel(s, a, d);
        }
      } else {
        // s2 == s1: s2[i] == s[best], s2[p] == s[p] >= s[i], s2[best] == s[i].
        assert s2[i] == s[best] && s2[p] == s[p] && s2[best] == s[i];
        if a == i {
          if d == best {
            assert s2[i] == s[best] < s[i] == s2[best];
          } else {
            assert s2[i] == s[best] <= s[d] == s2[d];
          }
        } else if a == p {
          if d == best {
            assert s2[p] == s[p] >= s[i] == s2[best];
          } else {
            assert MMRel(s, p, d);
          }
        } else if d == i {
          AncTrans(a, i, best);
          assert MMRel(s, a, best) && MMRel(s, a, i);
        } else if d == best {
          assert a != p && a != i;
          assert IsAnc(a, i) by {
            assert IsAnc(a, p);
            if Parent(p) != a {
              assert IsAnc(a, i);
            }
          }
          assert MMRel(s, a, i);
        } else {
          assert MMRel(s, a, d);
        }
      }
    }
  }

  // TrickleDownMax grandchild-swap lemma (dual).
  lemma {:isolate_assertions} TrickleMaxGrandchildStep(s: seq<int>, i: int, best: int)
    requires 0 <= i < best < |s| && !IsMinLevel(i) && MMDown(s, i)
    requires Parent(best) > 0 && Parent(Parent(best)) == i && s[best] > s[i]
    requires forall d :: i < d < |s| && IsAnc(i, d) ==> s[best] >= s[d]
    ensures var p := Parent(best);
            var s1 := s[i := s[best]][best := s[i]];
            var s2 := if s1[best] < s1[p] then s1[best := s1[p]][p := s1[best]] else s1;
            !IsMinLevel(best) && MMDown(s2, best)
  {
    var p := Parent(best);
    assert i < p < best;
    assert IsMinLevel(p) && !IsMinLevel(best);
    assert IsAnc(i, p) && IsAnc(p, best);
    AncTrans(i, p, best);
    var s1 := s[i := s[best]][best := s[i]];
    var s2 := if s1[best] < s1[p] then s1[best := s1[p]][p := s1[best]] else s1;

    forall a, d | 0 <= a < d < |s2| && IsAnc(a, d) && a != best
      ensures MMRel(s2, a, d)
    {
      if s1[best] < s1[p] {
        assert s2[i] == s[best] && s2[p] == s[i] && s2[best] == s[p];
        if a == i {
          if d == p {
            assert s2[i] == s[best] > s[i] == s2[p];
          } else if d == best {
            assert s2[i] == s[best] >= s[p] == s2[best];
          } else {
            assert s2[i] == s[best] >= s[d] == s2[d];
          }
        } else if a == p {
          if d == best {
            assert s2[p] == s[i] < s[p] == s2[best];
          } else {
            assert MMRel(s, p, d);
            assert s2[p] == s[i] < s[p] <= s[d] == s2[d];
          }
        } else if d == i {
          AncTrans(a, i, best);
          assert MMRel(s, a, best) && MMRel(s, a, i);
        } else if d == p {
          assert IsAnc(a, i);
          assert MMRel(s, a, i);
        } else if d == best {
          assert a != p && a != i;
          assert IsAnc(a, p);
          assert MMRel(s, a, p);
        } else {
          assert MMRel(s, a, d);
        }
      } else {
        assert s2[i] == s[best] && s2[p] == s[p] && s2[best] == s[i];
        if a == i {
          if d == best {
            assert s2[i] == s[best] > s[i] == s2[best];
          } else {
            assert s2[i] == s[best] >= s[d] == s2[d];
          }
        } else if a == p {
          if d == best {
            assert s2[p] == s[p] <= s[i] == s2[best];
          } else {
            assert MMRel(s, p, d);
          }
        } else if d == i {
          AncTrans(a, i, best);
          assert MMRel(s, a, best) && MMRel(s, a, i);
        } else if d == best {
          assert a != p && a != i;
          assert IsAnc(a, i) by {
            assert IsAnc(a, p);
            if Parent(p) != a {
              assert IsAnc(a, i);
            }
          }
          assert MMRel(s, a, i);
        } else {
          assert MMRel(s, a, d);
        }
      }
    }
  }

  class MinMaxPQ {
    var data: seq<int>
    const maxSize: int // -1 for unbounded, > 0 for bounded

    ghost predicate Valid()
      reads this
    {
      (maxSize == -1 || (maxSize > 0 && |data| <= maxSize)) &&
      IsMinMaxHeap(data)
    }

    constructor Unbounded()
      ensures Valid() && data == [] && maxSize == -1
    {
      data := [];
      maxSize := -1;
    }

    constructor Bounded(limit: int)
      requires limit > 0
      ensures Valid() && data == [] && maxSize == limit
    {
      data := [];
      maxSize := limit;
    }

    function Len(): int
      reads this
    {
      |data|
    }

    function IsEmpty(): bool
      reads this
    {
      |data| == 0
    }

    function MaxIndex(): int
      requires |data| > 0
      reads this
      ensures 0 <= MaxIndex() < |data|
      ensures |data| < 3 ==> MaxIndex() == |data| - 1
      ensures |data| >= 3 ==> (MaxIndex() == 1 && data[1] >= data[2]) || (MaxIndex() == 2 && data[1] < data[2])
    {
      if |data| < 3 then |data| - 1
      else if data[1] >= data[2] then 1
      else 2
    }

    function PeekMin(): (int, bool)
      requires Valid()
      reads this
      ensures var (v, ok) := PeekMin();
              (ok <==> |data| > 0) &&
              (ok ==> v == data[0] && (forall y :: y in multiset(data) ==> v <= y))
    {
      if |data| == 0 then (0, false)
      else (RootIsMin(data); (data[0], true))
    }

    function PeekMax(): (int, bool)
      requires Valid()
      reads this
      ensures var (v, ok) := PeekMax();
              (ok <==> |data| > 0) &&
              (ok ==> var m := MaxIndex(); v == data[m] && (forall y :: y in multiset(data) ==> y <= v))
    {
      if |data| == 0 then (0, false)
      else (var m := MaxIndex(); MaxIdxIsMax(data, m); (data[m], true))
    }

    // Mirrors min_max_pq.go:bubbleUpMin.
    method BubbleUpMin(index0: int, ghost hole: int)
      requires 0 <= index0 <= hole < |data| && IsMinLevel(index0)
      requires MMUpMin(data, index0, hole)
      modifies this
      ensures |data| == old(|data|) && multiset(data) == old(multiset(data))
      ensures MMDown(data, hole)
    {
      var index := index0;
      while index > 2
        invariant 0 <= index <= hole < |data| && IsMinLevel(index)
        invariant |data| == old(|data|) && multiset(data) == old(multiset(data))
        invariant MMUpMin(data, index, hole)
        decreases index
      {
        var gp := Parent(Parent(index));
        if data[index] >= data[gp] {
          BubbleUpMinDone(data, index, hole);
          return;
        }
        BubbleUpMinStep(data, index, hole);
        SwapPreservesMultiset(data, index, gp);
        data := data[index := data[gp]][gp := data[index]];
        index := gp;
      }
      BubbleUpMinDone(data, index, hole);
    }

    // Mirrors min_max_pq.go:bubbleUpMax.
    method BubbleUpMax(index0: int, ghost hole: int)
      requires 0 <= index0 <= hole < |data| && !IsMinLevel(index0)
      requires MMUpMax(data, index0, hole)
      modifies this
      ensures |data| == old(|data|) && multiset(data) == old(multiset(data))
      ensures MMDown(data, hole)
    {
      var index := index0;
      while index > 2
        invariant 0 <= index <= hole < |data| && !IsMinLevel(index)
        invariant |data| == old(|data|) && multiset(data) == old(multiset(data))
        invariant MMUpMax(data, index, hole)
        decreases index
      {
        var gp := Parent(Parent(index));
        if data[index] <= data[gp] {
          BubbleUpMaxDone(data, index, hole);
          return;
        }
        BubbleUpMaxStep(data, index, hole);
        SwapPreservesMultiset(data, index, gp);
        data := data[index := data[gp]][gp := data[index]];
        index := gp;
      }
      BubbleUpMaxDone(data, index, hole);
    }

    // Mirrors min_max_pq.go:bubbleUp.
    method {:isolate_assertions} BubbleUp(index: int)
      requires 0 <= index < |data| && MMExcept(data, index)
      modifies this
      ensures |data| == old(|data|) && multiset(data) == old(multiset(data))
      ensures MMDown(data, index)
    {
      if index == 0 {
        return;
      }
      var p := Parent(index);
      if IsMinLevel(index) {
        assert !IsMinLevel(p);
        if data[index] > data[p] {
          ghost var s := data;
          SwapPreservesMultiset(data, index, p);
          data := data[index := data[p]][p := data[index]];
          // Establish MMUpMax(data, p, index).
          forall a, d | 0 <= a < d < |data| && IsAnc(a, d) && a != index && d != p
            ensures MMRel(data, a, d)
          {
            if a == p {
              if d == index {
                assert data[p] == s[index] > s[p] == data[index];
              } else {
                assert MMRel(s, p, d);
                assert data[p] == s[index] > s[p] >= s[d] == data[d];
              }
            } else if d == index {
              assert a != p;
              assert IsAnc(a, p);
              assert MMRel(s, a, p);
            } else {
              assert MMRel(s, a, d);
            }
          }
          forall a | 0 <= a < p && IsAnc(a, p) && IsMinLevel(a)
            ensures data[a] <= data[p]
          {
            assert MMRel(s, a, p);
          }
          forall d | p < d < |data| && IsAnc(p, d)
            ensures data[p] >= data[d]
          {
            if d == index {
              assert data[p] == s[index] > s[p] == data[index];
            } else {
              assert MMRel(s, p, d);
            }
          }
          BubbleUpMax(p, index);
          return;
        }
        // data[index] <= data[p]: establish MMUpMin(data, index, index).
        forall a | 0 <= a < index && IsAnc(a, index) && !IsMinLevel(a)
          ensures data[a] >= data[index]
        {
          if a != p {
            assert IsAnc(a, p);
            assert MMRel(data, a, p);
          }
        }
        BubbleUpMin(index, index);
      } else {
        assert IsMinLevel(p);
        if data[index] < data[p] {
          ghost var s := data;
          SwapPreservesMultiset(data, index, p);
          data := data[index := data[p]][p := data[index]];
          forall a, d | 0 <= a < d < |data| && IsAnc(a, d) && a != index && d != p
            ensures MMRel(data, a, d)
          {
            if a == p {
              if d == index {
                assert data[p] == s[index] < s[p] == data[index];
              } else {
                assert MMRel(s, p, d);
                assert data[p] == s[index] < s[p] <= s[d] == data[d];
              }
            } else if d == index {
              assert a != p;
              assert IsAnc(a, p);
              assert MMRel(s, a, p);
            } else {
              assert MMRel(s, a, d);
            }
          }
          forall a | 0 <= a < p && IsAnc(a, p) && !IsMinLevel(a)
            ensures data[a] >= data[p]
          {
            assert MMRel(s, a, p);
          }
          forall d | p < d < |data| && IsAnc(p, d)
            ensures data[p] <= data[d]
          {
            if d == index {
              assert data[p] == s[index] < s[p] == data[index];
            } else {
              assert MMRel(s, p, d);
            }
          }
          BubbleUpMin(p, index);
          return;
        }
        forall a | 0 <= a < index && IsAnc(a, index) && IsMinLevel(a)
          ensures data[a] <= data[index]
        {
          if a != p {
            assert IsAnc(a, p);
            assert MMRel(data, a, p);
          }
        }
        BubbleUpMax(index, index);
      }
    }

    // Mirrors min_max_pq.go:bestDescendant.
    method BestDescendant(index: int) returns (best: int, grandchild: bool)
      requires 0 <= index < |data|
      ensures best == -1 ==> 2 * index + 1 >= |data|
      ensures best != -1 ==>
        index < best < |data| &&
        (!grandchild ==> Parent(best) == index) &&
        (grandchild ==> Parent(best) > 0 && Parent(Parent(best)) == index) &&
        (IsMinLevel(index) ==>
          (forall c :: 2 * index + 1 <= c < 2 * index + 3 && c < |data| ==> data[best] <= data[c]) &&
          (forall gc :: 4 * index + 3 <= gc < 4 * index + 7 && gc < |data| ==> data[best] <= data[gc])) &&
        (!IsMinLevel(index) ==>
          (forall c :: 2 * index + 1 <= c < 2 * index + 3 && c < |data| ==> data[best] >= data[c]) &&
          (forall gc :: 4 * index + 3 <= gc < 4 * index + 7 && gc < |data| ==> data[best] >= data[gc]))
    {
      best := -1;
      grandchild := false;
      var minLvl := IsMinLevel(index);
      var c := 2 * index + 1;
      var cEnd := if |data| < 2 * index + 3 then |data| else 2 * index + 3;
      while c < cEnd
        invariant 2 * index + 1 <= c
        invariant cEnd <= |data| && cEnd <= 2 * index + 3
        invariant c <= cEnd || 2 * index + 1 >= |data|
        invariant best == -1 ==> c == 2 * index + 1
        invariant best != -1 ==> 2 * index + 1 <= best < c && best < cEnd && !grandchild
        invariant best != -1 && minLvl ==> forall k :: 2 * index + 1 <= k < c ==> data[best] <= data[k]
        invariant best != -1 && !minLvl ==> forall k :: 2 * index + 1 <= k < c ==> data[best] >= data[k]
        decreases cEnd - c
      {
        if best < 0 || (if minLvl then data[c] < data[best] else data[c] > data[best]) {
          best := c;
          grandchild := false;
        }
        c := c + 1;
      }
      var g := 4 * index + 3;
      var gEnd := if |data| < 4 * index + 7 then |data| else 4 * index + 7;
      while g < gEnd
        invariant 4 * index + 3 <= g
        invariant gEnd <= |data| && gEnd <= 4 * index + 7
        invariant g <= gEnd || 4 * index + 3 >= |data|
        invariant best == -1 ==> 2 * index + 1 >= |data| && g == 4 * index + 3
        invariant best != -1 ==>
          index < best < |data| &&
          (!grandchild ==> 2 * index + 1 <= best < 2 * index + 3) &&
          (grandchild ==> 4 * index + 3 <= best < g && best < gEnd)
        invariant best != -1 && minLvl ==>
          (forall k :: 2 * index + 1 <= k < cEnd ==> data[best] <= data[k]) &&
          (forall k :: 4 * index + 3 <= k < g && k < |data| ==> data[best] <= data[k])
        invariant best != -1 && !minLvl ==>
          (forall k :: 2 * index + 1 <= k < cEnd ==> data[best] >= data[k]) &&
          (forall k :: 4 * index + 3 <= k < g && k < |data| ==> data[best] >= data[k])
        decreases gEnd - g
      {
        if best < 0 || (if minLvl then data[g] < data[best] else data[g] > data[best]) {
          best := g;
          grandchild := true;
        }
        g := g + 1;
      }
      if best != -1 {
        if !grandchild {
          ChildBounds(index, best);
        } else {
          assert 4 * index + 3 <= best < 4 * index + 7;
          GrandchildBounds(index, best);
        }
      }
    }

    // Mirrors min_max_pq.go:trickleDownMin.
    method TrickleDownMin(index: int)
      requires 0 <= index < |data| && IsMinLevel(index) && MMDown(data, index)
      modifies this
      ensures |data| == old(|data|) && multiset(data) == old(multiset(data))
      ensures IsMinMaxHeap(data)
      decreases |data| - index
    {
      var best, grandchild := BestDescendant(index);
      if best < 0 {
        forall d | index < d < |data| && IsAnc(index, d)
          ensures false
        {
          DescendantShape(index, d);
          if Parent(d) == index {
            ChildBounds(index, d);
          } else if Parent(d) > 0 && Parent(Parent(d)) == index {
            GrandchildBounds(index, d);
          } else {
            var gc :| 2 < gc < d && Parent(gc) > 0 && Parent(Parent(gc)) == index && IsAnc(gc, d);
            GrandchildBounds(index, gc);
          }
        }
        return;
      }
      BestMinCoversAllDescendants(data, index, best);
      if !grandchild {
        if data[best] < data[index] {
          TrickleMinChildSwap(data, index, best);
          SwapPreservesMultiset(data, index, best);
          data := data[index := data[best]][best := data[index]];
        }
        return;
      }
      if data[best] >= data[index] {
        return;
      }
      TrickleMinGrandchildStep(data, index, best);
      SwapPreservesMultiset(data, index, best);
      data := data[index := data[best]][best := data[index]];
      var p := Parent(best);
      if data[best] > data[p] {
        SwapPreservesMultiset(data, best, p);
        data := data[best := data[p]][p := data[best]];
      }
      TrickleDownMin(best);
    }

    // Mirrors min_max_pq.go:trickleDownMax.
    method TrickleDownMax(index: int)
      requires 0 <= index < |data| && !IsMinLevel(index) && MMDown(data, index)
      modifies this
      ensures |data| == old(|data|) && multiset(data) == old(multiset(data))
      ensures IsMinMaxHeap(data)
      decreases |data| - index
    {
      var best, grandchild := BestDescendant(index);
      if best < 0 {
        forall d | index < d < |data| && IsAnc(index, d)
          ensures false
        {
          DescendantShape(index, d);
          if Parent(d) == index {
            ChildBounds(index, d);
          } else if Parent(d) > 0 && Parent(Parent(d)) == index {
            GrandchildBounds(index, d);
          } else {
            var gc :| 2 < gc < d && Parent(gc) > 0 && Parent(Parent(gc)) == index && IsAnc(gc, d);
            GrandchildBounds(index, gc);
          }
        }
        return;
      }
      BestMaxCoversAllDescendants(data, index, best);
      if !grandchild {
        if data[best] > data[index] {
          TrickleMaxChildSwap(data, index, best);
          SwapPreservesMultiset(data, index, best);
          data := data[index := data[best]][best := data[index]];
        }
        return;
      }
      if data[best] <= data[index] {
        return;
      }
      TrickleMaxGrandchildStep(data, index, best);
      SwapPreservesMultiset(data, index, best);
      data := data[index := data[best]][best := data[index]];
      var p := Parent(best);
      if data[best] < data[p] {
        SwapPreservesMultiset(data, best, p);
        data := data[best := data[p]][p := data[best]];
      }
      TrickleDownMax(best);
    }

    method TrickleDown(index: int)
      requires 0 <= index < |data| && MMDown(data, index)
      modifies this
      ensures |data| == old(|data|) && multiset(data) == old(multiset(data))
      ensures IsMinMaxHeap(data)
    {
      if IsMinLevel(index) {
        TrickleDownMin(index);
      } else {
        TrickleDownMax(index);
      }
    }

    // Mirrors min_max_pq.go:removeAt.
    method RemoveAt(index: int) returns (removed: int)
      requires Valid() && 0 <= index < |data|
      modifies this
      ensures Valid() && |data| == old(|data|) - 1
      ensures removed == old(data[index])
      ensures multiset(data) + multiset{removed} == old(multiset(data))
    {
      var last := |data| - 1;
      removed := data[index];
      ghost var d0 := data;
      if index < last {
        assert d0 == d0[..index] + [d0[index]] + d0[index + 1..last] + [d0[last]];
        data := data[index := data[last]][..last];
        assert data == d0[..index] + [d0[last]] + d0[index + 1..last];
        assert multiset(data) + multiset{removed} == multiset(d0);
        assert MMExcept(data, index);
        BubbleUp(index);
        TrickleDown(index);
      } else {
        assert d0 == d0[..last] + [removed];
        data := data[..last];
      }
    }

    // Mirrors min_max_pq.go:PopMin.
    method PopMin() returns (v: int, ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures old(|data|) == 0 ==> !ok && v == 0 && data == old(data)
      ensures old(|data|) > 0 ==>
        ok && |data| == old(|data|) - 1 &&
        multiset(data) + multiset{v} == old(multiset(data)) &&
        (forall y :: y in old(multiset(data)) ==> v <= y)
    {
      if |data| == 0 {
        return 0, false;
      }
      RootIsMin(data);
      v := RemoveAt(0);
      return v, true;
    }

    // Mirrors min_max_pq.go:PopMax.
    method PopMax() returns (v: int, ok: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures old(|data|) == 0 ==> !ok && v == 0 && data == old(data)
      ensures old(|data|) > 0 ==>
        ok && |data| == old(|data|) - 1 &&
        multiset(data) + multiset{v} == old(multiset(data)) &&
        (forall y :: y in old(multiset(data)) ==> y <= v)
    {
      if |data| == 0 {
        return 0, false;
      }
      var m := MaxIndex();
      MaxIdxIsMax(data, m);
      v := RemoveAt(m);
      return v, true;
    }

    // Mirrors min_max_pq.go:Push (both unbounded and bounded eviction).
    method Push(value: int)
      requires Valid()
      modifies this
      ensures Valid()
      ensures (maxSize == -1 || old(|data|) < maxSize) ==>
        |data| == old(|data|) + 1 &&
        multiset(data) == old(multiset(data)) + multiset{value}
      ensures (maxSize > 0 && old(|data|) == maxSize) ==>
        |data| == maxSize &&
        (exists evicted ::
          multiset(data) + multiset{evicted} == old(multiset(data)) + multiset{value} &&
          (forall y :: y in old(multiset(data)) + multiset{value} ==> y <= evicted))
    {
      if maxSize > 0 && |data| == maxSize {
        var m := MaxIndex();
        MaxIdxIsMax(data, m);
        var maximum := data[m];
        if value >= maximum {
          assert multiset(data) + multiset{value} == old(multiset(data)) + multiset{value};
          return;
        }
        var evicted, _ := PopMax();
        assert evicted in old(multiset(data)) && maximum in old(multiset(data));
        assert evicted == maximum;
        data := data + [value];
        var last := |data| - 1;
        assert MMExcept(data, last);
        BubbleUp(last);
        // last is a leaf, so MMDown(data, last) is already IsMinMaxHeap(data)!
        forall d | last < d < |data| && IsAnc(last, d)
          ensures false
        {
        }
        assert multiset(data) + multiset{evicted} == old(multiset(data)) + multiset{value};
        return;
      }
      data := data + [value];
      var last := |data| - 1;
      assert MMExcept(data, last);
      BubbleUp(last);
      forall d | last < d < |data| && IsAnc(last, d)
        ensures false
      {
      }
    }

    // Mirrors min_max_pq.go:Clear.
    method Clear()
      requires Valid()
      modifies this
      ensures Valid() && data == []
    {
      data := [];
    }
  }
}
