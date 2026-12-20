---- MODULE game_search_protocol ----
EXTENDS Integers, Sequences

CONSTANTS MaxDepth, Positions
ASSUME MaxDepth = 3
ASSUME Positions = 0..6

VARIABLES initial, position, stack, cancelRequested, finished
vars == <<initial, position, stack, cancelRequested, finished>>

Init ==
    /\ initial \in Positions
    /\ position = initial
    /\ stack = << >>
    /\ cancelRequested = FALSE
    /\ finished = FALSE

Apply(move) ==
    /\ ~finished
    /\ ~cancelRequested
    /\ Len(stack) < MaxDepth
    /\ move \in Positions
    /\ stack' = Append(stack, position)
    /\ position' = move
    /\ UNCHANGED <<initial, cancelRequested, finished>>

Undo ==
    /\ ~finished
    /\ stack # << >>
    /\ position' = stack[Len(stack)]
    /\ stack' = SubSeq(stack, 1, Len(stack) - 1)
    /\ UNCHANGED <<initial, cancelRequested, finished>>

RequestCancellation ==
    /\ ~finished
    /\ cancelRequested' = TRUE
    /\ UNCHANGED <<initial, position, stack, finished>>

Finish ==
    /\ ~finished
    /\ stack = << >>
    /\ position = initial
    /\ finished' = TRUE
    /\ UNCHANGED <<initial, position, stack, cancelRequested>>

Next == (\E move \in Positions: Apply(move)) \/ Undo \/ RequestCancellation \/ Finish

StackBounds == Len(stack) <= MaxDepth
Restoration == finished => position = initial /\ stack = << >>
CancellationStopsApply == cancelRequested => ~ENABLED \E move \in Positions: Apply(move)
HistoryIsPreviousPositions ==
    \A i \in 1..Len(stack): stack[i] \in Positions

Spec == Init /\ [][Next]_vars
====
