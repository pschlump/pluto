---- MODULE cache_intern ----
EXTENDS Integers

CONSTANTS Keys, Values, Workers, NoValue
ASSUME NoValue \notin Values

VARIABLES cacheState, internValue, pc, result

CacheStates == {"missing", "loading", "present"}
Class == "class"

Candidate(w) == IF w = "w1" THEN "v1" ELSE "v2"

TypeOK ==
    /\ cacheState \in [Keys -> CacheStates]
    /\ internValue \in Values \cup {NoValue}
    /\ pc \in [Workers -> {"idle", "read", "publish", "done"}]
    /\ result \in [Workers -> Values \cup {NoValue}]

Init ==
    /\ cacheState = [k \in Keys |-> "missing"]
    /\ internValue = NoValue
    /\ pc = [w \in Workers |-> "idle"]
    /\ result = [w \in Workers |-> NoValue]

StartLoad(k) ==
    /\ cacheState[k] = "missing"
    /\ cacheState' = [cacheState EXCEPT ![k] = "loading"]
    /\ UNCHANGED <<internValue, pc, result>>

FinishLoad(k) ==
    /\ cacheState[k] = "loading"
    /\ cacheState' = [cacheState EXCEPT ![k] = "present"]
    /\ UNCHANGED <<internValue, pc, result>>

Evict(k) ==
    /\ cacheState[k] = "present"
    /\ cacheState' = [cacheState EXCEPT ![k] = "missing"]
    /\ UNCHANGED <<internValue, pc, result>>

InternStart(w) ==
    /\ pc[w] = "idle"
    /\ pc' = [pc EXCEPT ![w] = "read"]
    /\ UNCHANGED <<cacheState, internValue, result>>

InternRead(w) ==
    /\ pc[w] = "read"
    /\ IF internValue = NoValue
       THEN /\ pc' = [pc EXCEPT ![w] = "publish"]
            /\ result' = result
       ELSE /\ pc' = [pc EXCEPT ![w] = "done"]
            /\ result' = [result EXCEPT ![w] = internValue]
    /\ UNCHANGED <<cacheState, internValue>>

InternPublish(w) ==
    /\ pc[w] = "publish"
    /\ pc' = [pc EXCEPT ![w] = "done"]
    /\ IF internValue = NoValue
       THEN /\ internValue' = Candidate(w)
            /\ result' = [result EXCEPT ![w] = Candidate(w)]
       ELSE /\ result' = [result EXCEPT ![w] = internValue]
            /\ internValue' = internValue
    /\ UNCHANGED cacheState

Next ==
    \/ \E k \in Keys: StartLoad(k) \/ FinishLoad(k) \/ Evict(k)
    \/ \E w \in Workers: InternStart(w) \/ InternRead(w) \/ InternPublish(w)

Spec == Init /\ [][Next]_<<cacheState, internValue, pc, result>>

SingleFlight ==
    \A k \in Keys: cacheState[k] # "loading" \/ cacheState[k] # "present"

RepresentativeUnique ==
    /\ internValue \in Values \cup {NoValue}
    /\ \A w \in Workers: pc[w] = "done" => result[w] = internValue

CompletedReadHasRepresentative ==
    \A w \in Workers: pc[w] = "done" => result[w] \in Values
====
