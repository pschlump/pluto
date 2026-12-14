-------------------------- MODULE ts_hashes_graphs --------------------------
EXTENDS Integers, FiniteSets

CONSTANTS Workers, Keys, NoWorker

VARIABLES readers, writer, resizing, entries, edges, observed, snapshots

Init ==
    /\ readers = {}
    /\ writer = NoWorker
    /\ resizing = FALSE
    /\ entries = {}
    /\ edges = {}
    /\ observed = [w \in Workers |-> {}]
    /\ snapshots = [w \in Workers |-> {}]

AcquireRead(w) ==
    /\ w \notin readers /\ writer = NoWorker
    /\ readers' = readers \cup {w}
    /\ UNCHANGED <<writer, resizing, entries, edges, observed, snapshots>>

ReleaseRead(w) ==
    /\ w \in readers
    /\ readers' = readers \ {w}
    /\ UNCHANGED <<writer, resizing, entries, edges, observed, snapshots>>

Read(w) ==
    /\ w \in readers
    /\ observed' = [observed EXCEPT ![w] = entries]
    /\ UNCHANGED <<readers, writer, resizing, entries, edges, snapshots>>

Snapshot(w) ==
    /\ w \in readers
    /\ snapshots' = [snapshots EXCEPT ![w] = entries]
    /\ UNCHANGED <<readers, writer, resizing, entries, edges, observed>>

AcquireWrite(w) ==
    /\ writer = NoWorker /\ readers = {}
    /\ writer' = w
    /\ UNCHANGED <<readers, resizing, entries, edges, observed, snapshots>>

Put(k) ==
    /\ writer # NoWorker /\ k \in Keys
    /\ entries' = entries \cup {k}
    /\ UNCHANGED <<readers, writer, resizing, edges, observed, snapshots>>

MultiPut(a, b) ==
    /\ writer # NoWorker /\ a \in Keys /\ b \in Keys
    /\ entries' = entries \cup {a, b}
    /\ UNCHANGED <<readers, writer, resizing, edges, observed, snapshots>>

AddEdge(a, b) ==
    /\ writer # NoWorker /\ a \in Keys /\ b \in Keys
    /\ edges' = edges \cup {<<a, b>>}
    /\ UNCHANGED <<readers, writer, resizing, entries, observed, snapshots>>

ResizeStart ==
    /\ writer # NoWorker /\ ~resizing
    /\ resizing' = TRUE
    /\ UNCHANGED <<readers, writer, entries, edges, observed, snapshots>>

ResizeEnd ==
    /\ resizing
    /\ resizing' = FALSE
    /\ UNCHANGED <<readers, writer, entries, edges, observed, snapshots>>

ReleaseWrite ==
    /\ writer # NoWorker /\ ~resizing
    /\ writer' = NoWorker
    /\ UNCHANGED <<readers, resizing, entries, edges, observed, snapshots>>

Next ==
    \/ \E w \in Workers: AcquireRead(w) \/ ReleaseRead(w) \/ Read(w) \/ Snapshot(w) \/ AcquireWrite(w)
    \/ \E a, b \in Keys: MultiPut(a, b) \/ AddEdge(a, b)
    \/ \E k \in Keys: Put(k)
    \/ ResizeStart \/ ResizeEnd \/ ReleaseWrite

Vars == <<readers, writer, resizing, entries, edges, observed, snapshots>>
Spec == Init /\ [][Next]_Vars

TypeOK ==
    /\ readers \subseteq Workers
    /\ writer \in Workers \cup {NoWorker}
    /\ entries \subseteq Keys
    /\ edges \subseteq Keys \X Keys

MutualExclusion == writer # NoWorker => readers = {}
ResizeSafety == resizing => writer # NoWorker /\ readers = {}
ReadRefinement == \A w \in Workers: observed[w] \subseteq entries
SnapshotRefinement == \A w \in Workers: snapshots[w] \subseteq entries
=============================================================================
