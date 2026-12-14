include "astar_vector.dfy"

method Main()
{
  AstarVector.CheckModel();
  print "path ", AstarVector.PathCost([1, 2, 1]), "\n";
  print "direct ", AstarVector.Relax(-1, 0, 4), "\n";
  print "reopen ", AstarVector.Relax(AstarVector.Relax(-1, 0, 4), 1, 2), "\n";
  print "stale ", AstarVector.Stale(4, 3), "\n";
  var a := [[0, 0], [1, 0], [-1, 0], [2, 3]];
  var b := [[0, 0], [0, 0], [0, 0], [-1, -1]];
  var i := 0;
  while i < |a|
    invariant 0 <= i <= |a|
  {
    print "distance ", i, " ", AstarVector.SquaredDistance(a[i], b[i]), "\n";
    i := i + 1;
  }
  print "nearest ", AstarVector.NearestIndex([9], [[0], [10]]), "\n";
  print "tie ", AstarVector.NearestIndex([5], [[0], [10]]), "\n";
  var decoded := AstarVector.DecodeCenter([[0], [10]], 1);
  print "decode ", decoded[0], "\n";
}
