include "regex_ast.dfy"

module RegexParser {
  import opened RegexAST

  datatype PResult = POk(node: Regex, pos: nat) | PErr(at: nat)

  predicate Valid(r: Regex)
    decreases r
  {
    match r
    case RLit(b) => Byte(b)
    case RClass(rs, _) => forall x :: x in rs ==> 0 <= x.0 <= x.1 < 256
    case RAny => true
    case RCat(a, b) => Valid(a) && Valid(b)
    case RAlt(a, b) => Valid(a) && Valid(b)
    case RStar(a) => Valid(a)
    case RPlus(a) => Valid(a)
    case RQuest(a) => Valid(a)
    case REmpty => true
    case RBol => true
    case REol => true
    case RVoid => true
  }

  function Escape(src: seq<int>, pos: nat): PResult
    requires forall b :: b in src ==> Byte(b)
    requires pos <= |src|
    ensures Escape(src, pos).PErr? ==> Escape(src, pos).at <= |src|
    ensures Escape(src, pos).POk? ==> Escape(src, pos).pos <= |src| && Valid(Escape(src, pos).node)
  {
    if pos >= |src| then PErr(pos)
    else POk(RLit(if src[pos] == 110 then 10 else
                  if src[pos] == 116 then 9 else
                  if src[pos] == 114 then 13 else
                  if src[pos] == 48 then 0 else src[pos]), pos + 1)
  }

  function ClassByte(src: seq<int>, pos: nat): PResult
    requires forall b :: b in src ==> Byte(b)
    requires pos < |src|
    ensures ClassByte(src, pos).POk? ==> pos < ClassByte(src, pos).pos <= |src| && Valid(ClassByte(src, pos).node)
    ensures ClassByte(src, pos).PErr? ==> ClassByte(src, pos).at <= |src|
    decreases |src| - pos
  {
    if src[pos] == 92 then Escape(src, pos + 1)
    else POk(RLit(src[pos]), pos + 1)
  }

  function ClassItems(src: seq<int>, pos: nat, negated: bool,
                      ranges: seq<(int, int)>, first: bool): PResult
    requires forall b :: b in src ==> Byte(b)
    requires pos <= |src|
    requires forall x :: x in ranges ==> 0 <= x.0 <= x.1 < 256
    decreases |src| - pos
    ensures ClassItems(src, pos, negated, ranges, first).POk? ==>
      pos < ClassItems(src, pos, negated, ranges, first).pos <= |src| &&
      Valid(ClassItems(src, pos, negated, ranges, first).node)
    ensures ClassItems(src, pos, negated, ranges, first).PErr? ==>
      ClassItems(src, pos, negated, ranges, first).at <= |src|
  {
    if pos >= |src| then PErr(pos)
    else if src[pos] == 93 && !first then
      if |ranges| == 0 then PErr(pos + 1)
      else POk(RClass(ranges, negated), pos + 1)
    else
      var lo := ClassByte(src, pos);
      match lo
      case PErr(_) => lo
      case POk(ln, afterLo) =>
        if afterLo < |src| && src[afterLo] == 45 && afterLo + 1 < |src| && src[afterLo + 1] != 93 then
          var hi := ClassByte(src, afterLo + 1);
          match hi
          case PErr(_) => hi
          case POk(hn, afterHi) =>
            if hn.byte < ln.byte then PErr(afterHi)
            else ClassItems(src, afterHi, negated, ranges + [(ln.byte, hn.byte)], false)
        else ClassItems(src, afterLo, negated, ranges + [(ln.byte, ln.byte)], false)
  }

  function ParseAtom(src: seq<int>, pos: nat): PResult
    requires forall b :: b in src ==> Byte(b)
    requires pos < |src|
    decreases |src| - pos, 0
    ensures ParseAtom(src, pos).POk? ==> (pos < ParseAtom(src, pos).pos <= |src| &&
      Valid(ParseAtom(src, pos).node))
    ensures ParseAtom(src, pos).PErr? ==> ParseAtom(src, pos).at <= |src|
  {
    if src[pos] == 40 then
      var inside := ParseAlt(src, pos + 1);
      match inside
      case PErr(_) => inside
      case POk(n, next) =>
        if next >= |src| || src[next] != 41 then PErr(next)
        else POk(n, next + 1)
    else if src[pos] == 41 || src[pos] == 42 || src[pos] == 43 || src[pos] == 63 || src[pos] == 124 ||
            src[pos] == 32 || src[pos] == 9 || src[pos] == 13 || src[pos] == 10 then PErr(pos)
    else if src[pos] == 46 then POk(RAny, pos + 1)
    else if src[pos] == 91 then
      if pos + 1 < |src| && src[pos + 1] == 94 then ClassItems(src, pos + 2, true, [], true)
      else ClassItems(src, pos + 1, false, [], true)
    else if src[pos] == 92 then
      var escaped := Escape(src, pos + 1);
      match escaped
      case PErr(_) => escaped
      case POk(n, next) => POk(n, next)
    else POk(RLit(src[pos]), pos + 1)
  }

