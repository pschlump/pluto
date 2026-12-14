module AnalysisSearch {
  function Advance(position: int, increment: int): int
  {
    position + increment
  }

  lemma AdvanceStrict(position: int, increment: int)
    requires increment > 0
    ensures Advance(position, increment) > position
  {
  }

  lemma SamePosition(position: int)
    ensures Advance(position, 0) == position
  {
  }

  lemma RetainedGap(increment: int, removed: int)
    requires increment >= 0 && removed >= 0
    ensures increment + removed >= increment
  {
  }

  function CountTrue(values: seq<bool>): nat
    decreases values
  {
    if |values| == 0 then 0 else
      (if values[0] then 1 else 0) + CountTrue(values[1..])
  }

  lemma CountTrueBound(values: seq<bool>)
    ensures CountTrue(values) <= |values|
    decreases values
  {
    if |values| != 0 {
      CountTrueBound(values[1..]);
    }
  }

  function All(values: seq<bool>): bool
    decreases values
  {
    |values| == 0 || (values[0] && All(values[1..]))
  }

  function Accepted(required: seq<bool>, optional: seq<bool>, excluded: bool, minimum: nat): bool
  {
    !excluded && All(required) && CountTrue(optional) >= minimum
  }

  lemma PureNegativeIsEmpty(optional: seq<bool>)
    requires |optional| == 0
    ensures !Accepted([], optional, false, 1)
  {
  }

  lemma ExclusionDominates(required: seq<bool>, optional: seq<bool>, minimum: nat)
    ensures !Accepted(required, optional, true, minimum)
  {
  }

  lemma MissingRequiredFails(required: seq<bool>, optional: seq<bool>, minimum: nat)
    requires !All(required)
    ensures !Accepted(required, optional, false, minimum)
  {
  }

  datatype Hit = Hit(score: int, order: nat)

  predicate Better(a: Hit, b: Hit)
  {
    a.score > b.score || (a.score == b.score && a.order < b.order)
  }

  lemma BetterIrreflexive(a: Hit)
    ensures !Better(a, a)
  {
  }

  lemma BetterTransitive(a: Hit, b: Hit, c: Hit)
    requires Better(a, b) && Better(b, c)
    ensures Better(a, c)
  {
  }

  lemma BetterTotal(a: Hit, b: Hit)
    requires a.order != b.order
    ensures Better(a, b) || Better(b, a)
  {
  }

  function BoundedCount(count: nat, limit: nat): nat
  {
    if count < limit then count else limit
  }

  lemma BoundedCountLimit(count: nat, limit: nat)
    ensures BoundedCount(count, limit) <= limit
    ensures BoundedCount(count, limit) <= count
  {
  }

  function RecoveryBase(snapshot: nat, commitBase: nat): nat
  {
    if snapshot > commitBase then snapshot else commitBase
  }

  predicate Recovered(snapshot: nat, commitBase: nat, commit: nat, operation: nat)
  {
    operation > RecoveryBase(snapshot, commitBase) && operation <= commit
  }

  lemma UncommittedInvisible(snapshot: nat, commitBase: nat, commit: nat, operation: nat)
    requires operation > commit
    ensures !Recovered(snapshot, commitBase, commit, operation)
  {
  }

  lemma OldOperationInvisible(snapshot: nat, commitBase: nat, commit: nat, operation: nat)
    requires operation <= RecoveryBase(snapshot, commitBase)
    ensures !Recovered(snapshot, commitBase, commit, operation)
  {
  }

  lemma CommittedVisible(snapshot: nat, commitBase: nat, commit: nat, operation: nat)
    requires operation > RecoveryBase(snapshot, commitBase) && operation <= commit
    ensures Recovered(snapshot, commitBase, commit, operation)
  {
  }

  predicate CompleteFrame(remaining: nat, payload: nat)
  {
    remaining >= 8 && payload <= remaining - 8
  }

  lemma IncompleteFrameIgnored(remaining: nat, payload: nat)
    requires remaining < 8 || payload > remaining - 8
    ensures !CompleteFrame(remaining, payload)
  {
  }

  lemma FrameProgress(remaining: nat, payload: nat)
    requires CompleteFrame(remaining, payload)
    ensures 8 + payload <= remaining
  {
  }

  predicate CursorCompatible(cursorGeneration: nat, snapshotGeneration: nat)
  {
    cursorGeneration == snapshotGeneration
  }

  lemma SameGenerationCompatible(generation: nat)
    ensures CursorCompatible(generation, generation)
  {
  }

  lemma DifferentGenerationRejected(cursorGeneration: nat, snapshotGeneration: nat)
    requires cursorGeneration != snapshotGeneration
    ensures !CursorCompatible(cursorGeneration, snapshotGeneration)
  {
  }
}
