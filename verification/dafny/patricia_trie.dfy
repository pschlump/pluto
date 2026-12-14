include "trie.dfy"

module PatriciaTrie {
  import T = StringTrie

  function ByteBit(a: int, offset: nat): int
    requires 0 <= a < 256 && 1 <= offset <= 8
  {
    (((a as bv8) >> (8 - offset)) & 1) as int
  }

  function BitDir(key: T.Key, i: nat): int
    requires T.ValidKey(key)
  {
    var s := i / 9;
    var o := i % 9;
    if s >= |key| then 0
    else if o == 0 then 1
    else
      assert 1 <= o <= 8 && 0 <= s < |key|;
      assert key[s] in key;
      assert 0 <= key[s] < 256;
      ByteBit(key[s], o)
  }

  function FindDifference(a: T.Key, b: T.Key, i: nat, limit: nat): (nat, bool)
    requires T.ValidKey(a) && T.ValidKey(b) && i <= limit
    decreases limit - i
  {
    if i == limit then (0, false)
    else if BitDir(a, i) != BitDir(b, i) then (i, true)
    else FindDifference(a, b, i + 1, limit)
  }

  lemma PrefixHasCriticalBit(prefix: T.Key, longer: T.Key)
    requires T.ValidKey(prefix) && T.ValidKey(longer)
    requires T.IsPrefix(prefix, longer) && prefix != longer
    ensures BitDir(prefix, 9 * |prefix|) == 0
    ensures BitDir(longer, 9 * |prefix|) == 1
  {}

  lemma FindDifferenceComplete(a: T.Key, b: T.Key, i: nat, limit: nat, atIndex: nat)
    requires T.ValidKey(a) && T.ValidKey(b) && i <= atIndex < limit
    requires BitDir(a, atIndex) != BitDir(b, atIndex)
    ensures FindDifference(a, b, i, limit).1
    decreases limit - i
  {
    if i < limit && BitDir(a, i) == BitDir(b, i) {
      FindDifferenceComplete(a, b, i + 1, limit, atIndex);
    }
  }

  lemma ByteDifference(a: int, b: int)
    requires 0 <= a < 256 && 0 <= b < 256 && a != b
    ensures exists k :: 1 <= k < 9 && ByteBit(a, k) != ByteBit(b, k)
  {
    if ByteBit(a, 1) == ByteBit(b, 1) &&
       ByteBit(a, 2) == ByteBit(b, 2) &&
       ByteBit(a, 3) == ByteBit(b, 3) &&
       ByteBit(a, 4) == ByteBit(b, 4) &&
       ByteBit(a, 5) == ByteBit(b, 5) &&
       ByteBit(a, 6) == ByteBit(b, 6) &&
       ByteBit(a, 7) == ByteBit(b, 7) &&
       ByteBit(a, 8) == ByteBit(b, 8) {
      assert (a as bv8) == (b as bv8);
      assert false;
    }
  }

  function FirstByteDifference(a: int, b: int, offset: nat): (nat, bool)
    requires 0 <= a < 256 && 0 <= b < 256 && 1 <= offset <= 9
    ensures FirstByteDifference(a, b, offset).1 ==> 1 <= FirstByteDifference(a, b, offset).0 < 9
    ensures (exists k :: offset <= k < 9 && ByteBit(a, k) != ByteBit(b, k)) ==> FirstByteDifference(a, b, offset).1
    decreases 9 - offset
  {
    if offset == 9 then (0, false)
    else if ByteBit(a, offset) != ByteBit(b, offset) then (offset, true)
    else FirstByteDifference(a, b, offset + 1)
  }

  lemma SameLengthDifference(a: T.Key, b: T.Key)
    requires |a| == |b| && a != b
    ensures exists j :: 0 <= j < |a| && a[j] != b[j]
    decreases |a|
  {
    if a != [] {
      if a[0] == b[0] {
        SameLengthDifference(a[1..], b[1..]);
      } else {
        assert a[0] != b[0];
      }
    }
  }

  lemma NonPrefixDifference(a: T.Key, b: T.Key)
    requires a != b && !T.IsPrefix(a, b) && !T.IsPrefix(b, a)
    ensures exists j :: 0 <= j < |a| && j < |b| && a[j] != b[j]
    decreases |a|
  {
    if a[0] == b[0] {
      NonPrefixDifference(a[1..], b[1..]);
    } else {
      assert a[0] != b[0];
    }
  }

  lemma ValidElement(key: T.Key, j: nat)
    requires T.ValidKey(key) && j < |key|
    ensures 0 <= key[j] < 256
  {
    assert key[j] in key;
  }

