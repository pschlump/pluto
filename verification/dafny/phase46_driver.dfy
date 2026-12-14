include "metric_minhash.dfy"

method Main()
{
  MetricMinHash.CheckModel();
  print "prune ", MetricMinHash.Prune(2, 2, 0), " ", MetricMinHash.Prune(4, 6, 1), "\n";
  print "signature ", MetricMinHash.EqualCount([4, 8, 15], [4, 8, 15]), "\n";
  print "empty ", MetricMinHash.EmptySimilarity(true, true), " ", MetricMinHash.EmptySimilarity(true, false), "\n";
}
