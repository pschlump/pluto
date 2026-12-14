# Search hardening evidence and remaining M5 work

Date: 2026-12-06; updated 2026-12-13

M5 delivers inspection/repair, observability, a manually curated parity matrix,
fuzz targets with short real runs, cross-compilation checks, and an initial
long-duration soak campaign. It does not yet provide all the large-corpus,
race-enabled, portability, and policy evidence below. These items are explicit
follow-up work, not hidden completion claims.

## Remaining evidence and disposition

| Item | Current evidence | Planned approach and acceptance evidence | Priority |
|---|---|---|---|
| Public relevance corpora and query logs | Pinned BEIR NFCorpus: 3,633 documents and 323 judged test queries, all rankings checked against brute-force BM25. nDCG@10 0.3081, MRR 0.5187, recall@10 0.1491, recall@100 0.2369 | `go run ./benchmarks/lucene/relevance` downloads and verifies the URL/SHA-256, records licensing, and writes ignored JSON. Add larger corpora and real query logs before broad relevance claims. Do not compare Lucene scores unless analysis/scoring semantics match. | Medium; initial contract complete |
| Generated parity matrix | `docs/lucene-parity-matrix.md` is reviewed manually | Make a machine-readable capability inventory the source of truth and generate the Markdown table with a checked `go generate` or explicit standard-library generator. Test that regeneration is clean. Keep prose semantic differences reviewed; do not infer support from Java method names. | Medium |
| Interruption-safe soak | The 2026-12-06 through 2026-12-13 campaign at `45ab3744aa2c4d8d50fbc70306a8255b05ae0f2f` completed 6,382,432 cases in 110h25m2s of active work with zero findings. A full journal audit found sequential cases, no duplicates or malformed entries, and matching progress totals | Preserve future findings and use their one-command reproducers. Add race-enabled chunks and explicit sleep/wake field evidence; broaden the model and corpus coverage before stronger claims | Initial campaign complete; race coverage remains |
| Allocation and RSS budgets | Three-trial peak RSS, post-construction query-workload RSS, and final Go heap are archived. `laptop-budgets.json` supplies opt-in host/arm64 latency, tail, and RSS budgets; the checker passes | Run with `BUDGETS=benchmarks/lucene/laptop-budgets.json ./benchmarks/lucene/run-workloads.sh`. Keep generous local budgets and archived `testing.B` allocations. CI is not required; RSS is process-level, not a serialized index-size claim. | Complete for the named laptop; broaden with use |
| 32-bit and big-endian runtime checks | `linux/386` and `linux/s390x` cross-build; no runtime claim | Provide an optional Podman/QEMU script when the host supports it, with pinned images and package-scoped tests. Treat emulation as supplementary portability evidence. Do not block ordinary development or claim runtime correctness from cross-compilation alone. Native 64-bit systems remain the supported performance target. | Low |
| Versioning and migration policy | Snapshot versions 1 and 2 are supported; WAL remains version 1. Version 2 adds indexed lexical/numeric/HNSW data with source fallback; spatial snapshots remain version 1. No stable-release semantic-version policy exists | Before a stable search release, document semantic versioning for public Go APIs, snapshot/WAL compatibility, configuration/analyzer responsibilities, and migration/rollback behavior. Repair must never silently discard committed data. | Required before stable release |
| Formal correctness handoff | Model, differential, race, persistence fault-injection, and fuzz tests exist | Give the formal-verification work a stable API/commit inventory, state-machine properties, snapshot/WAL invariants, iterator ordering contracts, and reproduction commands. Proof work should extend these oracles rather than substitute for runtime evidence. | Ongoing; expected downstream work |

## Recorded soak campaign

The initial fixed-deadline campaign ran from 2026-12-06 through 2026-12-13:

| Field | Result |
|---|---|
| Source revision | `45ab3744aa2c4d8d50fbc70306a8255b05ae0f2f` |
| Seed | `344878044239` (`0x504c55544f`) |
| Fixed deadline | `2026-12-13T05:12:27.237089-07:00` |
| Final checkpoint | `2026-12-13T18:48:48.08308Z` |
| Completed cases | 6,382,432 (case numbers 0 through 6,382,431) |
| Active execution time | 397,502.420 seconds (110h25m2.420s) |
| Findings | 0 |

Every third case generated random Unicode text containing query-language characters
and exercised `bm25.UnicodeWords` and `search.ParseQuery`. The other cases exercised
a temporary on-disk index against a 12-document model over 24 operations: add,
update, delete, `MatchAll` count comparison, periodic and final commits, close, and
`InspectIndex`. Active time is the sum of case durations, not total campaign wall
time or battery-recharge waits.

