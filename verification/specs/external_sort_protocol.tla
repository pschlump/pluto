---- MODULE external_sort_protocol ----
EXTENDS Naturals, FiniteSets

CONSTANTS MaxRuns, MaxFanIn
ASSUME MaxRuns \in Nat /\ MaxRuns > 0
ASSUME MaxFanIn \in Nat /\ MaxFanIn >= 2

VARIABLES state, nextID, liveRuns, openRuns, workspace, output, cancelled
vars == <<state, nextID, liveRuns, openRuns, workspace, output, cancelled>>

RunIDs == 0..MaxRuns
States == {"idle", "running", "streaming", "done", "failed", "terminated"}

Init ==
  /\ state = "idle"
  /\ nextID = 0
  /\ liveRuns = {}
  /\ openRuns = {}
  /\ workspace = FALSE
  /\ output = "none"
  /\ cancelled = FALSE

CreateWorkspace ==
  /\ state = "idle"
  /\ state' = "running"
  /\ workspace' = TRUE
  /\ UNCHANGED <<nextID, liveRuns, openRuns, output, cancelled>>

MakeRun ==
  /\ state = "running"
  /\ nextID < MaxRuns
  /\ nextID \notin liveRuns
  /\ liveRuns' = liveRuns \union {nextID}
  /\ nextID' = nextID + 1
  /\ UNCHANGED <<state, openRuns, workspace, output, cancelled>>

StartMerge(group) ==
  /\ state = "running"
  /\ openRuns = {}
  /\ group \in SUBSET liveRuns
  /\ Cardinality(group) >= 1
  /\ Cardinality(group) <= MaxFanIn
  /\ openRuns' = group
  /\ UNCHANGED <<state, nextID, liveRuns, workspace, output, cancelled>>

FinishMerge ==
  /\ state = "running"
  /\ openRuns /= {}
  /\ nextID < MaxRuns
  /\ nextID \notin liveRuns
  /\ liveRuns' = (liveRuns \ openRuns) \union {nextID}
  /\ nextID' = nextID + 1
  /\ openRuns' = {}
  /\ UNCHANGED <<state, workspace, output, cancelled>>

StartFinal ==
  /\ state = "running"
  /\ openRuns = {}
  /\ Cardinality(liveRuns) = 1
  /\ state' = "streaming"
  /\ output' = "open"
  /\ UNCHANGED <<nextID, liveRuns, openRuns, workspace, cancelled>>

WriteFinal ==
  /\ state = "streaming"
  /\ output = "open"
  /\ UNCHANGED vars

CompleteFinal ==
  /\ state = "streaming"
  /\ output = "open"
  /\ state' = "done"
  /\ output' = "closed"
  /\ UNCHANGED <<nextID, liveRuns, openRuns, workspace, cancelled>>

Fail ==
  /\ state \in {"running", "streaming"}
  /\ state' = "failed"
  /\ openRuns' = {}
  /\ output' = IF output = "open" THEN "closed" ELSE output
  /\ UNCHANGED <<nextID, liveRuns, workspace, cancelled>>

Cancel ==
  /\ state \in {"running", "streaming"}
  /\ cancelled' = TRUE
  /\ state' = "failed"
  /\ openRuns' = {}
  /\ output' = IF output = "open" THEN "closed" ELSE output
  /\ UNCHANGED <<nextID, liveRuns, workspace>>

Cleanup ==
  /\ state \in {"done", "failed"}
  /\ state' = "terminated"
  /\ liveRuns' = {}
  /\ openRuns' = {}
  /\ workspace' = FALSE
  /\ output' = IF output = "open" THEN "closed" ELSE output
  /\ UNCHANGED <<nextID, cancelled>>

Next ==
  \/ CreateWorkspace
  \/ MakeRun
  \/ \E group \in SUBSET RunIDs: StartMerge(group)
  \/ FinishMerge
  \/ StartFinal
  \/ WriteFinal
  \/ CompleteFinal
  \/ Fail
  \/ Cancel
  \/ Cleanup

TypeOK ==
  /\ state \in States
  /\ nextID \in 0..MaxRuns
  /\ liveRuns \in SUBSET RunIDs
  /\ openRuns \in SUBSET liveRuns
  /\ workspace \in BOOLEAN
  /\ output \in {"none", "open", "closed"}
  /\ cancelled \in BOOLEAN

FreshNames == nextID \notin liveRuns
RunsFromIssuedNames == liveRuns \subseteq 0..nextID
MergeInputsClosed == state = "streaming" => openRuns = {}
FanInBound == Cardinality(openRuns) <= MaxFanIn
OutputBound == Cardinality(openRuns) + (IF output = "open" THEN 1 ELSE 0) <= MaxFanIn + 1
CancelledCloses == cancelled => state \in {"failed", "terminated"} /\ openRuns = {} /\ output /= "open"
CleanupComplete == state = "terminated" => ~workspace /\ liveRuns = {} /\ openRuns = {} /\ output /= "open"
WorkspaceLifetime == state \in {"running", "streaming", "done", "failed"} => workspace

Spec == Init /\ [][Next]_vars
====
