package verification_test

import (
	"iter"
	"reflect"
	"strings"
	"testing"

	"github.com/pschlump/pluto/patricia_trie"
	"github.com/pschlump/pluto/trie"
	"github.com/pschlump/pluto/tst"
)

type phase18Payload struct {
	Name string
	N    int
}

func phase18Keys[T any](all func() iter.Seq2[string, T]) []string {
	var keys []string
	for key := range all() {
		keys = append(keys, key)
	}
	return keys
}

func TestPhase18TrieEmptyBinaryAndPruning(t *testing.T) {
	var tree trie.Trie[phase18Payload]
	binary := string([]byte{0xff, 0x00, 0x80})
	keys := []string{"", "a", "ab", "abc", "b", binary, "é", "\xc3"}
	for i, key := range keys {
		if !tree.Insert(key, phase18Payload{Name: key, N: i}) {
			t.Fatalf("first Insert(%q) replaced a value", key)
		}
	}
	if tree.Insert("a", phase18Payload{Name: "replacement", N: 99}) || tree.Length() != len(keys) {
		t.Fatal("duplicate Insert did not replace without changing length")
	}
	if got, ok := tree.Search("a"); !ok || got.N != 99 {
		t.Fatalf("replacement = %#v, %v", got, ok)
	}
	if got := phase18Keys(tree.All); !reflect.DeepEqual(got, []string{"", "a", "ab", "abc", "b", "\xc3", "é", binary}) {
		t.Fatalf("byte-sorted keys = %q", got)
	}
	if got := tree.KeysThatMatch("."); !reflect.DeepEqual(got, []string{"a", "b", "\xc3"}) {
		t.Fatalf("dot must match exactly one byte: %q", got)
	}
	if got := tree.LongestPrefixOf("abcd"); got != "abc" {
		t.Fatalf("LongestPrefixOf = %q", got)
	}
	if !tree.Delete("a") || !tree.Contains("ab") || !tree.Contains("") {
		t.Fatal("deleting a prefix key damaged a descendant or the empty key")
	}
	if !tree.Delete("") || tree.Contains("") || tree.Length() != len(keys)-2 {
		t.Fatal("empty-key deletion or length accounting failed")
	}
	for _, key := range []string{"ab", "abc", "b", binary, "é", "\xc3"} {
		if !tree.Delete(key) {
			t.Fatalf("Delete(%q) failed", key)
		}
	}
	if !tree.IsEmpty() || len(tree.KeysWithPrefix("")) != 0 {
		t.Fatal("pruning did not return the trie to empty")
	}
}

func TestPhase18TSTEmptyRejectionAndByteNavigation(t *testing.T) {
	var tree tst.Tst[phase18Payload]
	if tree.Insert("", phase18Payload{}) || tree.Delete("") || tree.Contains("") || tree.Length() != 0 {
		t.Fatal("TST accepted an empty key")
	}
	binary := string([]byte{0xff, 0x00, 0x80})
	for i, key := range []string{"she", "shells", "sea", "shore", "by", binary, "é", "\xc3"} {
		tree.Insert(key, phase18Payload{Name: key, N: i})
	}
	if tree.Insert("sea", phase18Payload{N: 99}) || tree.Length() != 8 {
		t.Fatal("TST duplicate replacement changed length")
	}
	if got := tree.KeysWithPrefix("sh"); !reflect.DeepEqual(got, []string{"she", "shells", "shore"}) {
		t.Fatalf("prefix keys = %q", got)
	}
	if got := tree.KeysThatMatch(".he"); !reflect.DeepEqual(got, []string{"she"}) {
		t.Fatalf("wildcard keys = %q", got)
	}
	if got := tree.LongestPrefixOf("shellsort"); got != "shells" {
		t.Fatalf("LongestPrefixOf = %q", got)
	}
	if !tree.Delete("she") || !tree.Contains("shells") || !tree.Delete(binary) || tree.Contains(binary) {
		t.Fatal("ternary deletion or binary-key pruning failed")
	}
	if got, ok := tree.Search("sea"); !ok || got.N != 99 {
		t.Fatalf("remaining replacement = %#v, %v", got, ok)
	}
}

func phase18GlobMatch(pattern, key string) bool {
	var tree patricia_trie.PatriciaTrie[int]
	tree.Insert(key, 1)
	matched := false
	for got := range tree.KeysThatMatch(pattern) {
		if got == key {
			matched = true
		}
	}
	return matched
}

func TestPhase18PatriciaCriticalBitsAndGlob(t *testing.T) {
	var tree patricia_trie.PatriciaTrie[phase18Payload]
	binary := string([]byte{0xff, 0x00, 0x80})
	for i, key := range []string{"", "a", "ab", "abc", "b", "user", "user:1000", binary, "\x00", "\xff"} {
		tree.Insert(key, phase18Payload{Name: key, N: i})
	}
	if tree.Insert("ab", phase18Payload{N: 99}) || tree.Length() != 10 {
		t.Fatal("Patricia duplicate replacement changed length")
	}
	if key, value, ok := tree.LongestPrefixOf("user:1000:cart"); !ok || key != "user:1000" || value.N != 6 {
		t.Fatalf("LongestPrefixOf = %q, %#v, %v", key, value, ok)
	}
	if got := tree.KeysWithPrefix("ab"); !reflect.DeepEqual(got, []string{"ab", "abc"}) {
		t.Fatalf("prefix after critical-bit splits = %q", got)
	}
	if !tree.Delete("ab") || !tree.Contains("abc") || !tree.Delete("") || !tree.Contains("a") {
		t.Fatal("Patricia sibling collapse damaged another key")
	}

	vectors := []struct {
		pattern, key string
		want         bool
	}{
		{"", "", true}, {"*", "", false}, {"*", "abc", true},
		{"a*", "a", true}, {"*a", "ba", true}, {"a*b", "ab", true},
		{"?", "a", true}, {"?", "ab", false}, {`a\*b`, "a*b", true},
		{`a\*b`, "aXb", false}, {"[a-c]", "b", true}, {"[c-a]", "b", true},
		{"[^abc]", "d", true}, {"[^abc]", "a", false}, {"[b", "b", true},
		{"[", "[", false}, {"[^", "x", true}, {"[a-]", "^", true},
		{"[\x80-\xff]", "\xfe", true},
	}
	for _, vector := range vectors {
		if got := phase18GlobMatch(vector.pattern, vector.key); got != vector.want {
			t.Errorf("glob %q against %q = %v, want %v", vector.pattern, vector.key, got, vector.want)
		}
	}
	if phase18GlobMatch(strings.Repeat("*?", 1001)+"a", strings.Repeat("a", 1002)) {
		t.Fatal("glob nesting limit was not enforced")
	}
}
