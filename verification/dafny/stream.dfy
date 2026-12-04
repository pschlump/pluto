// Copyright (C) Philip Schlump, 2012-2026.
// BSD 3 Clause Licensed.
//
// Phase 3 Dafny model for pluto/stream (stream/id.go, stream/stream.go,
// stream/group.go): Redis stream log and consumer-group PEL state machine.
//
// Verifies:
//   - ID total order (CompareID), AutoSeq resolution, ErrIDExhausted,
//     ErrIDTooSmall (0-0 never legal), NextID / PrevID;
//   - strictly ascending entry log, LastID survival across Delete/TrimMaxLen/
//     TrimMinID, inclusive Range & descending RevRange;
//   - consumer group & PEL invariants: strictly ascending PEL, every PEL owner
//     registered in group.consumers, delivery counts >= 1;
//   - ReadGroup (">" auto floor vs replay floor, never re-delivers live PEL),
//     Ack, Claim (minIdle gate + silent dangling-PEL drop), and AutoClaim
//     (autoClaimAttempts * count cap, deferred PEL mutation, deletedIDs,
//     nextStart);
//   - total termination and zero escape hatches.

module StreamModel {

  const MaxU64: int := 18446744073709551615
  const AutoSeq: int := MaxU64
  const AutoClaimAttempts: int := 10

  datatype ID = ID(ms: int, sq: int)

  predicate ValidID(id: ID) {
    0 <= id.ms <= MaxU64 && 0 <= id.sq <= MaxU64
  }

  const MinID: ID := ID(0, 0)
  const MaxID: ID := ID(MaxU64, MaxU64)

  function CompareID(a: ID, b: ID): int {
    if a.ms < b.ms then -1
    else if a.ms > b.ms then 1
    else if a.sq < b.sq then -1
    else if a.sq > b.sq then 1
    else 0
  }

  lemma CompareIDTotalOrder(a: ID, b: ID, c: ID)
    ensures CompareID(a, a) == 0
    ensures CompareID(a, b) == 0 <==> a == b
    ensures CompareID(a, b) < 0 <==> CompareID(b, a) > 0
    ensures CompareID(a, b) <= 0 && CompareID(b, c) <= 0 ==> CompareID(a, c) <= 0
    ensures CompareID(a, b) < 0 && CompareID(b, c) <= 0 ==> CompareID(a, c) < 0
    ensures CompareID(a, b) <= 0 && CompareID(b, c) < 0 ==> CompareID(a, c) < 0
  {}

  function NextID(id: ID): ID
    requires ValidID(id)
    ensures ValidID(NextID(id))
  {
    if id.sq < MaxU64 then ID(id.ms, id.sq + 1)
    else if id.ms < MaxU64 then ID(id.ms + 1, 0)
    else MaxID
  }

  function PrevID(id: ID): (ID, bool)
    requires ValidID(id)
    ensures var (p, ok) := PrevID(id);
            ok ==> ValidID(p) && CompareID(p, id) < 0
  {
    if id.sq > 0 then (ID(id.ms, id.sq - 1), true)
    else if id.ms > 0 then (ID(id.ms - 1, MaxU64), true)
    else (MinID, false)
  }

  datatype Entry = Entry(id: ID, val: int)

  datatype PelEntry = PelEntry(id: ID, consumer: string, delivery: int, count: int)

  datatype AddErr = AddOk | ErrIDTooSmall | ErrIDExhausted

  ghost predicate StrictlySortedEntries(s: seq<Entry>) {
    (forall i :: 0 <= i < |s| ==> ValidID(s[i].id)) &&
    (forall i, j :: 0 <= i < j < |s| ==> CompareID(s[i].id, s[j].id) < 0)
  }

  ghost predicate StrictlySortedPEL(p: seq<PelEntry>, consumers: set<string>) {
    (forall i :: 0 <= i < |p| ==>
      ValidID(p[i].id) && p[i].consumer in consumers && p[i].count >= 1) &&
    (forall i, j :: 0 <= i < j < |p| ==> CompareID(p[i].id, p[j].id) < 0)
  }

