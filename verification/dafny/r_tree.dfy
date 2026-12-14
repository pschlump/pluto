module RTree {
  const MinEntries: nat := 6
  const MaxEntries: nat := 16

  datatype Rect = Rect(xmin: int, ymin: int, xmax: int, ymax: int)
  datatype Entry = Entry(bounds: Rect, id: int)

  predicate Valid(r: Rect) {
    r.xmin <= r.xmax && r.ymin <= r.ymax
  }

  predicate Overlaps(a: Rect, b: Rect) {
    a.xmin <= b.xmax && b.xmin <= a.xmax &&
    a.ymin <= b.ymax && b.ymin <= a.ymax
  }

  function Combine(a: Rect, b: Rect): Rect
  {
    Rect(if a.xmin < b.xmin then a.xmin else b.xmin,
         if a.ymin < b.ymin then a.ymin else b.ymin,
         if a.xmax > b.xmax then a.xmax else b.xmax,
         if a.ymax > b.ymax then a.ymax else b.ymax)
  }

  lemma CombineContains(a: Rect, b: Rect)
    ensures var combined := Combine(a, b);
      combined.xmin <= a.xmin && a.xmax <= combined.xmax &&
      combined.ymin <= a.ymin && a.ymax <= combined.ymax &&
      combined.xmin <= b.xmin && b.xmax <= combined.xmax &&
      combined.ymin <= b.ymin && b.ymax <= combined.ymax
  {}

  function LinearOverlaps(entries: seq<Entry>, query: Rect): seq<Entry>
  {
    if |entries| == 0 then []
    else
      var rest := LinearOverlaps(entries[1..], query);
      if Overlaps(entries[0].bounds, query) then [entries[0]] + rest else rest
  }

  lemma LinearCompleteness(entries: seq<Entry>, query: Rect, index: nat)
    requires index < |entries|
    requires Overlaps(entries[index].bounds, query)
    ensures entries[index] in LinearOverlaps(entries, query)
  {
    if index > 0 {
      LinearCompleteness(entries[1..], query, index - 1);
    }
  }

  function Partition(entries: seq<Entry>, leftCount: nat): (seq<Entry>, seq<Entry>)
    requires leftCount <= |entries|
  {
    (entries[..leftCount], entries[leftCount..])
  }

  lemma SplitPreserves(entries: seq<Entry>, leftCount: nat)
    requires MinEntries <= leftCount <= |entries| - MinEntries
    requires |entries| <= MaxEntries + 1
    ensures var (left, right) := Partition(entries, leftCount);
      MinEntries <= |left| <= MaxEntries && MinEntries <= |right| <= MaxEntries &&
      multiset(left + right) == multiset(entries) &&
      |left| + |right| == |entries|
  {
    var (left, right) := Partition(entries, leftCount);
    assert left + right == entries;
  }

  function DeleteAt(entries: seq<Entry>, index: nat): seq<Entry>
    requires index < |entries|
  {
    entries[..index] + entries[index + 1..]
  }

  lemma DeletePreserves(entries: seq<Entry>, index: nat)
    requires index < |entries|
    ensures |DeleteAt(entries, index)| == |entries| - 1
    ensures multiset(DeleteAt(entries, index)) + multiset{entries[index]} == multiset(entries)
    ensures forall other :: 0 <= other < index ==> DeleteAt(entries, index)[other] == entries[other]
    ensures forall other :: index <= other < |DeleteAt(entries, index)| ==> DeleteAt(entries, index)[other] == entries[other + 1]
  {
    assert entries[..index] + [entries[index]] + entries[index + 1..] == entries;
  }

  method CheckModel() {
    var a := Rect(0, 0, 2, 2);
    var b := Rect(2, 2, 4, 4);
    var c := Rect(3, 3, 5, 5);
    assert Overlaps(a, b);
    assert !Overlaps(a, c);
    CombineContains(a, b);
    var entries := seq(17, i => Entry(Rect(i, i, i + 1, i + 1), i));
    SplitPreserves(entries, 8);
    DeletePreserves(entries, 8);
    LinearCompleteness(entries, Rect(0, 0, 20, 20), 16);
  }
}
