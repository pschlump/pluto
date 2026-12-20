# Isolated verification harness for github.com/pschlump/pluto (Phases 0–54).
# Phase 54: stable multipass external sorting and workspace protocols.
# Pluto's production go.mod remains zero-dependency (stdlib only).

include tools.versions

PATH := $(HOME)/go/bin:$(HOME)/.elan/bin:/opt/homebrew/bin:$(PATH)
export PATH

GO2LEAN_TMP ?= /tmp/pluto-go2lean

.DEFAULT_GOAL := all

.PHONY: all doctor dafny dafny-diff go2lean gobra gobra-probes manifests regressions phase11-mutations phase12-mutations phase13-mutations phase14-mutations phase15-mutations phase16-mutations phase17-mutations phase18-mutations phase19-mutations phase20-mutations phase21-mutations phase22-mutations phase23-mutations phase24-mutations phase25-mutations phase26-mutations phase27-mutations phase28-mutations phase29-mutations phase30-mutations phase31-mutations phase32-mutations clean

all: manifests regressions dafny dafny-diff tla go2lean gobra phase11-mutations phase12-mutations phase13-mutations phase14-mutations phase15-mutations phase16-mutations phase17-mutations phase18-mutations phase19-mutations phase20-mutations phase21-mutations phase22-mutations phase23-mutations phase24-mutations phase25-mutations phase26-mutations phase27-mutations phase28-mutations phase29-mutations phase30-mutations phase31-mutations phase32-mutations phase33-mutations phase34-mutations phase35-mutations phase36-mutations phase37-mutations phase38-mutations phase39-mutations phase40-mutations phase41-mutations phase42-mutations phase43-mutations phase44-mutations phase45-mutations phase46-mutations phase47-mutations phase48-mutations phase49-mutations phase50-mutations phase51-mutations phase52-mutations phase53-mutations phase54-mutations phase55-mutations phase56-mutations phase57-mutations phase58-mutations phase59-mutations phase60-mutations

doctor:
	@echo "=== Tool versions ==="
	@go version
	@dafny --version
	@elan --version
	@go2lean version
	@java -version 2>&1 | head -1
	@test -x "$(Z3_416_EXE)" && "$(Z3_416_EXE)" --version || echo "MISSING Z3_416_EXE: $(Z3_416_EXE)"
	@test -f "$(GOBRA_JAR)" && echo "gobra.jar: $(GOBRA_JAR)" || echo "MISSING GOBRA_JAR: $(GOBRA_JAR)"
	@echo "=== go2lean doctor ==="
	@go2lean doctor || true

manifests:
	go test -v -count=1 ./manifests/

regressions:
	go test -v -count=1 . ./go2lean/... ./gobra/sll/ ./gobra/bag/ ./gobra/queue_dll/ ./gobra/dqueue/ ./gobra/dll/ ./gobra/binomial_queue/ ./gobra/hash_tab/ ./gobra/cuckoo/ ./gobra/set_view/ ./gobra/bimap/ ./gobra/linked_hash_map/ ./gobra/multiset/ ./gobra/multimap/ ./gobra/table/ ./gobra/immutable/ ./gobra/binary_tree/ ./gobra/splay_tree/

