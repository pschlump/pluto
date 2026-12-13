module RegexAST {
  datatype Regex =
    | RLit(byte: int)
    | RClass(ranges: seq<(int, int)>, negated: bool)
    | RAny
    | RCat(left: Regex, right: Regex)
    | RAlt(left: Regex, right: Regex)
    | RStar(kid: Regex)
    | RPlus(kid: Regex)
    | RQuest(kid: Regex)
    | REmpty
    | RBol
    | REol
    | RVoid

  predicate Byte(b: int) { 0 <= b < 256 }

  predicate InRanges(b: int, ranges: seq<(int, int)>)
    requires Byte(b)
  {
    exists i :: 0 <= i < |ranges| && ranges[i].0 <= b <= ranges[i].1
  }

  predicate InClass(r: Regex, b: int)
    requires r.RClass? && Byte(b)
  {
    InRanges(b, r.ranges) != r.negated
  }

  function Nullable(r: Regex, bol: bool): bool
    decreases r
  {
    match r
    case RLit(_) => false
    case RClass(_, _) => false
    case RAny => false
    case RCat(a, b) => Nullable(a, bol) && Nullable(b, bol)
    case RAlt(a, b) => Nullable(a, bol) || Nullable(b, bol)
    case RStar(_) => true
    case RPlus(a) => Nullable(a, bol)
    case RQuest(_) => true
    case REmpty => true
    case RBol => bol
    case REol => false
    case RVoid => false
  }

  // Endable means that the expression accepts the distinguished EOF symbol.
  function Endable(r: Regex, bol: bool): bool
    decreases r
  {
    match r
    case RLit(_) => false
    case RClass(_, _) => false
    case RAny => false
    case RCat(a, b) =>
      (Endable(a, bol) && Nullable(b, false)) ||
      (Nullable(a, bol) && Endable(b, bol))
    case RAlt(a, b) => Endable(a, bol) || Endable(b, bol)
    case RStar(a) => Endable(a, bol)
    case RPlus(a) => Endable(a, bol)
    case RQuest(a) => Endable(a, bol)
    case REmpty => false
    case RBol => false
    case REol => true
    case RVoid => false
  }

  function Derive(r: Regex, b: int, bol: bool): Regex
    requires Byte(b)
    decreases r
  {
    match r
    case RLit(a) => if a == b then REmpty else RVoid
    case RClass(_, _) => if InClass(r, b) then REmpty else RVoid
    case RAny => if b != 10 then REmpty else RVoid
    case RCat(a, c) =>
      if Nullable(a, bol) then
        RAlt(RCat(Derive(a, b, bol), c), Derive(c, b, bol))
      else RCat(Derive(a, b, bol), c)
    case RAlt(a, c) => RAlt(Derive(a, b, bol), Derive(c, b, bol))
    case RStar(a) => RCat(Derive(a, b, bol), RStar(a))
    case RPlus(a) => RCat(Derive(a, b, bol), RStar(a))
    case RQuest(a) => Derive(a, b, bol)
    case REmpty => RVoid
    case RBol => RVoid
    case REol => RVoid
    case RVoid => RVoid
  }

  function After(r: Regex, data: seq<int>, bol: bool): Regex
    requires forall b :: b in data ==> Byte(b)
    decreases data
  {
    if |data| == 0 then r
    else After(Derive(r, data[0], bol), data[1..], false)
  }

  function AcceptAfter(r: Regex, data: seq<int>, bol: bool, eof: bool): bool
    requires forall b :: b in data ==> Byte(b)
  {
    var rest := After(r, data, bol);
    Nullable(rest, false) || (eof && Endable(rest, false))
  }

  function AcceptCandidate(r: Regex, data: seq<int>, bol: bool, eof: bool, k: nat): bool
    requires forall b :: b in data ==> Byte(b)
    requires k <= |data|
  {
    AcceptAfter(r, data[..k], bol, eof && k == |data|)
  }

  function LongestFrom(r: Regex, data: seq<int>, bol: bool, eof: bool, candidate: int): int
    requires forall b :: b in data ==> Byte(b)
    requires -1 <= candidate <= |data|
    requires forall k :: candidate < k <= |data| ==> !AcceptCandidate(r, data, bol, eof, k)
    decreases candidate + 1
    ensures -1 <= LongestFrom(r, data, bol, eof, candidate) <= candidate
    ensures LongestFrom(r, data, bol, eof, candidate) >= 0 ==>
      AcceptCandidate(r, data, bol, eof, LongestFrom(r, data, bol, eof, candidate))
    ensures forall k :: LongestFrom(r, data, bol, eof, candidate) < k <= |data| ==>
      !AcceptCandidate(r, data, bol, eof, k)
  {
    if candidate >= 0 && AcceptCandidate(r, data, bol, eof, candidate) then candidate
    else if candidate < 0 then -1
    else LongestFrom(r, data, bol, eof, candidate - 1)
  }

  function Longest(r: Regex, data: seq<int>, bol: bool, eof: bool): int
    requires forall b :: b in data ==> Byte(b)
    ensures -1 <= Longest(r, data, bol, eof) <= |data|
    ensures Longest(r, data, bol, eof) >= 0 ==>
      AcceptCandidate(r, data, bol, eof, Longest(r, data, bol, eof))
    ensures forall k :: Longest(r, data, bol, eof) < k <= |data| ==>
      !AcceptCandidate(r, data, bol, eof, k)
  {
    LongestFrom(r, data, bol, eof, |data|)
  }

  lemma LiteralMatch(b: int, wrong: int)
    requires Byte(b) && Byte(wrong) && wrong != b
    ensures AcceptAfter(RLit(b), [b], true, false)
    ensures !AcceptAfter(RLit(b), [wrong], true, false)
    ensures !AcceptAfter(RLit(b), [], true, false)
  {
    assert After(RLit(b), [b], true) == REmpty;
    assert After(RLit(b), [wrong], true) == RVoid;
  }

  lemma DotExcludesNewline(b: int)
    requires Byte(b)
    ensures AcceptAfter(RAny, [b], true, false) == (b != 10)
  {
    assert After(RAny, [b], true) == if b != 10 then REmpty else RVoid;
  }

  lemma PlusIsOneThenStar(r: Regex, b: int, bol: bool)
    requires Byte(b)
    ensures Nullable(RPlus(r), bol) == Nullable(RCat(r, RStar(r)), bol)
    ensures Endable(RPlus(r), bol) == Endable(RCat(r, RStar(r)), bol)
  {}

  lemma QuestIsOptional(r: Regex, b: int, bol: bool)
    requires Byte(b)
    ensures Nullable(RQuest(r), bol) == Nullable(RAlt(REmpty, r), bol)
    ensures Endable(RQuest(r), bol) == Endable(RAlt(REmpty, r), bol)
  {}

  lemma ClassNeverEOF(ranges: seq<(int, int)>, negated: bool, bol: bool)
    ensures !Endable(RClass(ranges, negated), bol)
  {}

  lemma AfterConcat(r: Regex, left: seq<int>, right: seq<int>, bol: bool)
    requires forall b :: b in left + right ==> Byte(b)
    decreases left
    ensures After(r, left + right, bol) == After(After(r, left, bol), right, bol && |left| == 0)
  {
    if |left| > 0 {
      assert (left + right)[0] == left[0];
      assert (left + right)[1..] == left[1..] + right;
      assert After(r, left, bol) == After(Derive(r, left[0], bol), left[1..], false);
      assert After(r, left + right, bol) == After(Derive(r, left[0], bol), left[1..] + right, false);
      AfterConcat(Derive(r, left[0], bol), left[1..], right, false);
    } else {
      assert left + right == right;
      assert After(r, left, bol) == r;
    }
  }
}
