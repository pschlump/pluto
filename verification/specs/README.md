# Reusable Formal Specification Conventions for Pluto

This directory defines the shared abstract vocabulary used across Phase 0 and
subsequent verification phases. Every tool-specific library (`common.dfy`,
`common.gobra`, and Go postcondition helpers for `go2lean`) implements the
same mathematical contracts so claims remain comparable across verifiers.

## 1. Comparators and Equality

Pluto never boxes elements into interfaces; ordered structures use either
`cmp.Ordered` (`<`/`>`) or a caller-supplied `cmpFn func(a, b T) int`, and
equality-based structures use either `==` or `eq func(a, b T) bool`.

### Three-way comparator laws (`TotalOrder`)

A comparator `cmp(a, b) -> int` is **lawful** if, defining `a <= b` as
`cmp(a, b) <= 0` and `a ~ b` as `cmp(a, b) == 0`:

1. **Reflexivity:** `cmp(a, a) == 0`
2. **Antisymmetry (sign):** `cmp(a, b) < 0 <==> cmp(b, a) > 0` (and
   `cmp(a, b) == 0 <==> cmp(b, a) == 0`)
3. **Transitivity:**
   - `cmp(a, b) <= 0 && cmp(b, c) <= 0 ==> cmp(a, c) <= 0`
   - `cmp(a, b) < 0 && cmp(b, c) <= 0 ==> cmp(a, c) < 0`
   - `cmp(a, b) <= 0 && cmp(b, c) < 0 ==> cmp(a, c) < 0`
4. **Purity / determinism:** repeated calls on equal values return the same
   sign and do not mutate the container (no reentrancy).

Note: `cmp(a, b) == 0` defines an equivalence relation `~`, not necessarily
structural Go equality `==` (e.g., `TestTreeNode{S, N}` orders by `S` and
ignores satellite field `N`). Specifications that distinguish satellite data
(stability, duplicate replacement, `Equal`) must state explicitly whether
they assert structural equality `==` or comparator equivalence `~`.

For IEEE-754 floats, `NaN` violates reflexivity under `<`/`>` unless ordered
by `cmp.Compare` (which places `NaN` below `-Inf` and treats `NaN == NaN`).
Numeric proofs must state whether `NaN` is excluded or ordered via
`cmp.Compare`.

### Equivalence and hash agreement (`EqHash`)

An equality function `eq(a, b) -> bool` must be reflexive, symmetric, and
transitive (and pure/non-reentrant). When paired with `hash(a) -> uint64`,
**agreement** is required:

`eq(a, b) ==> hash(a) == hash(b)`

## 2. Sequences (`Seq`)

Used for `stack`, `queue`, `queue_dll`, `dqueue`, `evicting_queue`, `sll`,
`dll`, `quicklist`, `bag`, `stream`, and slice algorithms (`shell_sort`,
`merge_sort`, `quick_sort`, `heap_sort`, `multiway_merge`).

- Abstract state is a finite mathematical sequence `s : Seq<T>` indexed
  `0 .. |s| - 1`.
- **Sortedness (non-decreasing):**
  `Sorted(s, cmp) <==> forall i, j :: 0 <= i < j < |s| ==> cmp(s[i], s[j]) <= 0`
- **Strictly sorted:**
  `StrictlySorted(s, cmp) <==> forall i, j :: 0 <= i < j < |s| ==> cmp(s[i], s[j]) < 0`
- **Stability (sorting):** for any two elements with `cmp(x, y) == 0`, their
  relative order in the output equals their relative order in the input.
  (`shell_sort`, `quick_sort`, and `heap_sort` do **not** claim stability;
  `merge_sort`, `multiway_merge`, and `ordering.SortedCopy` do.)
- **Reversal:** `Rev(s)[i] == s[|s| - 1 - i]`.

## 3. Multisets (`Multiset`)

Used for `heap`, `priority_queue`, `multiway_pq`, `stable_pq`, `min_max_pq`,
`index_pq`, `binomial_queue`, `fib_heap`, `multiset`, and sorting permutation
obligations.

- Abstract state is a finite bag `m : Multiset<T>` mapping each value to its
  non-negative multiplicity `m[x] >= 0`, with total cardinality `|m|`.
- **Permutation:** `IsPermutation(a, b) <==> ToMultiset(a) == ToMultiset(b)`.
- **Min-heap property (0-based array `a` of length `n`):**
  `IsMinHeap(a, cmp) <==> forall i :: 1 <= i < |a| ==> cmp(a[(i-1)/2], a[i]) <= 0`
  Lemma: `|a| > 0 && IsMinHeap(a, cmp) ==> forall k :: 0 <= k < |a| ==> cmp(a[0], a[k]) <= 0`.

## 4. Finite Maps and Sets (`FiniteMap`, `FiniteSet`)

Used for `binary_tree`, `avl_tree`, `rb_tree`, `splay_tree`, `b_tree`,
`skip_list`, `binary_search_st`, `tree_set`, `hash_set`, `hash_tab*`,
`hash_grow`, `cuckoo*`, `sharded_hash_ts`, `linked_hash_map`, `bimap`,
`multimap`, `table`, `trie`, `tst`, `patricia_trie`, `sparse_vector`, and
`immutable` map/set families.

- Abstract state is a partial function `M : K -> V` with finite domain
  `dom(M)` (for sets, `S : FiniteSet<K>`).
- **Duplicate replacement:** Pluto's ordered trees and hash tables replace
  the stored element on insert of an equivalent key (`M' == M[k := v]`),
  returning `replaced`/`inserted` booleans per each package's documented
  contract. First-representative structures (`linked_hash_map`, `intern`,
  `multiset.LinkedHashMultiset`) explicitly specify `KeepFirst` instead.
- **Bijection (`bimap`):** two finite maps `F : K -> V`, `R : V -> K` with
  `k in dom(F) && F[k] == v <==> v in dom(R) && R[v] == k`.
- **Canonical nonzero map (`sparse_vector`):** `forall k in dom(M) :: M[k] != 0`.

## 5. Nil, Zero-Value, Error, and Panic Conventions

Pluto's global design contract separates **tolerant empty semantics** from
**documented programmer-error panics**:

1. **Tolerant nil / zero-value operations:** Reads, searches, deletes, pops,
   peeks, walks, iterators, and `Len`/`IsEmpty` on a `nil` pointer or zero-value
   struct never panic; they behave identically to an empty container (returning
   `(zero, false)`, `ErrEmpty*`, `ErrNotFound`, `0`, or an empty iterator).
2. **Documented panic surface:** Every package documents its exact panic
   preconditions (typically: passing a `nil` comparator/equality/hash callback
   to a `*Func` constructor, or mutating/inserting into a `nil` or
   unconstructed zero-value container that requires a stored comparator/eq/hash
   function).
3. **Verification treatment of panics:**
   - **Under normal preconditions** (non-nil constructed container, non-nil
     callbacks, in-bounds arguments where required): proofs establish **complete
     absence of panics** (no out-of-bounds access, no nil dereference, no
     divide-by-zero, no unexpected panic).
   - **At the documented panic boundary:** specifications explicitly record
     the panic precondition (e.g., `requires cmpFn != nil`) rather than hiding
     it, and differential/unit tests pin the exact panic condition and message.
4. **Assumptions & Trusted Computing Base (TCB):** Every proof manifest must
   explicitly list:
   - comparator/hash/equality law assumptions,
   - absence of caller aliasing or callback reentrancy,
   - integer width assumptions (64-bit `int` vs unbounded mathematical `int`),
   - verifier, SMT solver, translator, and standard-library models.
