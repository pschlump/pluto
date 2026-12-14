module PlutoLinkedHashMap {
  datatype State = State(keys: seq<int>, values: map<int, int>)

  predicate NoDuplicates(xs: seq<int>) {
    forall i, j :: 0 <= i < j < |xs| ==> xs[i] != xs[j]
  }

  ghost predicate Valid(s: State) {
    NoDuplicates(s.keys) &&
    (forall k :: k in s.values <==> k in s.keys)
  }

  function ShiftDelete(xs: seq<int>, k: int): seq<int>
    requires NoDuplicates(xs)
    ensures k !in ShiftDelete(xs, k)
    ensures forall x :: x in ShiftDelete(xs, k) <==> x in xs && x != k
    ensures |ShiftDelete(xs, k)| <= |xs|
    ensures k !in xs ==> ShiftDelete(xs, k) == xs
    decreases xs
  {
    if xs == [] then [] else if xs[0] == k then xs[1..] else [xs[0]] + ShiftDelete(xs[1..], k)
  }

  lemma ShiftDeleteNoDuplicates(xs: seq<int>, k: int)
    requires NoDuplicates(xs)
    ensures NoDuplicates(ShiftDelete(xs, k))
    decreases xs
  {
    if xs != [] && xs[0] != k {
      ShiftDeleteNoDuplicates(xs[1..], k);
      var rest := ShiftDelete(xs[1..], k);
      forall i, j | 0 <= i < j < |[xs[0]] + rest|
        ensures ([xs[0]] + rest)[i] != ([xs[0]] + rest)[j]
      {
        if i == 0 {
          assert xs[0] !in rest;
        }
      }
    }
  }

  function Put(s: State, k: int, v: int): State
    requires Valid(s)
    ensures Valid(Put(s, k, v))
    ensures Put(s, k, v).values[k] == v
    ensures k in s.values ==> Put(s, k, v).keys == s.keys
    ensures k !in s.values ==> Put(s, k, v).keys == s.keys + [k]
  {
    if k in s.values then State(s.keys, s.values[k := v]) else State(s.keys + [k], s.values[k := v])
  }

  function Delete(s: State, k: int): State
    requires Valid(s)
    ensures k !in Delete(s, k).values
    ensures Delete(s, k).keys == ShiftDelete(s.keys, k)
    ensures k !in s.values ==> Delete(s, k) == s
  {
    if k !in s.values then s else State(ShiftDelete(s.keys, k), s.values - {k})
  }

  lemma DeleteValid(s: State, k: int)
    requires Valid(s)
    ensures Valid(Delete(s, k))
  {
    ShiftDeleteNoDuplicates(s.keys, k);
  }

  function Clear(): State {
    State([], map[])
  }

  lemma ClearValid()
    ensures Valid(Clear())
  {}

  predicate OrderBefore(xs: seq<int>, x: int, y: int) {
    exists i, j :: 0 <= i < j < |xs| && xs[i] == x && xs[j] == y
  }

  lemma FirstInsertionOrder(s: State, k: int, v: int, x: int)
    requires Valid(s)
    requires k !in s.values && x in s.values
    ensures OrderBefore(Put(s, k, v).keys, x, k)
  {
    var i :| 0 <= i < |s.keys| && s.keys[i] == x;
    assert Put(s, k, v).keys[i] == x;
    assert Put(s, k, v).keys[|s.keys|] == k;
  }
}