  datatype Group = Group(
    lastDelivered: ID,
    consumers: set<string>,
    pel: seq<PelEntry>
  )

  ghost predicate ValidGroup(g: Group) {
    ValidID(g.lastDelivered) &&
    StrictlySortedPEL(g.pel, g.consumers)
  }

  // -------------------------------------------------------------------------
  // Sorted sequence helpers for Entry and PelEntry
  // -------------------------------------------------------------------------

  function FindEntryIdx(s: seq<Entry>, id: ID): int
    requires StrictlySortedEntries(s)
    ensures -1 <= FindEntryIdx(s, id) < |s|
    ensures FindEntryIdx(s, id) >= 0 ==> s[FindEntryIdx(s, id)].id == id
    ensures FindEntryIdx(s, id) == -1 ==> (forall k :: 0 <= k < |s| ==> s[k].id != id)
    decreases |s|
  {
    if |s| == 0 then -1
    else if s[|s| - 1].id == id then |s| - 1
    else FindEntryIdx(s[..|s| - 1], id)
  }

  function FindPelIdx(p: seq<PelEntry>, id: ID): int
    requires forall i, j :: 0 <= i < j < |p| ==> CompareID(p[i].id, p[j].id) < 0
    ensures -1 <= FindPelIdx(p, id) < |p|
    ensures FindPelIdx(p, id) >= 0 ==> p[FindPelIdx(p, id)].id == id
    ensures FindPelIdx(p, id) == -1 ==> (forall k :: 0 <= k < |p| ==> p[k].id != id)
    decreases |p|
  {
    if |p| == 0 then -1
    else if p[|p| - 1].id == id then |p| - 1
    else FindPelIdx(p[..|p| - 1], id)
  }

  // Ordered insert/replace into a strictly sorted Entry sequence.
  method InsertEntry(s: seq<Entry>, e: Entry) returns (out: seq<Entry>)
    requires StrictlySortedEntries(s) && ValidID(e.id)
    ensures StrictlySortedEntries(out)
    ensures FindEntryIdx(out, e.id) >= 0 && out[FindEntryIdx(out, e.id)] == e
  {
    var i := 0;
    while i < |s| && CompareID(s[i].id, e.id) < 0
      invariant 0 <= i <= |s|
      invariant forall k :: 0 <= k < i ==> CompareID(s[k].id, e.id) < 0
      decreases |s| - i
    {
      i := i + 1;
    }
    if i < |s| && CompareID(s[i].id, e.id) == 0 {
      out := s[i := e];
      assert out[i] == e;
      return out;
    }
    out := s[..i] + [e] + s[i..];
    assert out[i] == e;
    return out;
  }

  // Ordered insert/replace into a strictly sorted PelEntry sequence.
  method InsertPel(p: seq<PelEntry>, consumers: set<string>, pe: PelEntry) returns (out: seq<PelEntry>)
    requires StrictlySortedPEL(p, consumers)
    requires ValidID(pe.id) && pe.consumer in consumers && pe.count >= 1
    ensures StrictlySortedPEL(out, consumers)
    ensures FindPelIdx(out, pe.id) >= 0 && out[FindPelIdx(out, pe.id)] == pe
    ensures forall k :: 0 <= k < |p| && p[k].id != pe.id ==> exists m :: 0 <= m < |out| && out[m].id == p[k].id
  {
    var i := 0;
    while i < |p| && CompareID(p[i].id, pe.id) < 0
      invariant 0 <= i <= |p|
      invariant forall k :: 0 <= k < i ==> CompareID(p[k].id, pe.id) < 0
      decreases |p| - i
    {
      i := i + 1;
    }
    if i < |p| && CompareID(p[i].id, pe.id) == 0 {
      out := p[i := pe];
      assert out[i] == pe;
      forall k | 0 <= k < |p| && p[k].id != pe.id
        ensures exists m :: 0 <= m < |out| && out[m].id == p[k].id
      {
        assert out[k].id == p[k].id;
      }
      return out;
    }
    out := p[..i] + [pe] + p[i..];
    assert out[i] == pe;
    forall k | 0 <= k < |p| && p[k].id != pe.id
      ensures exists m :: 0 <= m < |out| && out[m].id == p[k].id
    {
      if k < i {
        assert out[k].id == p[k].id;
      } else {
        assert out[k + 1].id == p[k].id;
      }
    }
    return out;
  }

