include "sequence_algorithms.dfy"

method Main()
{
  var values := [3, 1, 2, 1];
  SequenceAlgorithms.SelectionCorrect(values, 1);
  SequenceAlgorithms.SortedSeqCorrect(values);
  print "select ", SequenceAlgorithms.QuickSelect(values, 1), " ",
    SequenceAlgorithms.BFPRT(values, 1), " ",
    SequenceAlgorithms.Introselect(values, 2), "\n";

  var keys := [-1, 2, -1, 0];
  SequenceAlgorithms.CountingSortCorrect(keys);
  var records := SequenceAlgorithms.CountingSort(keys);
  var i := 0;
  while i < |records|
    invariant 0 <= i <= |records|
  {
    print "record ", records[i].key, " ", records[i].serial, "\n";
    i := i + 1;
  }

  var a := [1, 2, 3];
  var b := [2, 3, 1];
  SequenceAlgorithms.LCSWitnessCorrect(a, b);
  print "lcs ", SequenceAlgorithms.LCSLength(a, b), " ",
    SequenceAlgorithms.HirschbergLength(a, b), "\n";
  var lcsSeq := SequenceAlgorithms.HirschbergWitness(a, b);
  var j := 0;
  while j < |lcsSeq|
    invariant 0 <= j <= |lcsSeq|
  {
    print "witness ", lcsSeq[j], "\n";
    j := j + 1;
  }
}
