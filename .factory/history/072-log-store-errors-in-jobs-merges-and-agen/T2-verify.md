Verdict: PASS

## AC check
- AC2: ✅ `TestAgentSurvivesClosedDB` (factory_test.go, right after `TestAgentDeletesSession`) passes: with `s.db.Close()` it asserts `alive == true` and `out["STATUS"] == "done"` from the parsed return block. Non-tautological — if `envForErr`/`addRunningJobErr`/`recordAgentRunErr` exited or short-circuited the run, the parsed block would be empty and the test fails. Code review confirms each bookkeeping error is log-only (`r.log(... "bookkeeping: %v" ...)`), `removeRunningJobErr` is skipped when the add failed, and `deleteSession` logs `removeAgentSessionErr` in its cleanup-log style without returning it.
- AC3: ✅ `TestRunnerFilesDoNotExit` in exit_test.go runs `exitingCalls` over exactly runner.go, scheduler.go, agent.go, jobs.go, merge.go, recover.go, integration.go and passes. Real guard: `rg` finds zero `check(`/`die(`/`os.Exit`/`envFor(` calls in those files, so adding one would fail the test (same mechanism as the pre-existing store.go/git.go guards).

## Packet conformance
- `reloadErr` → `reload` rename complete; no callers of the old names remain (`rg reloadErr|setFactoryConflict\(` clean).
- `setFactoryConflictErr` built on `execErr`/`setMetaErr`, no cmd_must wrapper; callers updated incl. git.go landFactory and the three test call sites with `t.Fatal` on error.
- `giveUpRebase` sets `r.rebaseGaveUp` before the error returns and uses `r.storeErr(Item{}, "give up rebase", err)`.
- `readyWithoutPlanning` calls `tasksErr` once and reuses the slice for both `missingPackets` and the final task-count log; `mergeMessage` falls back to an empty task list on `tasksErr`.
- scheduler.go MkdirAll guarded via `storeErr(it, "slots dir", err)`; `envForErr` returns Query/Scan errors (rows.Close on Scan error) with the `envFor` must-wrapper kept in cmd_must.go.
- `apply` returns `(nil, err)` on reload failure; the scheduler.go:224 caller already logs it with `storeErr(it, "apply", err)`.
- Constraints held: jobs.go touched only for the rename; git.go only the conflict setter; all listed signatures unchanged (build passes).

## Test runs
- `factory test TestRunnerFilesDoNotExit` → PASS
- `factory test TestAgentSurvivesClosedDB` → PASS
- `factory test ./internal/factory/...` → PASS
- `factory gate --item 72 --task 2` → PASS (format, lint, test, build)

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/factory_test.go:1035` (`TestAgentSurvivesClosedDB`): the agent command has no `{session}` placeholder, so `addAgentSessionErr`/`removeAgentSessionErr` are never exercised with the DB closed; only env, running-job and usage bookkeeping paths are covered by the test. The session paths are log-only by inspection (agent.go:99, 114, 201/206), so behavior is correct — a `{session}` variant would strengthen coverage.

Verdict stands: both ACs are proven by passing, non-vacuous tests; no correctness bugs or scope creep found.
