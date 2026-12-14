/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package rangekinds_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// phase7Wrappers are the go2lean wrapper packages of Phase 7.  From Phase 7 on
// a wrapper keeps two things apart: the functions go2lean searches (the
// targets of its `// go2lean:spec` properties) and the spec oracles that
// state their expected answers.
var phase7Wrappers = []string{
	"binary_search_st_int",
	"fenwick_tree_int",
	"segment_tree_int",
	"sparse_vector_int",
	"ranges_int",
	"range_set_int",
	"range_map_int",
}

// phase8Wrappers are the go2lean wrapper packages of Phase 8, under the
// same rule.
var phase8Wrappers = []string{
	"crc_int",
	"hashing_int",
	"bitmap_int",
}

// phase9Wrappers are the go2lean wrapper packages of Phase 9, under the
// same rule.
var phase9Wrappers = []string{
	"hash_tab_int",
	"hash_tab_dll_int",
	"hash_tab_bt_int",
	"hash_grow_int",
}

// phase10Wrappers are the go2lean wrapper packages of Phase 10, under the
// same rule.
var phase10Wrappers = []string{
	"cuckoo_int",
	"hash_set_int",
	"set_view_int",
	"set_util_int",
	"map_util_int",
	"iter_util_int",
	"g_lib_int",
}

var phase11Wrappers = []string{
	"bimap_int",
	"linked_hash_map_int",
	"multiset_int",
}

var phase12Wrappers = []string{"multimap_int"}

var phase13Wrappers = []string{"table_int", "immutable_int"}

// TestWrapperOraclesAreSeparate checks that no helper of a Phase 7–13
// wrapper is
// reachable from both a function under test and a spec oracle.  go2lean's
// mutation pass mutates the wrapper package's own functions and checks that
// each spec sees the change; a helper shared by a function and its oracle is
// mutated in both at once, so such a mutant is invisible and the pass reports
// a spec as insensitive when it is merely blind to its own guard.
func TestWrapperOraclesAreSeparate(t *testing.T) {
	all := make([]string, 0, len(phase7Wrappers)+len(phase8Wrappers)+len(phase9Wrappers)+len(phase10Wrappers)+len(phase11Wrappers)+len(phase12Wrappers)+len(phase13Wrappers))
	all = append(all, phase7Wrappers...)
	all = append(all, phase8Wrappers...)
	all = append(all, phase9Wrappers...)
	all = append(all, phase10Wrappers...)
	all = append(all, phase11Wrappers...)
	all = append(all, phase12Wrappers...)
	all = append(all, phase13Wrappers...)
	for _, pkg := range all {
		path := filepath.Join("..", pkg, pkg+".go")
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v", pkg, err)
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, source, parser.ParseComments)
		if err != nil {
			t.Fatalf("%s: %v", pkg, err)
		}

		// Every top-level function, and the local functions its body calls.
		bodies := map[string]*ast.BlockStmt{}
		calls := map[string]map[string]bool{}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil {
				continue
			}
			bodies[fn.Name.Name] = fn.Body
			called := map[string]bool{}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					if id, ok := call.Fun.(*ast.Ident); ok {
						called[id.Name] = true
					}
				}
				return true
			})
			calls[fn.Name.Name] = called
		}
		if len(bodies) == 0 {
			t.Fatalf("%s: no functions found in %s", pkg, path)
		}

		// The functions under test are the go2lean:spec targets.
		var targets, specs []string
		for _, group := range file.Comments {
			for _, comment := range group.List {
				if name, ok := strings.CutPrefix(comment.Text, "// go2lean:spec "); ok {
					targets = append(targets, strings.TrimSpace(name))
				}
			}
		}
		if len(targets) == 0 {
			t.Fatalf("%s: no `// go2lean:spec` targets found in %s", pkg, path)
		}
		for name := range bodies {
			if strings.HasPrefix(name, "Spec") {
				specs = append(specs, name)
			}
		}
		sort.Strings(targets)
		sort.Strings(specs)

		// The local functions reachable from each root, through other helpers.
		reach := func(root string) map[string]bool {
			seen := map[string]bool{}
			var walk func(string)
			walk = func(from string) {
				var next []string
				for name := range calls[from] {
					if _, isLocal := bodies[name]; isLocal && !seen[name] {
						seen[name] = true
						next = append(next, name)
					}
				}
				for _, name := range next {
					walk(name)
				}
			}
			walk(root)
			return seen
		}
		fromTargets, fromSpecs := map[string]bool{}, map[string]bool{}
		for _, name := range targets {
			if bodies[name] == nil {
				t.Fatalf("%s: go2lean:spec %s has no function", pkg, name)
			}
			for helper := range reach(name) {
				fromTargets[helper] = true
			}
		}
		for _, name := range specs {
			for helper := range reach(name) {
				fromSpecs[helper] = true
			}
		}
		var shared []string
		for helper := range fromTargets {
			if fromSpecs[helper] {
				shared = append(shared, helper)
			}
		}
		if len(shared) > 0 {
			sort.Strings(shared)
			t.Errorf("%s: %s is reachable from both a function under test and a spec oracle; "+
				"a mutant of a shared helper is invisible to the spec", pkg, strings.Join(shared, ", "))
		}
	}
}
