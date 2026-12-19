---- MODULE b_tree_ownership ----
EXTENDS FiniteSets

CONSTANTS Nodes

VARIABLES nodes, active, phase

vars == <<nodes, active, phase>>
Trees == {"original", "left", "right", "joined"}

Init ==
    /\ nodes = [t \in Trees |-> IF t = "original" THEN Nodes ELSE {}]
    /\ active = [t \in Trees |-> t = "original"]
    /\ phase = "source"

Split ==
    /\ phase = "source"
    /\ active.original
    /\ \E leftNodes \in SUBSET Nodes :
        /\ nodes' = [nodes EXCEPT
              !.left = leftNodes,
              !.right = Nodes \ leftNodes]
        /\ active' = [active EXCEPT
              !.original = FALSE, !.left = TRUE, !.right = TRUE]
        /\ phase' = "split"

Join ==
    /\ phase = "split"
    /\ active.left /\ active.right
    /\ nodes' = [nodes EXCEPT !.joined = nodes.left \union nodes.right]
    /\ active' = [active EXCEPT
          !.left = FALSE, !.right = FALSE, !.joined = TRUE]
    /\ phase' = "joined"

Next == Split \/ Join
Spec == Init /\ [][Next]_vars

TypeOK ==
    /\ \A t \in Trees : nodes[t] \subseteq Nodes
    /\ phase \in {"source", "split", "joined"}

ActiveTreesDisjoint ==
    \A a, b \in Trees : a # b /\ active[a] /\ active[b] =>
        nodes[a] \intersect nodes[b] = {}

SplitPartitionsSource ==
    phase \in {"split", "joined"} =>
        /\ nodes.left \union nodes.right = Nodes
        /\ nodes.left \intersect nodes.right = {}
        /\ ~active.original

JoinConservesNodes ==
    phase = "joined" =>
        /\ nodes.joined = Nodes
        /\ active.joined
        /\ ~active.left /\ ~active.right

ConsumedInputsCannotJoin ==
    phase = "source" => ~active.left /\ ~active.right /\ ~active.joined
====