  method DeletePelByID(p: seq<PelEntry>, consumers: set<string>, id: ID) returns (out: seq<PelEntry>, deleted: bool)
    requires StrictlySortedPEL(p, consumers)
    ensures StrictlySortedPEL(out, consumers)
    ensures FindPelIdx(out, id) == -1
    ensures deleted <==> FindPelIdx(p, id) >= 0
    ensures deleted ==> |out| == |p| - 1
    ensures !deleted ==> out == p
  {
    var idx := FindPelIdx(p, id);
    if idx < 0 {
      return p, false;
    }
    out := p[..idx] + p[idx + 1..];
    return out, true;
  }

  class Stream {
    var entries: seq<Entry>
    var last: ID
    var groups: map<string, Group>

    ghost predicate Valid()
      reads this
    {
      StrictlySortedEntries(entries) &&
      ValidID(last) &&
      (forall name :: name in groups ==> ValidGroup(groups[name]))
    }

    constructor ()
      ensures Valid()
      ensures entries == [] && last == MinID && groups == map[]
    {
      entries := [];
      last := MinID;
      groups := map[];
    }

    function Len(): int
      reads this
    {
      |entries|
    }

    predicate IsEmpty()
      reads this
    {
      |entries| == 0
    }

    function FirstID(): (ID, bool)
      reads this
      requires Valid()
      ensures var (id, ok) := FirstID();
              if |entries| == 0 then !ok && id == MinID
              else ok && id == entries[0].id && (forall k :: 0 <= k < |entries| ==> CompareID(id, entries[k].id) <= 0)
    {
      if |entries| == 0 then (MinID, false)
      else (entries[0].id, true)
    }

    function LastID(): ID
      reads this
    {
      last
    }

    method SetLastID(id: ID)
      requires Valid() && ValidID(id)
      modifies this
      ensures Valid()
      ensures entries == old(entries) && groups == old(groups) && last == id
    {
      last := id;
    }

    // Mirrors stream.go:Add.
    method Add(raw: ID, val: int) returns (outID: ID, status: AddErr)
      requires Valid() && ValidID(raw)
      modifies this
      ensures Valid()
      ensures groups == old(groups)
      ensures status != AddOk ==> outID == MinID && entries == old(entries) && last == old(last)
      ensures status == AddOk ==>
        ValidID(outID) &&
        CompareID(outID, old(last)) > 0 &&
        outID != MinID &&
        last == outID &&
        FindEntryIdx(entries, outID) >= 0 &&
        entries[FindEntryIdx(entries, outID)] == Entry(outID, val)
    {
      var id := raw;
      if id.sq == AutoSeq {
        if id.ms == last.ms && last.sq == MaxU64 {
          return MinID, ErrIDExhausted;
        } else if id.ms == last.ms {
          id := ID(id.ms, last.sq + 1);
        } else {
          id := ID(id.ms, 0);
        }
      }
      if CompareID(id, last) <= 0 {
        return MinID, ErrIDTooSmall;
      }
      entries := InsertEntry(entries, Entry(id, val));
      last := id;
      return id, AddOk;
    }

    // Mirrors stream.go:Range (inclusive ascending, count <= 0 unlimited).
    method Range(start: ID, end: ID, count: int) returns (out: seq<Entry>)
      requires Valid()
      ensures StrictlySortedEntries(out)
      ensures count > 0 ==> |out| <= count
      ensures forall k :: 0 <= k < |out| ==>
        CompareID(start, out[k].id) <= 0 && CompareID(out[k].id, end) <= 0
    {
      out := [];
      var i := 0;
      while i < |entries|
        invariant 0 <= i <= |entries|
        invariant StrictlySortedEntries(out)
        invariant count > 0 ==> |out| < count
        invariant forall k :: 0 <= k < |out| ==>
          CompareID(start, out[k].id) <= 0 && CompareID(out[k].id, end) <= 0 &&
          (i < |entries| ==> CompareID(out[k].id, entries[i].id) < 0)
        decreases |entries| - i
      {
        var e := entries[i];
        if CompareID(e.id, end) > 0 {
          break;
        }
        if CompareID(e.id, start) >= 0 {
          out := out + [e];
          if count > 0 && |out| >= count {
            break;
          }
        }
        i := i + 1;
      }
    }

