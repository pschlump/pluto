module OrderedTreeModel {
  datatype Entry = Entry(id: nat, value: int)
  datatype Option<T> = None | Some(value: T)
  datatype Node = Node(entry: Entry, children: seq<Node>)
  datatype Forest = Empty | Rooted(root: Node)

  function Size(node: Node): nat {
    1 + ForestSize(node.children)
  }

  function ForestSize(nodes: seq<Node>): nat {
    if |nodes| == 0 then 0 else Size(nodes[0]) + ForestSize(nodes[1..])
  }

  function Preorder(node: Node): seq<Entry> {
    [node.entry] + PreorderForest(node.children)
  }

  function PreorderForest(nodes: seq<Node>): seq<Entry> {
    if |nodes| == 0 then [] else Preorder(nodes[0]) + PreorderForest(nodes[1..])
  }

  function Postorder(node: Node): seq<Entry> {
    PostorderForest(node.children) + [node.entry]
  }

  function PostorderForest(nodes: seq<Node>): seq<Entry> {
    if |nodes| == 0 then [] else Postorder(nodes[0]) + PostorderForest(nodes[1..])
  }

  function LevelOrder(node: Node): seq<Entry> {
    BFS([node], Size(node))
  }

  function BFS(queue: seq<Node>, fuel: nat): seq<Entry>
    decreases fuel
  {
    if |queue| == 0 || fuel == 0 then []
    else [queue[0].entry] + BFS(queue[1..] + queue[0].children, fuel - 1)
  }

  function IDs(entries: seq<Entry>): seq<nat> {
    if |entries| == 0 then [] else [entries[0].id] + IDs(entries[1..])
  }

  ghost predicate UniqueIdentities(node: Node) {
    NoDuplicates(IDs(Preorder(node)))
  }

  ghost predicate NoDuplicates(values: seq<nat>) {
    forall i, j :: 0 <= i < j < |values| ==> values[i] != values[j]
  }

  lemma ForestSizeAppend(a: seq<Node>, b: seq<Node>)
    ensures ForestSize(a + b) == ForestSize(a) + ForestSize(b)
    decreases |a|
  {
    if |a| != 0 {
      ForestSizeAppend(a[1..], b);
      assert (a + b)[0] == a[0];
      assert (a + b)[1..] == a[1..] + b;
      calc {
        ForestSize(a + b);
        Size(a[0]) + ForestSize(a[1..] + b);
        Size(a[0]) + ForestSize(a[1..]) + ForestSize(b);
        ForestSize(a) + ForestSize(b);
      }
    } else {
      assert a + b == b;
      assert ForestSize(a) == 0;
    }
  }

  lemma PreorderForestAppend(a: seq<Node>, b: seq<Node>)
    ensures PreorderForest(a + b) == PreorderForest(a) + PreorderForest(b)
    decreases |a|
  {
    if |a| != 0 {
      PreorderForestAppend(a[1..], b);
      assert (a + b)[0] == a[0];
      assert (a + b)[1..] == a[1..] + b;
      calc {
        PreorderForest(a + b);
        Preorder(a[0]) + PreorderForest(a[1..] + b);
        Preorder(a[0]) + PreorderForest(a[1..]) + PreorderForest(b);
        PreorderForest(a) + PreorderForest(b);
      }
    } else {
      assert a + b == b;
      assert PreorderForest(a) == [];
    }
  }

  lemma PreorderSize(node: Node)
    ensures |Preorder(node)| == Size(node)
    decreases node, 0
  {
    PreorderForestSize(node.children);
  }

  lemma PreorderForestSize(nodes: seq<Node>)
    ensures |PreorderForest(nodes)| == ForestSize(nodes)
    decreases nodes, 1
  {
    if |nodes| != 0 {
      PreorderSize(nodes[0]);
      PreorderForestSize(nodes[1..]);
    }
  }

  lemma PostorderEntries(node: Node)
    ensures |Postorder(node)| == Size(node)
    ensures multiset(Postorder(node)) == multiset(Preorder(node))
    decreases node, 0
  {
    PostorderForestEntries(node.children);
    PreorderSize(node);
  }

  lemma PostorderForestEntries(nodes: seq<Node>)
    ensures |PostorderForest(nodes)| == ForestSize(nodes)
    ensures multiset(PostorderForest(nodes)) == multiset(PreorderForest(nodes))
    decreases nodes, 1
  {
    if |nodes| != 0 {
      PostorderEntries(nodes[0]);
      PostorderForestEntries(nodes[1..]);
      PreorderSize(nodes[0]);
      PreorderForestSize(nodes[1..]);
    }
  }

  lemma BFSEntries(queue: seq<Node>, fuel: nat)
    requires ForestSize(queue) <= fuel
    ensures |BFS(queue, fuel)| == ForestSize(queue)
    ensures multiset(BFS(queue, fuel)) == multiset(PreorderForest(queue))
    decreases fuel
  {
    if |queue| != 0 {
      var rest := queue[1..] + queue[0].children;
      ForestSizeAppend(queue[1..], queue[0].children);
      PreorderForestAppend(queue[1..], queue[0].children);
      assert ForestSize(rest) <= fuel - 1;
      BFSEntries(rest, fuel - 1);
      assert queue == [queue[0]] + queue[1..];
      assert Preorder(queue[0]) == [queue[0].entry] + PreorderForest(queue[0].children);
    }
  }

  lemma LevelOrderEntries(node: Node)
    ensures |LevelOrder(node)| == Size(node)
    ensures multiset(LevelOrder(node)) == multiset(Preorder(node))
  {
    PreorderSize(node);
    BFSEntries([node], Size(node));
  }

  function Take(entries: seq<Entry>, limit: nat): seq<Entry> {
    if limit >= |entries| then entries else entries[..limit]
  }

  lemma EarlyStop(entries: seq<Entry>, limit: nat)
    ensures |Take(entries, limit)| == if limit < |entries| then limit else |entries|
    ensures limit <= |entries| ==> Take(entries, limit) == entries[..limit]
  {
  }

  function SetRoot(node: Node): Forest {
    Rooted(node)
  }

  function Clear(forest: Forest): Forest {
    Empty
  }

  function DetachRoot(forest: Forest): (Forest, Option<Node>) {
    match forest
    case Empty => (Empty, None)
    case Rooted(root) => (Empty, Some(root))
  }

  lemma RootOperations(forest: Forest, node: Node)
    ensures SetRoot(node).root == node
    ensures Clear(forest) == Empty
    ensures DetachRoot(Empty) == (Empty, None)
    ensures DetachRoot(Rooted(node)) == (Empty, Some(node))
  {
  }

  lemma StableEntriesAcrossOrders(node: Node)
    ensures multiset(Postorder(node)) == multiset(Preorder(node))
    ensures multiset(LevelOrder(node)) == multiset(Preorder(node))
  {
    PostorderEntries(node);
    LevelOrderEntries(node);
  }
}
