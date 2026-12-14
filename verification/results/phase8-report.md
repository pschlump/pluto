# Phase 8 Verification Report and Gate Status (`verify/phase-08-math-bits-and-hashing`)

Date: 2026-12-11
Branch: `verify/phase-08-math-bits-and-hashing` (cut from Phase 7's `261274c`, in
the same worktree)
Host: macOS (Darwin 27.2.0, `darwin/arm64`), Go `1.27.4`
Pinned solver & tools: Dafny `4.11.0`, Z3 `4.16.0` (shared by Dafny and Gobra), `.NET 8.0.134`, go2lean `v0.1.3`, elan `4.5.0`, Lean `4.35.0` (`eb6cafb7`), Lake `5.0.0-src+eb6cafb`, Gobra `v26.09` (`d2c5af54`), OpenJDK `11.0.28`, sbt `2.1.2`

## 1. Phase 8 Summary & Gate Status

**Gate status: PASS** across the five Phase 8 packages (`math_util`,
`bitmap`, `crc`, `hashing` and `internal/murmur3`), bringing the total
formally verified Pluto packages to **38** (Phases 1–8).

Measured, not assumed: a full `make -C verification all` run — manifests,
regressions, Dafny, the differential tests, go2lean, Gobra — on the final
tree of this phase exited 0 in 13 min 58 s. All
42 Dafny files and all 8 Gobra targets report `0 errors`, with no
timeouts and no warnings (16,595 verification conditions in Dafny,
3,569 of them in this phase's five files). All 20 Go
test packages of `verification/` pass. go2lean ran on all 31
wrapper packages; the three of this phase report no counterexample, and the
only reports anywhere are the 9 already documented as model artefacts in
Phases 4, 5 and 7, at the same trial numbers as before. No production Go source of
the five packages changed in this phase: every path it touched is under
`verification/`, the packages' `README.adoc` (one of them new, for
`internal/murmur3`), the CI workflow and the plan document.

Phase 8 covers 2,998 lines of non-test Go: `math_util` (740), `bitmap`
(1,026), `crc` (181), `hashing` (969) and `internal/murmur3` (82). Its routes
are Dafny models linked to Go by differential tests, and go2lean's
direct-source search where go2lean can model the package. The models use
Dafny's bit-vectors for bytes and words (`crc`, `hashing`, `bitmap`) and
unbounded integers for Go's integer types (`math_util`), so that every
shift, rotate, xor and wraparound is Go's own or an exact function of the
type. No Gobra proof was attempted or needed (none of the five owns
pointers it reasons about). The Lean/Rocq check of Miller–Rabin's witness
completeness that the plan names for this phase was not attempted:
`IsPrime` is outside the model (§5).

**What this phase does not prove is a larger share of its packages than in
Phase 7, and the manifests say so.** In `hashing`, the five hash primitives
are transliterations of which Dafny proves termination and bounds, not
values — there is no simpler statement of a hash than the algorithm. In
`bitmap`, the model scans one bit and one byte at a time; Go's masked,
word-skipping and word-counting loops are tied to that definition by
differential tests, not by proof. In `math_util`, ten functions are proved
for every integer width at once and ten more are not modelled at all.
`ConsistentHash` is not modelled.

Gate criteria:

1. **Zero verifier errors.** All 42 Dafny files (models and drivers of
   Phases 1–8 plus `specs/common.dfy` and `specs/bheap.dfy`) and all
   8 Gobra targets report `0 errors`, with no timeouts and no
   warnings. No proof uses `assume`, `trust`, `decreases _`, `sorry`, or `axiom`
   (enforced by `manifest_test.go`).
2. **All Go tests pass**, including 38 packages' worth of manifests, the
   fifteen tests of this phase's differential suite, the regressions, the go2lean
   wrapper self-checks and the oracle-separation check, and the Gobra
   differential tests.
3. **SHA-256 manifests** exist for all 38 packages
   (`verification/manifests/*.json`; this phase adds `math_util.json`,
   `bitmap.json`, `crc.json`, `hashing.json` and `internal_murmur3.json`).
4. **All five newly verified packages** have a *Formal Verification* section
   in their `README.adoc` stating what was proved, by which route, and what was
   not. `internal/murmur3` had no README; it has one now.
