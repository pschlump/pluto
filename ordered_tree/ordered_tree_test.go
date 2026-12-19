/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package ordered_tree

import (
	"errors"
	"fmt"
	"iter"
	"math/rand"
	"slices"
	"sync"
	"testing"
)

func mustChild[T any](tb testing.TB, tree *Tree[T], parent *Node[T], value T) *Node[T] {
	tb.Helper()
	node, err := tree.AppendChild(parent, value)
	if err != nil {
		tb.Fatal(err)
	}
	return node
}

func buildFixture(tb testing.TB) (*Tree[string], map[string]*Node[string]) {
	tb.Helper()
	tree := NewWithRoot("A")
	nodes := map[string]*Node[string]{"A": tree.Root()}
	nodes["B"] = mustChild(tb, tree, nodes["A"], "B")
	nodes["C"] = mustChild(tb, tree, nodes["A"], "C")
	nodes["D"] = mustChild(tb, tree, nodes["A"], "D")
	nodes["E"] = mustChild(tb, tree, nodes["B"], "E")
	nodes["F"] = mustChild(tb, tree, nodes["B"], "F")
	nodes["G"] = mustChild(tb, tree, nodes["D"], "G")
	validateTree(tb, tree)
	return tree, nodes
}

func validateTree[T any](tb testing.TB, tree *Tree[T]) {
	tb.Helper()
	if tree.root == nil {
		if tree.size != 0 {
			tb.Fatalf("empty tree has size %d", tree.size)
		}
		return
	}
	if tree.root.parent != nil || tree.root.prevSibling != nil || tree.root.nextSibling != nil {
		tb.Fatal("root has a parent or sibling")
	}
	count := validateSubtree(tb, tree.root, tree)
	if count != tree.size {
		tb.Fatalf("tree size = %d, counted %d nodes", tree.size, count)
	}
}

func validateSubtree[T any](tb testing.TB, root *Node[T], owner *Tree[T]) int {
	tb.Helper()
	seen := make(map[*Node[T]]bool)
	stack := []*Node[T]{root}
	count := 0
	for len(stack) > 0 {
		last := len(stack) - 1
		node := stack[last]
		stack = stack[:last]
		if seen[node] {
			tb.Fatal("node reachable more than once")
		}
		seen[node] = true
		count++
		if node.owner != owner {
			tb.Fatal("node has incorrect owner")
		}
		children := slices.Collect(node.Children())
		if len(children) != node.childCount {
			tb.Fatalf("node child count = %d, counted %d", node.childCount, len(children))
		}
		for i, child := range children {
			if child.parent != node {
				tb.Fatal("child has incorrect parent")
			}
			var wantPrev, wantNext *Node[T]
			if i > 0 {
				wantPrev = children[i-1]
			}
			if i+1 < len(children) {
				wantNext = children[i+1]
			}
			if child.prevSibling != wantPrev || child.nextSibling != wantNext {
				tb.Fatal("incorrect sibling links")
			}
			stack = append(stack, child)
		}
		if len(children) == 0 {
			if node.firstChild != nil || node.lastChild != nil {
				tb.Fatal("leaf has child links")
			}
		} else if node.firstChild != children[0] || node.lastChild != children[len(children)-1] {
			tb.Fatal("incorrect first or last child")
		}
	}
	return count
}

func TestNavigation(t *testing.T) {
	tree, nodes := buildFixture(t)
	root := tree.Root()
	if root != nodes["A"] || root.Parent() != nil || root.LeftSibling() != nil || root.RightSibling() != nil {
		t.Fatal("incorrect root navigation")
	}
	if root.LeftmostChild() != nodes["B"] || root.RightmostChild() != nodes["D"] || root.ChildCount() != 3 {
		t.Fatal("incorrect root children")
	}
	if nodes["B"].Parent() != root || nodes["B"].LeftSibling() != nil || nodes["B"].RightSibling() != nodes["C"] {
		t.Fatal("incorrect leftmost-child navigation")
	}
	if nodes["C"].LeftSibling() != nodes["B"] || nodes["C"].RightSibling() != nodes["D"] {
		t.Fatal("incorrect middle-child navigation")
	}
	if nodes["D"].LeftSibling() != nodes["C"] || nodes["D"].RightSibling() != nil {
		t.Fatal("incorrect rightmost-child navigation")
	}
	if !nodes["E"].IsAttached() || nodes["E"].LeftmostChild() != nil || nodes["E"].ChildCount() != 0 {
		t.Fatal("incorrect leaf state")
	}
	if (*Node[string])(nil).Parent() != nil || (*Node[string])(nil).LeftmostChild() != nil || (*Node[string])(nil).RightSibling() != nil {
		t.Fatal("nil node navigation should be empty")
	}

	children := slices.Collect(root.Children())
	if !slices.Equal(children, []*Node[string]{nodes["B"], nodes["C"], nodes["D"]}) {
		t.Fatalf("children = %v", children)
	}
	nodes["C"].SetValue("changed")
	if nodes["C"].Value() != "changed" {
		t.Fatal("SetValue did not update label")
	}
	nodes["C"].SetValue("C")
}

