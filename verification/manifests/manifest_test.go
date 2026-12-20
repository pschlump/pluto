/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package manifests_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

type SourceFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type Route struct {
	Tool             string   `json:"tool"`
	ToolVersion      string   `json:"tool_version"`
	Solver           string   `json:"solver,omitempty"`
	LeanToolchain    string   `json:"lean_toolchain,omitempty"`
	ClaimType        string   `json:"claim_type"`
	ProofFiles       []string `json:"proof_files"`
	DifferentialTest string   `json:"differential_test,omitempty"`
}

type Manifest struct {
	SchemaVersion  int          `json:"schema_version"`
	Package        string       `json:"package"`
	Phase          int          `json:"phase"`
	Status         string       `json:"status"`
	Updated        string       `json:"updated"`
	SourceFiles    []SourceFile `json:"source_files"`
	CoveredSymbols []string     `json:"covered_symbols"`
	Properties     []string     `json:"properties"`
	Routes         []Route      `json:"routes"`
	Assumptions    []string     `json:"assumptions"`
	EscapeHatches  []string     `json:"escape_hatches"`

	// KnownSpurious records counterexamples a bounded-search tool reported that
	// were shown NOT to reproduce on the real Go code, with the evidence. They
	// are recorded so a later reader does not mistake them for open defects —
	// or mistake a silently-dropped finding for a clean run.
	KnownSpurious []struct {
		ID       string `json:"id"`
		Cause    string `json:"cause"`
		Evidence string `json:"evidence"`
		Status   string `json:"status"`
	} `json:"known_spurious_counterexamples,omitempty"`
}

// Disallowed undocumented proof escape hatches across Dafny, Gobra, and Lean.
var escapeHatchPattern = regexp.MustCompile(`(?m)^\s*(assume\b|trusted\b|decreases\s+_\b|sorry\b|axiom\b|expect\b|\{:axiom\})`)