dafny:
	dafny verify --solver-path "$(Z3_416_EXE)" specs/common.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/shell_sort.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/heap.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/union_find.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/merge_sort.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/stack.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/queue.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/evicting_queue.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/linear_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/quicklist.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/stream.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase3_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/quick_sort.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/heap_sort.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/multiway_merge.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/string_sort.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/ordering.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase4_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" specs/bheap.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/priority_queue.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/multiway_pq.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/stable_pq.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/min_max_pq.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/index_pq.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase5_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/binomial_queue.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/fib_heap.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase6_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/ranges.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/range_set.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/range_map.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/binary_search_st.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/fenwick_tree.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/segment_tree.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/sparse_vector.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase7_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/math_util.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/bitmap.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/crc.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/hashing.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase8_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/hash_specs.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/hash_tab.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/hash_tab_dll.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/hash_tab_bt.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/hash_grow.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase9_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/cuckoo.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/hash_set.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/set_view.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/set_util.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/map_util.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/iter_util.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/g_lib.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase10_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/bimap.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/linked_hash_map.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/multiset.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase11_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/multimap.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase12_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/table.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/immutable.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase13_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/avl_tree.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/tree_set.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase15_driver.dfy
	dafny verify --verification-time-limit 120 --solver-path "$(Z3_416_EXE)" dafny/rb_tree.dfy
	dafny verify --verification-time-limit 120 --solver-path "$(Z3_416_EXE)" dafny/interval_tree.dfy
	dafny verify --verification-time-limit 120 --solver-path "$(Z3_416_EXE)" dafny/phase16_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/b_tree.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/skip_list.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase17_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/trie.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/tst.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/patricia_trie.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase18_driver.dfy
	dafny verify --verification-time-limit 120 --solver-path "$(Z3_416_EXE)" dafny/substring.dfy
	dafny verify --verification-time-limit 120 --solver-path "$(Z3_416_EXE)" dafny/suffix_array.dfy
	dafny verify --verification-time-limit 120 --solver-path "$(Z3_416_EXE)" dafny/phase19_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/srcpos.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/regex_ast.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/regex_parser.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/automata.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase20_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/graph.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase21_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/graph.dfy dafny/generic_graph.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase22_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/weighted_graphs.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase23_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/optimization.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase24_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/stats.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase25_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/numerical_geometry.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase26_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/ieee754.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/probabilistic.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase28_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/codecs.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase29_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/framing.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase30_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/lz4_bzip2.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase31_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/lzma_xz.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase32_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/zstd.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase33_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/ppmd.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase34_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/cache_policies.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/phase35_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/lexical_ranking.dfy dafny/phase43_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/astar_vector.dfy dafny/phase44_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/roaring.dfy dafny/phase45_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/metric_minhash.dfy dafny/phase46_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/cuckoo_filter.dfy dafny/phase47_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/countmin_ddsketch.dfy dafny/phase48_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/r_tree.dfy dafny/phase49_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/hnsw.dfy dafny/phase50_driver.dfy
	dafny verify --solver-path "$(Z3_416_EXE)" dafny/analysis_search.dfy dafny/phase52_driver.dfy
	dafny verify --verification-time-limit 60 --solver-path "$(Z3_416_EXE)" dafny/sequence_algorithms.dfy
	dafny verify --verification-time-limit 60 --solver-path "$(Z3_416_EXE)" dafny/phase53_driver.dfy
	dafny verify --verification-time-limit 60 --solver-path "$(Z3_416_EXE)" dafny/external_sort.dfy
	dafny verify --verification-time-limit 60 --solver-path "$(Z3_416_EXE)" dafny/ordered_tree.dfy
	dafny verify --verification-time-limit 60 --solver-path "$(Z3_416_EXE)" dafny/graph_relations.dfy
	dafny verify --verification-time-limit 60 --solver-path "$(Z3_416_EXE)" dafny/b_tree_split_join.dfy
	dafny verify --verification-time-limit 60 --solver-path "$(Z3_416_EXE)" dafny/game_search.dfy
	dafny verify --verification-time-limit 60 --solver-path "$(Z3_416_EXE)" dafny/round_robin.dfy
	dafny verify --verification-time-limit 60 --solver-path "$(Z3_416_EXE)" dafny/optimal_search_geometry.dfy
	dafny verify --verification-time-limit 60 --solver-path "$(Z3_416_EXE)" dafny/buddy_allocator.dfy

dafny-diff:
	go test -v -count=1 ./dafny/

