Verdict: PASS

## AC check
- AC1: ✅ `rg -nw 'eventErr|setStatusErr' .` finds only the two forbidden-string
  literals in layering_test.go:84-85 — zero definitions, zero callers anywhere.
  All call sites use the embedded `.Event(`/`.SetStatus(` (27 sites across
  cmd_must.go, decision.go, git.go, integration.go, jobs.go, merge.go,
  recover.go, runner.go, scheduler.go, stale.go, store.go, store_err_test.go).
  Embedded methods exist with identical signatures (internal/store/store.go:302,
  :479); deleted wrappers were pure forwarders (git show store.go), so no
  behaviour change. Both names added to TestNoItemTaskForwarders.
  Focused `factory test internal/factory/layering_test.go` PASS; full
  `factory gate --item 81 --task 1` PASS (format, lint, test, build).
  Test is non-tautological: it skips _test.go files (so its own forbidden
  strings don't self-match) and would fail if a forwarder were re-added to
  any non-test file.

## Findings
- [nit] `internal/factory/layering_test.go:84`: forbidden patterns are
  receiver-name specific (`func (s *Store) eventErr(`); a forwarder declared as
  `func (st *Store) eventErr(` would slip past the test. Pre-existing pattern
  shared by all list entries, not introduced by this commit.

Scope: diff is exactly the mechanical rewrite + wrapper deletions + layering
list update. No leftovers, no scope creep.