5. **Regressions** for the Phase 8 boundary witnesses and the packages' panic
   contracts are in `verification/phase8_regressions_test.go`
   (`TestPhase8MathBitsAndHashingRegressions`: 24 documented panic sites, and
   the boundary values each model takes as its precondition).
6. **`gofmt -l .` is empty over the whole repository, `go vet ./...` is
   clean** inside `verification/`, the Pluto root module still has no
   `go.sum`, and the five packages' own test suites pass. One gate could
   not be run on this host: `golangci-lint 2.13.1` fails to typecheck
   under the host's Go `1.27.4` ("export data version 5 is greater than
   maximum supported version 4") and reports only that toolchain error, so
   lint results for the new Go under `verification/` are **not claimed**.
   The patterns that made lint fail in Phase 4 — an unchecked error,
   `WriteString(fmt.Sprint(v))`, a self-comparison — were looked for by
   hand in the new files. (`make lint` at the repository root does not
   reach `verification/`, a nested module, and no Go source outside it
   changed.)

## 2. Phase 8 Package Verification Matrix

| Package | Unbounded model (Dafny `4.11.0` + Z3 `4.16.0`) | Go differential test vs. Pluto | `go2lean v0.1.3` direct-source search |
|---|---|---|---|
| `math_util` | `math_util.dfy`: **799/799**, 0 errors (slowest single verification condition 0.2 s) | `TestMathUtilCheckedAndSaturatingAgainstDafny` — every pair of the twelve boundary values of each of the eight fixed-width integer types, plus 120 random pairs, for the eight operations; `TestMathUtilConvertAgainstDafny` — all 64 conversions between those types on twenty values each, checked and saturating | none: every bound comes from `unsafe.Sizeof`, which go2lean v0.1.3 treats as an arbitrary value (§3.4) |
| `bitmap` | `bitmap.dfy`: **802/802**, 0 errors (1.1 s) | four tests: `SetBit` on every one-byte buffer at 14 offsets and every two-byte buffer at 7; `BitCount` on every two-byte buffer for 30 ranges in each unit; `BitPos` on every two-byte buffer for 20 ranges in each unit, both bits, with and without an explicit end; the bit operations on every pair of one-byte sources; and nil, empty and longer buffers at random | 11/11 specs hold; 27 properties, 15 exhaustive; 56/70 mutants; 54 of 6,000 random runs of one function out of fuel |
| `crc` | `crc.dfy`: **762/762**, 0 errors (0.3 s) | `TestCRC32DifferentialAgainstDafny` and `TestCRC64DifferentialAgainstDafny` — the tables entry by entry for 12 32-bit and 10 64-bit polynomials, the updates and checksums of 95 messages per polynomial, each update in one step and in two; `TestCRCKnownVectors` | 8/8 specs hold; 16 properties, 8 exhaustive; no mutants generated |
| `hashing` | `hashing.dfy`: **1,165/1,165**, 0 errors (0.8 s) | six tests: the accessors on codes of every length 0..24 in both orders; the combiners; the primitives on every length 0..300 and longer ones at random for eleven keyed and unkeyed instances; the hasher fed in random chunks; `Rendezvous` with duplicate, added and reordered nodes; the SipHash and MurmurHash3 reference vectors | 17/17 specs hold; 37 properties, 27 exhaustive; 36/78 mutants |
| `internal/murmur3` | `Sum128`, inside `hashing.dfy`: termination and bounds only | `TestHashPrimitivesDifferentialAgainstDafny` — `Sum128` for three seeds, and the code `hashing.Murmur3_128` builds from its halves | none of its own; reached through `hashing`'s wrapper |

Shared Phase 8 driver: `verification/dafny/phase8_driver.dfy` (41
verified, slowest condition 0.3 s), built with `dafny build --no-verify
--target:cs` by the tests (or taken from `$PLUTO_PHASE8_DRIVER` when set);
it is itself verified by `make dafny`, so that each call it makes satisfies
the model's precondition. Its batch modes run a whole family in one
process — every buffer of one or two bytes, every pair of one-byte sources —
which is what makes exhaustive differential testing affordable.

go2lean column: *specs hold* / properties in all (specs, no-panic, no-hang) /
properties checked on every input of a small domain / mutants of the wrapper
functions killed by their spec. The search is evidence, not a proof, and its
mutation pass mutates the wrapper package, not Pluto's code (§3.4).

### What each proof establishes

