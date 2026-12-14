---- MODULE ts_linear ----
EXTENDS Integers

CONSTANTS Workers, NoWorker
VARIABLES owner, value, pc, observed, snapshot

Init ==
    /\ owner = NoWorker
    /\ value = 0
    /\ pc = [w \in Workers |-> "idle"]
    /\ observed = [w \in Workers |-> -1]
    /\ snapshot = [w \in Workers |-> -1]

Acquire(w, operation) ==
    /\ pc[w] = "idle" /\ owner = NoWorker
    /\ owner' = w /\ pc' = [pc EXCEPT ![w] = operation]
    /\ UNCHANGED <<value, observed, snapshot>>

Read(w) ==
    /\ pc[w] = "read" /\ owner = w
    /\ observed' = [observed EXCEPT ![w] = value]
    /\ owner' = NoWorker /\ pc' = [pc EXCEPT ![w] = "idle"]
    /\ UNCHANGED <<value, snapshot>>

Write(w) ==
    /\ pc[w] = "write" /\ owner = w
    /\ value' = IF value < 3 THEN value + 1 ELSE value
    /\ owner' = NoWorker /\ pc' = [pc EXCEPT ![w] = "idle"]
    /\ UNCHANGED <<observed, snapshot>>

Snapshot(w) ==
    /\ pc[w] = "snapshot" /\ owner = w
    /\ snapshot' = [snapshot EXCEPT ![w] = value]
    /\ owner' = NoWorker /\ pc' = [pc EXCEPT ![w] = "idle"]
    /\ UNCHANGED <<value, observed>>

Next == \E w \in Workers:
    \/ Acquire(w, "read") \/ Acquire(w, "write") \/ Acquire(w, "snapshot")
    \/ Read(w) \/ Write(w) \/ Snapshot(w)

Spec == Init /\ [][Next]_<<owner, value, pc, observed, snapshot>>

TypeOK ==
    /\ owner \in Workers \cup {NoWorker}
    /\ value \in 0..3
    /\ pc \in [Workers -> {"idle", "read", "write", "snapshot"}]
    /\ observed \in [Workers -> -1..3]
    /\ snapshot \in [Workers -> -1..3]

MutualExclusion == \A w \in Workers: pc[w] # "idle" => owner = w
SnapshotStable == \A w \in Workers: snapshot[w] >= 0 => snapshot[w] <= value
ReadInPastOrPresent == \A w \in Workers: observed[w] >= 0 => observed[w] <= value
====
