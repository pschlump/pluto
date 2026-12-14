include "countmin_ddsketch.dfy"

method Main()
{
  CountMinDDSketch.CheckModel();
  print "total ", CountMinDDSketch.Totals(CountMinDDSketch.MergeCounts([2, 3], [1, 4])), "\n";
  print "rank ", CountMinDDSketch.Rank(500, 5), "\n";
}
