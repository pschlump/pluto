---------------------- MODULE ts_caches_probabilistic ----------------------
EXTENDS Integers, FiniteSets

CONSTANTS Workers, Slots, Events, NoWorker

VARIABLES readers, writer, bits, snapshots, cachedCount, epoch, ring, accepted

Init ==
    /\ readers = {} /\ writer = NoWorker
    /\ bits = {} /\ snapshots = [w \in Workers |-> {}] /\ cachedCount = 0
    /\ epoch = 0 /\ ring = {} /\ accepted = {}

AcquireRead(w) ==
    /\ w \notin readers /\ writer = NoWorker
    /\ readers' = readers \cup {w}
    /\ UNCHANGED <<writer, bits, snapshots, cachedCount, epoch, ring, accepted>>

ReleaseRead(w) ==
    /\ w \in readers /\ readers' = readers \ {w}
    /\ UNCHANGED <<writer, bits, snapshots, cachedCount, epoch, ring, accepted>>

Snapshot(w) ==
    /\ w \in readers
    /\ snapshots' = [snapshots EXCEPT ![w] = bits]
    /\ UNCHANGED <<readers, writer, bits, cachedCount, epoch, ring, accepted>>

AcquireWrite(w) ==
    /\ writer = NoWorker /\ readers = {} /\ writer' = w
    /\ UNCHANGED <<readers, bits, snapshots, cachedCount, epoch, ring, accepted>>

AddBit(s) ==
    /\ writer # NoWorker /\ s \in Slots
    /\ bits' = bits \cup {s}
    /\ cachedCount' = Cardinality(bits \cup {s})
    /\ UNCHANGED <<readers, writer, snapshots, epoch, ring, accepted>>

Merge(other) ==
    /\ writer # NoWorker /\ other \in SUBSET Slots
    /\ bits' = bits \cup other
    /\ cachedCount' = Cardinality(bits \cup other)
    /\ UNCHANGED <<readers, writer, snapshots, epoch, ring, accepted>>

Publish(e) ==
    /\ writer # NoWorker /\ e \in Events
    /\ ring' = ring \cup {<<e, epoch>>}
    /\ UNCHANGED <<readers, writer, bits, snapshots, cachedCount, epoch, accepted>>

Deliver(e, stamp) ==
    /\ <<e, stamp>> \in ring
    /\ stamp = epoch
    /\ accepted' = accepted \cup {<<e, stamp>>}
    /\ UNCHANGED <<readers, writer, bits, snapshots, cachedCount, epoch, ring>>

AdvanceEpoch ==
    /\ writer # NoWorker /\ epoch < 1
    /\ epoch' = epoch + 1 /\ ring' = {} /\ accepted' = {}
    /\ UNCHANGED <<readers, writer, bits, snapshots, cachedCount>>

ReleaseWrite ==
    /\ writer # NoWorker /\ writer' = NoWorker
    /\ UNCHANGED <<readers, bits, snapshots, cachedCount, epoch, ring, accepted>>

Next ==
    \/ \E w \in Workers: AcquireRead(w) \/ ReleaseRead(w) \/ Snapshot(w) \/ AcquireWrite(w)
    \/ \E s \in Slots: AddBit(s)
    \/ \E other \in SUBSET Slots: Merge(other)
    \/ \E e \in Events: Publish(e)
    \/ \E e \in Events, stamp \in 0..1: Deliver(e, stamp)
    \/ AdvanceEpoch \/ ReleaseWrite

Vars == <<readers, writer, bits, snapshots, cachedCount, epoch, ring, accepted>>
Spec == Init /\ [][Next]_Vars

TypeOK ==
    /\ readers \subseteq Workers /\ writer \in Workers \cup {NoWorker}
    /\ bits \subseteq Slots /\ cachedCount \in 0..Cardinality(Slots)
    /\ epoch \in 0..1

MutualExclusion == writer # NoWorker => readers = {}
AtomicCountCache == cachedCount = Cardinality(bits)
MergeSnapshotRefinement == \A w \in Workers: snapshots[w] \subseteq bits
StaleEventSuppression == \A event \in accepted: event[2] = epoch
=============================================================================
