include "r_tree.dfy"

method Main() {
  var entries := seq(17, i => RTree.Entry(RTree.Rect(i, i, i + 1, i + 1), i));
  var touching := RTree.Overlaps(RTree.Rect(0, 0, 1, 1), RTree.Rect(1, 1, 2, 2));
  print "touch ", if touching then 1 else 0, "\n";
  var (left, right) := RTree.Partition(entries, 8);
  print "split ", |left|, ",", |right|, "\n";
  var remaining := RTree.DeleteAt(entries, 8);
  var matches := RTree.LinearOverlaps(remaining, RTree.Rect(2, 2, 12, 12));
  print "matches ";
  var index := 0;
  while index < |matches| {
    if index > 0 { print ","; }
    print matches[index].id;
    index := index + 1;
  }
  print "\n";
}
