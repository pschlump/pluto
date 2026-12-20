#!/usr/bin/env python3
"""Generate source-pinned manifests and README verification sections."""
import hashlib
import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
VERIFY = ROOT / "verification"
TODAY = "2026-12-19"

PHASES = {
    32: (["lzma", "xz", "internal/lzmacore"], ["range coder normalization and probability bounds", "LZMA/LZMA2 framing and termination", "hostile-input bounds"], ["verification/dafny/lzma_xz.dfy"]),
    33: (["zstd"], ["RFC 8878 frame and block decoding", "FSE/Huffman table validity", "sequence and optimal-parse validity", "hostile-input bounds"], ["verification/dafny/zstd.dfy"]),
    34: (["ppmd", "ppmd8"], ["carryless range coder bounds", "arena and context safety", "SEE escape and model restart/rebuild validity", "hostile-input bounds"], ["verification/dafny/ppmd.dfy"]),
    35: (["lru", "lfu", "tiny_lfu"], ["map contents and eviction policy", "counter arithmetic and aging", "capacity and weighted-size conservation"], ["verification/dafny/cache_policies.dfy"]),
    36: (["cache", "intern"], ["bounded concurrent protocol safety", "single-flight and representative uniqueness", "snapshot and expiration invariants"], ["verification/specs/cache_intern.tla"]),
    37: (["stack_ts", "stack_sll_ts", "queue_ts", "bag_ts", "dqueue_ts", "evicting_queue_ts", "sll_ts", "dll_ts", "quicklist_ts", "stream_ts", "union_find_ts", "heap_ts", "heap_sort_ts", "priority_queue_ts", "multiway_pq_ts", "min_max_pq_ts", "index_pq_ts"], ["mutual exclusion and linearizable operations", "snapshot iterator safety", "compound lock discipline"], ["verification/specs/ts_linear.tla"]),
    38: (["binary_tree_ts", "avl_tree_ts", "rb_tree_ts", "interval_tree_ts", "skip_list_ts", "tree_set_ts", "binary_search_st_ts", "range_set_ts", "range_map_ts", "fenwick_tree_ts", "segment_tree_ts", "sparse_vector_ts", "trie_ts", "tst_ts", "patricia_trie_ts"], ["RWMutex ownership and single-lock operands", "snapshot iterator safety", "ordered model refinement"], ["verification/specs/ts_trees.tla"]),
    39: (["hash_tab_ts", "hash_tab_bt_ts", "hash_tab_dll_ts", "hash_grow_ts", "hash_set_ts", "cuckoo_ts", "cuckoo_grow15_ts", "sharded_hash_ts", "bimap_ts", "linked_hash_map_ts", "multiset_ts", "multimap_ts", "table_ts", "graph_ts", "digraph_ts", "dijkstra_ts", "mst_ts", "bellman_ford_ts", "floyd_warshall_ts", "kd_tree_ts"], ["mutual exclusion and snapshot traversal", "resizer and multi-key lock safety", "map/graph model refinement"], ["verification/specs/ts_hashes_graphs.tla"]),
    40: (["lru_ts", "lfu_ts", "tiny_lfu_ts", "bloom_ts", "bloom_filter_ts", "hyperloglog_ts"], ["cache policy under mutual exclusion", "bounded event rings and stale-event suppression", "merge snapshots and atomic count caches"], ["verification/specs/ts_caches_probabilistic.tla"]),
    41: (["lru_disk_ts", "b_tree_disk_ts", "hash_index_disk_ts"], ["crash/recovery protocol safety", "block and directory invariants", "bounded deadlock freedom"], ["verification/specs/disk_indexes.tla"]),
    42: (["database_disk_ts"], ["multi-file persistence ordering", "record-slot repair", "cross-index crash recovery"], ["verification/specs/disk_database.tla"]),
    43: (["aho_corasick", "bm25", "edit_distance", "rank_fusion"], ["exact string matching and ranking arithmetic", "stable ordering and bounded top-k", "chunk-stream equivalence"], ["verification/dafny/lexical_ranking.dfy"]),
    44: (["astar", "vector_search"], ["frontier ordering and path validity", "admissible-heuristic optimality", "exact distance and stable top-k", "product-quantizer nearest-centroid selection, bounded codes, and decoding"], ["verification/dafny/astar_vector.dfy"]),
    45: (["roaring"], ["ordered unique set representation", "container conversion and cardinality", "rank/select and set algebra", "clone/freeze/thaw ownership"], ["verification/dafny/roaring.dfy"]),
    46: (["bk_tree", "minhash"], ["metric pruning completeness and result order", "deterministic minima and immutable signatures", "band membership and stable candidate order"], ["verification/dafny/metric_minhash.dfy", "verification/gobra/bk_tree/bk_tree.gobra", "verification/gobra/minhash/minhash.gobra"]),
    47: (["cuckoo_filter"], ["alternate-bucket involution and nonzero fingerprints", "duplicate limit and count conservation", "bounded relocation and exact rollback"], ["verification/dafny/cuckoo_filter.dfy", "verification/gobra/cuckoo_filter/cuckoo_filter.gobra"]),
    48: (["count_min", "ddsketch"], ["minimum counters and overflow-safe updates", "merge totality and equivalence", "nearest-rank bucket selection"], ["verification/dafny/countmin_ddsketch.dfy", "verification/gobra/count_min/count_min.gobra", "verification/gobra/ddsketch/ddsketch.gobra"]),
    49: (["r_tree"], ["finite ordered geometry and inclusive overlap", "split occupancy and entry preservation", "exact deletion, condensation, and insertion order"], ["verification/dafny/r_tree.dfy", "verification/gobra/r_tree/r_tree.gobra"]),
    50: (["hnsw"], ["live node/ID bijection, tombstones, and bounded layered links", "greedy progress, exact/filter order, and bounded best-first retention", "compact storage, memory rejection, generation wrap, and snapshot restore validation"], ["verification/dafny/hnsw.dfy", "verification/gobra/hnsw/hnsw.gobra"]),
    51: (["roaring_ts", "cuckoo_filter_ts", "r_tree_ts"], ["RWMutex exclusion and snapshot isolation", "Lock/Nl compound ownership", "operand-at-a-time algebra without lock cycles"], ["verification/specs/ts_new_twins.tla", "verification/gobra/ts_new_twins/ts_new_twins.gobra"]),
    52: (["analysis", "search"], ["Unicode token offsets, position gaps, and structured-filter adjacency", "Boolean/phrase acceptance, stable top-k, and cursor generation isolation", "filtered-vector exactness and committed-only WAL recovery with bounded frames"], ["verification/dafny/analysis_search.dfy", "verification/gobra/analysis_search/analysis_search.gobra"]),
    53: (["selection", "counting_sort", "lcs_subsequence"], ["order-statistic sorted specification, duplicate multiset conservation, partition refinement, and median-group/introselect termination recurrences", "stable counting-sort key and original-serial order with prefix/rank differential checks", "LCS length recurrence, common-subsequence witnesses, Hirschberg differential equivalence, and linear auxiliary-row bounds"], ["verification/dafny/sequence_algorithms.dfy"]),
    54: (["external_sort"], ["stable bounded-run construction and serial-order ties", "bounded-fan-in multipass merge with sorted multiset-preserving final output", "fresh run naming, bounded open files, cancellation, and complete workspace cleanup"], ["verification/dafny/external_sort.dfy", "verification/specs/external_sort_protocol.tla", "verification/gobra/external_sort_protocol/external_sort_protocol.gobra"]),
    55: (["ordered_tree"], ["stable node identities and exact parent/child/sibling structure", "preorder, postorder, and level-order traversal conservation and early stop", "detach/clear ownership and bounded attach protocol safety"], ["verification/dafny/ordered_tree.dfy", "verification/specs/ordered_tree_protocol.tla", "verification/gobra/ordered_tree/ordered_tree.gobra"]),
    56: (["graph", "graph_ts", "graph_coloring"], ["articulation points, bridges, and biconnected components", "proper greedy, largest-degree-first, and DSATUR coloring with nonnegative sparse labels", "thread-safe snapshot isolation and detached result ownership"], ["verification/dafny/graph_relations.dfy", "verification/specs/graph_snapshot_protocol.tla", "verification/gobra/graph_snapshot/graph_snapshot.gobra"]),
    57: (["b_tree"], ["order-respecting split and join with lower-bound partitions", "split/join round-trip multiset conservation and equal-height inorder preservation", "bounded ownership conservation and active-tree disjointness"], ["verification/dafny/b_tree_split_join.dfy", "verification/specs/b_tree_ownership.tla", "verification/gobra/b_tree_split_join/b_tree_split_join.gobra"]),
    58: (["game_search", "round_robin"], ["minimax negation and bounded alpha-beta equivalence with stable move ordering", "apply/undo restoration, bounded depth, cancellation, and history ownership", "circle-method rounds with exact pair counts and unique unordered pairs"], ["verification/dafny/game_search.dfy", "verification/dafny/round_robin.dfy", "verification/specs/game_search_protocol.tla", "verification/gobra/game_search/game_search.gobra"]),
    59: (["optimal_bst", "polygon_triangulation", "tsp"], ["exact interval dynamic programming with lowest-root/split ties and valid reconstruction", "minimum-cost polygon triangulation with exact triangle count and noncrossing output", "exhaustive lexicographic TSP optimality, bounded incumbent search, and defensive tour ownership"], ["verification/dafny/optimal_search_geometry.dfy", "verification/specs/tsp_search_protocol.tla", "verification/gobra/optimal_search_geometry/optimal_search_geometry.gobra"]),
    60: (["buddy_allocator"], ["power-of-two allocation rounding, alignment, and disjoint byte ranges", "split/coalesce coverage, exact free-plus-allocated partition, and coalescing", "bounded storage ownership and allocation/free accounting"], ["verification/dafny/buddy_allocator.dfy", "verification/specs/buddy_allocator_protocol.tla", "verification/gobra/buddy_allocator/buddy_allocator.gobra"]),
}


