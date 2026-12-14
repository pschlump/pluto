include "hnsw.dfy"

method Main() {
  print "caps ", HNSW.DegreeCap(8, 0), ",", HNSW.DegreeCap(8, 2), "\n";
  var candidates := [HNSW.Candidate(0, 0, 0), HNSW.Candidate(1, 1, 1), HNSW.Candidate(2, 1, 2)];
  var kept := HNSW.Take(candidates, 2);
  print "kept ";
  var index := 0;
  while index < |kept| {
    if index > 0 { print ","; }
    print kept[index].node;
    index := index + 1;
  }
  print "\n";
}
