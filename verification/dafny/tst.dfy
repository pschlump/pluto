include "trie.dfy"

module TernarySearchTrie {
  import T = StringTrie

  datatype Node = Nil | Node(c: int, left: Node, mid: Node, right: Node, value: int, hasValue: bool)

  function Lookup(tree: Node, key: T.Key): (int, bool)
    requires key != []
    decreases tree
  {
    match tree
    case Nil => (0, false)
    case Node(c, left, mid, right, value, hasValue) =>
      if key[0] < c then Lookup(left, key)
      else if key[0] > c then Lookup(right, key)
      else if |key| > 1 then Lookup(mid, key[1..])
      else if hasValue then (value, true) else (0, false)
  }

  function Insert(tree: Node, key: T.Key, newValue: int): Node
    requires key != []
    decreases tree, |key|
  {
    match tree
    case Nil =>
      var created := Node(key[0], Nil, Nil, Nil, 0, false);
      if |key| == 1 then created.(value := newValue, hasValue := true)
      else created.(mid := Insert(Nil, key[1..], newValue))
    case Node(c, left, mid, right, value, hasValue) =>
      if key[0] < c then Node(c, Insert(left, key, newValue), mid, right, value, hasValue)
      else if key[0] > c then Node(c, left, mid, Insert(right, key, newValue), value, hasValue)
      else if |key| > 1 then Node(c, left, Insert(mid, key[1..], newValue), right, value, hasValue)
      else Node(c, left, mid, right, newValue, true)
  }

  lemma InsertLookup(tree: Node, key: T.Key, value: int)
    requires key != []
    ensures Lookup(Insert(tree, key, value), key) == (value, true)
    decreases tree, |key|
  {
    match tree
    case Nil =>
      if |key| > 1 {
        InsertLookup(Nil, key[1..], value);
      }
    case Node(c, left, mid, right, oldValue, hasValue) =>
      if key[0] < c {
        InsertLookup(left, key, value);
      } else if key[0] > c {
        InsertLookup(right, key, value);
      } else if |key| > 1 {
        InsertLookup(mid, key[1..], value);
      }
  }

  predicate Leafless(tree: Node) {
    match tree
    case Nil => true
    case Node(_, left, mid, right, _, hasValue) =>
      !hasValue && left == Nil && mid == Nil && right == Nil
  }

  function Delete(tree: Node, key: T.Key): Node
    requires key != []
    decreases tree
  {
    match tree
    case Nil => Nil
    case Node(c, left, mid, right, value, hasValue) =>
      if key[0] < c then
        var newLeft := Delete(left, key);
        if !hasValue && newLeft == Nil && mid == Nil && right == Nil then Nil
        else Node(c, newLeft, mid, right, value, hasValue)
      else if key[0] > c then
        var newRight := Delete(right, key);
        if !hasValue && left == Nil && mid == Nil && newRight == Nil then Nil
        else Node(c, left, mid, newRight, value, hasValue)
      else if |key| > 1 then
        var newMid := Delete(mid, key[1..]);
        if !hasValue && left == Nil && newMid == Nil && right == Nil then Nil
        else Node(c, left, newMid, right, value, hasValue)
      else
        if left == Nil && mid == Nil && right == Nil then Nil
        else Node(c, left, mid, right, 0, false)
  }

  lemma DeleteLookup(tree: Node, key: T.Key)
    requires key != []
    ensures !Lookup(Delete(tree, key), key).1
    decreases tree
  {
    match tree
    case Nil => {}
    case Node(c, left, mid, right, value, hasValue) =>
      if key[0] < c {
        DeleteLookup(left, key);
      } else if key[0] > c {
        DeleteLookup(right, key);
      } else if |key| > 1 {
        DeleteLookup(mid, key[1..]);
      }
  }
}