def symbols(source):
    text = source.read_text()
    found = re.findall(r"(?m)^func\s+(?:\([^)]*\)\s*)?([A-Z]\w*)|^type\s+([A-Z]\w*)", text)
    return sorted({a or b for a, b in found})


def main(phase):
    packages, properties, proofs = PHASES[phase]
    tool = "dafny" if proofs[0].endswith(".dfy") else "tla"
    version = "4.11.0" if tool == "dafny" else "TLC 2.20 bounded model"
    for package in packages:
        directory = ROOT / package
        files = sorted(p for p in directory.glob("*.go") if not p.name.endswith("_test.go"))
        manifest = {
            "schema_version": 1,
            "package": package,
            "phase": phase,
            "status": f"verified_phase{phase}",
            "updated": TODAY,
            "source_files": [{"path": str(p.relative_to(ROOT)), "sha256": hashlib.sha256(p.read_bytes()).hexdigest()} for p in files],
            "covered_symbols": sorted({s for p in files for s in symbols(p)}),
            "properties": properties,
            "routes": [{
                "tool": tool,
                "tool_version": version,
                "claim_type": "bounded model plus real-Go differential regression" if tool == "tla" else "deductive model plus real-Go differential regression",
                "proof_files": proofs + [f"verification/phase{phase}_regression_test.go"],
                "differential_test": f"TestPhase{phase}",
            }],
            "assumptions": ["Finite differential inputs and the stated bounded model; Go scheduler, runtime, and cryptographic hashes are trusted.", "Claims are limited to the listed properties and do not assert whole-program verification."],
            "escape_hatches": [],
        }
        if phase == 53:
            manifest["routes"][0]["proof_files"] += [
                "verification/dafny/phase53_driver.dfy",
                "verification/dafny/phase53_diff_test.go",
            ]
            manifest["routes"].append({
                "tool": "go2lean",
                "tool_version": "v0.1.3",
                "claim_type": "concrete int translation with executable postcondition checks",
                "proof_files": [
                    "verification/go2lean/selection_int/selection_int.go",
                    "verification/go2lean/counting_sort_int/counting_sort_int.go",
                    "verification/go2lean/lcs_subsequence_int/lcs_subsequence_int.go",
                ],
                "differential_test": "go2lean hunt -prove=false",
            })
        manifest_path = VERIFY / "manifests" / f"{package.replace('/', '_')}.json"
        if manifest_path.exists():
            previous = json.loads(manifest_path.read_text())
            for key in ("properties", "routes", "assumptions", "escape_hatches"):
                combined = []
                for value in previous.get(key, []) + manifest[key]:
                    if value not in combined:
                        combined.append(value)
                manifest[key] = combined
        manifest_path.write_text(json.dumps(manifest, indent=2) + "\n")
        readme = directory / "README.adoc"
        text = readme.read_text() if readme.exists() else ""
        if readme.exists() and "== Formal Verification" not in text:
            text = text.rstrip() + f"""

== Formal Verification

Phase {phase} pins the production sources in `verification/manifests/{package.replace('/', '_')}.json`.
The {tool.upper()} model covers {', '.join(properties)}. Real-Go regression and
mutation tests connect the model to this package; the exact bounds and trusted
base are recorded in the manifest. Run `make -C verification all` to check the
proofs, manifests, and cumulative regressions.
"""
            readme.write_text(text)
    roadmap = ROOT / "docs" / "formal-proof-todo.adoc"
    text = roadmap.read_text()
    text = text.replace(f"* [ ] *Phase {phase} ", f"* [x] *Phase {phase} ", 1)
    roadmap.write_text(text)


if __name__ == "__main__":
    main(int(sys.argv[1]))
