---- MODULE ordered_tree_protocol ----
EXTENDS Naturals, Sequences, FiniteSets

CONSTANT MaxNodes
ASSUME MaxNodes \in Nat /\ MaxNodes > 0

VARIABLES nextID, allocated, root, parent, children, attached
vars == <<nextID, allocated, root, parent, children, attached>>

Nodes == 1..MaxNodes
Nil == 0
SeqToSet(items) == {items[i] : i \in 1..Len(items)}
Appears(node, items) == Cardinality({i \in 1..Len(items) : items[i] = node}) = 1

RECURSIVE Subtree(_, _)
Subtree(node, fuel) ==
  IF node = Nil \/ fuel = 0 THEN {}
  ELSE {node} \union UNION {Subtree(children[node][i], fuel-1) : i \in 1..Len(children[node])}

Init ==
  /\ nextID = 1
  /\ allocated = {}
  /\ root = Nil
  /\ parent = [node \in Nodes |-> Nil]
  /\ children = [node \in Nodes |-> <<>>]
  /\ attached = {}

CreateRoot ==
  /\ root = Nil
  /\ nextID <= MaxNodes
  /\ nextID \notin allocated
  /\ root' = nextID
  /\ parent' = [parent EXCEPT ![nextID] = Nil]
  /\ children' = [children EXCEPT ![nextID] = <<>>]
  /\ attached' = attached \union {nextID}
  /\ allocated' = allocated \union {nextID}
  /\ nextID' = nextID + 1

CreateDetached ==
  /\ nextID <= MaxNodes
  /\ nextID \notin allocated
  /\ parent' = [parent EXCEPT ![nextID] = Nil]
  /\ children' = [children EXCEPT ![nextID] = <<>>]
  /\ allocated' = allocated \union {nextID}
  /\ nextID' = nextID + 1
  /\ UNCHANGED <<root, attached>>

Attach(node, atParent, index) ==
  /\ node \in allocated \ attached
  /\ parent[node] = Nil
  /\ atParent \in attached
  /\ index \in 1..(Len(children[atParent])+1)
  /\ children' = [children EXCEPT ![atParent] =
       SubSeq(children[atParent], 1, index-1) \o <<node>> \o
       SubSeq(children[atParent], index, Len(children[atParent]))]
  /\ parent' = [parent EXCEPT ![node] = atParent]
  /\ attached' = attached \union Subtree(node, MaxNodes)
  /\ UNCHANGED <<nextID, allocated, root>>

Detach(node) ==
  /\ node \in attached
  /\ node /= root
  /\ parent[node] \in attached
  /\ LET oldParent == parent[node]
         index == CHOOSE i \in 1..Len(children[oldParent]) : children[oldParent][i] = node
     IN /\ children' = [children EXCEPT ![oldParent] =
             SubSeq(children[oldParent], 1, index-1) \o
             SubSeq(children[oldParent], index+1, Len(children[oldParent]))]
        /\ parent' = [parent EXCEPT ![node] = Nil]
        /\ attached' = attached \ Subtree(node, MaxNodes)
        /\ UNCHANGED <<nextID, allocated, root>>

Clear ==
  /\ root /= Nil
  /\ parent' = [parent EXCEPT ![root] = Nil]
  /\ root' = Nil
  /\ attached' = {}
  /\ UNCHANGED <<nextID, allocated, children>>

Next ==
  \/ CreateRoot
  \/ CreateDetached
  \/ \E node \in Nodes, atParent \in Nodes, index \in 1..(MaxNodes+1) : Attach(node, atParent, index)
  \/ \E node \in Nodes : Detach(node)
  \/ Clear

Spec == Init /\ [][Next]_vars

TypeOK ==
  /\ nextID \in 1..(MaxNodes+1)
  /\ allocated = 1..(nextID-1)
  /\ root \in Nodes \union {Nil}
  /\ parent \in [Nodes -> Nodes \union {Nil}]
  /\ children \in [Nodes -> Seq(Nodes)]
  /\ attached \subseteq allocated

ParentChildConsistency ==
  \A atParent \in allocated :
    \A i \in 1..Len(children[atParent]) :
      LET node == children[atParent][i]
      IN /\ node \in allocated
         /\ parent[node] = atParent
         /\ node /= root

NoSiblingDuplicates ==
  \A atParent \in allocated : Cardinality(SeqToSet(children[atParent])) = Len(children[atParent])

AttachedParentLinks ==
  /\ root = Nil => attached = {}
  /\ root /= Nil =>
       /\ root \in attached
       /\ parent[root] = Nil
       /\ \A node \in attached \ {root} :
            /\ parent[node] \in attached
            /\ Appears(node, children[parent[node]])

RootReachability == attached = Subtree(root, MaxNodes)

DetachedSubtreeRoots ==
  \A node \in allocated \ attached :
    parent[node] = Nil \/ parent[node] \in allocated \ attached

StableNodeIdentity ==
  /\ root /= Nil => root \in allocated
  /\ \A node \in allocated : node < nextID

SubtreeShapePreserved ==
  \A node \in allocated :
    \A child \in SeqToSet(children[node]) : Subtree(child, MaxNodes) \subseteq allocated

INVARIANTS_OK == TypeOK /\ ParentChildConsistency /\ NoSiblingDuplicates /\ AttachedParentLinks /\ RootReachability /\ DetachedSubtreeRoots /\ StableNodeIdentity /\ SubtreeShapePreserved
====