func TestTraversalOrders(t *testing.T) {
	tree, _ := buildFixture(t)
	for _, test := range []struct {
		name string
		seq  func(*Tree[string]) iter.Seq[string]
		want []string
	}{
		{name: "preorder", seq: (*Tree[string]).Preorder, want: []string{"A", "B", "E", "F", "C", "D", "G"}},
		{name: "postorder", seq: (*Tree[string]).Postorder, want: []string{"E", "F", "B", "C", "G", "D", "A"}},
		{name: "levelOrder", seq: (*Tree[string]).LevelOrder, want: []string{"A", "B", "C", "D", "E", "F", "G"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := slices.Collect(test.seq(tree)); !slices.Equal(got, test.want) {
				t.Fatalf("traversal = %v, want %v", got, test.want)
			}
			count := 0
			for range test.seq(tree) {
				count++
				if count == 3 {
					break
				}
			}
			if count != 3 {
				t.Fatalf("early stop visited %d values", count)
			}
		})
	}
}

func TestEmptyAndRootOperations(t *testing.T) {
	var zero Tree[int]
	if !zero.IsEmpty() || zero.Len() != 0 || zero.Root() != nil {
		t.Fatal("zero tree is not empty")
	}
	if len(slices.Collect(zero.Preorder())) != 0 || len(slices.Collect(zero.Postorder())) != 0 || len(slices.Collect(zero.LevelOrder())) != 0 {
		t.Fatal("empty tree produced traversal values")
	}
	var nilTree *Tree[int]
	if !nilTree.IsEmpty() || nilTree.Len() != 0 || nilTree.Root() != nil || len(slices.Collect(nilTree.Preorder())) != 0 {
		t.Fatal("nil tree read operations are not empty")
	}

	root, err := zero.SetRoot(10)
	if err != nil {
		t.Fatal(err)
	}
	if root.Value() != 10 || zero.Len() != 1 {
		t.Fatal("SetRoot did not initialize tree")
	}
	if _, err := zero.SetRoot(20); !errors.Is(err, ErrRootExists) {
		t.Fatalf("second SetRoot error = %v", err)
	}
	if err := zero.Attach(nil, 0, NewNode(30)); !errors.Is(err, ErrRootExists) {
		t.Fatalf("Attach root into nonempty tree error = %v", err)
	}

	detached, err := zero.Detach(root)
	if err != nil {
		t.Fatal(err)
	}
	if detached != root || !zero.IsEmpty() || root.IsAttached() {
		t.Fatal("root detach failed")
	}
	if err := zero.Attach(nil, 1, root); !errors.Is(err, ErrInvalidIndex) {
		t.Fatalf("invalid root index error = %v", err)
	}
	if err := zero.Attach(nil, 0, root); err != nil {
		t.Fatal(err)
	}
	if zero.Root() != root || zero.Len() != 1 || !root.IsAttached() {
		t.Fatal("root reattach failed")
	}
	zero.Clear()
	if !zero.IsEmpty() || root.IsAttached() || root.Value() != 10 {
		t.Fatal("Clear did not preserve detached root")
	}
}

func TestChildInsertionAndInvalidIndexes(t *testing.T) {
	tree := NewWithRoot("root")
	mustChild(t, tree, tree.Root(), "B")
	mustChild(t, tree, tree.Root(), "D")
	if _, err := tree.InsertChild(tree.Root(), -1, "X"); !errors.Is(err, ErrInvalidIndex) {
		t.Fatalf("negative index error = %v", err)
	}
	if _, err := tree.InsertChild(tree.Root(), 3, "X"); !errors.Is(err, ErrInvalidIndex) {
		t.Fatalf("large index error = %v", err)
	}
	if _, err := tree.InsertChild(nil, 0, "X"); !errors.Is(err, ErrNilNode) {
		t.Fatalf("nil parent error = %v", err)
	}
	if tree.Len() != 3 {
		t.Fatal("invalid insertion changed tree")
	}
	if _, err := tree.InsertChild(tree.Root(), 1, "C"); err != nil {
		t.Fatal(err)
	}
	if _, err := tree.InsertChild(tree.Root(), 0, "A"); err != nil {
		t.Fatal(err)
	}
	if _, err := tree.InsertChild(tree.Root(), 4, "E"); err != nil {
		t.Fatal(err)
	}
	if got, want := slices.Collect(tree.Preorder()), []string{"root", "A", "B", "C", "D", "E"}; !slices.Equal(got, want) {
		t.Fatalf("preorder = %v, want %v", got, want)
	}
	validateTree(t, tree)
}

