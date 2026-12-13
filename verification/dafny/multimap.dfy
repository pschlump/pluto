module PlutoMultiMap {
  const MaxAssociations: int := 9223372036854775807

  datatype Association = Association(key: int, value: int)
  datatype State = State(entries: seq<Association>, unique: bool)
  datatype Change = Change(state: State, ok: bool)

  predicate Valid(s: State) {
    !s.unique || UniquePairs(s.entries)
  }

  predicate UniquePairs(entries: seq<Association>)
    decreases entries
  {
    entries == [] || (!HasPair(entries[1..], entries[0]) && UniquePairs(entries[1..]))
  }

  function HasPair(entries: seq<Association>, probe: Association): bool
    decreases entries
  {
    entries != [] && (entries[0] == probe || HasPair(entries[1..], probe))
  }

  function Contains(s: State, key: int, value: int): bool {
    HasPair(s.entries, Association(key, value))
  }

  lemma HasPairAppend(entries: seq<Association>, probe: Association, x: Association)
    ensures HasPair(entries + [probe], x) == (x == probe || HasPair(entries, x))
    decreases entries
  {
    if entries == [] {
      assert HasPair(entries + [probe], x) == (x == probe || HasPair(entries, x));
    } else {
      HasPairAppend(entries[1..], probe, x);
      assert entries + [probe] == [entries[0]] + (entries[1..] + [probe]);
      assert HasPair(entries + [probe], x) == (x == probe || HasPair(entries, x));
    }
  }

  lemma AppendUnique(entries: seq<Association>, probe: Association)
    requires UniquePairs(entries) && !HasPair(entries, probe)
    ensures UniquePairs(entries + [probe])
    decreases entries
  {
    if entries != [] {
      AppendUnique(entries[1..], probe);
      HasPairAppend(entries[1..], probe, entries[0]);
      assert entries + [probe] == [entries[0]] + (entries[1..] + [probe]);
      assert !HasPair(entries[1..] + [probe], entries[0]);
      assert UniquePairs([entries[0]] + (entries[1..] + [probe]));
    }
  }

  lemma AppendValid(s: State, key: int, value: int)
    requires Valid(s)
    requires !s.unique || !Contains(s, key, value)
    ensures Valid(State(s.entries + [Association(key, value)], s.unique))
  {
    if s.unique {
      AppendUnique(s.entries, Association(key, value));
    }
  }

  lemma BatchStepValid(s: State, key: int, value: int)
    requires Valid(s)
    ensures Valid(if s.unique && Contains(s, key, value) then s
      else State(s.entries + [Association(key, value)], s.unique))
  {
    if !s.unique || !Contains(s, key, value) {
      AppendValid(s, key, value);
    }
  }

  function Put(s: State, key: int, value: int): Change
    requires Valid(s)
    ensures Put(s, key, value).ok ==> Valid(Put(s, key, value).state)
    ensures !Put(s, key, value).ok ==> Put(s, key, value).state == s
    ensures s.unique && Contains(s, key, value) ==>
      Put(s, key, value).state == s && Put(s, key, value).ok
  {
    if s.unique && Contains(s, key, value) then Change(s, true)
    else if |s.entries| == MaxAssociations then Change(s, false)
    else AppendValid(s, key, value); Change(State(s.entries + [Association(key, value)], s.unique), true)
  }

  function PutAll(s: State, key: int, values: seq<int>): Change
    requires Valid(s)
    ensures PutAll(s, key, values).ok ==> Valid(PutAll(s, key, values).state)
    ensures !PutAll(s, key, values).ok ==> PutAll(s, key, values).state == s
  {
    var next := AppendBatch(s, key, values);
    if |next.entries| > MaxAssociations then Change(s, false) else Change(next, true)
  }

  function AppendBatch(s: State, key: int, values: seq<int>): State
    requires Valid(s)
    ensures Valid(AppendBatch(s, key, values))
    ensures |AppendBatch(s, key, values).entries| >= |s.entries|
    decreases values
  {
    if values == [] then s else
      BatchStepValid(s, key, values[0]);
      var next := if s.unique && Contains(s, key, values[0]) then s
        else State(s.entries + [Association(key, values[0])], s.unique);
      AppendBatch(next, key, values[1..])
  }

  function RemoveFirst(entries: seq<Association>, key: int, value: int): seq<Association>
    ensures |RemoveFirst(entries, key, value)| <= |entries|
    ensures !(exists i :: 0 <= i < |entries| && entries[i].key == key && entries[i].value == value) ==>
      RemoveFirst(entries, key, value) == entries
    ensures forall probe :: HasPair(RemoveFirst(entries, key, value), probe) ==> HasPair(entries, probe)
    decreases entries
  {
    if entries == [] then [] else if entries[0].key == key && entries[0].value == value then entries[1..]
    else [entries[0]] + RemoveFirst(entries[1..], key, value)
  }

  function RemoveAll(entries: seq<Association>, key: int): seq<Association>
    ensures |RemoveAll(entries, key)| <= |entries|
    ensures !(exists i :: 0 <= i < |entries| && entries[i].key == key) ==> RemoveAll(entries, key) == entries
    ensures forall probe :: HasPair(RemoveAll(entries, key), probe) ==> HasPair(entries, probe)
    decreases entries
  {
    if entries == [] then [] else if entries[0].key == key then RemoveAll(entries[1..], key)
    else [entries[0]] + RemoveAll(entries[1..], key)
  }

  lemma RemoveFirstValid(entries: seq<Association>, unique: bool, key: int, value: int)
    requires Valid(State(entries, unique))
    ensures Valid(State(RemoveFirst(entries, key, value), unique))
    decreases entries
  {
    if unique && entries != [] && (entries[0].key != key || entries[0].value != value) {
      RemoveFirstValid(entries[1..], unique, key, value);
      assert !HasPair(entries[1..], entries[0]);
      assert !HasPair(RemoveFirst(entries[1..], key, value), entries[0]);
      assert UniquePairs([entries[0]] + RemoveFirst(entries[1..], key, value));
    }
  }

  lemma RemoveAllValid(entries: seq<Association>, unique: bool, key: int)
    requires Valid(State(entries, unique))
    ensures Valid(State(RemoveAll(entries, key), unique))
    decreases entries
  {
    if unique && entries != [] {
      RemoveAllValid(entries[1..], unique, key);
      if entries[0].key != key {
        assert !HasPair(entries[1..], entries[0]);
        assert !HasPair(RemoveAll(entries[1..], key), entries[0]);
        assert UniquePairs([entries[0]] + RemoveAll(entries[1..], key));
      }
    }
  }

  function Remove(s: State, key: int, value: int): State
    requires Valid(s)
    ensures Valid(Remove(s, key, value))
  {
    RemoveFirstValid(s.entries, s.unique, key, value);
    State(RemoveFirst(s.entries, key, value), s.unique)
  }

  function RemoveKey(s: State, key: int): State
    requires Valid(s)
    ensures Valid(RemoveKey(s, key))
  {
    RemoveAllValid(s.entries, s.unique, key);
    State(RemoveAll(s.entries, key), s.unique)
  }

  function Replace(s: State, key: int, values: seq<int>): Change
    requires Valid(s)
    ensures Replace(s, key, values).ok ==> Valid(Replace(s, key, values).state)
    ensures !Replace(s, key, values).ok ==> Replace(s, key, values).state == s
  {
    var base := RemoveKey(s, key);
    var next := AppendBatch(base, key, values);
    if |next.entries| > MaxAssociations then Change(s, false) else Change(next, true)
  }

  function ValuesFor(entries: seq<Association>, key: int): seq<int>
    decreases entries
  {
    if entries == [] then [] else
      (if entries[0].key == key then [entries[0].value] else []) + ValuesFor(entries[1..], key)
  }

  function Clear(unique: bool): State
    ensures Valid(Clear(unique))
  {
    State([], unique)
  }

  lemma NonEmptyCollections(entries: seq<Association>, key: int)
    requires exists i :: 0 <= i < |entries| && entries[i].key == key
    ensures ValuesFor(entries, key) != []
    decreases entries
  {}

  lemma OverflowIsAtomic(s: State, key: int, values: seq<int>)
    requires Valid(s)
    requires |AppendBatch(s, key, values).entries| > MaxAssociations
    ensures PutAll(s, key, values).state == s && !PutAll(s, key, values).ok
  {}
}
