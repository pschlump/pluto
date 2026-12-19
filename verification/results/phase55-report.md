# Phase 55 verification report: ordered tree

Scope: `ordered_tree/ordered_tree.go` and `ordered_tree/iter.go`.

## Dafny

`verification/dafny/ordered_tree.dfy` verifies **23 obligations with 0 errors**. The recursive model proves exact subtree size, preorder and postorder multiset preservation, fueled queue-based level-order adequacy, stable `(id,value)` entries across traversal orders, and exact `Take` prefixes for early termination. Root set/clear and detach preserve detached subtrees.

The model uses finite mathematical trees and identities; it is a model of the Go pointer implementation rather than direct translation.

## TLA+

`verification/specs/ordered_tree_protocol.tla` models stable fresh IDs, insertion at exact child indexes, detached-subtree attachment, detach, and clear. TLC checked **1,441 generated states, 529 distinct states, depth 10** for `MaxNodes = 4` with no errors. Invariants cover parent/child agreement, no duplicate siblings, root reachability, detached subtree roots, stable identities, and preservation of allocated subtree shapes.

## Gobra

`verification/gobra/ordered_tree/ordered_tree.gobra` is a concrete-int specialization of the pointer representation. Gobra reports **0 errors**. Recursive `NodeMem`/`ChildSeg` predicates own complete subtrees and bidirectional sibling links. Verified operations cover construction, root set/clear/detach, prepending a root leaf, and detaching the first root leaf while retaining the detached node. Tree size is bounded below by the root and its direct children; exact arbitrary-subtree size and traversal order are established in Dafny and real-Go differential tests.

## Real Go and mutation evidence

`verification/phase55_regression_test.go` compares 40 seeded operation sequences (250 operations each) against an independent stable-ID ordered-forest oracle. Every step checks length, attachment, parent/child/sibling links, exact preorder/postorder/level-order sequences, and early-stop prefixes. Explicit cases cover cross-tree transfer, cycle and foreign-parent rejection, clear/detach subtree retention, and a 20,000-node chain for nonrecursive iterators.

Focused `go test -race -run Phase55 -count=1 .` passed in 4.759s. Production `go test -race -count=1 ./ordered_tree` is included in the mutation harness. All **12/12 exact-source mutations were killed**, covering rebind ownership, subtree size accounting, ordered links, detach/clear behavior, index bounds, traversal order, and early termination.