Before cleanup, an independent audit decoded all 63,829 JSONL chunk journals. It
confirmed exactly 6,382,432 sequential successful entries with no gaps, duplicates,
out-of-range cases, malformed lines, or `ok:false` results. The summed case durations
matched `soak.json`, and `findings/` was empty. The approximately 499 MiB of journals
and 5.1 MiB compiled helper were then removed; this summary is the retained campaign
record. Individual cases remain reproducible without the journals:

```sh
go run ./benchmarks/lucene/soak -seed 344878044239 -replay-case 6382431
```

This was not a race-enabled campaign. It did not exercise compaction, committed
recovery after reopen, full match-set comparisons, large corpora, or real query logs.
Those require separate evidence; zero findings here is not a general correctness
proof.

## Laptop-safe, resumable soak implementation

The design follows the successful `../glasm/bin/run-fuzzer.sh` and
`../glasm/bin/soak-7nights.sh` process and its `luafuzz/soak.go` state model.
The existing `$HOME/go/bin/battery-check` is present. Its contract is exit 0 at
or above the requested level, exit 1 below it, and exit 2 when battery status is
unavailable.

The Pluto runner is a small Go command plus a thin shell watchdog, not a
single seven-day `go test -fuzz` process:

1. **Deterministic cases.** A case is a pure function of a recorded master seed
   and case number. Recovery needs only the next case number; generated inputs do
   not need to be stored for passing cases.
2. **Bounded chunks.** Run a limited number of cases per invocation. Check signal
   contexts and the stop file between cases. Process bounds limit the effect of
   leaks and wedges; there is no per-case timeout.
3. **Durable state.** Write an atomic `soak.json` snapshot (temporary file, fsync,
   rename) at a short checkpoint interval and clean shutdown. Append completed
   case outcomes to a per-session JSONL journal. On restart, replay only journal
   entries at or after the snapshot's next case. A torn final journal line is
   discarded and that case is repeated.
4. **Findings first.** Immediately persist the error signature, seed, case number,
   error, revision, first-found time, and reproduction command. A crash must not
   lose a finding. Deduplicate finding signatures without hiding repeated cases.
   Determinism regenerates the input; passing inputs are not stored separately.
5. **One owner.** Use a lock with live-PID checking so two runners cannot advance
   the same state. Keep a stop file for a prompt manual stop.
6. **Fixed campaign deadline.** Persist the campaign end time before starting.
   Restarting after sleep, reboot, logout, or transport resumes the same campaign
   instead of extending it. Track active execution time separately from wall
   time and sleep/recharge pauses.
7. **Battery hysteresis.** Poll every 30 seconds by default. Require 50% battery
   before launching a chunk and 60% before leaving a recharge wait. These values
   remain configurable. The watchdog does not interrupt an active chunk when the
   battery falls below 50%. Poll the installed `battery-check` directly rather
   than parsing localized `pmset` output in multiple places.
8. **Unavailable battery data.** Default to pausing on exit 2 on macOS for this
   laptop-safe runner. An explicit `BATTERY_ALLOW_UNKNOWN=1` may reproduce the
   `glasm` fail-open behavior on desktops. Never silently disable a requested
   battery gate merely because the helper is missing.
9. **Sleep only while working.** Use `caffeinate -i` around an active chunk on
   macOS, never around recharge waits. Lid close, network changes, and ordinary
   sleep must not be treated as failures.
10. **Fast-failure circuit breaker.** Stop when the failure circuit reaches three,
    preserving state for diagnosis instead of spinning for days. Chunk failures
    in under ten seconds increment the circuit twice.

Implemented state layout:

```text
benchmarks/lucene/.cache/soak/
  campaign.json                    fixed seed, deadline, and revision
  soak.json                        atomic progress snapshot
  chunks/sPID-UnixNano.jsonl       replayable completed-case outcomes
  findings/                        immediately persisted failures and reproducers
  lock                             single-runner ownership while active
  stop                             optional manual stop request
```

## Execution order

The initial campaign is complete. Operating, stop/resume, replay, and cleanup
commands are in `benchmarks/lucene/README.md`. Add race-enabled chunks and explicit
sleep/wake evidence during future supervised use. Complete the compatibility policy
before a stable release. Podman/QEMU and CI remain optional evidence multipliers,
not promises that infrastructure exists.
