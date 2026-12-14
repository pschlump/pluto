---------------------- MODULE ts_new_twins ----------------------
EXTENDS Integers, FiniteSets

CONSTANTS Workers, Values, NoWorker

VARIABLES readers, writer, bits, fingerprints, snapshots, leftSnapshot, rightSnapshot, algebraResult

Init ==
    /\ readers = {} /\ writer = NoWorker
    /\ bits = {} /\ fingerprints = 0
    /\ snapshots = [w \in Workers |-> {}]
    /\ leftSnapshot = {} /\ rightSnapshot = {} /\ algebraResult = {}

AcquireRead(w) ==
    /\ w \notin readers /\ writer = NoWorker
    /\ readers' = readers \cup {w}
    /\ UNCHANGED <<writer, bits, fingerprints, snapshots, leftSnapshot, rightSnapshot, algebraResult>>

ReleaseRead(w) ==
    /\ w \in readers /\ readers' = readers \ {w}
    /\ UNCHANGED <<writer, bits, fingerprints, snapshots, leftSnapshot, rightSnapshot, algebraResult>>

Snapshot(w) ==
    /\ w \in readers
    /\ snapshots' = [snapshots EXCEPT ![w] = bits]
    /\ UNCHANGED <<readers, writer, bits, fingerprints, leftSnapshot, rightSnapshot, algebraResult>>

SnapshotLeft(w) ==
    /\ w \in readers /\ leftSnapshot' = bits
    /\ UNCHANGED <<readers, writer, bits, fingerprints, snapshots, rightSnapshot, algebraResult>>

SnapshotRight(w) ==
    /\ w \in readers /\ rightSnapshot' = bits
    /\ UNCHANGED <<readers, writer, bits, fingerprints, snapshots, leftSnapshot, algebraResult>>

ComputeUnion ==
    /\ algebraResult' = leftSnapshot \cup rightSnapshot
    /\ UNCHANGED <<readers, writer, bits, fingerprints, snapshots, leftSnapshot, rightSnapshot>>

AcquireWrite(w) ==
    /\ writer = NoWorker /\ readers = {} /\ writer' = w
    /\ UNCHANGED <<readers, bits, fingerprints, snapshots, leftSnapshot, rightSnapshot, algebraResult>>

AddBit(value) ==
    /\ writer # NoWorker /\ value \in Values
    /\ bits' = bits \cup {value}
    /\ UNCHANGED <<readers, writer, fingerprints, snapshots, leftSnapshot, rightSnapshot, algebraResult>>

InsertFingerprint ==
    /\ writer # NoWorker /\ fingerprints < 2
    /\ fingerprints' = fingerprints + 1
    /\ UNCHANGED <<readers, writer, bits, snapshots, leftSnapshot, rightSnapshot, algebraResult>>

CompoundWrite(value) ==
    /\ writer # NoWorker /\ value \in Values /\ fingerprints < 2
    /\ bits' = bits \cup {value} /\ fingerprints' = fingerprints + 1
    /\ UNCHANGED <<readers, writer, snapshots, leftSnapshot, rightSnapshot, algebraResult>>

ReleaseWrite ==
    /\ writer # NoWorker /\ writer' = NoWorker
    /\ UNCHANGED <<readers, bits, fingerprints, snapshots, leftSnapshot, rightSnapshot, algebraResult>>

Next ==
    \/ \E w \in Workers:
        AcquireRead(w) \/ ReleaseRead(w) \/ Snapshot(w) \/
        SnapshotLeft(w) \/ SnapshotRight(w) \/ AcquireWrite(w)
    \/ \E value \in Values: AddBit(value) \/ CompoundWrite(value)
    \/ InsertFingerprint \/ ComputeUnion \/ ReleaseWrite

Vars == <<readers, writer, bits, fingerprints, snapshots, leftSnapshot, rightSnapshot, algebraResult>>
Spec == Init /\ [][Next]_Vars

TypeOK ==
    /\ readers \subseteq Workers /\ writer \in Workers \cup {NoWorker}
    /\ bits \subseteq Values /\ fingerprints \in 0..2
    /\ leftSnapshot \subseteq Values /\ rightSnapshot \subseteq Values

MutualExclusion == writer # NoWorker => readers = {}
SnapshotRefinement == \A w \in Workers: snapshots[w] \subseteq Values
AlgebraBounded == algebraResult \subseteq Values
=============================================================================
