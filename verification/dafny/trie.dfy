module StringTrie {
  type Key = seq<int>
  datatype Entry = Entry(key: Key, value: int)

  predicate ValidKey(key: Key) {
    forall b :: b in key ==> 0 <= b < 256
  }

  predicate Less(a: Key, b: Key)
    decreases |a|
  {
    if a == [] then b != []
    else if b == [] then false
    else if a[0] < b[0] then true
    else if a[0] > b[0] then false
    else Less(a[1..], b[1..])
  }

  function Lookup(xs: seq<Entry>, key: Key): (int, bool) {
    if xs == [] then (0, false)
    else if xs[0].key == key then (xs[0].value, true)
    else Lookup(xs[1..], key)
  }

  function Put(xs: seq<Entry>, key: Key, value: int): seq<Entry>
    ensures Lookup(Put(xs, key, value), key) == (value, true)
    ensures forall k :: Lookup(Put(xs, key, value), k).1 <==> k == key || Lookup(xs, k).1
  {
    if xs == [] then [Entry(key, value)]
    else if key == xs[0].key then [Entry(key, value)] + xs[1..]
    else [xs[0]] + Put(xs[1..], key, value)
  }

  function Delete(xs: seq<Entry>, key: Key): seq<Entry>
    ensures !Lookup(Delete(xs, key), key).1
    ensures forall k :: Lookup(Delete(xs, key), k).1 <==> Lookup(xs, k).1 && k != key
  {
    if xs == [] then []
    else if key == xs[0].key then Delete(xs[1..], key)
    else [xs[0]] + Delete(xs[1..], key)
  }

  function InsertSorted(xs: seq<Entry>, e: Entry): seq<Entry> {
    if xs == [] then [e]
    else if Less(e.key, xs[0].key) then [e] + xs
    else [xs[0]] + InsertSorted(xs[1..], e)
  }

  function SortEntries(xs: seq<Entry>): seq<Entry> {
    if xs == [] then [] else InsertSorted(SortEntries(xs[1..]), xs[0])
  }

  predicate IsPrefix(prefix: Key, key: Key) {
    |prefix| <= |key| && key[..|prefix|] == prefix
  }

  function FilterPrefix(xs: seq<Entry>, prefix: Key): seq<Entry>
    ensures forall e :: e in FilterPrefix(xs, prefix) <==> e in xs && IsPrefix(prefix, e.key)
  {
    if xs == [] then []
    else if IsPrefix(prefix, xs[0].key) then [xs[0]] + FilterPrefix(xs[1..], prefix)
    else FilterPrefix(xs[1..], prefix)
  }

  function Keys(xs: seq<Entry>): seq<Key> {
    if xs == [] then [] else [xs[0].key] + Keys(xs[1..])
  }

  function KeysWithPrefix(xs: seq<Entry>, prefix: Key): seq<Key> {
    Keys(SortEntries(FilterPrefix(xs, prefix)))
  }

  lemma KeysWithPrefixExact(xs: seq<Entry>, prefix: Key)
    ensures forall k :: k in Keys(FilterPrefix(xs, prefix)) <==> Lookup(xs, k).1 && IsPrefix(prefix, k)
  {
    if xs != [] {
      KeysWithPrefixExact(xs[1..], prefix);
    }
  }

  predicate DotMatch(pattern: Key, key: Key)
    decreases |pattern| + |key|
  {
    if pattern == [] then key == []
    else if key == [] then false
    else (pattern[0] == 46 || pattern[0] == key[0]) && DotMatch(pattern[1..], key[1..])
  }

  function FilterDot(xs: seq<Entry>, pattern: Key): seq<Entry>
    ensures forall e :: e in FilterDot(xs, pattern) <==> e in xs && DotMatch(pattern, e.key)
  {
    if xs == [] then []
    else if DotMatch(pattern, xs[0].key) then [xs[0]] + FilterDot(xs[1..], pattern)
    else FilterDot(xs[1..], pattern)
  }

  function LongestPrefix(xs: seq<Entry>, query: Key): (Entry, bool)
    ensures LongestPrefix(xs, query).1 ==> IsPrefix(LongestPrefix(xs, query).0.key, query) && Lookup(xs, LongestPrefix(xs, query).0.key).1
    ensures forall e :: e in xs && IsPrefix(e.key, query) ==> LongestPrefix(xs, query).1 && |e.key| <= |LongestPrefix(xs, query).0.key|
  {
    if xs == [] then (Entry([], 0), false)
    else
      var rest := LongestPrefix(xs[1..], query);
      if IsPrefix(xs[0].key, query) && (!rest.1 || |rest.0.key| <= |xs[0].key|)
      then (xs[0], true) else rest
  }

  datatype RNode = RNode(value: int, hasValue: bool, children: map<int, RNode>)

  function EmptyNode(): RNode {
    RNode(0, false, map[])
  }

  function RGet(node: RNode, key: Key): (int, bool)
    decreases |key|
  {
    if key == [] then
      if node.hasValue then (node.value, true) else (0, false)
    else if key[0] !in node.children then (0, false)
    else RGet(node.children[key[0]], key[1..])
  }

  function RInsert(node: RNode, key: Key, value: int): RNode
    decreases |key|
  {
    if key == [] then node.(value := value, hasValue := true)
    else
      var c := key[0];
      var child := if c in node.children then node.children[c] else EmptyNode();
      node.(children := node.children[c := RInsert(child, key[1..], value)])
  }

  lemma RInsertLookup(node: RNode, key: Key, value: int)
    ensures RGet(RInsert(node, key, value), key) == (value, true)
    decreases |key|
  {
    if key != [] {
      var c := key[0];
      var child := if c in node.children then node.children[c] else EmptyNode();
      RInsertLookup(child, key[1..], value);
    }
  }

  predicate REmpty(node: RNode) {
    !node.hasValue && |node.children| == 0
  }

  function RDelete(node: RNode, key: Key): RNode
    decreases |key|
  {
    if key == [] then node.(value := 0, hasValue := false)
    else if key[0] !in node.children then node
    else
      var c := key[0];
      var child := RDelete(node.children[c], key[1..]);
      var children := if REmpty(child) then node.children - {c} else node.children[c := child];
      node.(children := children)
  }

  lemma RDeleteLookup(node: RNode, key: Key)
    ensures !RGet(RDelete(node, key), key).1
    decreases |key|
  {
    if key != [] && key[0] in node.children {
      RDeleteLookup(node.children[key[0]], key[1..]);
    }
  }
}
