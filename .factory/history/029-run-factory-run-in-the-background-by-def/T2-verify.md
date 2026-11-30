Verdict: PASS

## AC check
- AC1: ✅ TestShouldDetach exercises all 8 truth-table rows; wiring at run.go:156 passes a.Bools["foreground"] and isTerminal(os.Stdout); the dry-run branch returns before the shouldDetach call, so --dry-run can never detach. TestRunUsageMentionsForeground proves --foreground is a registered bool (parser at main.go:75 only sets Bools for names in the bools list) and named in usage.
- AC3: ✅ The only cmdRun change is 4 lines gated by isTerminal(os.Stdout); every `factory run` in test/e2e redirects stdout (run.sh:41,53; rerun/integrate/claude/tags/stale/budget/phase3) or is --dry-run (run.sh:38) / command-substituted (run.sh:79), so non-TTY output is byte-identical. `factory gate --item 29 --task 2` PASS; `factory test internal/factory/detach_test.go` PASS fresh.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/detach.go:75-78`: if the background child acquires the lock and finishes a very fast run (lock released, child reaped by spawnDetached's `go cmd.Wait()`) inside one 100ms poll window, the parent sees kill(pid,0) fail before ever matching the lock, prints the (likely empty) run-detached.err tail and exits 1 — a successful run reported as failure. Scenario is narrow (any real run does several git subprocess calls before releasing the lock) and this is the exact logic the packet prescribed, so not blocking.

Notes: lock/log handshake is sound (child writes its own pid + abs log path in acquireRunLock; detachRun polls for pid match with non-empty log; followLog drains final bytes before honoring alive=false). SIGINT only hits the follower since the child is in its own session (Setsid). No debug leftovers; scope matches packet (78 insertions, runStopSignals untouched).
