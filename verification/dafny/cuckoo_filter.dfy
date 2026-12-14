module CuckooFilter {
  const BucketCapacity: nat := 4
  const MaxKicks: nat := 500
  const DuplicateLimit: nat := 2 * BucketCapacity

  function Alternate16(index: bv32, mixed: bv32): bv32
  {
    (index ^ mixed) & 0xF
  }

  lemma Alternate16Involution(index: bv32, mixed: bv32)
    requires index & 0xF == index
    ensures Alternate16(Alternate16(index, mixed), mixed) == index
  {
  }

  function NonZero(value: nat): nat
    ensures NonZero(value) > 0
  {
    if value == 0 then 1 else value
  }

  predicate DuplicateAllowed(duplicates: nat)
  {
    duplicates < DuplicateLimit
  }

  function Swap(values: seq<int>, left: nat, right: nat): seq<int>
    requires left < |values| && right < |values|
  {
    values[left := values[right]][right := values[left]]
  }

  lemma SwapInvolution(values: seq<int>, left: nat, right: nat)
    requires left < |values| && right < |values|
    ensures Swap(Swap(values, left, right), left, right) == values
  {
  }

  predicate ContainsAt(values: seq<int>, fingerprint: int)
  {
    exists slot :: 0 <= slot < |values| && values[slot] == fingerprint
  }

  lemma SwapPreservesMembership(values: seq<int>, left: nat, right: nat, fingerprint: int)
    requires left < |values| && right < |values|
    ensures ContainsAt(Swap(values, left, right), fingerprint) == ContainsAt(values, fingerprint)
  {
    var swapped := Swap(values, left, right);
    assert swapped[left] == values[right] && swapped[right] == values[left];
    assert forall slot :: 0 <= slot < |values| && slot != left && slot != right ==> swapped[slot] == values[slot];
    if ContainsAt(values, fingerprint) {
      var slot :| 0 <= slot < |values| && values[slot] == fingerprint;
      if slot == left {
        assert swapped[right] == fingerprint;
      } else if slot == right {
        assert swapped[left] == fingerprint;
      } else {
        assert swapped[slot] == fingerprint;
      }
    }
    if ContainsAt(swapped, fingerprint) {
      var slot :| 0 <= slot < |values| && swapped[slot] == fingerprint;
      if slot == left {
        assert values[right] == fingerprint;
      } else if slot == right {
        assert values[left] == fingerprint;
      } else {
        assert values[slot] == fingerprint;
      }
    }
  }
  method CheckModel()
  {
    Alternate16Involution(3, 5);
    SwapInvolution([1, 2, 3], 0, 2);
    SwapPreservesMembership([1, 2, 3], 0, 2, 1);
    assert NonZero(0) == 1;
    assert DuplicateAllowed(7) && !DuplicateAllowed(8);
    assert MaxKicks == 500;
  }
}
