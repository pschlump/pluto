----------------------------- MODULE disk_database -----------------------------
EXTENDS Integers

CONSTANTS IDs, Names, Slots, NoSlot

VARIABLES owner, eqIndex, ordIndex, slotID, slotName, live, crashes, recovering

Init ==
    /\ owner = FALSE
    /\ eqIndex = [id \in IDs |-> NoSlot] /\ ordIndex = [n \in Names |-> NoSlot]
    /\ slotID = [s \in Slots |-> 0] /\ slotName = [s \in Slots |-> 0]
    /\ live = {} /\ crashes = 0 /\ recovering = FALSE

Acquire == ~owner /\ ~recovering /\ owner' = TRUE /\ UNCHANGED <<eqIndex, ordIndex, slotID, slotName, live, crashes, recovering>>
Release == owner /\ owner' = FALSE /\ UNCHANGED <<eqIndex, ordIndex, slotID, slotName, live, crashes, recovering>>

Allocate(id, name, slot) ==
    /\ owner /\ slot \notin live
    /\ eqIndex[id] = NoSlot /\ ordIndex[name] = NoSlot
    /\ \A other \in Slots: slotID[other] # id /\ slotName[other] # name
    /\ slotID' = [slotID EXCEPT ![slot] = id]
    /\ slotName' = [slotName EXCEPT ![slot] = name]
    /\ UNCHANGED <<owner, eqIndex, ordIndex, live, crashes, recovering>>

WriteEq(id) ==
    /\ owner /\ \E slot \in Slots: slotID[slot] = id /\ slot \notin live
    /\ eqIndex' = [eqIndex EXCEPT ![id] = CHOOSE slot \in Slots: slotID[slot] = id /\ slot \notin live]
    /\ UNCHANGED <<owner, ordIndex, slotID, slotName, live, crashes, recovering>>

WriteName(name) ==
    /\ owner /\ \E slot \in Slots: slotName[slot] = name /\ slot \notin live
    /\ ordIndex' = [ordIndex EXCEPT ![name] = CHOOSE slot \in Slots: slotName[slot] = name /\ slot \notin live]
    /\ UNCHANGED <<owner, eqIndex, slotID, slotName, live, crashes, recovering>>

Publish(slot) ==
    /\ owner /\ slot \notin live
    /\ slotID[slot] # 0 /\ slotName[slot] # 0
    /\ eqIndex[slotID[slot]] = slot /\ ordIndex[slotName[slot]] = slot
    /\ live' = live \cup {slot}
    /\ UNCHANGED <<owner, eqIndex, ordIndex, slotID, slotName, crashes, recovering>>

RepairEq(id) ==
    /\ owner /\ eqIndex[id] # NoSlot
    /\ LET slot == eqIndex[id] IN slot \notin live \/ slotID[slot] # id
    /\ eqIndex' = [eqIndex EXCEPT ![id] = NoSlot]
    /\ UNCHANGED <<owner, ordIndex, slotID, slotName, live, crashes, recovering>>

RepairName(name) ==
    /\ owner /\ ordIndex[name] # NoSlot
    /\ LET slot == ordIndex[name] IN slot \notin live \/ slotName[slot] # name
    /\ ordIndex' = [ordIndex EXCEPT ![name] = NoSlot]
    /\ UNCHANGED <<owner, eqIndex, slotID, slotName, live, crashes, recovering>>

DeleteEq(id) ==
    /\ owner /\ eqIndex[id] # NoSlot
    /\ eqIndex' = [eqIndex EXCEPT ![id] = NoSlot]
    /\ UNCHANGED <<owner, ordIndex, slotID, slotName, live, crashes, recovering>>

DeleteName(name) ==
    /\ owner /\ ordIndex[name] # NoSlot
    /\ ordIndex' = [ordIndex EXCEPT ![name] = NoSlot]
    /\ UNCHANGED <<owner, eqIndex, slotID, slotName, live, crashes, recovering>>

Free(slot) ==
    /\ owner /\ slot \in live
    /\ eqIndex[slotID[slot]] = NoSlot /\ ordIndex[slotName[slot]] = NoSlot
    /\ live' = live \ {slot}
    /\ UNCHANGED <<owner, eqIndex, ordIndex, slotID, slotName, crashes, recovering>>

Crash ==
    /\ crashes < 1 /\ owner' = FALSE /\ crashes' = crashes + 1 /\ recovering' = TRUE
    /\ UNCHANGED <<eqIndex, ordIndex, slotID, slotName, live>>

Recover ==
    /\ recovering /\ recovering' = FALSE
    /\ UNCHANGED <<owner, eqIndex, ordIndex, slotID, slotName, live, crashes>>

Next ==
    \/ Acquire \/ Release \/ Crash \/ Recover
    \/ \E id \in IDs, name \in Names, slot \in Slots: Allocate(id, name, slot)
    \/ \E id \in IDs: WriteEq(id) \/ RepairEq(id) \/ DeleteEq(id)
    \/ \E name \in Names: WriteName(name) \/ RepairName(name) \/ DeleteName(name)
    \/ \E slot \in Slots: Publish(slot) \/ Free(slot)

Vars == <<owner, eqIndex, ordIndex, slotID, slotName, live, crashes, recovering>>
Spec == Init /\ [][Next]_Vars

LiveSlotIndexed ==
    \A slot \in live:
        /\ eqIndex[slotID[slot]] \in {slot, NoSlot}
        /\ ordIndex[slotName[slot]] \in {slot, NoSlot}

LiveRecordsUnique ==
    \A a, b \in live: a # b => slotID[a] # slotID[b] /\ slotName[a] # slotName[b]

IndexBounds ==
    /\ \A id \in IDs: eqIndex[id] \in Slots \cup {NoSlot}
    /\ \A name \in Names: ordIndex[name] \in Slots \cup {NoSlot}

CrashReleasesOwner == recovering => ~owner
=============================================================================