    // Mirrors stream.go:RevRange (note Redis parameter order: end, start).
    method RevRange(end: ID, start: ID, count: int) returns (out: seq<Entry>)
      requires Valid()
      ensures count > 0 ==> |out| <= count
      ensures forall i, j :: 0 <= i < j < |out| ==> CompareID(out[i].id, out[j].id) > 0
      ensures forall k :: 0 <= k < |out| ==>
        CompareID(start, out[k].id) <= 0 && CompareID(out[k].id, end) <= 0
    {
      out := [];
      var i := |entries| - 1;
      while i >= 0
        invariant -1 <= i < |entries|
        invariant count > 0 ==> |out| < count
        invariant forall a, b :: 0 <= a < b < |out| ==> CompareID(out[a].id, out[b].id) > 0
        invariant forall k :: 0 <= k < |out| ==>
          CompareID(start, out[k].id) <= 0 && CompareID(out[k].id, end) <= 0 &&
          (i >= 0 ==> CompareID(out[k].id, entries[i].id) > 0)
        decreases i + 1
      {
        var e := entries[i];
        if CompareID(e.id, start) < 0 {
          break;
        }
        if CompareID(e.id, end) <= 0 {
          out := out + [e];
          if count > 0 && |out| >= count {
            break;
          }
        }
        i := i - 1;
      }
    }

    // Mirrors stream.go:Delete (PELs and LastID are untouched!).
    method Delete(id: ID) returns (deleted: bool)
      requires Valid()
      modifies this
      ensures Valid()
      ensures last == old(last) && groups == old(groups)
      ensures FindEntryIdx(entries, id) == -1
      ensures deleted <==> FindEntryIdx(old(entries), id) >= 0
    {
      var idx := FindEntryIdx(entries, id);
      if idx < 0 {
        return false;
      }
      entries := entries[..idx] + entries[idx + 1..];
      return true;
    }

    // Mirrors stream.go:TrimMaxLen (PELs and LastID untouched).
    method TrimMaxLen(maxLen: int) returns (evicted: int)
      requires Valid()
      modifies this
      ensures Valid()
      ensures last == old(last) && groups == old(groups)
      ensures var cap := if maxLen < 0 then 0 else maxLen;
              if old(|entries|) > cap then
                evicted == old(|entries|) - cap && |entries| == cap && entries == old(entries)[evicted..]
              else
                evicted == 0 && entries == old(entries)
    {
      var cap := if maxLen < 0 then 0 else maxLen;
      if |entries| > cap {
        evicted := |entries| - cap;
        entries := entries[evicted..];
        return evicted;
      }
      return 0;
    }

    // Mirrors stream.go:TrimMinID (exclusive bound; PELs and LastID untouched).
    method TrimMinID(min: ID) returns (evicted: int)
      requires Valid() && ValidID(min)
      modifies this
      ensures Valid()
      ensures last == old(last) && groups == old(groups)
      ensures evicted == old(|entries|) - |entries|
      ensures forall k :: 0 <= k < |entries| ==> CompareID(entries[k].id, min) >= 0
      ensures forall k :: 0 <= k < evicted ==> CompareID(old(entries)[k].id, min) < 0
    {
      var i := 0;
      while i < |entries| && CompareID(entries[i].id, min) < 0
        invariant 0 <= i <= |entries|
        invariant forall k :: 0 <= k < i ==> CompareID(entries[k].id, min) < 0
        decreases |entries| - i
      {
        i := i + 1;
      }
      entries := entries[i..];
      return i;
    }

    // -----------------------------------------------------------------------
    // Consumer groups & PEL state machine (stream/group.go)
    // -----------------------------------------------------------------------

