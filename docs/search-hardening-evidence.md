# Search hardening evidence and remaining M5 work

Date: 2026-12-05

M5 delivers inspection/repair, observability, a manually curated parity matrix,
fuzz targets with short real runs, and cross-compilation checks. It does not yet
provide the long-duration or large-corpus evidence below. These items are explicit
follow-up work, not hidden completion claims.

## Remaining evidence and disposition

| Item | Current evidence | Planned approach and acceptance evidence | Priority |
|---|---|---|---|
| Public relevance corpora and query logs | The 10,000-document generated corpus checks exact match contracts, not real-world relevance | Add an opt-in, standard-library downloader/runner for a small pinned public corpus with qrels, such as a BEIR/MSMARCO-derived fixture. Record source URL, license, digest, analyzer configuration, and query subset. Compare naive and engine results, then report nDCG@10, MRR, recall@k, indexing time, and query latency. Keep downloaded data out of Git. Do not compare scores with Lucene unless analysis and scoring semantics match. | High after M6 hot paths |
| Generated parity matrix | `docs/lucene-parity-matrix.md` is reviewed manually | Make a machine-readable capability inventory the source of truth and generate the Markdown table with a checked `go generate` or explicit standard-library generator. Test that regeneration is clean. Keep prose semantic differences reviewed; do not infer support from Java method names. | Medium |
| Interruption-safe soak | Short fuzz runs passed; no long campaign has run | Build the deterministic, checkpointed runner specified below. Acceptance requires clean stop/restart, kill/replay, duplicate-prevention, low-battery pause/recharge/resume, sleep/wake, and finding-preservation tests before starting a multi-night run. Report active work time and completed cases, not laptop uptime. | High, but not a blocker to M6 development |
| Allocation and RSS budgets | `-benchmem` baselines exist; `run-workloads.sh` archives three-trial whole-process peak RSS and Go final heap for the generated fixture, but no steady-state index RSS or enforced budget exists | Add opt-in local benchmark assertions only on a named stable host/configuration. Archive `testing.B` allocation measurements and process peak RSS with OS/architecture, Go version, corpus, and revision. Add steady-state index measurements separately from whole-process/JMH overhead. Use generous regression budgets and repeated runs. CI trends may be added later, but CI is not required or planned as a release gate now. | High during M6 |
| 32-bit and big-endian runtime checks | `linux/386` and `linux/s390x` cross-build; no runtime claim | Provide an optional Podman/QEMU script when the host supports it, with pinned images and package-scoped tests. Treat emulation as supplementary portability evidence. Do not block ordinary development or claim runtime correctness from cross-compilation alone. Native 64-bit systems remain the supported performance target. | Low |
| Versioning and migration policy | Snapshot format has version 1 and rejects unsupported versions; no release compatibility policy | Before a stable search release, document semantic versioning for public Go APIs, snapshot/WAL compatibility, configuration/analyzer responsibilities, and migration/rollback behavior. A format change must use a new version, fixtures, explicit migration, and downgrade limits. Repair must never silently discard committed data. | Required before stable release |
| Formal correctness handoff | Model, differential, race, persistence fault-injection, and fuzz tests exist | Give the formal-verification work a stable API/commit inventory, state-machine properties, snapshot/WAL invariants, iterator ordering contracts, and reproduction commands. Proof work should extend these oracles rather than substitute for runtime evidence. | Ongoing; expected downstream work |

## Laptop-safe, resumable soak design

The design follows the successful `../glasm/bin/run-fuzzer.sh` and
`../glasm/bin/soak-7nights.sh` process and its `luafuzz/soak.go` state model.
The existing `$HOME/go/bin/battery-check` is present. Its contract is exit 0 at
or above the requested level, exit 1 below it, and exit 2 when battery status is
unavailable.

The Pluto runner should be a small Go command plus a thin shell watchdog, not a
single seven-day `go test -fuzz` process:

1. **Deterministic cases.** A case is a pure function of a recorded master seed
   and case number. Recovery needs only the next case number; generated inputs do
   not need to be stored unless they produce a finding.
2. **Bounded chunks.** Run a limited number of cases or minutes per invocation.
   Use per-case timeouts and stop cleanly on SIGINT/SIGTERM. Process bounds limit
   the effect of leaks and wedges.
3. **Durable state.** Write an atomic `soak.json` snapshot (temporary file, fsync,
   rename) at a short checkpoint interval and clean shutdown. Append completed
   case outcomes to a per-session JSONL journal. On restart, replay only journal
   entries at or after the snapshot's next case. A torn final journal line is
   discarded and that case is repeated.
4. **Findings first.** Immediately persist every minimized failing input, seed,
   case number, stack/error, revision, and reproduction command. A crash must not
   lose a finding. Deduplicate finding signatures without hiding repeated cases.
5. **One owner.** Use a lock with live-PID checking so two runners cannot advance
   the same state. Keep a stop file for a prompt manual stop.
6. **Fixed campaign deadline.** Persist the campaign end time before starting.
   Restarting after sleep, reboot, logout, or transport resumes the same campaign
   instead of extending it. Track active execution time separately from wall
   time and sleep/recharge pauses.
7. **Battery hysteresis.** Poll every 30 seconds by default. Below 50%, send
   SIGTERM and wait for a checkpoint; resume only after reaching 60%. These values
   remain configurable. Poll the installed `battery-check` directly rather than
   parsing localized `pmset` output in multiple places.
8. **Unavailable battery data.** Default to pausing on exit 2 on macOS for this
   laptop-safe runner. An explicit `BATTERY_ALLOW_UNKNOWN=1` may reproduce the
   `glasm` fail-open behavior on desktops. Never silently disable a requested
   battery gate merely because the helper is missing.
9. **Sleep only while working.** Use `caffeinate -i` around an active chunk on
   macOS, never around recharge waits. Lid close, network changes, and ordinary
   sleep must not be treated as failures.
10. **Fast-failure circuit breaker.** Stop after several consecutive invocations
    fail or exit within seconds, preserving state for diagnosis instead of
    spinning for days.

Planned state layout (not yet implemented):

```text
benchmarks/lucene/.cache/soak/
  campaign.json          fixed seed, deadline, limits, and revision
  soak.json              atomic progress snapshot
  chunks/sNNNN.jsonl     replayable completed-case outcomes
  findings/              immediately persisted failures and reproducers
  lock                   single-runner ownership
  stop                   optional manual stop request
```

The first campaign should mix parser/analysis/persistence fuzz cases with a
writer/searcher model workload. The latter repeatedly adds, updates, deletes,
refreshes, commits, compacts, closes, reopens, and inspects an index while
checking match sets and committed recovery against a simple model. Long-running
race-enabled chunks should alternate with ordinary chunks; race timing is not a
performance measurement.

## Execution order

M6 performance work can proceed without waiting for a multi-night campaign. Add
resource measurements alongside each optimization and preserve all correctness
oracles. In parallel with later use of the library, implement and test the soak
runner, then collect public relevance evidence. Complete the compatibility policy
before declaring a stable release. Podman/QEMU and CI remain optional evidence
multipliers, not promises that infrastructure exists.
