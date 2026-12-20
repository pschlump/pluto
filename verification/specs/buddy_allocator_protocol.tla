---- MODULE buddy_allocator_protocol ----
EXTENDS Integers, FiniteSets, TLC

CONSTANTS Capacity, MaxOperations
ASSUME Capacity = 8 /\ MaxOperations = 6

VARIABLES freeBlocks, allocatedBlocks, operations

Block(offset, size) == [offset |-> offset, size |-> size]
Sizes == {1, 2, 4, 8}
Requests == {1, 2, 4}

MinBlock(blocks) ==
    CHOOSE b \in blocks : \A c \in blocks :
        b.size < c.size \/ (b.size = c.size /\ b.offset <= c.offset)

RECURSIVE AllocateFrom(_, _, _)
AllocateFrom(free, allocated, target) ==
    LET candidates == {b \in free : b.size >= target}
        b == MinBlock(candidates)
        half == b.size \div 2
        left == Block(b.offset, half)
        right == Block(b.offset + half, half)
    IN IF b.size = target
       THEN [free |-> free \ {b}, allocated |-> allocated \cup {b}]
       ELSE AllocateFrom((free \ {b}) \cup {left, right}, allocated, target)

RECURSIVE Coalesce(_, _)
Coalesce(free, b) ==
    LET buddy == Block(IF (b.offset \div b.size) % 2 = 0 THEN b.offset + b.size ELSE b.offset - b.size, b.size)
    IN IF buddy \in free
       THEN Coalesce(free \ {buddy}, Block(CHOOSE x \in {b.offset, buddy.offset} : \A y \in {b.offset, buddy.offset} : x <= y, 2 * b.size))
       ELSE free \cup {b}

RECURSIVE SizeSum(_)
SizeSum(blocks) ==
    IF blocks = {} THEN 0
    ELSE LET b == CHOOSE x \in blocks : TRUE
         IN b.size + SizeSum(blocks \ {b})

Init ==
    /\ freeBlocks = {Block(0, Capacity)}
    /\ allocatedBlocks = {}
    /\ operations = 0

Allocate(target) ==
    /\ operations < MaxOperations
    /\ \E b \in freeBlocks : b.size >= target
    /\ LET result == AllocateFrom(freeBlocks, allocatedBlocks, target)
       IN /\ freeBlocks' = result.free
          /\ allocatedBlocks' = result.allocated
    /\ operations' = operations + 1

Free ==
    /\ operations < MaxOperations
    /\ allocatedBlocks /= {}
    /\ LET b == CHOOSE x \in allocatedBlocks : TRUE
       IN /\ allocatedBlocks' = allocatedBlocks \ {b}
          /\ freeBlocks' = Coalesce(freeBlocks, b)
    /\ operations' = operations + 1

Next == Allocate(1) \/ Allocate(2) \/ Allocate(4) \/ Free
Spec == Init /\ [][Next]_<<freeBlocks, allocatedBlocks, operations>>

Bounds ==
    /\ operations <= MaxOperations
    /\ \A b \in freeBlocks \cup allocatedBlocks :
        /\ b.size \in Sizes
        /\ 0 <= b.offset /\ b.offset + b.size <= Capacity
        /\ b.offset % b.size = 0

Disjoint ==
    \A a, b \in freeBlocks \cup allocatedBlocks :
        a /= b => (a.offset + a.size <= b.offset \/ b.offset + b.size <= a.offset)

Partition == SizeSum(freeBlocks) + SizeSum(allocatedBlocks) = Capacity
AllocationUnique ==
    \A a, b \in allocatedBlocks : a.offset = b.offset => a = b

TypeOK == operations \in Nat
Invariant == Bounds /\ Disjoint /\ Partition /\ AllocationUnique /\ TypeOK
====
