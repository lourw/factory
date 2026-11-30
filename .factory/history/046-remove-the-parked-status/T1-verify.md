Verdict: PASS

## AC check
- AC1: ⚠️ weak test — migrate clause is well proven (`TestMigrateParkedToReady` inserts parked + blocked/failed tasks, runs `migrate()`, asserts ready/empty-note/todo/fixes-0; would fail if the UPDATEs were removed). But two clauses have no test that would fail if broken: `set --status parked` rejection (only structural: `parked` removed from `statuses`, cmd_human.go:400 dies) and the history-import mapping (history.go:43-76 is correct by inspection — status→ready, reason→'', blocked/failed→todo/0/'' — but untested). Packet's Verify scoped only the two added tests, so not blocking.
- AC2: ✅ — `TestSetReadyResumesNeedsYou` is non-tautological: with the resume branch removed, status would still flip ready but park_reason would stay "needs you: y", rescopes 2, T1 blocked → test fails. Worktree-reuse clause: `startFeature` (run.go:404-406) moves `parkedPath` when the dir exists, keyed on directory not status, so dropping parked cannot break it; needsYou keeps the worktree there (git.go:80). Untested end-to-end but unchanged code path.

Gate: PASS (format/lint/test/build). Focused: `factory test TestMigrateParkedToReady TestSetReadyResumesNeedsYou` PASS; both test funcs exist.

## Findings
- [nit] `internal/factory/requires_test.go:71-73`: still writes `status='parked'` via raw SQL and asserts "blocked: requires parked 001", exercising the now-dead parked branch of `waitingNote`. Packet said "update tests that reference parked"; this one was missed (groom/ui/factory tests were updated). Scenario: parked semantics fully removed in T2 → this test fails for no real regression. Fix: replace the parked dependency case with `dropped` or delete it in T2.
- [nit] `internal/factory/store.go:502`: `waitingNote` still branches on `status == "parked"` — unreachable after migrate; harmless, clean up with the T2 sweep.
- [nit] `internal/factory/history.go:43-76`: the parked→ready import mapping has no test; a regression there (e.g. reason not blanked) would ship silently. Consider a history_cmd_test case importing a parked item.

No blocking issues: parked is out of `statuses`/`openStatuses`/`nextStep`/colours/both status lists, migrate UPDATEs are correct and idempotent (run on every `openStore`, store.go:171), resume matches the packet exactly, `Store.park` deleted with no remaining callers (build clean), and git.go gc / run summary were left untouched per the constraint.