tla:
	java -XX:+UseParallelGC -jar "$(TLA_TOOLS_JAR)" -workers 2 specs/cache_intern.tla
	java -XX:+UseParallelGC -jar "$(TLA_TOOLS_JAR)" -workers 2 specs/ts_linear.tla
	java -XX:+UseParallelGC -jar "$(TLA_TOOLS_JAR)" -workers 2 specs/ts_trees.tla
	java -XX:+UseParallelGC -jar "$(TLA_TOOLS_JAR)" -workers 2 specs/ts_hashes_graphs.tla
	java -XX:+UseParallelGC -jar "$(TLA_TOOLS_JAR)" -workers 2 specs/ts_caches_probabilistic.tla
	java -XX:+UseParallelGC -jar "$(TLA_TOOLS_JAR)" -workers 2 specs/disk_indexes.tla
	java -XX:+UseParallelGC -jar "$(TLA_TOOLS_JAR)" -workers 2 specs/disk_database.tla
	java -XX:+UseParallelGC -jar "$(TLA_TOOLS_JAR)" -workers 2 specs/ts_new_twins.tla
	java -XX:+UseParallelGC -jar "$(TLA_TOOLS_JAR)" -workers 2 specs/external_sort_protocol.tla
	java -XX:+UseParallelGC -jar "$(TLA_TOOLS_JAR)" -workers 2 specs/ordered_tree_protocol.tla
	java -XX:+UseParallelGC -jar "$(TLA_TOOLS_JAR)" -workers 2 specs/graph_snapshot_protocol.tla
	java -XX:+UseParallelGC -jar "$(TLA_TOOLS_JAR)" -workers 2 specs/b_tree_ownership.tla
	java -XX:+UseParallelGC -jar "$(TLA_TOOLS_JAR)" -workers 2 specs/game_search_protocol.tla
	java -XX:+UseParallelGC -jar "$(TLA_TOOLS_JAR)" -workers 2 specs/tsp_search_protocol.tla
	java -XX:+UseParallelGC -jar "$(TLA_TOOLS_JAR)" -workers 2 specs/buddy_allocator_protocol.tla

GO2LEAN_PKGS := shell_sort_int heap_int union_find_int merge_sort_int \
                stack_int queue_int evicting_queue_int bag_int \
                quicklist_int \
                quick_sort_int heap_sort_int multiway_merge_int \
                string_sort_int ordering_int \
                priority_queue_int multiway_pq_int stable_pq_int \
                min_max_pq_int index_pq_int \
                binomial_queue_int fib_heap_int \
                binary_search_st_int fenwick_tree_int segment_tree_int sparse_vector_int \
                ranges_int range_set_int range_map_int \
                crc_int hashing_int bitmap_int \
                hash_tab_int hash_tab_dll_int hash_tab_bt_int hash_grow_int \
                cuckoo_int hash_set_int set_view_int set_util_int map_util_int iter_util_int g_lib_int \
                bimap_int linked_hash_map_int multiset_int multimap_int table_int immutable_int stats_int \
                run_length_int huffman_int lzw_int compress_z_int \
                selection_int counting_sort_int lcs_subsequence_int

go2lean:
	@for p in $(GO2LEAN_PKGS); do \
	  ws="$(GO2LEAN_TMP)-$$p"; \
	  rm -rf "$$ws"; \
	  go2lean compile -workspace "$$ws" -module . "./go2lean/$$p" || exit 1; \
	  go2lean props   -workspace "$$ws" -module . -package "github.com/pschlump/pluto/verification/go2lean/$$p" || exit 1; \
	  go2lean hunt    -prove=false -workspace "$$ws" -module . || exit 1; \
	done

gobra:
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i specs/common.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/generics_spike/probe_comparator.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/sll/sll.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/bag/bag.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/queue_dll/queue_dll.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/dqueue/dqueue.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/dll/dll.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/binomial_queue/binomial_queue.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/hash_tab/hash_tab.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" --chop 10 -i gobra/cuckoo/cuckoo.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/set_view/set_view.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/bimap/bimap.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/linked_hash_map/linked_hash_map.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/multiset/multiset.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/multimap/multimap.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/table/table.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/immutable/immutable.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/binary_tree/binary_tree.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/splay_tree/splay_tree.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/avl_tree/avl_tree.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/rb_tree/rb_tree.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/interval_tree/interval_tree.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/b_tree/b_tree.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/skip_list/skip_list.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/trie/trie.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/tst/tst.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/patricia_trie/patricia_trie.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/substring/substring.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/suffix_array/suffix_array.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/srcpos/srcpos.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/regex_ast/regex_ast.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/nfa/nfa.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/dfa/dfa.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/graph/graph.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/digraph/digraph.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/symbol_graph/symbol_graph.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/generic_graph/generic_graph.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/dijkstra/dijkstra.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/bellman_ford/bellman_ford.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/floyd_warshall/floyd_warshall.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/mst/mst.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/global_mincut/global_mincut.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/maxflow/maxflow.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/bipartite/bipartite.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/assignment_problem/assignment_problem.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/bloom/bloom.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/bloom_filter/bloom_filter.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/hyperloglog/hyperloglog.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/deflate/deflate.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/gzip/gzip.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/zlib/zlib.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/bk_tree/bk_tree.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/minhash/minhash.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/cuckoo_filter/cuckoo_filter.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/count_min/count_min.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/ddsketch/ddsketch.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/r_tree/r_tree.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/hnsw/hnsw.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/ts_new_twins/ts_new_twins.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/analysis_search/analysis_search.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/external_sort_protocol/external_sort_protocol.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/ordered_tree/ordered_tree.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/graph_snapshot/graph_snapshot.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/b_tree_split_join/b_tree_split_join.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/game_search/game_search.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/optimal_search_geometry/optimal_search_geometry.gobra
	Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/buddy_allocator/buddy_allocator.gobra