func TestProofManifests(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}

	requiredPkgs := []string{
		// Phase 1
		"shell_sort", "union_find", "heap", "merge_sort", "sll",
		// Phase 2
		"stack", "queue", "bag", "evicting_queue", "queue_dll", "dqueue",
		// Phase 3
		"dll", "quicklist", "stream",
		// Phase 4
		"quick_sort", "heap_sort", "multiway_merge", "string_sort", "ordering",
		// Phase 5
		"priority_queue", "multiway_pq", "stable_pq", "min_max_pq", "index_pq",
		// Phase 6
		"binomial_queue", "fib_heap",
		// Phase 7
		"binary_search_st", "fenwick_tree", "segment_tree", "sparse_vector",
		"ranges", "range_set", "range_map",
		// Phase 8
		"math_util", "bitmap", "crc", "hashing", "internal/murmur3",
		// Phase 9
		"hash_tab", "hash_tab_dll", "hash_tab_bt", "hash_grow",
		// Phase 10
		"cuckoo", "hash_set", "set_view", "set_util", "map_util", "iter_util", "g_lib",
		// Phase 11
		"bimap", "linked_hash_map", "multiset",
		// Phase 12
		"multimap",
		// Phase 13
		"table", "immutable",
		// Phase 14
		"binary_tree", "splay_tree",
		// Phase 15
		"avl_tree", "tree_set",
		// Phase 16
		"rb_tree", "interval_tree",
		// Phase 17
		"b_tree", "skip_list",
		// Phase 18
		"trie", "tst", "patricia_trie",
		// Phase 19
		"substring", "suffix_array",
		"srcpos", "regex_ast", "nfa", "dfa",
		// Phase 21
		"graph", "digraph", "symbol_graph", "internal/testgraphs",
		// Phase 22
		"generic_graph",
		// Phase 23
		"dijkstra", "bellman_ford", "floyd_warshall", "mst",
		// Phase 24
		"global_mincut", "maxflow", "bipartite", "assignment_problem",
		// Phase 25
		"stats",
		// Phase 26
		"fft", "gauss", "geometry", "kd_tree", "geo",
		// Phase 28
		"bloom", "bloom_filter", "hyperloglog",
		// Phase 29
		"run_length", "huffman", "lzw", "compress_z",
		// Phase 30
		"deflate", "gzip", "zlib",
		// Phase 31
		"lz4", "bzip2",
		// Phase 32
		"lzma", "xz", "internal/lzmacore",
		// Phase 33
		"zstd",
		// Phase 34
		"ppmd", "ppmd8",
		// Phase 35
		"lru", "lfu", "tiny_lfu",
		// Phase 60
		"buddy_allocator",
		// Phase 59
		"optimal_bst", "polygon_triangulation", "tsp",
		// Phase 58
		"game_search", "round_robin",
		// Phase 55
		"ordered_tree",
		// Phase 54
		"external_sort",
		// Phase 53
		"selection", "counting_sort", "lcs_subsequence",
		// Phase 52
		"analysis", "search",
		// Phase 51
		"roaring_ts", "cuckoo_filter_ts", "r_tree_ts",
		// Phase 50
		"hnsw",
		// Phase 49
		"r_tree",
		// Phase 48
		"count_min", "ddsketch",
		// Phase 47
		"cuckoo_filter",
		// Phase 46
		"bk_tree", "minhash",
		// Phase 45
		"roaring",
		// Phase 44
		"astar", "vector_search",
		// Phase 43
		"aho_corasick", "bm25", "edit_distance", "rank_fusion",
		// Phase 42
		"database_disk_ts",
		// Phase 41
		"b_tree_disk_ts", "hash_index_disk_ts", "lru_disk_ts",
		// Phase 40
		"lru_ts", "lfu_ts", "tiny_lfu_ts", "bloom_ts", "bloom_filter_ts", "hyperloglog_ts",
		// Phase 39
		"hash_tab_ts", "hash_tab_bt_ts", "hash_tab_dll_ts", "hash_grow_ts", "hash_set_ts", "cuckoo_ts", "cuckoo_grow15_ts", "sharded_hash_ts", "bimap_ts", "linked_hash_map_ts", "multiset_ts", "multimap_ts", "table_ts", "graph_ts", "digraph_ts", "dijkstra_ts", "mst_ts", "bellman_ford_ts", "floyd_warshall_ts", "kd_tree_ts",
		// Phase 38
		"binary_tree_ts", "avl_tree_ts", "rb_tree_ts", "interval_tree_ts", "skip_list_ts", "tree_set_ts", "binary_search_st_ts", "range_set_ts", "range_map_ts", "fenwick_tree_ts", "segment_tree_ts", "sparse_vector_ts", "trie_ts", "tst_ts", "patricia_trie_ts",
		// Phase 37
		"stack_ts", "stack_sll_ts", "queue_ts", "bag_ts", "dqueue_ts", "evicting_queue_ts", "sll_ts", "dll_ts", "quicklist_ts", "stream_ts", "union_find_ts", "heap_ts", "heap_sort_ts", "priority_queue_ts", "multiway_pq_ts", "min_max_pq_ts", "index_pq_ts",
		// Phase 36
		"cache", "intern",
	}
	seen := make(map[string]bool)

	entries, err := filepath.Glob("*.json")
	if err != nil {
		t.Fatalf("glob manifests: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("no proof manifests found")
	}

	for _, name := range entries {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		var m Manifest
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		seen[m.Package] = true

		if m.SchemaVersion != 1 {
			t.Errorf("%s: unsupported schema_version %d", name, m.SchemaVersion)
		}
		if m.Package == "" || len(m.SourceFiles) == 0 || len(m.Routes) == 0 || len(m.Properties) == 0 {
			t.Errorf("%s: missing required fields", name)
		}
		if len(m.EscapeHatches) != 0 {
			t.Errorf("%s: unexpected escape_hatches=%v (Phase 1 gate forbids undocumented hatches)", name, m.EscapeHatches)
		}

		// Verify every covered Pluto production source file matches its pinned SHA-256.
		for _, sf := range m.SourceFiles {
			fullPath := filepath.Join(repoRoot, sf.Path)
			data, err := os.ReadFile(fullPath)
			if err != nil {
				t.Errorf("%s: missing source file %s: %v", name, sf.Path, err)
				continue
			}
			sum := sha256.Sum256(data)
			got := hex.EncodeToString(sum[:])
			if got != sf.SHA256 {
				t.Errorf("%s: source file %s SHA-256 drifted!\n  manifest: %s\n  actual:   %s\n  Re-verify proofs and update the manifest.",
					name, sf.Path, sf.SHA256, got)
			}
		}

		// Verify every referenced proof file exists and has zero escape hatches.
		for _, r := range m.Routes {
			if r.Tool == "" || r.ToolVersion == "" || r.ClaimType == "" || len(r.ProofFiles) == 0 {
				t.Errorf("%s: incomplete route %+v", name, r)
			}
			for _, pf := range r.ProofFiles {
				fullPath := filepath.Join(repoRoot, pf)
				data, err := os.ReadFile(fullPath)
				if err != nil {
					t.Errorf("%s: missing proof file %s: %v", name, pf, err)
					continue
				}
				// Strip single-line comments before checking escape hatches.
				var uncommented strings.Builder
				for _, line := range strings.Split(string(data), "\n") {
					trimmed := strings.TrimSpace(line)
					if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "--") {
						continue
					}
					uncommented.WriteString(line)
					uncommented.WriteByte('\n')
				}
				if loc := escapeHatchPattern.FindString(uncommented.String()); loc != "" {
					t.Errorf("%s: proof file %s contains disallowed escape hatch %q", name, pf, strings.TrimSpace(loc))
				}
			}
		}
	}

	for _, pkg := range requiredPkgs {
		if !seen[pkg] {
			t.Errorf("missing required Phase 1 proof manifest for package %q", pkg)
		}
	}
}
