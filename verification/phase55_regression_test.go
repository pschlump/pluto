package verification

import (
	"errors"
	"iter"
	"math/rand"
	"slices"
	"testing"

	ot "github.com/pschlump/pluto/ordered_tree"
)

type phase55RefNode struct {
	parent   int
	children []int
	attached bool
}

type phase55Model struct {
	tree  *ot.Tree[int]
	nodes map[int]*ot.Node[int]
	ref   map[int]*phase55RefNode
	root  int
	next  int
}

func newPhase55Model() *phase55Model {
	return &phase55Model{tree: ot.New[int](), nodes: make(map[int]*ot.Node[int]), ref: make(map[int]*phase55RefNode), root: -1}
}

func (m *phase55Model) newNode(detached bool) int {
	id := m.next
	m.next++
	m.nodes[id] = ot.NewNode(id)
	m.ref[id] = &phase55RefNode{parent: -1, attached: !detached}
	return id
}

func (m *phase55Model) attached() []int {
	var out []int
	var visit func(int)
	visit = func(id int) {
		out = append(out, id)
		for _, child := range m.ref[id].children {
			visit(child)
		}
	}
	if m.root >= 0 {
		visit(m.root)
	}
	return out
}

func (m *phase55Model) detachedRoots() []int {
	var out []int
	for id, node := range m.ref {
		if !node.attached && node.parent < 0 {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

func (m *phase55Model) mark(root int, attached bool) {
	m.ref[root].attached = attached
	for _, child := range m.ref[root].children {
		m.mark(child, attached)
	}
}

func phase55Preorder(ref map[int]*phase55RefNode, root int) []int {
	if root < 0 {
		return nil
	}
	out := []int{root}
	for _, child := range ref[root].children {
		out = append(out, phase55Preorder(ref, child)...)
	}
	return out
}

func phase55Postorder(ref map[int]*phase55RefNode, root int) []int {
	if root < 0 {
		return nil
	}
	var out []int
	for _, child := range ref[root].children {
		out = append(out, phase55Postorder(ref, child)...)
	}
	return append(out, root)
}

func phase55LevelOrder(ref map[int]*phase55RefNode, root int) []int {
	if root < 0 {
		return nil
	}
	queue := []int{root}
	for head := 0; head < len(queue); head++ {
		queue = append(queue, ref[queue[head]].children...)
	}
	return queue
}

func phase55Collect(seq iter.Seq[int], limit int) []int {
	var out []int
	for value := range seq {
		if len(out) == limit {
			break
		}
		out = append(out, value)
	}
	return out
}

func (m *phase55Model) check(t *testing.T) {
	t.Helper()
	attached := m.attached()
	if got, want := m.tree.Len(), len(attached); got != want {
		t.Fatalf("Len=%d, want %d", got, want)
	}
	root := m.tree.Root()
	if m.root < 0 {
		if root != nil || !m.tree.IsEmpty() {
			t.Fatalf("empty tree has root %v", root)
		}
	} else if root == nil || root.Value() != m.root || m.tree.IsEmpty() {
		t.Fatalf("root=%v, want %d", root, m.root)
	}
	for id, node := range m.nodes {
		ref := m.ref[id]
		if got := node.Value(); got != id {
			t.Fatalf("node value=%d, want %d", got, id)
		}
		if got := node.IsAttached(); got != ref.attached {
			t.Fatalf("node %d IsAttached=%v, want %v", id, got, ref.attached)
		}
		parent := node.Parent()
		if (ref.parent < 0) != (parent == nil) || parent != nil && parent.Value() != ref.parent {
			t.Fatalf("node %d parent=%v, want %d", id, parent, ref.parent)
		}
		if got := node.ChildCount(); got != len(ref.children) {
			t.Fatalf("node %d ChildCount=%d, want %d", id, got, len(ref.children))
		}
		var children []int
		for child := range node.Children() {
			children = append(children, child.Value())
		}
		if !slices.Equal(children, ref.children) {
			t.Fatalf("node %d children=%v, want %v", id, children, ref.children)
		}
		for i, childID := range ref.children {
			child := m.nodes[childID]
			left, right := child.LeftSibling(), child.RightSibling()
			if i == 0 && left != nil || i > 0 && (left == nil || left.Value() != ref.children[i-1]) {
				t.Fatalf("node %d left sibling is inconsistent", childID)
			}
			if i+1 == len(ref.children) && right != nil || i+1 < len(ref.children) && (right == nil || right.Value() != ref.children[i+1]) {
				t.Fatalf("node %d right sibling is inconsistent", childID)
			}
		}
	}
	orders := []struct {
		name string
		seq  iter.Seq[int]
		want []int
	}{
		{"preorder", m.tree.Preorder(), phase55Preorder(m.ref, m.root)},
		{"postorder", m.tree.Postorder(), phase55Postorder(m.ref, m.root)},
		{"level-order", m.tree.LevelOrder(), phase55LevelOrder(m.ref, m.root)},
	}
	for _, order := range orders {
		if got := phase55Collect(order.seq, len(attached)+1); !slices.Equal(got, order.want) {
			t.Fatalf("%s=%v, want %v", order.name, got, order.want)
		}
		for _, limit := range []int{0, 1, 3, 7} {
			if limit > len(order.want) {
				continue
			}
			want := order.want[:limit]
			if got := phase55Collect(order.seq, limit); !slices.Equal(got, want) {
				t.Fatalf("early %s limit %d=%v, want %v", order.name, limit, got, want)
			}
		}
	}
}

func TestPhase55OrderedTreeDifferential(t *testing.T) {
	for seed := int64(0); seed < 40; seed++ {
		t.Run("seed", func(t *testing.T) {
			rng := rand.New(rand.NewSource(seed))
			m := newPhase55Model()
			for step := 0; step < 250; step++ {
				attached := m.attached()
				detached := m.detachedRoots()
				op := rng.Intn(9)
				switch {
				case m.root < 0:
					id := m.next
					m.next++
					got, err := m.tree.SetRoot(id)
					if err != nil || got == nil {
						t.Fatalf("SetRoot: got=%v err=%v", got, err)
					}
					m.nodes[id] = got
					m.ref[id] = &phase55RefNode{parent: -1, attached: true}
					m.root = id
				case op <= 1:
					parent := attached[rng.Intn(len(attached))]
					index := rng.Intn(len(m.ref[parent].children) + 1)
					id := m.next
					got, err := m.tree.InsertChild(m.nodes[parent], index, id)
					if err != nil {
						t.Fatal(err)
					}
					m.next++
					m.nodes[id] = got
					m.ref[id] = &phase55RefNode{parent: parent, attached: true}
					children := m.ref[parent].children
					children = append(children, 0)
					copy(children[index+1:], children[index:])
					children[index] = id
					m.ref[parent].children = children
				case op == 2 && len(detached) > 0:
					subtree := detached[rng.Intn(len(detached))]
					parent := attached[rng.Intn(len(attached))]
					index := rng.Intn(len(m.ref[parent].children) + 1)
					if err := m.tree.Attach(m.nodes[parent], index, m.nodes[subtree]); err != nil {
						t.Fatal(err)
					}
					m.ref[subtree].parent = parent
					m.mark(subtree, true)
					children := m.ref[parent].children
					children = append(children, 0)
					copy(children[index+1:], children[index:])
					children[index] = subtree
					m.ref[parent].children = children
				case op == 3:
					id := attached[rng.Intn(len(attached))]
					got, err := m.tree.Detach(m.nodes[id])
					if err != nil || got != m.nodes[id] {
						t.Fatalf("Detach: got=%v err=%v", got, err)
					}
					parent := m.ref[id].parent
					if parent < 0 {
						m.root = -1
					} else {
						m.ref[parent].children = slices.DeleteFunc(m.ref[parent].children, func(child int) bool { return child == id })
						m.ref[id].parent = -1
					}
					m.mark(id, false)
				case op == 4 && rng.Intn(12) == 0:
					m.tree.Clear()
					m.mark(m.root, false)
					m.root = -1
				case op == 5:
					parent := attached[rng.Intn(len(attached))]
					index := len(m.ref[parent].children) + 1 + rng.Intn(3)
					if _, err := m.tree.InsertChild(m.nodes[parent], index, -1); !errors.Is(err, ot.ErrInvalidIndex) {
						t.Fatalf("invalid index error=%v", err)
					}
				case op == 6:
					id := attached[rng.Intn(len(attached))]
					if err := m.tree.Attach(nil, 0, m.nodes[id]); !errors.Is(err, ot.ErrRootExists) {
						t.Fatalf("attached-as-root error=%v", err)
					}
				case op == 7:
					if err := m.tree.Attach(nil, 0, nil); !errors.Is(err, ot.ErrNilNode) {
						t.Fatalf("nil subtree error=%v", err)
					}
				case op == 8:
					id := m.newNode(true)
					_ = id
				}
				m.check(t)
			}
		})
	}
}

func TestPhase55OrderedTreeCrossTreeAndDeepIterators(t *testing.T) {
	left, right := newPhase55Model(), newPhase55Model()
	root, err := left.tree.SetRoot(0)
	if err != nil {
		t.Fatal(err)
	}
	left.next = 1
	left.nodes[0] = root
	left.ref[0] = &phase55RefNode{parent: -1, attached: true}
	left.root = 0
	child, err := left.tree.AppendChild(root, 1)
	if err != nil {
		t.Fatal(err)
	}
	left.next = 2
	left.nodes[1] = child
	left.ref[1] = &phase55RefNode{parent: 0, attached: true}
	left.ref[0].children = []int{1}
	if _, err := right.tree.AppendChild(root, 9); !errors.Is(err, ot.ErrNotAttached) {
		t.Fatalf("foreign parent error=%v", err)
	}
	if err := left.tree.Attach(child, 0, root); !errors.Is(err, ot.ErrCycle) {
		t.Fatalf("cycle error=%v", err)
	}
	detached, err := left.tree.Detach(child)
	if err != nil || detached != child {
		t.Fatalf("detach=%v, %v", detached, err)
	}
	left.ref[0].children = nil
	left.ref[1].parent = -1
	left.mark(1, false)
	if err := right.tree.Attach(nil, 0, detached); err != nil {
		t.Fatal(err)
	}
	right.root = 1
	right.nodes[1] = detached
	right.ref[1] = left.ref[1]
	right.mark(1, true)
	left.check(t)
	right.check(t)

	deep := ot.New[int]()
	current, err := deep.SetRoot(0)
	if err != nil {
		t.Fatal(err)
	}
	const depth = 20000
	for i := 1; i < depth; i++ {
		current, err = deep.AppendChild(current, i)
		if err != nil {
			t.Fatal(err)
		}
	}
	for name, seq := range map[string]iter.Seq[int]{"preorder": deep.Preorder(), "postorder": deep.Postorder(), "level-order": deep.LevelOrder()} {
		values := phase55Collect(seq, depth+1)
		if len(values) != depth {
			t.Fatalf("%s length=%d", name, len(values))
		}
		if name == "postorder" && values[0] != depth-1 || name != "postorder" && values[0] != 0 {
			t.Fatalf("%s first value=%d", name, values[0])
		}
	}
}
