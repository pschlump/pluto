// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 0 Dafny model for pluto/shell_sort (shell_sort/shell_sort.go):
// exact 3h+1 gap schedule and hoisted-value gapped insertion sort,
// verified for sortedness, permutation preservation, bounds safety,
// and total termination.

include "../specs/common.dfy"

module ShellSortModel {
  import opened PlutoSpecs

  // Partial h-sortedness up to index `limit`: every stride-h pair ending
  // strictly before `limit` is ordered.
  ghost predicate HSortedPrefix(s: seq<int>, h: int, limit: int)
    requires h >= 1 && 0 <= limit <= |s|
  {
    forall k :: h <= k < limit ==> s[k - h] <= s[k]
  }

  // While shifting hole `j` left by `h` inside pass `i`:
  //  - every stride-h pair strictly before `i+1` that does NOT touch `j`
  //    is ordered;
  //  - if both `j - h` and `j + h` are in range, s[j - h] <= s[j + h]
  //    (bridge across the hole);
  //  - if `j + h <= i`, `v < s[j + h]` (the element just shifted right is > v).
  ghost predicate ShiftInvariant(s: seq<int>, h: int, i: int, j: int, v: int)
    requires h >= 1 && h <= i < |s|
    requires 0 <= j <= i
  {
    (forall k :: h <= k <= i && k != j && k != j + h ==> s[k - h] <= s[k]) &&
    (j >= h && j + h <= i ==> s[j - h] <= s[j + h]) &&
    (j + h <= i ==> v < s[j + h])
  }

  // Inductive characterization of the 3h+1 gap sequence: 1, 4, 13, 40, ...
  // Guarantees that descending via h := h / 3 hits h == 1 exactly before 0
  // (never h == 2).
  ghost predicate IsGap(h: int)
    decreases h
  {
    h == 1 || (h >= 4 && h % 3 == 1 && IsGap(h / 3))
  }

  lemma ShiftMultisetStep(s: seq<int>, j: int, prev: int, v: int)
    requires 0 <= prev < j < |s|
    ensures multiset(s[j := s[prev]][prev := v]) == multiset(s[j := v])
  {
    var a := s[j := v];
    var b := s[j := s[prev]][prev := v];
    assert a[j] == v && a[prev] == s[prev];
    assert b[j] == s[prev] && b[prev] == v;
    assert b == a[j := a[prev]][prev := a[j]];
    SwapPreservesMultiset(a, j, prev);
  }

  // Single gapped insertion pass for gap h.
  //
  // The split attribute is load-bearing for reproducibility, not for the
  // theorem.  Verified as one program point per assertion, this method was
  // the one fragile obligation in the suite: its Z3 time swung from 4s to
  // 26s between otherwise identical runs, and it exceeded the 30s default
  // limit on a host that was merely busy with unrelated processes (observed
  // 2026-12-07).  With the finer split every piece is trivial (about 1s for
  // the whole file, stable across runs).  Same requires, ensures, invariants
  // and body; only the verification-condition granularity changes.
  method {:vcs_split_on_every_assert} HSortPass(data: array<int>, h: int)
    requires 1 <= h < data.Length
    modifies data
    ensures HSortedInt(data[..], h)
    ensures multiset(data[..]) == old(multiset(data[..]))
  {
    var n := data.Length;
    var i := h;
    while i < n
      invariant h <= i <= n
      invariant multiset(data[..]) == old(multiset(data[..]))
      invariant HSortedPrefix(data[..], h, i)
      decreases n - i
    {
      var v := data[i];
      var j := i;
      ghost var baseMultiset := multiset(data[..]);

      while j >= h && data[j - h] > v
        invariant 0 <= j <= i
        invariant multiset(data[..][j := v]) == baseMultiset
        invariant ShiftInvariant(data[..], h, i, j, v)
        decreases j
      {
        ghost var prevSeq := data[..];
        data[j] := data[j - h];
        ShiftMultisetStep(prevSeq, j, j - h, v);
        j := j - h;
      }

      data[j] := v;
      assert multiset(data[..]) == baseMultiset;
      assert HSortedPrefix(data[..], h, i + 1);
      i := i + 1;
    }
  }

  // Mirrors pluto/shell_sort.shell[int](data, cmp.Compare[int]).
  method ShellSort(data: array<int>)
    modifies data
    ensures SortedInt(data[..])
    ensures multiset(data[..]) == old(multiset(data[..]))
  {
    var n := data.Length;
    if n <= 1 {
      return;
    }

    var h := 1;
    while h < n / 3
      invariant IsGap(h)
      invariant h < n
      decreases n - h
    {
      var next := 3 * h + 1;
      assert next / 3 == h;
      assert next % 3 == 1 && next >= 4;
      h := next;
    }

    while h >= 1
      invariant h == 0 || (IsGap(h) && h < n)
      invariant multiset(data[..]) == old(multiset(data[..]))
      invariant h == 0 ==> HSortedInt(data[..], 1)
      decreases h
    {
      HSortPass(data, h);
      if h == 1 {
        assert h / 3 == 0;
      } else {
        assert IsGap(h / 3) && h / 3 < n;
      }
      h := h / 3;
    }

    OneSortedImpliesSorted(data[..]);
  }
}
