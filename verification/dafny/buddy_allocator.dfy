module BuddyAllocator {
  datatype Block = Block(offset: nat, size: nat)

  predicate PowerTwo(n: nat)
    decreases n
  {
    n >= 1 && (n == 1 || (n % 2 == 0 && PowerTwo(n / 2)))
  }

  predicate ValidBlockGeometry(capacity: nat, minimum: nat, block: Block) {
    PowerTwo(capacity) && PowerTwo(minimum) && PowerTwo(block.size) &&
    minimum <= block.size && block.offset + block.size <= capacity
  }

  predicate ValidBlock(capacity: nat, minimum: nat, block: Block) {
    ValidBlockGeometry(capacity, minimum, block) && block.offset % block.size == 0
  }

  function Range(start: nat, count: nat): seq<nat>
    decreases count
  {
    if count == 0 then [] else [start] + Range(start + 1, count - 1)
  }

  function Bytes(block: Block): seq<nat> {
    Range(block.offset, block.size)
  }

  function Split(block: Block): (Block, Block)
    requires block.size >= 2 && block.size % 2 == 0
  {
    var half := block.size / 2;
    (Block(block.offset, half), Block(block.offset + half, half))
  }

  function Concat(blocks: seq<Block>): seq<nat>
    decreases blocks
  {
    if blocks == [] then [] else Bytes(blocks[0]) + Concat(blocks[1..])
  }

  function AllocateFrom(block: Block, target: nat): (Block, seq<Block>)
    requires block.size >= 1 && PowerTwo(block.size)
    requires PowerTwo(target) && target <= block.size
    decreases block.size - target
    ensures var result := AllocateFrom(block, target);
      result.0.offset == block.offset && result.0.size == target &&
      Bytes(result.0) + Concat(result.1) == Bytes(block)
  {
    if block.size == target then
      (block, [])
    else
      PowerTwoAtLeastTwice(block.size, target);
      RangeSplit(block.offset, block.size / 2, block.size / 2);
      var half := block.size / 2;
      var left := Block(block.offset, half);
      var right := Block(block.offset + half, half);
      var result := AllocateFrom(left, target);
      ConcatAppend(result.1, [right]);
      (result.0, result.1 + [right])
  }

  lemma PowerTwoAtLeastTwice(size: nat, target: nat)
    requires PowerTwo(size) && PowerTwo(target) && target < size
    ensures 2 * target <= size
    decreases size
  {
    if target == 1 {
    } else {
      PowerTwoAtLeastTwice(size / 2, target / 2);
    }
  }

  lemma ConcatAppend(left: seq<Block>, right: seq<Block>)
    ensures Concat(left + right) == Concat(left) + Concat(right)
    decreases left
  {
    if left != [] {
      calc {
        Concat(left + right);
        == { assert (left + right)[0] == left[0]; assert (left + right)[1..] == left[1..] + right; }
        Bytes(left[0]) + Concat(left[1..] + right);
        == { ConcatAppend(left[1..], right); }
        Bytes(left[0]) + (Concat(left[1..]) + Concat(right));
        == { assert (Bytes(left[0]) + Concat(left[1..])) + Concat(right) == Bytes(left[0]) + (Concat(left[1..]) + Concat(right)); }
        (Bytes(left[0]) + Concat(left[1..])) + Concat(right);
        ==
        Concat(left) + Concat(right);
      }
      assert Concat(left + right) == Concat(left) + Concat(right);
    } else {
      assert [] + right == right;
      assert Concat([]) == [];
      assert Concat([] + right) == Concat([]) + Concat(right);
    }
  }

  lemma RangeIndex(start: nat, count: nat)
    ensures |Range(start, count)| == count
    ensures forall i :: 0 <= i < count ==> Range(start, count)[i] == start + i
    decreases count
  {
    if count > 0 {
      RangeIndex(start + 1, count - 1);
    }
  }

  lemma RangeNoDuplicates(start: nat, count: nat)
    ensures forall i, j :: 0 <= i < |Range(start, count)| && 0 <= j < |Range(start, count)| && i != j ==>
      Range(start, count)[i] != Range(start, count)[j]
    ensures |Range(start, count)| == count
  {
    RangeIndex(start, count);
  }

  lemma RangeSplit(start: nat, left: nat, right: nat)
    ensures Range(start, left + right) == Range(start, left) + Range(start + left, right)
    decreases left
  {
    if left > 0 {
      RangeSplit(start + 1, left - 1, right);
    }
  }

  lemma SplitCorrect(capacity: nat, minimum: nat, block: Block)
    requires ValidBlock(capacity, minimum, block) && block.size >= 2 * minimum
    ensures var result := Split(block);
      ValidBlockGeometry(capacity, minimum, result.0) && ValidBlockGeometry(capacity, minimum, result.1) &&
      Bytes(result.0) + Bytes(result.1) == Bytes(block) &&
      result.0.offset + result.0.size == result.1.offset
  {
    var split := Split(block);
    var left := split.0;
    var right := split.1;
    RangeSplit(block.offset, left.size, right.size);
  }

  lemma CoalesceCorrect(capacity: nat, minimum: nat, left: Block, right: Block)
    requires ValidBlock(capacity, minimum, left) && ValidBlock(capacity, minimum, right)
    requires left.size == right.size && right.offset == left.offset + left.size
    requires left.offset % (2 * left.size) == 0
    ensures var merged := Block(left.offset, 2 * left.size);
      ValidBlock(capacity, minimum, merged) &&
      Bytes(merged) == Bytes(left) + Bytes(right) &&
      Split(merged) == (left, right)
  {
    RangeSplit(left.offset, left.size, right.size);
  }

  lemma AllocationPartition(capacity: nat, minimum: nat, block: Block, target: nat)
    requires ValidBlock(capacity, minimum, block)
    requires PowerTwo(target) && minimum <= target <= block.size
    ensures var result := AllocateFrom(block, target);
      result.0.offset == block.offset && result.0.size == target &&
      Bytes(result.0) + Concat(result.1) == Bytes(block)
  {
  }
}
