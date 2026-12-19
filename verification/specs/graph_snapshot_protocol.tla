---- MODULE graph_snapshot_protocol ----
EXTENDS Naturals, FiniteSets

CONSTANTS Readers, MaxWrites

VARIABLES mode, readerCount, graphVersion, writerActive,
          held, snapshotVersion, resultVersion, resultDetached

vars == <<mode, readerCount, graphVersion, writerActive,
          held, snapshotVersion, resultVersion, resultDetached>>

IdleReaders == { r \in Readers : ~held[r] }

Init ==
    /\ mode = "idle"
    /\ readerCount = 0
    /\ graphVersion = 0
    /\ writerActive = FALSE
    /\ held = [r \in Readers |-> FALSE]
    /\ snapshotVersion = [r \in Readers |-> 0]
    /\ resultVersion = [r \in Readers |-> 0]
    /\ resultDetached = [r \in Readers |-> FALSE]

BeginRead(r) ==
    /\ r \in Readers
    /\ ~held[r]
    /\ mode \in {"idle", "read"}
    /\ mode' = "read"
    /\ readerCount' = readerCount + 1
    /\ held' = [held EXCEPT ![r] = TRUE]
    /\ UNCHANGED <<graphVersion, writerActive, snapshotVersion,
                   resultVersion, resultDetached>>

Snapshot(r) ==
    /\ r \in Readers
    /\ held[r]
    /\ mode = "read"
    /\ ~writerActive
    /\ snapshotVersion' = [snapshotVersion EXCEPT ![r] = graphVersion]
    /\ resultDetached' = [resultDetached EXCEPT ![r] = FALSE]
    /\ UNCHANGED <<mode, readerCount, graphVersion, writerActive,
                   held, resultVersion>>

Query(r) ==
    /\ r \in Readers
    /\ held[r]
    /\ snapshotVersion[r] <= graphVersion
    /\ resultVersion' = [resultVersion EXCEPT ![r] = snapshotVersion[r]]
    /\ resultDetached' = [resultDetached EXCEPT ![r] = TRUE]
    /\ UNCHANGED <<mode, readerCount, graphVersion, writerActive,
                   held, snapshotVersion>>

EndRead(r) ==
    /\ r \in Readers
    /\ held[r]
    /\ readerCount > 0
    /\ held' = [held EXCEPT ![r] = FALSE]
    /\ readerCount' = readerCount - 1
    /\ mode' = IF readerCount = 1 THEN "idle" ELSE "read"
    /\ UNCHANGED <<graphVersion, writerActive, snapshotVersion,
                   resultVersion, resultDetached>>

BeginWrite ==
    /\ mode = "idle"
    /\ readerCount = 0
    /\ graphVersion < MaxWrites
    /\ mode' = "write"
    /\ writerActive' = TRUE
    /\ UNCHANGED <<readerCount, graphVersion, held, snapshotVersion,
                   resultVersion, resultDetached>>

CommitWrite ==
    /\ mode = "write"
    /\ writerActive
    /\ graphVersion < MaxWrites
    /\ graphVersion' = graphVersion + 1
    /\ UNCHANGED <<mode, readerCount, writerActive, held,
                   snapshotVersion, resultVersion, resultDetached>>

EndWrite ==
    /\ mode = "write"
    /\ writerActive
    /\ mode' = "idle"
    /\ writerActive' = FALSE
    /\ UNCHANGED <<readerCount, graphVersion, held, snapshotVersion,
                   resultVersion, resultDetached>>

Next ==
    \/ \E r \in Readers : BeginRead(r) \/ Snapshot(r) \/ Query(r) \/ EndRead(r)
    \/ BeginWrite \/ CommitWrite \/ EndWrite

Spec == Init /\ [][Next]_vars /\ WF_vars(EndWrite)

ReaderCountMatches ==
    readerCount = Cardinality({r \in Readers : held[r]})

ModeMatchesReaders ==
    /\ readerCount = 0 => mode \in {"idle", "write"}
    /\ readerCount > 0 => mode = "read"

WriterExclusion ==
    writerActive => mode = "write" /\ readerCount = 0 /\ \A r \in Readers : ~held[r]

SnapshotLinearizable ==
    \A r \in Readers : held[r] => snapshotVersion[r] <= graphVersion

PublishedResultsImmutable ==
    \A r \in Readers : resultDetached[r] => resultVersion[r] <= graphVersion

BoundedVersion == graphVersion <= MaxWrites
====
