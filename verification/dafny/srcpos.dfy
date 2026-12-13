module SourcePos {
  datatype Pos = Pos(line: int, col: int, offset: int)

  function Advance(p: Pos, text: seq<int>): Pos
    decreases text
  {
    if |text| == 0 then p
    else if text[0] == 10 then
      Advance(Pos(p.line + 1, 1, p.offset + 1), text[1..])
    else
      Advance(Pos(p.line, p.col + 1, p.offset + 1), text[1..])
  }

  function Clamp(off: int, size: nat): nat {
    if off < 0 then 0 else if off > size then size else off
  }

  function Within(p: Pos, text: seq<int>, off: int): Pos {
    Advance(p, text[..Clamp(off, |text|)])
  }

  lemma AdvanceOffset(p: Pos, text: seq<int>)
    decreases text
    ensures Advance(p, text).offset == p.offset + |text|
  {
    if |text| > 0 {
      AdvanceOffset(if text[0] == 10 then Pos(p.line + 1, 1, p.offset + 1)
                    else Pos(p.line, p.col + 1, p.offset + 1), text[1..]);
    }
  }

  lemma AdvanceConcat(p: Pos, left: seq<int>, right: seq<int>)
    decreases left
    ensures Advance(p, left + right) == Advance(Advance(p, left), right)
  {
    if |left| > 0 {
      var next := if left[0] == 10 then Pos(p.line + 1, 1, p.offset + 1)
                  else Pos(p.line, p.col + 1, p.offset + 1);
      assert (left + right)[0] == left[0];
      assert (left + right)[1..] == left[1..] + right;
      assert Advance(p, left) == Advance(next, left[1..]);
      assert Advance(p, left + right) == Advance(next, left[1..] + right);
      AdvanceConcat(next, left[1..], right);
    } else {
      assert left + right == right;
      assert Advance(p, left) == p;
    }
  }

  lemma WithinOffset(p: Pos, text: seq<int>, off: int)
    ensures Within(p, text, off).offset == p.offset + Clamp(off, |text|)
  {
    AdvanceOffset(p, text[..Clamp(off, |text|)]);
  }

  lemma WithinWhole(p: Pos, text: seq<int>)
    ensures Within(p, text, |text|) == Advance(p, text)
  {
    assert text[..|text|] == text;
  }

  lemma WithinBounds(p: Pos, text: seq<int>, off: int)
    ensures 0 <= Clamp(off, |text|) <= |text|
  {}
}
