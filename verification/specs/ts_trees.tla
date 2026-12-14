----------------------------- MODULE ts_ordered -----------------------------
EXTENDS Integers, FiniteSets

CONSTANTS Workers, Keys, NoWorker

VARIABLES readers, writer, present, observed, snapshots

Init ==
    /\ readers = {}
    /\ writer = NoWorker
    /\ present = {}
    /\ observed = [w \in Workers |-> {}]
    /\ snapshots = [w \in Workers |-> {}]

AcquireRead(w) ==
    /\ w \notin readers
    /\ writer = NoWorker
    /\ readers' = readers \cup {w}
    /\ UNCHANGED <<writer, present, observed, snapshots>>

ReleaseRead(w) ==
    /\ w \in readers
    /\ readers' = readers \ {w}
    /\ UNCHANGED <<writer, present, observed, snapshots>>

Read(w) ==
    /\ w \in readers
    /\ observed' = [observed EXCEPT ![w] = present]
    /\ UNCHANGED <<readers, writer, present, snapshots>>

Snapshot(w) ==
    /\ w \in readers
    /\ snapshots' = [snapshots EXCEPT ![w] = present]
    /\ UNCHANGED <<readers, writer, present, observed>>

AcquireWrite(w) ==
    /\ writer = NoWorker
    /\ readers = {}
    /\ writer' = w
    /\ UNCHANGED <<readers, present, observed, snapshots>>

Insert(k) ==
    /\ writer # NoWorker
    /\ k \in Keys
    /\ present' = present \cup {k}
    /\ UNCHANGED <<readers, writer, observed, snapshots>>

ReleaseWrite ==
    /\ writer # NoWorker
    /\ writer' = NoWorker
    /\ UNCHANGED <<readers, present, observed, snapshots>>

Next ==
    \/ \E w \in Workers: AcquireRead(w) \/ ReleaseRead(w) \/ Read(w) \/ Snapshot(w)
    \/ \E w \in Workers: AcquireWrite(w)
    \/ \E k \in Keys: Insert(k)
    \/ ReleaseWrite

Vars == <<readers, writer, present, observed, snapshots>>
Spec == Init /\ [][Next]_Vars

TypeOK ==
    /\ readers \subseteq Workers
    /\ writer \in Workers \cup {NoWorker}
    /\ present \subseteq Keys
    /\ \A w \in Workers: observed[w] \subseteq Keys /\ snapshots[w] \subseteq Keys

MutualExclusion == writer # NoWorker => readers = {}
ReadRefinement == \A w \in Workers: observed[w] \subseteq present
OrderedSnapshotRefinement == \A w \in Workers: snapshots[w] \subseteq present
=============================================================================
