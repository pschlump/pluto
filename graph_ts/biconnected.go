/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package graph_ts

import (
	"cmp"
	"slices"
)

// Edge is an undirected edge between V and W. Biconnectivity results use
// canonical endpoints, so V is less than or equal to W.
type Edge struct {
	V, W int
}

// Biconnected holds the articulation points, bridges, and biconnected
// components of a graph snapshot. Self-loops do not affect the results, and
// edge components do not represent isolated vertices.
type Biconnected struct {
	articulationPoints []int
	bridges            []Edge
	components         [][]Edge
}

// NewBiconnected computes biconnectivity results in one iterative depth-first
// traversal of an adjacency snapshot. A nil or zero-value graph is treated as
// an empty graph. Construction takes expected O(V+E) time plus result sorting
// and O(V+E) space.
func NewBiconnected(g *Graph) *Biconnected {
	if g == nil {
		return &Biconnected{}
	}
	g.lock.RLock()
	adj := g.snapshotAdj()
	g.lock.RUnlock()
	return computeBiconnected(adj)
}

// ArticulationPoints returns the cut vertices in increasing vertex order.
// The returned slice is independent of the query object.
func (b *Biconnected) ArticulationPoints() []int {
	if b == nil {
		return nil
	}
	return slices.Clone(b.articulationPoints)
}

// Bridges returns the bridges in lexicographic endpoint order. The returned
// slice is independent of the query object.
func (b *Biconnected) Bridges() []Edge {
	if b == nil {
		return nil
	}
	return slices.Clone(b.bridges)
}

// BiconnectedComponents returns the edge sets of the biconnected components.
// Every non-loop edge belongs to exactly one component. Components and their
// edges have deterministic lexicographic ordering, and the returned slices
// are independent of the query object.
func (b *Biconnected) BiconnectedComponents() [][]Edge {
	if b == nil || b.components == nil {
		return nil
	}
	components := make([][]Edge, len(b.components))
	for i := range b.components {
		components[i] = slices.Clone(b.components[i])
	}
	return components
}

type biconnectedArc struct {
	to int
	id int
}

type biconnectedFrame struct {
	vertex int
	next   int
}

type biconnectedPair struct {
	v int
	w int
}

type biconnectedPairEdges struct {
	ids  []int
	next int
}

func computeBiconnected(adj [][]int) *Biconnected {
	arcs, edges := biconnectedArcs(adj)
	n := len(arcs)
	disc := make([]int, n)
	low := make([]int, n)
	parentEdge := make([]int, n)
	for v := range parentEdge {
		parentEdge[v] = -1
	}

	articulation := make([]bool, n)
	bridge := make([]bool, len(edges))
	var components [][]Edge
	var edgeStack []int
	discovery := 0

	for root := 0; root < n; root++ {
		if disc[root] != 0 {
			continue
		}
		discovery++
		disc[root], low[root] = discovery, discovery
		stack := []biconnectedFrame{{vertex: root}}
		rootChildren := 0

		for len(stack) > 0 {
			frame := &stack[len(stack)-1]
			v := frame.vertex
			if frame.next < len(arcs[v]) {
				arc := arcs[v][frame.next]
				frame.next++
				if arc.id == parentEdge[v] {
					continue
				}

				w := arc.to
				if disc[w] == 0 {
					edgeStack = append(edgeStack, arc.id)
					if parentEdge[v] == -1 {
						rootChildren++
					}
					parentEdge[w] = arc.id
					discovery++
					disc[w], low[w] = discovery, discovery
					stack = append(stack, biconnectedFrame{vertex: w})
				} else if disc[w] < disc[v] {
					edgeStack = append(edgeStack, arc.id)
					if disc[w] < low[v] {
						low[v] = disc[w]
					}
				}
				continue
			}

			stack = stack[:len(stack)-1]
			id := parentEdge[v]
			if id == -1 {
				continue
			}
			p := stack[len(stack)-1].vertex
			if low[v] < low[p] {
				low[p] = low[v]
			}
			if parentEdge[p] != -1 && low[v] >= disc[p] {
				articulation[p] = true
			}
			if low[v] > disc[p] {
				bridge[id] = true
			}
			if low[v] >= disc[p] {
				var component []Edge
				for {
					last := len(edgeStack) - 1
					edgeID := edgeStack[last]
					edgeStack = edgeStack[:last]
					component = append(component, edges[edgeID])
					if edgeID == id {
						break
					}
				}
				components = append(components, component)
			}
		}
		if rootChildren > 1 {
			articulation[root] = true
		}
	}

	result := &Biconnected{components: components}
	for v, ok := range articulation {
		if ok {
			result.articulationPoints = append(result.articulationPoints, v)
		}
	}
	for id, ok := range bridge {
		if ok {
			result.bridges = append(result.bridges, edges[id])
		}
	}
	sortBiconnectedResults(result)
	return result
}

func biconnectedArcs(adj [][]int) ([][]biconnectedArc, []Edge) {
	arcs := make([][]biconnectedArc, len(adj))
	var edges []Edge
	pairs := make(map[biconnectedPair]*biconnectedPairEdges)

	for v, neighbors := range adj {
		selfLoops := 0
		for _, w := range neighbors {
			if v > w {
				pair := pairs[biconnectedPair{v: w, w: v}]
				id := pair.ids[pair.next]
				pair.next++
				arcs[v] = append(arcs[v], biconnectedArc{to: w, id: id})
				continue
			}

			if v == w {
				selfLoops++
				if selfLoops%2 == 0 {
					continue
				}
				id := len(edges)
				edges = append(edges, Edge{V: v, W: w})
				arcs[v] = append(arcs[v], biconnectedArc{to: w, id: id}, biconnectedArc{to: w, id: id})
				continue
			}

			id := len(edges)
			edges = append(edges, Edge{V: v, W: w})
			arcs[v] = append(arcs[v], biconnectedArc{to: w, id: id})
			key := biconnectedPair{v: v, w: w}
			pair := pairs[key]
			if pair == nil {
				pair = &biconnectedPairEdges{}
				pairs[key] = pair
			}
			pair.ids = append(pair.ids, id)
		}
	}
	return arcs, edges
}

func sortBiconnectedResults(result *Biconnected) {
	slices.SortFunc(result.bridges, compareBiconnectedEdges)
	for _, component := range result.components {
		slices.SortFunc(component, compareBiconnectedEdges)
	}
	slices.SortFunc(result.components, func(a, b []Edge) int {
		for i := 0; i < len(a) && i < len(b); i++ {
			if order := compareBiconnectedEdges(a[i], b[i]); order != 0 {
				return order
			}
		}
		return cmp.Compare(len(a), len(b))
	})
}

func compareBiconnectedEdges(a, b Edge) int {
	if order := cmp.Compare(a.V, b.V); order != 0 {
		return order
	}
	return cmp.Compare(a.W, b.W)
}
