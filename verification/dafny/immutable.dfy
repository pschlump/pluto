module PlutoImmutable {
  datatype List = List(values: seq<int>)

  function NewList(values: seq<int>): List {
    List(values)
  }

  function Slice(list: List): seq<int> {
    list.values
  }

  function SubList(list: List, start: nat, end: nat): List
    requires start <= end <= |list.values|
    ensures SubList(list, start, end).values == list.values[start..end]
  {
    List(list.values[start..end])
  }

  lemma DefensiveSlice(values: seq<int>, extra: int)
    ensures Slice(NewList(values)) == values
    ensures Slice(NewList(values + [extra])) == values + [extra]
    ensures values == values
  {}

  lemma SubListBounds(list: List, start: nat, end: nat)
    requires start <= end <= |list.values|
    ensures |SubList(list, start, end).values| == end - start
    ensures forall i :: 0 <= i < end - start ==>
      SubList(list, start, end).values[i] == list.values[start + i]
  {}

  datatype Entry = Entry(key: int, value: int)
  datatype Map = Map(entries: seq<Entry>)
  datatype MapResult = MapResult(state: Map, ok: bool)

  function HasKey(entries: seq<Entry>, key: int): bool
    decreases entries
  {
    entries != [] && (entries[0].key == key || HasKey(entries[1..], key))
  }

  function HasValue(entries: seq<Entry>, value: int): bool
    decreases entries
  {
    entries != [] && (entries[0].value == value || HasValue(entries[1..], value))
  }

  predicate UniqueKeys(entries: seq<Entry>)
    decreases entries
  {
    entries == [] || (!HasKey(entries[1..], entries[0].key) && UniqueKeys(entries[1..]))
  }

  predicate UniqueValues(entries: seq<Entry>)
    decreases entries
  {
    entries == [] || (!HasValue(entries[1..], entries[0].value) && UniqueValues(entries[1..]))
  }

  predicate ValidMap(m: Map) {
    UniqueKeys(m.entries)
  }

  predicate ValidBiMap(m: Map) {
    UniqueKeys(m.entries) && UniqueValues(m.entries)
  }

  function NewMap(entries: seq<Entry>): MapResult
    ensures NewMap(entries).ok ==> ValidMap(NewMap(entries).state)
    ensures !NewMap(entries).ok ==> !UniqueKeys(entries)
  {
    MapResult(Map(entries), UniqueKeys(entries))
  }

  function NewBiMap(entries: seq<Entry>): MapResult
    ensures NewBiMap(entries).ok ==> ValidBiMap(NewBiMap(entries).state)
    ensures !NewBiMap(entries).ok ==> !(UniqueKeys(entries) && UniqueValues(entries))
  {
    MapResult(Map(entries), UniqueKeys(entries) && UniqueValues(entries))
  }

  function Get(entries: seq<Entry>, key: int): (int, bool)
    decreases entries
  {
    if entries == [] then (0, false)
    else if entries[0].key == key then (entries[0].value, true)
    else Get(entries[1..], key)
  }

  function InverseGet(entries: seq<Entry>, value: int): (int, bool)
    decreases entries
  {
    if entries == [] then (0, false)
    else if entries[0].value == value then (entries[0].key, true)
    else InverseGet(entries[1..], value)
  }

  lemma MapLookup(entries: seq<Entry>, key: int)
    requires ValidMap(Map(entries))
    ensures Get(entries, key).1 <==> HasKey(entries, key)
    decreases entries
  {}
}
