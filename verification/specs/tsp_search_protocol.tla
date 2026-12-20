---- MODULE tsp_search_protocol ----
EXTENDS Naturals, Sequences, FiniteSets

Tours == {<<0, 1, 2>>, <<0, 2, 1>>, <<1, 0, 2>>,
          <<1, 2, 0>>, <<2, 0, 1>>, <<2, 1, 0>>}

Cost(tour) ==
    CASE tour = <<0, 1, 2>> -> 5
      [] tour = <<0, 2, 1>> -> 7
      [] tour = <<1, 0, 2>> -> 9
      [] tour = <<1, 2, 0>> -> 11
      [] tour = <<2, 0, 1>> -> 13
      [] OTHER -> 15

Minimum(values) == CHOOSE value \in values : \A other \in values : value <= other

VARIABLES pending, visited, incumbent, bestCost
vars == <<pending, visited, incumbent, bestCost>>

Init ==
    /\ pending = Tours
    /\ visited = {}
    /\ incumbent = <<0, 0, 0>>
    /\ bestCost = 16

Examine ==
    /\ pending /= {}
    /\ LET tour == CHOOSE candidate \in pending : TRUE IN
        /\ pending' = pending \ {tour}
        /\ visited' = visited \union {tour}
        /\ IF Cost(tour) < bestCost
            THEN /\ incumbent' = tour
                 /\ bestCost' = Cost(tour)
            ELSE UNCHANGED <<incumbent, bestCost>>

Prune ==
    /\ \E candidate \in pending : bestCost <= Cost(candidate)
    /\ LET tour == CHOOSE candidate \in pending : bestCost <= Cost(candidate) IN
        /\ bestCost <= Cost(tour)
        /\ pending' = pending \ {tour}
        /\ UNCHANGED <<visited, incumbent, bestCost>>

Next == Examine \/ Prune
Spec == Init /\ [][Next]_vars

Partition == pending \intersect visited = {} /\ pending \union visited \subseteq Tours
VisitedBound == visited \subseteq Tours
IncumbentBound == visited = {} => incumbent = <<0, 0, 0>> /\ bestCost = 16
IncumbentOptimal == visited /= {} =>
    /\ incumbent \in visited
    /\ bestCost = Cost(incumbent)
    /\ bestCost = Minimum({Cost(tour) : tour \in visited})
PruningSound == \A tour \in Tours \ pending : tour \in visited \/ bestCost <= Cost(tour)
TerminalOptimal == pending = {} => bestCost = Minimum({Cost(tour) : tour \in Tours})

TypeOK == incumbent \in Tours \union {<<0, 0, 0>>} /\ bestCost \in 0..16
====