  function ParsePostfix(src: seq<int>, pos: nat): PResult
    requires forall b :: b in src ==> Byte(b)
    requires pos < |src|
    decreases |src| - pos, 1
    ensures ParsePostfix(src, pos).POk? ==> (pos < ParsePostfix(src, pos).pos <= |src| &&
      Valid(ParsePostfix(src, pos).node))
    ensures ParsePostfix(src, pos).PErr? ==> ParsePostfix(src, pos).at <= |src|
  {
    var atom := ParseAtom(src, pos);
    match atom
    case PErr(_) => atom
    case POk(n, next) => Postfixes(src, n, next)
  }

  function Postfixes(src: seq<int>, n: Regex, pos: nat): PResult
    requires forall b :: b in src ==> Byte(b)
    requires pos <= |src| && Valid(n)
    decreases |src| - pos
    ensures Postfixes(src, n, pos).POk? ==> (pos <= Postfixes(src, n, pos).pos <= |src| &&
      Valid(Postfixes(src, n, pos).node))
    ensures Postfixes(src, n, pos).PErr? ==> Postfixes(src, n, pos).at <= |src|
  {
    if pos < |src| && src[pos] == 42 then Postfixes(src, RStar(n), pos + 1)
    else if pos < |src| && src[pos] == 43 then Postfixes(src, RPlus(n), pos + 1)
    else if pos < |src| && src[pos] == 63 then Postfixes(src, RQuest(n), pos + 1)
    else POk(n, pos)
  }

  function ParseCat(src: seq<int>, pos: nat): PResult
    requires forall b :: b in src ==> Byte(b)
    requires pos <= |src|
    decreases |src| - pos, 2
    ensures ParseCat(src, pos).POk? ==> (pos < ParseCat(src, pos).pos <= |src| &&
      Valid(ParseCat(src, pos).node))
    ensures ParseCat(src, pos).PErr? ==> ParseCat(src, pos).at <= |src|
  {
    if pos >= |src| || src[pos] == 124 || src[pos] == 41 then PErr(pos)
    else
      var first := ParsePostfix(src, pos);
      match first
      case PErr(_) => first
      case POk(n, next) => MoreCat(src, n, next)
  }

  function MoreCat(src: seq<int>, left: Regex, pos: nat): PResult
    requires forall b :: b in src ==> Byte(b)
    requires pos <= |src| && Valid(left)
    decreases |src| - pos, 3
    ensures MoreCat(src, left, pos).POk? ==> (pos <= MoreCat(src, left, pos).pos <= |src| &&
      Valid(MoreCat(src, left, pos).node))
    ensures MoreCat(src, left, pos).PErr? ==> MoreCat(src, left, pos).at <= |src|
  {
    if pos >= |src| || src[pos] == 124 || src[pos] == 41 then POk(left, pos)
    else
      var right := ParsePostfix(src, pos);
      match right
      case PErr(_) => right
      case POk(n, next) => MoreCat(src, RCat(left, n), next)
  }

  function ParseAlt(src: seq<int>, pos: nat): PResult
    requires forall b :: b in src ==> Byte(b)
    requires pos <= |src|
    decreases |src| - pos, 4
    ensures ParseAlt(src, pos).POk? ==> (pos < ParseAlt(src, pos).pos <= |src| &&
      Valid(ParseAlt(src, pos).node))
    ensures ParseAlt(src, pos).PErr? ==> ParseAlt(src, pos).at <= |src|
  {
    var first := ParseCat(src, pos);
    match first
    case PErr(_) => first
    case POk(n, next) => MoreAlt(src, n, next)
  }

  function MoreAlt(src: seq<int>, left: Regex, pos: nat): PResult
    requires forall b :: b in src ==> Byte(b)
    requires pos <= |src| && Valid(left)
    decreases |src| - pos, 5
    ensures MoreAlt(src, left, pos).POk? ==> (pos <= MoreAlt(src, left, pos).pos <= |src| &&
      Valid(MoreAlt(src, left, pos).node))
    ensures MoreAlt(src, left, pos).PErr? ==> MoreAlt(src, left, pos).at <= |src|
  {
    if pos < |src| && src[pos] == 124 then
      var right := ParseCat(src, pos + 1);
      match right
      case PErr(_) => right
      case POk(n, next) => MoreAlt(src, RAlt(left, n), next)
    else POk(left, pos)
  }

  function Parse(src: seq<int>): PResult
    requires forall b :: b in src ==> Byte(b)
    ensures Parse(src).PErr? ==> Parse(src).at <= |src|
    ensures Parse(src).POk? ==> Parse(src).pos == |src| && Valid(Parse(src).node)
  {
    var parsed := ParseAlt(src, 0);
    match parsed
    case PErr(_) => parsed
    case POk(_, next) => if next < |src| then PErr(next) else parsed
  }
}