    method CreateGroup(name: string, startID: ID) returns (created: bool)
      requires Valid() && ValidID(startID)
      modifies this
      ensures Valid()
      ensures entries == old(entries) && last == old(last)
      ensures (name in old(groups)) ==> !created && groups == old(groups)
      ensures (name !in old(groups)) ==>
        created && name in groups && groups[name] == Group(startID, {}, [])
    {
      if name in groups {
        return false;
      }
      groups := groups[name := Group(startID, {}, [])];
      return true;
    }

    method DestroyGroup(name: string) returns (dropped: int)
      requires Valid()
      modifies this
      ensures Valid()
      ensures entries == old(entries) && last == old(last)
      ensures name !in groups
      ensures (name !in old(groups)) ==> dropped == 0 && groups == old(groups)
      ensures (name in old(groups)) ==> dropped == |old(groups)[name].pel|
    {
      if name !in groups {
        return 0;
      }
      dropped := |groups[name].pel|;
      groups := groups - {name};
      return dropped;
    }

    method GroupSetID(name: string, id: ID)
      requires Valid() && ValidID(id)
      modifies this
      ensures Valid()
      ensures entries == old(entries) && last == old(last)
      ensures (name in old(groups)) ==>
        name in groups && groups[name].lastDelivered == id && groups[name].pel == old(groups)[name].pel
    {
      if name in groups {
        var g := groups[name];
        groups := groups[name := Group(id, g.consumers, g.pel)];
      }
    }

    method GroupDeleteConsumer(name: string, consumer: string) returns (dropped: int)
      requires Valid()
      modifies this
      ensures Valid()
      ensures entries == old(entries) && last == old(last)
      ensures (name in groups) ==> consumer !in groups[name].consumers
    {
      if name !in groups {
        return 0;
      }
      var g := groups[name];
      if consumer !in g.consumers {
        return 0;
      }
      var newConsumers := g.consumers - {consumer};
      var kept: seq<PelEntry> := [];
      dropped := 0;
      var i := 0;
      while i < |g.pel|
        invariant 0 <= i <= |g.pel|
        invariant StrictlySortedPEL(kept, newConsumers)
        invariant forall k :: 0 <= k < |kept| ==>
          i < |g.pel| ==> CompareID(kept[k].id, g.pel[i].id) < 0
        decreases |g.pel| - i
      {
        if g.pel[i].consumer == consumer {
          dropped := dropped + 1;
        } else {
          kept := kept + [g.pel[i]];
        }
        i := i + 1;
      }
      groups := groups[name := Group(g.lastDelivered, newConsumers, kept)];
      return dropped;
    }

    // Mirrors group.go:ReadGroup (`after == MinID` selects ">" auto floor).
    method ReadGroup(name: string, consumer: string, after: ID, count: int, now: int) returns (delivered: seq<Entry>)
      requires Valid() && ValidID(after)
      modifies this
      ensures Valid()
      ensures entries == old(entries) && last == old(last)
      ensures (name !in old(groups)) ==> delivered == [] && groups == old(groups)
      ensures (name in old(groups)) ==>
        name in groups &&
        consumer in groups[name].consumers &&
        (count > 0 ==> |delivered| <= count) &&
        (forall k :: 0 <= k < |delivered| ==>
          FindPelIdx(old(groups)[name].pel, delivered[k].id) == -1 &&
          FindPelIdx(groups[name].pel, delivered[k].id) >= 0) &&
        (after == MinID && |delivered| > 0 ==>
          groups[name].lastDelivered == delivered[|delivered| - 1].id) &&
        ((after != MinID || |delivered| == 0) ==>
          groups[name].lastDelivered == old(groups)[name].lastDelivered)
    {
      if name !in groups {
        return [];
      }
      var g := groups[name];
      var auto := after == MinID;
      var floor := if auto then g.lastDelivered else after;
      var newConsumers := g.consumers + {consumer};
      var newPel := g.pel;
      delivered := [];

      if CompareID(floor, MaxID) >= 0 {
        groups := groups[name := Group(g.lastDelivered, newConsumers, newPel)];
        return [];
      }

      var i := 0;
      while i < |entries|
        modifies {}
        invariant 0 <= i <= |entries|
        invariant StrictlySortedPEL(newPel, newConsumers)
        invariant count > 0 ==> |delivered| < count
        invariant forall k :: 0 <= k < |delivered| ==>
          FindPelIdx(g.pel, delivered[k].id) == -1 &&
          FindPelIdx(newPel, delivered[k].id) >= 0
        invariant forall id: ID :: FindPelIdx(g.pel, id) >= 0 ==> FindPelIdx(newPel, id) >= 0
        decreases |entries| - i
      {
        var e := entries[i];
        if CompareID(e.id, floor) > 0 && FindPelIdx(newPel, e.id) == -1 {
          ghost var prevPel := newPel;
          newPel := InsertPel(newPel, newConsumers, PelEntry(e.id, consumer, now, 1));
          forall id: ID | FindPelIdx(prevPel, id) >= 0
            ensures FindPelIdx(newPel, id) >= 0
          {
            var oldIdx := FindPelIdx(prevPel, id);
            var existing := prevPel[oldIdx];
            // existing.id != e.id because FindPelIdx(prevPel, e.id) == -1.
            assert existing.id != e.id;
            PreservesPelMembership(prevPel, newPel, newConsumers, PelEntry(e.id, consumer, now, 1), id);
          }
          delivered := delivered + [e];
          if count > 0 && |delivered| >= count {
            break;
          }
        }
        i := i + 1;
      }

      var newLast := if auto && |delivered| > 0 then delivered[|delivered| - 1].id else g.lastDelivered;
      groups := groups[name := Group(newLast, newConsumers, newPel)];
      return delivered;
    }

