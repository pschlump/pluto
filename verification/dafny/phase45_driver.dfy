include "roaring.dfy"

method Main()
{
  Roaring.CheckModel();
  var values := [1, 3, 65537];
  print "split ", Roaring.High(65537), " ", Roaring.Low(65537), " ", Roaring.Join(1, 1), "\n";
  var i := 0;
  while i < 4
    invariant 0 <= i <= 4
  {
    var value := if i == 0 then 0 else values[i - 1];
    print "rank ", value, " ", Roaring.Rank(values, value), "\n";
    i := i + 1;
  }
  i := 0;
  while i < |values|
    invariant 0 <= i <= |values|
  {
    print "select ", i, " ", Roaring.Select(values, i), "\n";
    i := i + 1;
  }
  var left := {1, 3, 65537};
  var right := {3, 5};
  print "intersection ", |left * right|, "\n";
  print "union ", |left + right|, "\n";
  print "difference ", |left - right|, "\n";
  print "xor ", |(left - right) + (right - left)|, "\n";
  print "bit ", Roaring.BitMembership([4], 2), " ", Roaring.BitMembership([4], 1), "\n";
}