func TestDetachPreservesAndReattachesSubtree(t *testing.T) {
	tree, nodes := buildFixture(t)
	detached, err := tree.Detach(nodes["B"])
	if err != nil {
		t.Fatal(err)
	}
	if detached != nodes["B"] || detached.Parent() != nil || detached.LeftSibling() != nil || detached.RightSibling() != nil || detached.IsAttached() {
		t.Fatal("detached root has incorrect links")
	}
	if nodes["E"].Parent() != nodes["B"] || nodes["F"].Parent() != nodes["B"] {
		t.Fatal("detached subtree was not preserved")
	}
	if nodes["E"].IsAttached() {
		t.Fatal("descendant of detached subtree still reports attached")
	}
	if tree.Len() != 4 {
		t.Fatalf("tree length = %d, want 4", tree.Len())
	}
	if got, want := slices.Collect(tree.Preorder()), []string{"A", "C", "D", "G"}; !slices.Equal(got, want) {
		t.Fatalf("preorder after detach = %v, want %v", got, want)
	}
	validateTree(t, tree)
	if err := tree.Attach(nodes["A"], 0, detached); err != nil {
		t.Fatal(err)
	}
	if tree.Len() != 7 || !nodes["E"].IsAttached() {
		t.Fatal("subtree reattach failed")
	}
	validateTree(t, tree)
	if got, want := slices.Collect(tree.Preorder()), []string{"A", "B", "E", "F", "C", "D", "G"}; !slices.Equal(got, want) {
		t.Fatalf("preorder after reattach = %v, want %v", got, want)
	}
}

func TestCrossTreeSubtreeMove(t *testing.T) {
	source, nodes := buildFixture(t)
	destination := NewWithRoot("X")
	subtree, err := source.Detach(nodes["B"])
	if err != nil {
		t.Fatal(err)
	}
	if err := destination.Attach(nodes["E"], 0, NewNode("bad")); !errors.Is(err, ErrNotAttached) {
		t.Fatalf("detached destination parent error = %v", err)
	}
	if err := destination.Attach(destination.Root(), 0, nodes["E"]); !errors.Is(err, ErrHasParent) {
		t.Fatalf("descendant with parent error = %v", err)
	}
	if err := destination.Attach(destination.Root(), 0, subtree); err != nil {
		t.Fatal(err)
	}
	if source.Len() != 4 || destination.Len() != 4 {
		t.Fatalf("lengths after move = %d and %d", source.Len(), destination.Len())
	}
	for _, label := range []string{"B", "E", "F"} {
		if nodes[label].owner != destination || !nodes[label].IsAttached() {
			t.Fatalf("node %s was not rebound", label)
		}
	}
	if _, err := source.AppendChild(subtree, "bad"); !errors.Is(err, ErrNotAttached) {
		t.Fatalf("old tree accepted moved parent: %v", err)
	}
	mustChild(t, destination, subtree, "H")
	if got, want := slices.Collect(destination.Preorder()), []string{"X", "B", "E", "F", "H"}; !slices.Equal(got, want) {
		t.Fatalf("destination preorder = %v, want %v", got, want)
	}
	validateTree(t, source)
	validateTree(t, destination)
}

func TestInvalidParentAndAttachmentOperations(t *testing.T) {
	tree, nodes := buildFixture(t)
	other := NewWithRoot("other")
	if _, err := tree.AppendChild(nil, "X"); !errors.Is(err, ErrNilNode) {
		t.Fatalf("nil parent error = %v", err)
	}
	if _, err := tree.AppendChild(other.Root(), "X"); !errors.Is(err, ErrNotAttached) {
		t.Fatalf("foreign parent error = %v", err)
	}
	if _, err := tree.Detach(nil); !errors.Is(err, ErrNilNode) {
		t.Fatalf("nil detach error = %v", err)
	}
	if _, err := tree.Detach(other.Root()); !errors.Is(err, ErrNotAttached) {
		t.Fatalf("foreign detach error = %v", err)
	}
	if err := tree.Attach(nodes["A"], 0, nil); !errors.Is(err, ErrNilNode) {
		t.Fatalf("nil subtree error = %v", err)
	}
	if err := tree.Attach(nodes["A"], 0, nodes["C"]); !errors.Is(err, ErrAttached) {
		t.Fatalf("multiple-parent error = %v", err)
	}
	if err := tree.Attach(nodes["B"], 0, nodes["A"]); !errors.Is(err, ErrCycle) {
		t.Fatalf("cycle error = %v", err)
	}
	if err := other.Attach(other.Root(), 0, nodes["C"]); !errors.Is(err, ErrAttached) {
		t.Fatalf("cross-tree multiple-parent error = %v", err)
	}
	validateTree(t, tree)
}

