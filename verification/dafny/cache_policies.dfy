module CachePolicies {
  function Decay(counter: nat, periods: int): nat
  {
    if periods <= 0 then counter
    else if periods > counter then 0
    else counter - periods
  }

  function Elapsed(now: nat, last: nat): nat
    requires now < 65536 && last < 65536
  {
    if now >= last then now - last else 65535 - last + now
  }

  function Admit(candidate: nat, victim: nat): bool { candidate > victim }
  function WindowCap(capacity: nat): nat { capacity / 100 + if capacity % 100 == 0 then 0 else 1 }
  function ProtectedCap(capacity: nat): nat
    requires capacity >= 1
    requires WindowCap(capacity) <= capacity
  { (capacity - WindowCap(capacity)) * 80 / 100 }

  function Remove(order: seq<nat>, key: nat): seq<nat>
  {
    if order == [] then []
    else if order[0] == key then Remove(order[1..], key)
    else [order[0]] + Remove(order[1..], key)
  }

  function Touch(order: seq<nat>, key: nat): seq<nat> { [key] + Remove(order, key) }

  lemma DecayBounds(counter: nat, periods: int)
    ensures Decay(counter, periods) <= counter
  {}

  lemma RemoveLength(order: seq<nat>, key: nat)
    ensures |Remove(order, key)| <= |order|
  {
    if order != [] { RemoveLength(order[1..], key); }
  }

  lemma TouchMembership(order: seq<nat>, key: nat)
    ensures key in Touch(order, key)
    ensures |Touch(order, key)| <= |order| + 1
  { RemoveLength(order, key); }

  lemma WindowBound(capacity: nat)
    requires capacity >= 1
    ensures WindowCap(capacity) <= capacity
  {
    if capacity >= 100 && capacity / 100 > capacity {
      assert capacity / 100 >= capacity + 1;
      assert 100 * (capacity / 100) >= 100 * (capacity + 1);
      assert 100 * (capacity / 100) <= capacity;
      assert false;
    }
  }

  lemma SegmentBounds(capacity: nat)
    requires capacity >= 1
    ensures WindowCap(capacity) <= capacity
    ensures ProtectedCap(capacity) <= capacity
  { WindowBound(capacity); }

  method CheckModel()
  {
    assert Decay(5, 5) == 0;
    assert Decay(5, 6) == 0;
    assert Elapsed(0, 65535) == 0;
    assert Elapsed(1, 65535) == 1;
    assert !Admit(4, 4);
    assert Touch([0, 1, 2], 1) == [1, 0, 2];
    DecayBounds(255, 300);
    TouchMembership([0, 1, 2], 1);
    SegmentBounds(101);
  }
}
