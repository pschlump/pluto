module PlutoMultiset {
  const MaxInt: int := 9223372036854775807

  datatype State = State(counts: map<int, int>, order: seq<int>)
  datatype Change = Change(state: State, ok: bool)

  predicate NoDuplicates(xs: seq<int>) {
    forall i, j :: 0 <= i < j < |xs| ==> xs[i] != xs[j]
  }

  ghost predicate Valid(s: State) {
    NoDuplicates(s.order) &&
    (forall v :: v in s.counts <==> v in s.order) &&
    (forall v :: v in s.counts ==> s.counts[v] > 0)
  }

  function Total(order: seq<int>, counts: map<int, int>): int
    requires forall v :: v in order ==> v in counts && counts[v] > 0
    ensures Total(order, counts) >= |order|
    decreases order
  {
    if order == [] then 0 else counts[order[0]] + Total(order[1..], counts)
  }

  function ShiftDelete(xs: seq<int>, v: int): seq<int>
    requires NoDuplicates(xs)
    ensures v !in ShiftDelete(xs, v)
    ensures forall x :: x in ShiftDelete(xs, v) <==> x in xs && x != v
    ensures v !in xs ==> ShiftDelete(xs, v) == xs
    decreases xs
  {
    if xs == [] then [] else if xs[0] == v then xs[1..] else [xs[0]] + ShiftDelete(xs[1..], v)
  }

  lemma ShiftDeleteNoDuplicates(xs: seq<int>, v: int)
    requires NoDuplicates(xs)
    ensures NoDuplicates(ShiftDelete(xs, v))
    decreases xs
  {
    if xs != [] && xs[0] != v {
      ShiftDeleteNoDuplicates(xs[1..], v);
      var rest := ShiftDelete(xs[1..], v);
      forall i, j | 0 <= i < j < |[xs[0]] + rest|
        ensures ([xs[0]] + rest)[i] != ([xs[0]] + rest)[j]
      {
        if i == 0 {
          assert xs[0] !in rest;
        }
      }
    }
  }

  function Add(s: State, v: int, n: int): Change
    requires Valid(s)
    ensures Add(s, v, n).ok ==> Valid(Add(s, v, n).state)
    ensures !Add(s, v, n).ok ==> Add(s, v, n).state == s
    ensures n < 0 ==> !Add(s, v, n).ok
    ensures n > 0 && Total(s.order, s.counts) > MaxInt - n ==> !Add(s, v, n).ok
    ensures n == 0 ==> (Add(s, v, n).state == s && Add(s, v, n).ok)
    ensures Add(s, v, n).ok && n > 0 ==> (Add(s, v, n).state.counts[v] ==
      (if v in s.counts then s.counts[v] else 0) + n)
  {
    if n < 0 || (n > 0 && Total(s.order, s.counts) > MaxInt - n) then Change(s, false)
    else if n == 0 then Change(s, true)
    else if v in s.counts then
      Change(State(s.counts[v := s.counts[v] + n], s.order), true)
    else
      Change(State(s.counts[v := n], s.order + [v]), true)
  }

  function SetCount(s: State, v: int, n: int): Change
    requires Valid(s)
    ensures !SetCount(s, v, n).ok ==> SetCount(s, v, n).state == s
    ensures n < 0 ==> !SetCount(s, v, n).ok
    ensures SetCount(s, v, n).ok && n == 0 ==> v !in SetCount(s, v, n).state.counts
    ensures SetCount(s, v, n).ok && n > 0 ==> SetCount(s, v, n).state.counts[v] == n
  {
    var previous := if v in s.counts then s.counts[v] else 0;
    if n < 0 || (n > previous && Total(s.order, s.counts) > MaxInt - (n - previous)) then Change(s, false)
    else if n == 0 then Change(State(s.counts - {v}, ShiftDelete(s.order, v)), true)
    else if v in s.counts then Change(State(s.counts[v := n], s.order), true)
    else Change(State(s.counts[v := n], s.order + [v]), true)
  }

  function Remove(s: State, v: int, n: int): Change
    requires Valid(s)
    ensures n < 0 ==> !Remove(s, v, n).ok && Remove(s, v, n).state == s
    ensures n >= 0 && Remove(s, v, n).ok && v in s.counts && n >= s.counts[v] ==>
      v !in Remove(s, v, n).state.counts
  {
    if n < 0 then Change(s, false)
    else if v !in s.counts || n == 0 then Change(s, true)
    else if n >= s.counts[v] then SetCount(s, v, 0)
    else Change(State(s.counts[v := s.counts[v] - n], s.order), true)
  }

  lemma SetCountValid(s: State, v: int, n: int)
    requires Valid(s)
    ensures SetCount(s, v, n).ok ==> Valid(SetCount(s, v, n).state)
  {
    ShiftDeleteNoDuplicates(s.order, v);
  }

  lemma RemoveValid(s: State, v: int, n: int)
    requires Valid(s)
    ensures Remove(s, v, n).ok ==> Valid(Remove(s, v, n).state)
  {
    SetCountValid(s, v, 0);
  }

  function Clear(): State {
    State(map[], [])
  }

  lemma ClearValid()
    ensures Valid(Clear())
  {}

  lemma ExistingKeepsOrder(s: State, v: int, n: int)
    requires Valid(s) && v in s.counts
    requires n >= 0 && Total(s.order, s.counts) <= MaxInt - n
    ensures Add(s, v, n).state.order == s.order
  {}

  lemma NewAppends(s: State, v: int, n: int)
    requires Valid(s) && v !in s.counts && n > 0
    requires Total(s.order, s.counts) <= MaxInt - n
    ensures Add(s, v, n).state.order == s.order + [v]
  {}

  predicate Sorted(xs: seq<int>) {
    forall i, j :: 0 <= i < j < |xs| ==> xs[i] < xs[j]
  }

  ghost predicate TreeValid(s: State) {
    Valid(s) && Sorted(s.order)
  }

  function InRange(v: int, lo: int, includeLo: bool, hi: int, includeHi: bool): bool {
    (if includeLo then lo <= v else lo < v) &&
    (if includeHi then v <= hi else v < hi)
  }

  function Range(s: State, lo: int, includeLo: bool, hi: int, includeHi: bool): State
    requires TreeValid(s)
    ensures forall v :: v in Range(s, lo, includeLo, hi, includeHi).counts <==>
      v in s.counts && InRange(v, lo, includeLo, hi, includeHi)
    ensures forall v :: v in Range(s, lo, includeLo, hi, includeHi).counts ==>
      Range(s, lo, includeLo, hi, includeHi).counts[v] == s.counts[v]
  {
    var kept := FilterOrder(s.order, lo, includeLo, hi, includeHi);
    State(FilterCounts(s.counts, s.order, lo, includeLo, hi, includeHi), kept)
  }

  function FilterOrder(xs: seq<int>, lo: int, includeLo: bool, hi: int, includeHi: bool): seq<int>
    ensures forall v :: v in FilterOrder(xs, lo, includeLo, hi, includeHi) <==>
      v in xs && InRange(v, lo, includeLo, hi, includeHi)
    decreases xs
  {
    if xs == [] then [] else
      var rest := FilterOrder(xs[1..], lo, includeLo, hi, includeHi);
      if InRange(xs[0], lo, includeLo, hi, includeHi) then [xs[0]] + rest else rest
  }

  lemma FilterOrderStructure(xs: seq<int>, lo: int, includeLo: bool, hi: int, includeHi: bool)
    requires NoDuplicates(xs) && Sorted(xs)
    ensures NoDuplicates(FilterOrder(xs, lo, includeLo, hi, includeHi))
    ensures Sorted(FilterOrder(xs, lo, includeLo, hi, includeHi))
    decreases xs
  {
    if xs != [] {
      FilterOrderStructure(xs[1..], lo, includeLo, hi, includeHi);
      var rest := FilterOrder(xs[1..], lo, includeLo, hi, includeHi);
      if InRange(xs[0], lo, includeLo, hi, includeHi) {
        forall i, j | 0 <= i < j < |[xs[0]] + rest|
          ensures ([xs[0]] + rest)[i] < ([xs[0]] + rest)[j]
        {
          if i == 0 {
            var value := rest[j - 1];
            assert value in xs[1..];
            var q :| 1 <= q < |xs| && xs[q] == value;
            assert xs[0] < xs[q];
          }
        }
        forall i, j | 0 <= i < j < |[xs[0]] + rest|
          ensures ([xs[0]] + rest)[i] != ([xs[0]] + rest)[j]
        {}
      }
    }
  }

  lemma RangeValid(s: State, lo: int, includeLo: bool, hi: int, includeHi: bool)
    requires TreeValid(s)
    ensures TreeValid(Range(s, lo, includeLo, hi, includeHi))
  {
    FilterOrderStructure(s.order, lo, includeLo, hi, includeHi);
  }

  function FilterCounts(counts: map<int, int>, xs: seq<int>, lo: int, includeLo: bool, hi: int, includeHi: bool): map<int, int>
    requires forall v :: v in xs ==> v in counts
    ensures forall v :: v in FilterCounts(counts, xs, lo, includeLo, hi, includeHi) <==>
      v in xs && InRange(v, lo, includeLo, hi, includeHi)
    ensures forall v :: v in FilterCounts(counts, xs, lo, includeLo, hi, includeHi) ==>
      FilterCounts(counts, xs, lo, includeLo, hi, includeHi)[v] == counts[v]
    decreases xs
  {
    if xs == [] then map[] else
      var rest := FilterCounts(counts, xs[1..], lo, includeLo, hi, includeHi);
      if InRange(xs[0], lo, includeLo, hi, includeHi) then rest[xs[0] := counts[xs[0]]] else rest
  }

  datatype AVL = Leaf | Node(left: AVL, value: int, count: int, height: int, right: AVL)

  function Height(t: AVL): int {
    match t case Leaf => 0 case Node(_, _, _, h, _) => h
  }

  function Inorder(t: AVL): seq<int>
    decreases t
  {
    match t
    case Leaf => []
    case Node(l, v, _, _, r) => Inorder(l) + [v] + Inorder(r)
  }

  function RotateRight(t: AVL): AVL
    requires t.Node? && t.left.Node?
    ensures Inorder(RotateRight(t)) == Inorder(t)
  {
    var Node(Node(a, x, xc, _, b), y, yc, _, c) := t;
    Node(a, x, xc, if Height(a) >= Height(Node(b, y, yc, 0, c)) then Height(a) + 1 else Height(Node(b, y, yc, 0, c)) + 1, Node(b, y, yc, 0, c))
  }

  lemma RotationPreservesValues(t: AVL)
    requires t.Node? && t.left.Node?
    ensures Inorder(RotateRight(t)) == Inorder(t)
  {}
}
