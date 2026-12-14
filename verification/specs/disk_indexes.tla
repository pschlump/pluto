---------------------------- MODULE disk_structures ----------------------------
EXTENDS Integers

CONSTANTS Workers, Pages, Values, NoWorker

VARIABLES owner, locked, durable, cache, directory, generation, recovering, recovered

Init ==
    /\ owner = NoWorker /\ locked = {}
    /\ durable = [p \in Pages |-> 0] /\ cache = durable
    /\ directory = {} /\ generation = 0
    /\ recovering = FALSE /\ recovered = FALSE

Acquire(w) ==
    /\ owner = NoWorker /\ ~recovering /\ w \notin locked
    /\ owner' = w /\ locked' = locked \cup {w}
    /\ UNCHANGED <<durable, cache, directory, generation, recovering, recovered>>

Write(p, v) ==
    /\ owner # NoWorker /\ p \in Pages /\ v \in Values
    /\ cache' = [cache EXCEPT ![p] = v]
    /\ directory' = directory \cup {p}
    /\ recovered' = FALSE
    /\ UNCHANGED <<owner, locked, durable, generation, recovering>>

Commit ==
    /\ owner # NoWorker /\ durable' = cache
    /\ UNCHANGED <<owner, locked, cache, directory, generation, recovering, recovered>>

Release(w) ==
    /\ owner = w /\ locked' = locked \ {w} /\ owner' = NoWorker
    /\ UNCHANGED <<durable, cache, directory, generation, recovering, recovered>>

Crash ==
    /\ generation < 2
    /\ owner' = NoWorker /\ locked' = {}
    /\ generation' = generation + 1 /\ recovering' = TRUE /\ recovered' = FALSE
    /\ UNCHANGED <<durable, cache, directory>>

Recover(w) ==
    /\ recovering /\ owner = NoWorker /\ w \in Workers
    /\ cache' = durable /\ recovering' = FALSE /\ recovered' = TRUE
    /\ UNCHANGED <<owner, locked, durable, directory, generation>>

Next ==
    \/ \E w \in Workers: Acquire(w) \/ Release(w) \/ Recover(w)
    \/ \E p \in Pages, v \in Values: Write(p, v)
    \/ Commit \/ Crash \/ Recover(CHOOSE w \in Workers: TRUE)

Vars == <<owner, locked, durable, cache, directory, generation, recovering, recovered>>
Spec == Init /\ [][Next]_Vars

TypeOK ==
    /\ owner \in Workers \cup {NoWorker}
    /\ locked \subseteq Workers
    /\ directory \subseteq Pages
    /\ generation \in 0..2

SingleOwner == owner # NoWorker <=> locked # {}
CrashReleasesOwner == recovering => owner = NoWorker /\ locked = {}
RecoveryRestoresDurable == recovered => cache = durable
DirectoryBounds == directory \subseteq Pages
=============================================================================
