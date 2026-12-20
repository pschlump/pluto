module GameSearchModel {
  datatype Game = Game(eval: int, children: seq<Game>)

  predicate Valid(g: Game) {
    (forall c :: c in g.children ==> Valid(c))
  }

  function Max(a: int, b: int): int { if a >= b then a else b }
  function Min(a: int, b: int): int { if a <= b then a else b }

  function Minimax(g: Game, depth: nat): int
    decreases g, depth
  {
    if depth == 0 || |g.children| == 0 then g.eval
    else ChildMinimax(g.children, depth - 1)
  }

  function ChildMinimax(children: seq<Game>, depth: nat): int
    requires |children| > 0
    decreases children, depth
  {
    if |children| == 1 then -Minimax(children[0], depth)
    else Max(-Minimax(children[0], depth), ChildMinimax(children[1..], depth))
  }

  function AlphaBeta(g: Game, depth: nat, alpha: int, beta: int): int
    decreases g, depth
  {
    if depth == 0 || |g.children| == 0 then g.eval
    else AlphaBetaChildren(g.children, depth - 1, alpha, beta)
  }

  function AlphaBetaChildren(children: seq<Game>, depth: nat, alpha: int, beta: int): int
    requires |children| > 0
    decreases children, depth
  {
    var first := -AlphaBeta(children[0], depth, -beta, -alpha);
    var nextAlpha := Max(alpha, first);
    if nextAlpha >= beta || |children| == 1 then first
    else Max(first, AlphaBetaChildren(children[1..], depth, nextAlpha, beta))
  }

  lemma AlphaBetaBounds(g: Game, depth: nat, alpha: int, beta: int)
    requires alpha < beta
    ensures AlphaBeta(g, depth, alpha, beta) <= Max(alpha, Minimax(g, depth))
    ensures AlphaBeta(g, depth, alpha, beta) >= Min(beta, Minimax(g, depth))
    ensures alpha < Minimax(g, depth) < beta ==> AlphaBeta(g, depth, alpha, beta) == Minimax(g, depth)
    decreases g, depth
  {
    if depth == 0 || |g.children| == 0 {
    } else {
      AlphaBetaChildrenBounds(g.children, depth - 1, alpha, beta);
    }
  }

  lemma AlphaBetaChildrenBounds(children: seq<Game>, depth: nat, alpha: int, beta: int)
    requires |children| > 0
    requires alpha < beta
    ensures AlphaBetaChildren(children, depth, alpha, beta) <= Max(alpha, ChildMinimax(children, depth))
    ensures AlphaBetaChildren(children, depth, alpha, beta) >= Min(beta, ChildMinimax(children, depth))
    ensures alpha < ChildMinimax(children, depth) < beta ==> AlphaBetaChildren(children, depth, alpha, beta) == ChildMinimax(children, depth)
    decreases children, depth
  {
    var child := children[0];
    var exact := -Minimax(child, depth);
    var searched := -AlphaBeta(child, depth, -beta, -alpha);
    AlphaBetaBounds(child, depth, -beta, -alpha);
    if |children| == 1 {
      return;
    }
    var restExact := ChildMinimax(children[1..], depth);
    if Max(alpha, searched) >= beta {
      assert exact >= beta;
      return;
    }
    var nextAlpha := Max(alpha, searched);
    if nextAlpha < beta {
      AlphaBetaChildrenBounds(children[1..], depth, nextAlpha, beta);
    }
  }

  lemma FullWindowEquivalence(g: Game, depth: nat, lower: int, upper: int)
    requires lower < Minimax(g, depth) < upper
    ensures AlphaBeta(g, depth, lower, upper) == Minimax(g, depth)
  {
    AlphaBetaBounds(g, depth, lower, upper);
  }

  function BestMove(g: Game, depth: nat): nat
    requires |g.children| > 0
    requires depth > 0
  {
    BestChild(g.children, depth - 1)
  }

  function BestChild(children: seq<Game>, depth: nat): nat
    requires |children| > 0
    decreases children
  {
    if |children| == 1 then 0
    else
      var tailBest := BestChild(children[1..], depth);
      if -Minimax(children[0], depth) > ChildMinimax(children[1..], depth)
      then 0 else 1 + tailBest
  }

  lemma BestMoveLegal(g: Game, depth: nat)
    requires |g.children| > 0 && depth > 0
    ensures BestMove(g, depth) < |g.children|
    ensures -Minimax(g.children[BestMove(g, depth)], depth - 1) == Minimax(g, depth)
  {
    BestChildLegal(g.children, depth - 1);
  }

  lemma BestChildLegal(children: seq<Game>, depth: nat)
    requires |children| > 0
    ensures BestChild(children, depth) < |children|
    ensures -Minimax(children[BestChild(children, depth)], depth) == ChildMinimax(children, depth)
    decreases children
  {
    if |children| > 1 {
      BestChildLegal(children[1..], depth);
    }
  }
}