phase11-mutations:
	python3 phase11_mutations.py

phase12-mutations:
	python3 phase12_mutations.py

phase13-mutations:
	python3 phase13_mutations.py

phase14-mutations:
	python3 phase14_mutations.py

phase15-mutations:
	python3 phase15_mutations.py

phase16-mutations:
	python3 phase16_mutations.py

phase17-mutations:
	python3 phase17_mutations.py

phase18-mutations:
	python3 phase18_mutations.py

phase19-mutations:
	python3 phase19_mutations.py

phase20-mutations:
	python3 phase20_mutations.py

phase21-mutations:
	python3 phase21_mutations.py

phase22-mutations:
	python3 phase22_mutations.py

phase23-mutations:
	python3 phase23_mutations.py

phase24-mutations:
	python3 phase24_mutations.py

phase25-mutations:
	python3 phase25_mutations.py

phase26-mutations:
	python3 phase26_mutations.py

phase27-mutations:
	python3 phase27_mutations.py

phase28-mutations:
	python3 phase28_mutations.py

phase29-mutations:
	python3 phase29_mutations.py

phase30-mutations:
	python3 phase30_mutations.py

phase31-mutations:
	python3 phase31_mutations.py

phase32-mutations:
	python3 phase32_mutations.py

phase33-mutations:
	python3 phase33_mutations.py

phase34-mutations:
	python3 phase34_mutations.py

phase35-mutations:
	python3 phase35_mutations.py

phase36-mutations:
	python3 phase36_mutations.py

phase37-mutations:
	python3 phase37_mutations.py

phase38-mutations:
	python3 phase38_mutations.py

phase39-mutations:
	python3 phase39_mutations.py

phase40-mutations:
	python3 phase40_mutations.py

phase41-mutations:
	python3 phase41_mutations.py

phase42-mutations:
	python3 phase42_mutations.py

phase43-mutations:
	python3 phase43_mutations.py

phase44-mutations:
	python3 phase44_mutations.py

phase45-mutations:
	python3 phase45_mutations.py

phase46-mutations:
	python3 phase46_mutations.py

phase53-mutations:
	python3 phase53_mutations.py

phase54-mutations:
	python3 phase54_mutations.py

phase55-mutations:
	python3 phase55_mutations.py

phase56-mutations:
	python3 phase56_mutations.py

phase57-mutations:
	python3 phase57_mutations.py

phase58-mutations:
	python3 phase58_mutations.py

phase59-mutations:
	python3 phase59_mutations.py

phase60-mutations:
	python3 phase60_mutations.py

phase52-mutations:
	python3 phase52_mutations.py

phase51-mutations:
	python3 phase51_mutations.py

phase50-mutations:
	python3 phase50_mutations.py

phase49-mutations:
	python3 phase49_mutations.py

phase48-mutations:
	python3 phase48_mutations.py

phase47-mutations:
	python3 phase47_mutations.py

# Expected-failure capability probes documenting Gobra v26.09's Go-subset gaps.
gobra-probes:
	@echo "--- Probe 1: Go generics (expected parser failure on v26.09) ---"
	-Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/generics_spike/probe_generics.gobra
	@echo "--- Probe 3: range-over-func iter.Seq (expected type error on v26.09) ---"
	-Z3_EXE="$(Z3_416_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/generics_spike/probe_iter.gobra

clean:
	rm -rf "$(GO2LEAN_TMP)"-*
