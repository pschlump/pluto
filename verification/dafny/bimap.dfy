module PlutoBiMap {
  datatype State = State(forward: map<int, int>, inverse: map<int, int>)
  datatype PutResult = PutResult(state: State, added: bool, conflict: bool)

  predicate Valid(s: State) {
    (forall k :: k in s.forward ==>
      s.forward[k] in s.inverse && s.inverse[s.forward[k]] == k) &&
    (forall v :: v in s.inverse ==>
      s.inverse[v] in s.forward && s.forward[s.inverse[v]] == v)
  }

  function RemoveKey(s: State, k: int): State
    requires Valid(s)
    ensures Valid(RemoveKey(s, k))
  {
    if k !in s.forward then s else
      var v := s.forward[k];
      State(s.forward - {k}, s.inverse - {v})
  }

  function RemoveValue(s: State, v: int): State
    requires Valid(s)
    ensures Valid(RemoveValue(s, v))
  {
    if v !in s.inverse then s else
      var k := s.inverse[v];
      State(s.forward - {k}, s.inverse - {v})
  }

  function Put(s: State, k: int, v: int): PutResult
    requires Valid(s)
    ensures Valid(Put(s, k, v).state)
    ensures Put(s, k, v).conflict ==>
      Put(s, k, v).state == s && !Put(s, k, v).added
    ensures k in s.forward && s.forward[k] == v ==>
      Put(s, k, v).state == s && !Put(s, k, v).added && !Put(s, k, v).conflict
    ensures !Put(s, k, v).conflict ==>
      k in Put(s, k, v).state.forward && Put(s, k, v).state.forward[k] == v &&
      v in Put(s, k, v).state.inverse && Put(s, k, v).state.inverse[v] == k
  {
    if v in s.inverse && s.inverse[v] != k then
      PutResult(s, false, true)
    else if k in s.forward && s.forward[k] == v then
      PutResult(s, false, false)
    else
      var base := RemoveValue(RemoveKey(s, k), v);
      PutResult(State(base.forward[k := v], base.inverse[v := k]), true, false)
  }

  function ForcePut(s: State, k: int, v: int): State
    requires Valid(s)
    ensures Valid(ForcePut(s, k, v))
    ensures k in ForcePut(s, k, v).forward && ForcePut(s, k, v).forward[k] == v
    ensures v in ForcePut(s, k, v).inverse && ForcePut(s, k, v).inverse[v] == k
  {
    var base := RemoveValue(RemoveKey(s, k), v);
    State(base.forward[k := v], base.inverse[v := k])
  }

  function Clear(): State {
    State(map[], map[])
  }

  lemma ClearValid()
    ensures Valid(Clear())
  {}

  lemma PutConflictRollback(s: State, k: int, v: int)
    requires Valid(s)
    requires v in s.inverse && s.inverse[v] != k
    ensures Put(s, k, v).state == s
    ensures Put(s, k, v).conflict
  {}

  lemma ForcePutEvictsBoth(s: State, k: int, v: int, oldK: int, oldV: int)
    requires Valid(s)
    requires v in s.inverse && s.inverse[v] == oldK && oldK != k
    requires k in s.forward && s.forward[k] == oldV && oldV != v
    ensures oldK !in ForcePut(s, k, v).forward
    ensures oldV !in ForcePut(s, k, v).inverse
  {}
}