func TestDeepAndWideTrees(t *testing.T) {
	t.Run("deep", func(t *testing.T) {
		const depth = 5000
		tree := NewWithRoot(0)
		parent := tree.Root()
		for i := 1; i < depth; i++ {
			parent = mustChild(t, tree, parent, i)
		}
		if tree.Len() != depth || parent.ChildCount() != 0 {
			t.Fatal("incorrect deep tree shape")
		}
		for name, sequence := range map[string]func(*Tree[int]) iter.Seq[int]{
			"preorder": (*Tree[int]).Preorder, "postorder": (*Tree[int]).Postorder, "levelOrder": (*Tree[int]).LevelOrder,
		} {
			count := 0
			for range sequence(tree) {
				count++
			}
			if count != depth {
				t.Fatalf("%s visited %d nodes", name, count)
			}
		}
	})

	t.Run("wide", func(t *testing.T) {
		const width = 5000
		tree := NewWithRoot(-1)
		for i := 0; i < width; i++ {
			mustChild(t, tree, tree.Root(), i)
		}
		if tree.Root().ChildCount() != width || tree.Root().LeftmostChild().Value() != 0 || tree.Root().RightmostChild().Value() != width-1 {
			t.Fatal("incorrect wide tree shape")
		}
		if got := len(slices.Collect(tree.LevelOrder())); got != width+1 {
			t.Fatalf("level order visited %d nodes", got)
		}
	})
}

func TestRandomizedLeafMovesAgainstSliceModel(t *testing.T) {
	random := rand.New(rand.NewSource(42))
	tree := NewWithRoot(-1)
	nodes := make([]*Node[int], 100)
	model := make([]int, len(nodes))
	for i := range nodes {
		nodes[i] = mustChild(t, tree, tree.Root(), i)
		model[i] = i
	}
	for iteration := 0; iteration < 500; iteration++ {
		oldIndex := random.Intn(len(nodes))
		node := nodes[model[oldIndex]]
		if _, err := tree.Detach(node); err != nil {
			t.Fatal(err)
		}
		model = slices.Delete(model, oldIndex, oldIndex+1)
		newIndex := random.Intn(len(model) + 1)
		if err := tree.Attach(tree.Root(), newIndex, node); err != nil {
			t.Fatal(err)
		}
		model = slices.Insert(model, newIndex, node.Value())
		children := slices.Collect(tree.Root().Children())
		for i, child := range children {
			if child.Value() != model[i] {
				t.Fatalf("iteration %d child %d = %d, want %d", iteration, i, child.Value(), model[i])
			}
		}
		validateTree(t, tree)
	}
}

func TestConcurrentIndependentTrees(t *testing.T) {
	var wait sync.WaitGroup
	errorsFound := make(chan error, 8)
	for worker := 0; worker < cap(errorsFound); worker++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for iteration := 0; iteration < 100; iteration++ {
				tree := NewWithRoot(0)
				for i := 1; i < 20; i++ {
					if _, err := tree.AppendChild(tree.Root(), i); err != nil {
						errorsFound <- err
						return
					}
				}
				if tree.Len() != 20 || len(slices.Collect(tree.Preorder())) != 20 {
					errorsFound <- fmt.Errorf("incorrect tree length %d", tree.Len())
					return
				}
			}
		}()
	}
	wait.Wait()
	close(errorsFound)
	for err := range errorsFound {
		t.Error(err)
	}
}

func BenchmarkTraversals(b *testing.B) {
	tree := NewWithRoot(0)
	parent := tree.Root()
	for i := 1; i < 1024; i++ {
		var err error
		parent, err = tree.AppendChild(parent, i)
		if err != nil {
			b.Fatal(err)
		}
	}
	for _, benchmark := range []struct {
		name string
		seq  func(*Tree[int]) iter.Seq[int]
	}{
		{name: "preorder", seq: (*Tree[int]).Preorder},
		{name: "postorder", seq: (*Tree[int]).Postorder},
		{name: "levelOrder", seq: (*Tree[int]).LevelOrder},
	} {
		b.Run(benchmark.name, func(b *testing.B) {
			b.SetBytes(1024 * 8)
			b.ReportAllocs()
			for range b.N {
				count := 0
				for range benchmark.seq(tree) {
					count++
				}
				if count != 1024 {
					b.Fatal(count)
				}
			}
		})
	}
}
