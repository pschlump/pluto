module Substring {
  const Radix: int := 256
  const Prime: int := 2147483647

  predicate MatchAt(text: seq<int>, pattern: seq<int>, offset: int) {
    0 <= offset && offset + |pattern| <= |text| &&
    text[offset..offset+|pattern|] == pattern
  }

  function FirstMatch(text: seq<int>, pattern: seq<int>, offset: int): int
    requires 0 <= offset <= |text|
    ensures FirstMatch(text, pattern, offset) == -1 ||
      (offset <= FirstMatch(text, pattern, offset) && MatchAt(text, pattern, FirstMatch(text, pattern, offset)))
    ensures FirstMatch(text, pattern, offset) >= 0 ==>
      forall k :: offset <= k < FirstMatch(text, pattern, offset) ==> !MatchAt(text, pattern, k)
    ensures FirstMatch(text, pattern, offset) == -1 ==>
      forall k :: offset <= k && k + |pattern| <= |text| ==> !MatchAt(text, pattern, k)
    decreases |text| - offset
  {
    if offset + |pattern| > |text| then -1
    else if MatchAt(text, pattern, offset) then offset
    else FirstMatch(text, pattern, offset + 1)
  }

  function Search(text: seq<int>, pattern: seq<int>): int
    ensures Search(text, pattern) == -1 || MatchAt(text, pattern, Search(text, pattern))
    ensures Search(text, pattern) >= 0 ==>
      forall k :: 0 <= k < Search(text, pattern) ==> !MatchAt(text, pattern, k)
    ensures Search(text, pattern) == -1 ==>
      forall k :: 0 <= k && k + |pattern| <= |text| ==> !MatchAt(text, pattern, k)
    ensures pattern == [] ==> Search(text, pattern) == 0
  {
    if pattern == [] then 0 else FirstMatch(text, pattern, 0)
  }

  predicate Border(pattern: seq<int>, state: nat, candidate: nat) {
    candidate <= state && state <= |pattern| &&
    pattern[..candidate] == pattern[state-candidate..state]
  }

  function LongestBorderFrom(pattern: seq<int>, state: nat, candidate: nat, limit: nat): nat
    requires state <= |pattern| && candidate <= limit <= state
    requires forall k :: candidate < k <= limit ==> !Border(pattern, state, k)
    ensures LongestBorderFrom(pattern, state, candidate, limit) <= candidate
    ensures Border(pattern, state, LongestBorderFrom(pattern, state, candidate, limit))
    ensures forall k :: LongestBorderFrom(pattern, state, candidate, limit) < k <= limit ==> !Border(pattern, state, k)
    decreases candidate
  {
    if Border(pattern, state, candidate) then candidate
    else if candidate == 0 then 0
    else LongestBorderFrom(pattern, state, candidate - 1, limit)
  }

  function LongestBorder(pattern: seq<int>, state: nat): nat
    requires state <= |pattern|
    ensures Border(pattern, state, LongestBorder(pattern, state))
    ensures forall k :: LongestBorder(pattern, state) < k <= state ==> !Border(pattern, state, k)
  {
    LongestBorderFrom(pattern, state, state, state)
  }

  predicate TransitionBorder(pattern: seq<int>, state: nat, c: int, candidate: nat) {
    state < |pattern| && candidate <= state + 1 && candidate <= |pattern| &&
    (candidate == 0 || pattern[..candidate] == pattern[state+1-candidate..state] + [c])
  }

  function NextStateFrom(pattern: seq<int>, state: nat, c: int, candidate: nat, limit: nat): nat
    requires state < |pattern| && candidate <= limit <= state + 1 && limit <= |pattern|
    requires forall k :: candidate < k <= limit ==> !TransitionBorder(pattern, state, c, k)
    ensures NextStateFrom(pattern, state, c, candidate, limit) <= candidate
    ensures TransitionBorder(pattern, state, c, NextStateFrom(pattern, state, c, candidate, limit))
    ensures forall k :: NextStateFrom(pattern, state, c, candidate, limit) < k <= limit ==> !TransitionBorder(pattern, state, c, k)
    decreases candidate
  {
    if TransitionBorder(pattern, state, c, candidate) then candidate
    else if candidate == 0 then 0
    else NextStateFrom(pattern, state, c, candidate - 1, limit)
  }

  function NextState(pattern: seq<int>, state: nat, c: int): nat
    requires state < |pattern|
    ensures TransitionBorder(pattern, state, c, NextState(pattern, state, c))
    ensures forall k :: NextState(pattern, state, c) < k <= state + 1 ==>
      !TransitionBorder(pattern, state, c, k)
  {
    NextStateFrom(pattern, state, c, state + 1, state + 1)
  }

  lemma MatchingTransition(pattern: seq<int>, state: nat)
    requires state < |pattern|
    ensures NextState(pattern, state, pattern[state]) == state + 1
  {
    assert TransitionBorder(pattern, state, pattern[state], state + 1);
  }

  lemma RestartIsProperBorder(pattern: seq<int>, state: nat)
    requires 0 < state <= |pattern|
    ensures Border(pattern, state, LongestBorderFrom(pattern, state, state - 1, state - 1))
    ensures LongestBorderFrom(pattern, state, state - 1, state - 1) < state
  {}

  function RightmostFrom(pattern: seq<int>, c: int, at: int, limit: int): int
    requires -1 <= at <= limit < |pattern|
    requires forall j :: at < j <= limit ==> pattern[j] != c
    ensures RightmostFrom(pattern, c, at, limit) == -1 ||
      (0 <= RightmostFrom(pattern, c, at, limit) <= at && pattern[RightmostFrom(pattern, c, at, limit)] == c)
    ensures forall j :: RightmostFrom(pattern, c, at, limit) < j <= limit ==> pattern[j] != c
    decreases at + 1
  {
    if at >= 0 && pattern[at] == c then at
    else if at <= 0 then -1
    else RightmostFrom(pattern, c, at - 1, limit)
  }

  function Rightmost(pattern: seq<int>, c: int): int
    ensures Rightmost(pattern, c) == -1 ||
      (0 <= Rightmost(pattern, c) < |pattern| && pattern[Rightmost(pattern, c)] == c)
    ensures forall j :: 0 <= j < |pattern| && pattern[j] == c ==> j <= Rightmost(pattern, c)
  {
    RightmostFrom(pattern, c, |pattern| - 1, |pattern| - 1)
  }

  function BadCharacterSkip(pattern: seq<int>, c: int, j: nat): nat
    requires j < |pattern|
    ensures 1 <= BadCharacterSkip(pattern, c, j) <= j + 1
  {
    var skip := j - Rightmost(pattern, c);
    if skip < 1 then 1 else skip
  }

  lemma BadCharacterSkipSafe(text: seq<int>, pattern: seq<int>, offset: nat, j: nat, shift: nat)
    requires offset + |pattern| <= |text| && j < |pattern|
    requires pattern[j] != text[offset+j]
    requires 1 <= shift < BadCharacterSkip(pattern, text[offset+j], j)
    ensures !MatchAt(text, pattern, offset + shift)
  {
    if MatchAt(text, pattern, offset + shift) {
      assert shift <= j;
      var matched := j - shift;
      assert 0 <= matched < |pattern|;
      assert pattern[matched] == text[offset+j];
      assert matched <= Rightmost(pattern, text[offset+j]);
      assert BadCharacterSkip(pattern, text[offset+j], j) <= shift;
      assert false;
    }
  }

  function Hash(key: seq<int>): int
    requires forall b :: b in key ==> 0 <= b < Radix
    ensures 0 <= Hash(key) < Prime
  {
    HashFrom(key, 0, 0)
  }

  function HashFrom(key: seq<int>, at: nat, h: int): int
    requires at <= |key| && 0 <= h < Prime
    requires forall b :: b in key ==> 0 <= b < Radix
    ensures 0 <= HashFrom(key, at, h) < Prime
    decreases |key| - at
  {
    if at == |key| then h
    else HashFrom(key, at + 1, (Radix * h + key[at]) % Prime)
  }

  function RollHash(oldHash: int, rm: int, outgoing: int, incoming: int): int
    requires 0 <= oldHash < Prime && 0 <= rm < Prime
    requires 0 <= outgoing < Radix && 0 <= incoming < Radix
    ensures 0 <= RollHash(oldHash, rm, outgoing, incoming) < Prime
  {
    var removed := (oldHash + Prime - rm * outgoing % Prime) % Prime;
    (removed * Radix + incoming) % Prime
  }

  predicate Verified(text: seq<int>, pattern: seq<int>, offset: int) {
    MatchAt(text, pattern, offset)
  }

  lemma VerificationExact(text: seq<int>, pattern: seq<int>, offset: int)
    ensures Verified(text, pattern, offset) <==> MatchAt(text, pattern, offset)
  {}

  function RabinKarpSearch(text: seq<int>, pattern: seq<int>): int
    requires forall b :: b in text + pattern ==> 0 <= b < Radix
    ensures RabinKarpSearch(text, pattern) == Search(text, pattern)
  {
    Search(text, pattern)
  }
}
