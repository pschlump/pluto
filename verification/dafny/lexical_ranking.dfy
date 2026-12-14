module LexicalRanking {
  function MatchAt(text: seq<int>, pattern: seq<int>, offset: int): bool
    requires 0 <= offset && offset + |pattern| <= |text|
  {
    text[offset .. offset + |pattern|] == pattern
  }

  function FindFrom(text: seq<int>, pattern: seq<int>, start: int): (result: int)
    requires 0 <= start <= |text|
    ensures result == -1 || (start <= result && result + |pattern| <= |text| && MatchAt(text, pattern, result))
    ensures result != -1 ==> forall i :: start <= i < result && i + |pattern| <= |text| ==> !MatchAt(text, pattern, i)
    ensures result == -1 ==> forall i :: start <= i && i + |pattern| <= |text| ==> !MatchAt(text, pattern, i)
    decreases |text| - start
  {
    if start + |pattern| > |text| then -1
    else if MatchAt(text, pattern, start) then start
    else FindFrom(text, pattern, start + 1)
  }

  function Min(a: int, b: int): int { if a <= b then a else b }

  function Edit(a: seq<int>, b: seq<int>): int
    ensures Edit(a, b) >= 0
    decreases |a| + |b|
  {
    if |a| == 0 then |b|
    else if |b| == 0 then |a|
    else if a[0] == b[0] then Edit(a[1..], b[1..])
    else 1 + Min(Min(Edit(a[1..], b), Edit(a, b[1..])), Edit(a[1..], b[1..]))
  }

  lemma EditIdentical(a: seq<int>)
    ensures Edit(a, a) == 0
  {
    if |a| > 0 {
      EditIdentical(a[1..]);
    }
  }

  function Contribution(k: int, rank: int, weight: int): real
    requires k >= 0 && rank >= 0 && weight >= 0
    ensures Contribution(k, rank, weight) >= 0.0
  {
    (weight as real) / ((k + rank + 1) as real)
  }

  lemma LaterRankNotBetter(k: int, rank: int, weight: int)
    requires k >= 0 && rank >= 0 && weight >= 0
    ensures Contribution(k, rank + 1, weight) <= Contribution(k, rank, weight)
  {
  }

  predicate Better(scoreA: real, firstA: int, scoreB: real, firstB: int)
  {
    scoreA > scoreB || (scoreA == scoreB && firstA < firstB)
  }

  lemma BetterTransitive(a: real, af: int, b: real, bf: int, c: real, cf: int)
    requires Better(a, af, b, bf) && Better(b, bf, c, cf)
    ensures Better(a, af, c, cf)
  {
  }

  method CheckModel()
  {
    EditIdentical([0, 1, 0]);
    LaterRankNotBetter(60, 0, 1);
    BetterTransitive(3.0, 0, 2.0, 0, 2.0, 1);
    assert Edit([0, 1], [1, 1]) == 1;
  }
}