**`math_util.dfy`** (799 conditions). A Go integer type is a *kind* — a width
and a signedness — and one proof covers every kind of at least two bits:
int8…int64, int, uint8…uint64, uint and uintptr, at any machine width. A
value of a kind is a mathematical integer in its range; what the conversion
`T(x)` makes of an out-of-range integer is the kind's wraparound,
`Min(k) + (x − Min(k)) mod 2^bits`.

- `CheckedAdd`, `CheckedSubtract`, `CheckedMultiply`, `CheckedConvert` equal
  the mathematical result with `true` exactly when it is a value of the kind,
  and `(0, false)` otherwise. The interest is in Go's tests being *right*:
  the bound comparisons `(b > 0 && a > max − b) || (b < 0 && a < min − b)`;
  for multiplication the division of the wrapped product, `result/b != a`,
  signed and unsigned, once `Min × −1` is set aside — which is also the one
  division of a kind that wraps (`Min / −1 = Min`, remainder 0), proved
  separately. For a signed kind the test is symmetric in its two factors
  (`MultiplySignedTestSwapped`). For a conversion it is the range
  comparisons for every pair of kinds, including why Go tests nothing when a
  signed source is no wider
  than a signed target.
- `SaturatingAdd`, `SaturatingSubtract`, `SaturatingMultiply` and
  `SaturatingConvert` are the result, or the nearest bound of the kind
  (`Clamp`).
- `Modulo` is the Euclidean remainder — at least 0 and below the divisor,
  the dividend less a multiple of it — and reports a zero divisor and a
  negative divisor of a signed kind as its two errors.
- `GCD` returns the greatest common divisor of `|a|` and `|b|`, defined as a
  common divisor at least every common divisor (0 for gcd(0, 0)), whenever
  that is a value of the kind, and reports overflow exactly when it is not:
  a signed kind whose gcd is `2^(bits−1)`. The proof is Euclid's — the
  common divisors of `(x, y)` are those of `(y, x mod y)` — with the
  existence of the gcd by induction on `y`.

**`bitmap.dfy`** (802 conditions). A nil buffer and an empty one are
different values, as they are to Redis.

- `GetBit` is the bit at the offset — bit 0 is the most significant bit of
  byte 0 — and 0 past the end.
- `SetBit` returns exactly the old buffer with that one bit changed,
  zero-extended when it had to grow, together with the bit's old value; no
  other bit changes. A bit that is not 0 or 1 (`ErrBitValue`) and an offset
  past `MaxBitOffset` (`ErrBitOffset`) return the buffer unchanged.
- `BitCount` is the number of set bits of the resolved range; `BitPos` is
  the first offset of the resolved range whose bit is the one asked for.
  The range resolution follows Go's statements — negative indexes from the
  end in the range's unit, start clamped up to 0, end clamped down to the
  last element — and `BitPos` carries Redis's conventions: a nil buffer is
  an infinite zero array (bit 0 is at 0, bit 1 is not found); with no end
  given the right of the range counts as zero, so a missing 0 is found at
  the first offset past the buffer, while with an end given it is not found;
  the answer is a bit offset whatever the unit.
- `BitOpAnd`, `BitOpOr` and `BitOpXor` combine their sources byte by byte
  (shorter sources read as zero, and AND clears the tail beyond a shorter
  one); `BitOpNot` complements every byte.

**`crc.dfy`** (762 conditions). For 32- and 64-bit CRCs alike:

