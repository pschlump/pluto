# Isolated verification harness for github.com/pschlump/pluto (Phase 0).
# Pluto's production go.mod remains zero-dependency (stdlib only).

include tools.versions

PATH := $(HOME)/go/bin:$(HOME)/.elan/bin:/opt/homebrew/bin:$(PATH)
export PATH

GO2LEAN_TMP ?= /tmp/pluto-go2lean

.DEFAULT_GOAL := all

.PHONY: all doctor dafny dafny-diff go2lean gobra gobra-probes clean

all: dafny dafny-diff go2lean gobra

doctor:
	@echo "=== Tool versions ==="
	@go version
	@dafny --version
	@elan --version
	@go2lean version
	@java -version 2>&1 | head -1
	@test -x "$(GOBRA_Z3_EXE)" && "$(GOBRA_Z3_EXE)" --version || echo "MISSING GOBRA_Z3_EXE: $(GOBRA_Z3_EXE)"
	@test -f "$(GOBRA_JAR)" && echo "gobra.jar: $(GOBRA_JAR)" || echo "MISSING GOBRA_JAR: $(GOBRA_JAR)"
	@echo "=== go2lean doctor ==="
	@go2lean doctor || true

dafny:
	dafny verify specs/common.dfy
	dafny verify dafny/shell_sort.dfy
	dafny verify dafny/heap.dfy
	dafny verify dafny/driver.dfy

dafny-diff:
	go test -v -count=1 ./dafny/

go2lean:
	rm -rf "$(GO2LEAN_TMP)-shell" "$(GO2LEAN_TMP)-heap"
	go2lean compile -workspace "$(GO2LEAN_TMP)-shell" -module . ./go2lean/shell_sort_int
	go2lean props   -workspace "$(GO2LEAN_TMP)-shell" -module . -package github.com/pschlump/pluto/verification/go2lean/shell_sort_int
	go2lean hunt    -workspace "$(GO2LEAN_TMP)-shell" -module .
	go2lean compile -workspace "$(GO2LEAN_TMP)-heap"  -module . ./go2lean/heap_int
	go2lean props   -workspace "$(GO2LEAN_TMP)-heap"  -module . -package github.com/pschlump/pluto/verification/go2lean/heap_int
	go2lean hunt    -workspace "$(GO2LEAN_TMP)-heap"  -module .

gobra:
	Z3_EXE="$(GOBRA_Z3_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i specs/common.gobra
	Z3_EXE="$(GOBRA_Z3_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/generics_spike/probe_comparator.gobra
	Z3_EXE="$(GOBRA_Z3_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/sll/sll.gobra

# Expected-failure capability probes documenting Gobra v26.09's Go-subset gaps.
gobra-probes:
	@echo "--- Probe 1: Go generics (expected parser failure on v26.09) ---"
	-Z3_EXE="$(GOBRA_Z3_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/generics_spike/probe_generics.gobra
	@echo "--- Probe 3: range-over-func iter.Seq (expected type error on v26.09) ---"
	-Z3_EXE="$(GOBRA_Z3_EXE)" java -jar -Xss128m "$(GOBRA_JAR)" -i gobra/generics_spike/probe_iter.gobra

clean:
	rm -rf "$(GO2LEAN_TMP)-shell" "$(GO2LEAN_TMP)-heap" "$(GO2LEAN_TMP)-direct"
