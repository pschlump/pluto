include "lexical_ranking.dfy"

method Main()
{
  LexicalRanking.CheckModel();
  var texts := [[0], [1], [0, 1], [1, 0], [0, 1, 0], [1, 1, 1]];
  var patterns := [[0], [1], [0, 1], [1, 0], [1, 1]];
  var i := 0;
  while i < |texts|
    invariant 0 <= i <= |texts|
  {
    var j := 0;
    while j < |patterns|
      invariant 0 <= j <= |patterns|
    {
      print "match ", i, " ", j, " ", LexicalRanking.FindFrom(texts[i], patterns[j], 0), "\n";
      j := j + 1;
    }
    i := i + 1;
  }
  i := 0;
  while i < |texts|
    invariant 0 <= i <= |texts|
  {
    var j := 0;
    while j < |texts|
      invariant 0 <= j <= |texts|
    {
      print "edit ", i, " ", j, " ", LexicalRanking.Edit(texts[i], texts[j]), "\n";
      j := j + 1;
    }
    i := i + 1;
  }
  var rank := 0;
  while rank < 8
    invariant 0 <= rank <= 8
  {
    print "rrf ", rank, " ", LexicalRanking.Contribution(60, rank, 2), "\n";
    rank := rank + 1;
  }
}