- a table entry is the byte run through eight steps of the CRC shift
  register (the step being "shift right, and xor in the polynomial if the
  bit shifted out was 1");
- the table-driven update equals the bit-by-bit CRC for every message;
- updating with `a` then `b` is updating with `a` followed by `b`, and a
  checksum is the update of zero;
- `MakeTable`, the update fold and the checksum terminate on every input.

**`hashing.dfy`** (1,165 conditions), with a Go string as its sequence of
bytes.

- `AsUint32` and `AsUint64` are the big-endian word of the low bytes, or
  the same word of those bytes reversed for a little-endian code; Go's two
  loops (first byte to eighth, and eighth back to first) are proved to
  compute them. `PadToUint64` zero-extends a short code on the side its
  order says. Round trips: a word's little-endian bytes decode back to it,
  and so do those bytes reversed under the other order; a 32-bit word is
  zero-extended by `PadToUint64`.
- `Equal` is identity; `CombineOrdered` is the byte-wise
  multiply-by-37/xor recurrence over the codes in order, `CombineUnordered`
  the byte-wise sum.
- The hasher is chunk-independent: its result depends only on the bytes put
  into it, not on how they were split, and each put appends exactly the
  little-endian bytes of its value.
- `Rendezvous` (and `RendezvousString`, the same function of the bytes)
  returns the first node of highest weight, where a weight is the framed
  hash padded to 64 bits; with all weights distinct it picks the same node
  whatever the node order; and adding a node moves a key only when the new
  node wins outright — so removing a node remaps only the keys assigned to
  it. The model also shows which of its functions meet Rendezvous's
  64-bit requirement (all but `Murmur3_32`, whose code is 32 bits: Go
  panics there, and the model's precondition leaves it out).
- MurmurHash3 x86 32-bit, MurmurHash3 x64 128-bit, SipHash-2-4, FarmHash
  Fingerprint64 and FarmHash Fingerprint2011 are modelled statement for
  statement; Dafny proves that each terminates and reads only bytes that
  are there. The 128-bit Murmur3 code reads back as its two halves.

## 3. Notable Engineering Findings from Phase 8

### 3.1 Bit-vectors under Dafny 4.11 and Z3 4.16

This is the first phase whose models are bit-vector arithmetic, and the
solver needed a discipline that earlier phases did not. Every rule below
was found by timing a condition that timed out until it was applied; each
is written into the header of the file that needed it.

- **A merge is the unit of cost.** Equating a function's result with a bit
  expression costs about 0.1 s; a check that merges three or more at once,
  or nests visible definitions, is exponential. So every bit-vector-valued
  function is `{:opaque}`, facts come only from lemmas, the lemmas that
  combine facts are split on every assertion with one merge per assertion
  (`crc.dfy`'s eight-level chains are generated from one template), and a
  lemma that merely states a definition is *not* split (with the split its
  own postcondition check does not finish).
- **Unroll, do not induct, on a step count.** Induction over "k steps of
  the register" with bit-vector terms timed out in every form tried; eight
  steps written out, each level a lemma call and one assertion, takes
  0.1 s a level.
- **Keep shift amounts constant on 64-bit words.** Every pure law with a
  constant shift takes 0.01–0.1 s; the same law with a variable amount
  (`w >> (8 * k)` under `k == 5`) ran to the 40 s limit, even inside a
  helper function and under a case split. On 8-bit vectors a variable shift
  is cheap, which is why `bitmap.dfy`'s byte proofs can be written directly.
- **Order is not comparison.** `x <= y <==> (x as nat) <= (y as nat)` timed
  out, and so did transitivity over opaque 64-bit results. Where only the
  order of words matters (`Rendezvous`), the weights are carried as
  naturals.
- **Dafny's `&`, `|`, `^` bind tighter than `*`, `+` and shifts — the
  reverse of Go.** Measured: `2 * 3 ^ 1` is 4, `1 | 3 * 2` is 6,
  `1 << 1 | 1` is 2. A Go expression copied as `y * k2 ^ z * k0` silently
  means `y * (k2 ^ z) * k0`.
- A Dafny function body is an expression: no loops, no assignment. Each Go
  loop became a recursive function of the loop's variables (one call per
  iteration, termination by `decreases`) and each reassigned Go variable a
  chain of bindings `x0, x1, x2`.

### 3.2 A verified model can still be the wrong transliteration

Verification checks the proofs against the specification, not the
specification against Go. `hashing.dfy` verified — 1,165 conditions, 0
errors — while two of its primitives computed something other than Go:

- in Go's two long-input loops the swap `z, x = x, z` is the last statement
  of the body, so it runs before the loop test and the closing combination
  sees the swapped pair; the first model swapped only on the recursive call;
- `farmShiftMix(y*k2^z*k0)` was copied without parentheses (§3.1) and so
  multiplied by the xor of two constants.

Both were found by the differential test within its first run, on inputs
of 190 bytes, and neither is visible to any proof. The differential tests
are therefore not a complement to the models here but the only check that
the models *are* the library, and they were written before any further
proof was invested in a transliteration.

### 3.3 The eight-byte word loops of `bitmap`: what was not proved, and why

`bitop.go` steps through its sources eight bytes at a time
(`binary.LittleEndian.Uint64`, the operation on words,
`PutUint64`), then finishes the tail bytes; `bitcount.go` counts with
`bits.OnesCount64`; `bitpos.go` skips whole words that are all ones or all
zeros. The model proves the byte-wise meaning and leaves these loops to the
tests. Proving the word-step identity — that storing the word combination of
two loads is the byte combination of the eight bytes — was attempted for
some ten lemmas and given up: every formulation that worked was slower than
it was worth under §3.1, and the one that did verify (eight constant-index
assertions over three unfolded sequence displays) took 5 s a lemma. The
shape that would work is a recursive store `Store(w >> 8, n − 1)` with
constant shifts, as `crc.dfy`'s `Steps8` is unrolled. It is recorded under
Carried forward (§6). In its place the differential tests are exhaustive
where the word loops bite: every two-byte buffer (so every tail and partial
mask at the smallest size where they differ), every pair of one-byte
sources for each operation, and random buffers of 1..80 bytes built from
runs of `00`, `ff`, `0f` and `f0` with a few changed bytes — the inputs on
which word skipping and masked counting disagree with a bit-by-bit scan
when they are wrong.

### 3.4 go2lean: one model gap, three mistakes caught before the search, two found by it

- **`math_util` has no go2lean route.** Every bound of its checked
  functions comes from `integerBits`, which is `unsafe.Sizeof`; go2lean
  v0.1.3 treats that as an arbitrary value. A probe wrapper of eleven
  functions on `int8`, `uint8` and `int` produced 17 reports, all of them
  the same thing — a `negative_shift` panic from `1 << (bits − 1)` with an
  unknown `bits`, or a wrong answer from the unknown width. The wrapper was
  withdrawn rather than recorded as spurious: seventeen reports with one
  cause say nothing about the package. The manifest states the gap.
- **Three mistakes were caught before the search, none of them the
  library's.** `Modulo`'s oracle compared residues with Go's truncated `%`,
  which is wrong for a negative dividend (`TestSpecsHold`); the bitmap
  harness handed `SetBit` a buffer it had already modified in place
  (`TestSpecsHold`); and the first specification of the bit operations
  folded from zero, which is the identity for OR and XOR and annihilates
  AND — the Dafny verifier found that one as a failed loop invariant in
  `bitmap.dfy`, before there was a wrapper at all.
- **go2lean then found two more in the bitmap wrapper**, both real: the
  oracle of "a bad bit changes nothing" forgot that an offset past
  `MaxBitOffset` is an error too (the test window never went that far); and
  a spec that reads the buffer *after* `SetBit` has written it in place
  compares the old bit with the new one. The wrapper now hands `SetBit` a
  copy. Neither touches the library.
- A capability probe first established what go2lean v0.1.3 does model
  here: xor, shifts, unsigned narrowing conversions, `bits.OnesCount8`, and
  wraparound addition of `uint32` — all checked exhaustively on small
  domains.
- **Partial mutant kills are stated, not hidden.** `hashing_int` kills 36
  of 78 and `bitmap_int` 56 of 70: the survivors change which hash function
  a wrapper picks, or a copy or sentinel branch, which the specs that do not
  depend on them cannot see. `crc_int` generated no mutants.
- Every wrapper of the phase keeps its functions and its oracles apart
  (`TestWrapperOraclesAreSeparate`, extended to the three packages).

### 3.5 Seeded-bug check of the differential tests

One bug was planted at a time in the Go sources — 25 in all: three in `crc`, nine in `hashing` and `internal/murmur3`, seven in `bitmap` and six in `math_util` — each a plausible slip (a rotate by the wrong amount, a shift by 4 instead of 8, a tie given to the last node, a fold from the wrong byte, an overflow test off by its bound, `GCD` dividing instead of taking the remainder, `BitOpAnd` leaving the tail alone). For each, the matching differential test was run: **24 of the 25 were killed**. The one that was not is the same program: `CheckedMultiply`'s signed branch testing the wrapped product with the other factor (`result/a != b`), which `math_util.dfy`'s `MultiplySignedTestSwapped` shows to accept exactly the products Go's test does. The check restores each file from git and refuses to start unless the packages' Go sources are clean; it found nothing to report about the library.

### 3.6 A subagent drafted `math_util.dfy`

The arithmetic of `math_util.dfy` — sections 0 to 3, the kinds, the
wraparound, Go's division and the checked and saturating operations — was
drafted by a subagent from a written brief, and cut off by an API usage
limit after reporting its first groups verified. Its report was not taken
on trust: the file was re-verified on arrival (654 conditions, 0 errors),
read line by line against Go's statements, and found faithful, including
Go's four cases of `CheckedConvert` and the signed and unsigned division
tests of `CheckedMultiply`. `Modulo` and `GCD`, the missing header and
the differential test were added here. The test is the check on the whole
file: every boundary pair of eight kinds for eight operations, and every
conversion, against the library.

## 4. Verification-Cost Profile (the five Phase 8 Dafny files)

| File | Conditions | Slowest condition | Solver total |
|---|---|---|---|
| `math_util.dfy` | 799 | 0.2 s | 13 s |
| `bitmap.dfy` | 802 | 1.1 s | 13 s |
| `crc.dfy` | 762 | 0.3 s | 12 s |
| `hashing.dfy` | 1,165 | 0.8 s | 36 s |
| `phase8_driver.dfy` | 41 | 0.3 s | 1 s |

Slowest single condition of the phase: 1.1 s (`bitmap.dfy`, `SetBit`), against
the Makefile's default per-condition limit; no condition of the phase needs
`--verification-time-limit`. The Go differential tests take 147 s
in all (`go test ./dafny/`, one driver process per core — fourteen here), of which the
exhaustive bitmap batches are 51 s; the driver's batch modes hold
that down — one process answers 65,536 buffers.

## 5. Not Proved, and Not Claimed

- **The values of the hash primitives.** Dafny proves that MurmurHash3 x86
  32-bit, MurmurHash3 x64 128-bit, SipHash-2-4, FarmHash Fingerprint64 and
  Fingerprint2011 terminate and read only bytes that are there. That they
  compute the published algorithms rests on the differential tests against
  Go and on the reference vectors in the test (SipHash's reference list for
  the key `00 01 … 0f`; MurmurHash3's empty-string values and two values
  from an independent implementation).
- **`ConsistentHash` is not modelled at all**: its division is
  floating-point and its termination is a property of the linear congruential
  step. The minimal-remapping claim is not proved; the regression test pins
  the behaviour on 300 codes.
- **`bitmap`'s word loops** (§3.3), `ExecuteFieldOps` (the BITFIELD get,
  set and incrby commands with their WRAP, SAT and FAIL policies), the JSON
  code, and the in-place half of `SetBit`'s contract.
- **`math_util`:** `IsPowerOfTwo` and `Mean` (bitwise operators and a shift
  on native integers), `CheckedPow`, `SaturatingPow`, `Factorial`,
  `Binomial`, the rounding modes of `Divide`, `Log2`, `Log10` and `Sqrt`,
  and `IsPrime` with its Montgomery arithmetic. The plan's entry for this
  phase named the rounding modes, `Binomial`'s overflow, `IsPrime` and the
  Miller–Rabin witness check; none of them was reached.
- **The algebraic meaning of a CRC.** A table entry is proved to be the
  shift register and the table update to equal the bit-by-bit loop; which
  polynomial is which is pinned by the published check values, not proved.
- **Performance** of anything: CRC's O(n), the word loops' speed-up,
  rendezvous's O(nodes).
- **go2lean on `math_util` and `internal/murmur3`** (§3.4), and the lint
  gate (§1).

## 6. Carried Forward

- The word-step lemmas for `bitmap` in the recursive-store shape (§3.3),
  which would bring `bitop.go`'s loops, and then `popcount` and the word
  skipping of `bitpos.go`, inside the proof.
- `ExecuteFieldOps`: a model of its own — signed and unsigned fields with
  the three overflow policies are integer arithmetic of the kind
  `math_util.dfy` already handles.
- `math_util`'s remainder: `CheckedPow`/`SaturatingPow` on top of the proved
  multiply; `Factorial` and `Binomial` as products; `IsPowerOfTwo` and
  `Mean` need laws for bitwise operators on integers, which Dafny 4.11 does
  not give — a bit-vector model per width would. The rounding modes, the
  logs and the square root are integer arithmetic with exact-rational
  oracles; `IsPrime` and the Miller–Rabin witness completeness remain the
  Lean/Rocq check the plan names.
- `ConsistentHash`: a model needs IEEE-754 division in the verifier.
- go2lean: a model of `unsafe.Sizeof`, without which no generic function
  that computes its own bounds can be searched.
- The bit-vector discipline of §3.1, for every later phase that touches
  bytes or words.