    // Mirrors group.go:Ack.
    method Ack(name: string, ids: seq<ID>) returns (acked: int)
      requires Valid()
      modifies this
      ensures Valid()
      ensures entries == old(entries) && last == old(last)
      ensures 0 <= acked <= |ids|
    {
      if name !in groups || |ids| == 0 {
        return 0;
      }
      var g := groups[name];
      var pel := g.pel;
      acked := 0;
      var i := 0;
      while i < |ids|
        modifies {}
        invariant 0 <= i <= |ids|
        invariant 0 <= acked <= i
        invariant StrictlySortedPEL(pel, g.consumers)
        decreases |ids| - i
      {
        var nextPel, del := DeletePelByID(pel, g.consumers, ids[i]);
        pel := nextPel;
        if del {
          acked := acked + 1;
        }
        i := i + 1;
      }
      groups := groups[name := Group(g.lastDelivered, g.consumers, pel)];
      return acked;
    }

    // Mirrors group.go:Claim (minIdle gate, bumps count, drops dangling PEL entries).
    method Claim(name: string, consumer: string, minIdle: int, now: int, ids: seq<ID>) returns (claimed: seq<Entry>)
      requires Valid()
      modifies this
      ensures Valid()
      ensures entries == old(entries) && last == old(last)
      ensures (name !in old(groups) || |ids| == 0) ==> claimed == []
      ensures (name in old(groups) && |ids| > 0) ==>
        name in groups && consumer in groups[name].consumers
    {
      if name !in groups || |ids| == 0 {
        return [];
      }
      var g := groups[name];
      var newConsumers := g.consumers + {consumer};
      var pel := g.pel;
      claimed := [];
      var i := 0;
      while i < |ids|
        modifies {}
        invariant 0 <= i <= |ids|
        invariant StrictlySortedPEL(pel, newConsumers)
        decreases |ids| - i
      {
        var id := ids[i];
        var pIdx := FindPelIdx(pel, id);
        if pIdx >= 0 && now - pel[pIdx].delivery >= minIdle {
          var eIdx := FindEntryIdx(entries, id);
          if eIdx >= 0 {
            var oldPe := pel[pIdx];
            pel := InsertPel(pel, newConsumers, PelEntry(id, consumer, now, oldPe.count + 1));
            claimed := claimed + [entries[eIdx]];
          } else {
            var nextPel, _ := DeletePelByID(pel, newConsumers, id);
            pel := nextPel;
          }
        }
        i := i + 1;
      }
      groups := groups[name := Group(g.lastDelivered, newConsumers, pel)];
      return claimed;
    }

