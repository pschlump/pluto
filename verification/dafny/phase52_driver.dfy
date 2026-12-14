include "analysis_search.dfy"

method Main()
{
  AnalysisSearch.AdvanceStrict(-1, 2);
  AnalysisSearch.SamePosition(4);
  AnalysisSearch.RetainedGap(1, 2);
  print "position ", AnalysisSearch.Advance(-1, 2), " ", AnalysisSearch.Advance(4, 0), "\n";
  print "removed ", 1 + 2, "\n";
  print "boolean ", AnalysisSearch.Accepted([], [], false, 1), " ",
    AnalysisSearch.Accepted([true], [false, true], false, 1), " ",
    AnalysisSearch.Accepted([true], [true], true, 0), "\n";
  var a := AnalysisSearch.Hit(10, 0);
  var b := AnalysisSearch.Hit(10, 1);
  print "order ", AnalysisSearch.Better(a, b), " ", AnalysisSearch.Better(b, a), " ",
    AnalysisSearch.BoundedCount(7, 3), "\n";
  var operation := 0;
  while operation <= 5
    invariant 0 <= operation <= 6
  {
    print "recover ", operation, " ", AnalysisSearch.Recovered(0, 0, 4, operation), "\n";
    operation := operation + 1;
  }
  print "frame ", AnalysisSearch.CompleteFrame(7, 0), " ",
    AnalysisSearch.CompleteFrame(10, 2), " ", AnalysisSearch.CompleteFrame(9, 2), "\n";
  print "cursor ", AnalysisSearch.CursorCompatible(8, 8), " ",
    AnalysisSearch.CursorCompatible(7, 8), "\n";
}