  lemma DistinctKeysHaveCriticalBit(a: T.Key, b: T.Key)
    requires T.ValidKey(a) && T.ValidKey(b) && a != b
    ensures exists i :: 0 <= i <= 9 * (if |a| >= |b| then |a| else |b|) && BitDir(a, i) != BitDir(b, i)
  {
    if |a| < |b| && T.IsPrefix(a, b) {
      PrefixHasCriticalBit(a, b);
      assert BitDir(a, 9 * |a|) != BitDir(b, 9 * |a|);
    } else if |b| < |a| && T.IsPrefix(b, a) {
      PrefixHasCriticalBit(b, a);
      assert BitDir(a, 9 * |b|) != BitDir(b, 9 * |b|);
    } else {
      NonPrefixDifference(a, b);
      var j :| 0 <= j < |a| && j < |b| && a[j] != b[j];
      ValidElement(a, j);
      ValidElement(b, j);
      ByteDifference(a[j], b[j]);
      var d := FirstByteDifference(a[j], b[j], 1);
      assert d.1;
      assert BitDir(a, 9 * j + d.0) != BitDir(b, 9 * j + d.0);
    }
  }

  datatype Node = Leaf(key: T.Key, value: int) | Branch(bit: nat, zero: Node, one: Node)

  function Find(tree: Node, key: T.Key): (T.Entry, bool)
    requires T.ValidKey(key)
    decreases tree
  {
    match tree
    case Leaf(stored, value) => (T.Entry(stored, value), stored == key)
    case Branch(bit, zero, one) =>
      if BitDir(key, bit) == 0 then Find(zero, key) else Find(one, key)
  }

  lemma FindLeaf(tree: Node, key: T.Key)
    requires T.ValidKey(key)
    ensures Find(tree, key).1 ==> Find(tree, key).0.key == key
    decreases tree
  {
    match tree
    case Leaf(stored, value) => {}
    case Branch(bit, zero, one) =>
      if BitDir(key, bit) == 0 { FindLeaf(zero, key); } else { FindLeaf(one, key); }
  }

  function ClassScan(pattern: T.Key, i: nat, c: int): (bool, nat)
    requires 0 < i <= |pattern|
    ensures ClassScan(pattern, i, c).1 < |pattern|
    decreases |pattern| - i
  {
    if i == |pattern| then (false, i - 1)
    else if pattern[i] == 93 then (false, i)
    else if pattern[i] == 92 && i + 1 < |pattern| then
      var rest := ClassScan(pattern, i + 2, c);
      (pattern[i + 1] == c || rest.0, rest.1)
    else if i + 2 < |pattern| && pattern[i + 1] == 45 then
      var start := pattern[i];
      var end := pattern[i + 2];
      var lo := if start <= end then start else end;
      var hi := if start <= end then end else start;
      var rest := ClassScan(pattern, i + 3, c);
      ((lo <= c <= hi) || rest.0, rest.1)
    else
      var rest := ClassScan(pattern, i + 1, c);
      (pattern[i] == c || rest.0, rest.1)
  }

  function GlobMatch(pattern: T.Key, key: T.Key, fuel: nat): bool
    decreases fuel
  {
    if fuel == 0 then false
    else if pattern == [] then key == []
    else if pattern[0] == 42 then
      GlobMatch(pattern[1..], key, fuel - 1) ||
      (key != [] && GlobMatch(pattern, key[1..], fuel - 1))
    else if key == [] then false
    else if pattern[0] == 63 then GlobMatch(pattern[1..], key[1..], fuel - 1)
    else if pattern[0] == 91 then
      var negated := |pattern| > 1 && pattern[1] == 94;
      var start := if negated then 2 else 1;
      var scan := ClassScan(pattern, start, key[0]);
      var matched := if negated then !scan.0 else scan.0;
      matched && GlobMatch(pattern[scan.1 + 1..], key[1..], fuel - 1)
    else if pattern[0] == 92 && |pattern| > 1 then
      pattern[1] == key[0] && GlobMatch(pattern[2..], key[1..], fuel - 1)
    else
      pattern[0] == key[0] && GlobMatch(pattern[1..], key[1..], fuel - 1)
  }

  function Match(pattern: T.Key, key: T.Key): bool {
    if key == [] then pattern == [] else GlobMatch(pattern, key, |pattern| + |key| + 1)
  }

  function FilterGlob(xs: seq<T.Entry>, pattern: T.Key): seq<T.Entry>
    ensures forall e :: e in FilterGlob(xs, pattern) <==> e in xs && Match(pattern, e.key)
  {
    if xs == [] then []
    else if Match(pattern, xs[0].key) then [xs[0]] + FilterGlob(xs[1..], pattern)
    else FilterGlob(xs[1..], pattern)
  }

  function LiteralPrefix(pattern: T.Key): T.Key {
    if pattern == [] then []
    else if pattern[0] == 42 || pattern[0] == 63 || pattern[0] == 91 then []
    else if pattern[0] == 92 && |pattern| > 1 then [pattern[1]] + LiteralPrefix(pattern[2..])
    else [pattern[0]] + LiteralPrefix(pattern[1..])
  }
}