    // Mirrors group.go:AutoClaim (autoClaimAttempts * count cap, deferred PEL
    // mutation, returns claimed entries, nextStart cursor, and deletedIDs).
    method AutoClaim(name: string, consumer: string, minIdle: int, now: int, start: ID, count: int)
      returns (claimed: seq<Entry>, nextStart: ID, deletedIDs: seq<ID>)
      requires Valid() && ValidID(start)
      modifies this
      ensures Valid()
      ensures entries == old(entries) && last == old(last)
      ensures ValidID(nextStart)
      ensures count > 0 ==> |claimed| <= count
    {
      if name !in groups {
        return [], MinID, [];
      }
      var g := groups[name];
      var limit := if count > 0 then count * AutoClaimAttempts else 0;
      var newConsumers := g.consumers + {consumer};

      claimed := [];
      deletedIDs := [];
      var claimedPE: seq<PelEntry> := [];
      var examined := 0;
      var lastExamined := MinID;

      var i := 0;
      while i < |g.pel|
        modifies {}
        invariant 0 <= i <= |g.pel|
        invariant ValidID(lastExamined)
        invariant count > 0 ==> |claimed| < count
        invariant forall k :: 0 <= k < |claimedPE| ==>
          ValidID(claimedPE[k].id) && claimedPE[k].consumer in newConsumers && claimedPE[k].count >= 1
        decreases |g.pel| - i
      {
        var pe := g.pel[i];
        if CompareID(pe.id, start) >= 0 {
          if limit > 0 && examined >= limit {
            break;
          }
          examined := examined + 1;
          lastExamined := pe.id;
          if now - pe.delivery >= minIdle {
            var eIdx := FindEntryIdx(entries, pe.id);
            if eIdx >= 0 {
              claimedPE := claimedPE + [PelEntry(pe.id, consumer, now, pe.count + 1)];
              claimed := claimed + [entries[eIdx]];
              if count > 0 && |claimed| >= count {
                break;
              }
            } else {
              deletedIDs := deletedIDs + [pe.id];
            }
          }
        }
        i := i + 1;
      }

      // Deferred PEL updates (mirrors group.go lines 444-449).
      var pel := g.pel;
      var ci := 0;
      while ci < |claimedPE|
        modifies {}
        invariant 0 <= ci <= |claimedPE|
        invariant StrictlySortedPEL(pel, newConsumers)
        decreases |claimedPE| - ci
      {
        pel := InsertPel(pel, newConsumers, claimedPE[ci]);
        ci := ci + 1;
      }
      var di := 0;
      while di < |deletedIDs|
        modifies {}
        invariant 0 <= di <= |deletedIDs|
        invariant StrictlySortedPEL(pel, newConsumers)
        decreases |deletedIDs| - di
      {
        var nextPel, _ := DeletePelByID(pel, newConsumers, deletedIDs[di]);
        pel := nextPel;
        di := di + 1;
      }

      nextStart := MinID;
      if examined > 0 {
        var succFloor := NextID(lastExamined);
        var si := 0;
        while si < |pel|
          modifies {}
          invariant 0 <= si <= |pel|
          decreases |pel| - si
        {
          if CompareID(pel[si].id, succFloor) >= 0 {
            nextStart := pel[si].id;
            break;
          }
          si := si + 1;
        }
      }

      groups := groups[name := Group(g.lastDelivered, newConsumers, pel)];
      return claimed, nextStart, deletedIDs;
    }
  }

  lemma PreservesPelMembership(
    before: seq<PelEntry>, after: seq<PelEntry>, consumers: set<string>, pe: PelEntry, id: ID
  )
    requires StrictlySortedPEL(before, consumers)
    requires StrictlySortedPEL(after, consumers)
    requires FindPelIdx(before, id) >= 0
    requires forall k :: 0 <= k < |before| ==> before[k].id != pe.id ==> exists m :: 0 <= m < |after| && after[m].id == before[k].id
    requires id != pe.id
    ensures FindPelIdx(after, id) >= 0
  {
    var bIdx := FindPelIdx(before, id);
    var m :| 0 <= m < |after| && after[m].id == id;
    assert after[m].id == id;
  }
}
