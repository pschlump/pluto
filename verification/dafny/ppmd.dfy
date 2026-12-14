module Ppmd {
  const UnitSize: nat := 12
  const PeriodBits: nat := 7

  predicate ValidProps(order: int, memMB: int, restore: int)
  {
    2 <= order <= 16 && 1 <= memMB <= 256 && 0 <= restore <= 1
  }

  function PackProps(order: int, memMB: int, restore: int): nat
    requires ValidProps(order, memMB, restore)
  {
    order - 1 + 16 * (memMB - 1) + 4096 * restore
  }

  function UnpackOrder(props: nat): int { props % 16 + 1 }
  function UnpackMemory(props: nat): int { (props / 16) % 256 + 1 }
  function UnpackRestore(props: nat): int { props / 4096 }

  predicate ArenaReference(offset: nat, size: nat, arena: nat)
  {
    offset <= arena && size <= arena - offset
  }

  predicate UnitReference(offset: nat, units: nat, arena: nat)
  {
    ArenaReference(offset, units * UnitSize, arena)
  }

  datatype See = See(summ: nat, shift: nat, count: nat)

  function UpdateSee(s: See): See
    requires s.shift <= PeriodBits && s.count > 0
  {
    if s.shift == PeriodBits then s
    else if s.count > 1 then s.(count := s.count - 1)
    else See(2 * s.summ, s.shift + 1, 3 * Pow2(s.shift))
  }

  function Pow2(n: nat): nat
  {
    if n == 0 then 1 else 2 * Pow2(n - 1)
  }

  predicate RangeInterval(low: nat, range: nat, limit: nat)
  {
    low <= limit && range <= limit - low
  }

  lemma PropsRoundTrip(order: int, memMB: int, restore: int)
    requires ValidProps(order, memMB, restore)
    ensures UnpackOrder(PackProps(order, memMB, restore)) == order
    ensures UnpackMemory(PackProps(order, memMB, restore)) == memMB
    ensures UnpackRestore(PackProps(order, memMB, restore)) == restore
  {}

  lemma ReferencesStayInArena(offset: nat, units: nat, arena: nat)
    requires UnitReference(offset, units, arena)
    ensures offset + units * UnitSize <= arena
  {}

  lemma SeeUsesOldShift(s: See)
    requires s.shift < PeriodBits && s.count == 1
    ensures UpdateSee(s).count == 3 * Pow2(s.shift)
    ensures UpdateSee(s).shift == s.shift + 1
    ensures UpdateSee(s).summ == 2 * s.summ
  {}

  lemma RangeCannotWrap(low: nat, range: nat, limit: nat)
    requires RangeInterval(low, range, limit)
    ensures low + range <= limit
  {}

  method CheckModel()
  {
    PropsRoundTrip(6, 16, 0);
    PropsRoundTrip(16, 256, 1);
    assert PackProps(6, 16, 0) == 245;
    assert UpdateSee(See(100, 3, 1)) == See(200, 4, 24);
    assert UnitReference(24, 2, 48);
  }
}
