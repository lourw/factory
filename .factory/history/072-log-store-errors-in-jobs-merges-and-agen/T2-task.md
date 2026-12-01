## Goal
The rest of the runner handles store errors; `reload` returns an error; a test keeps every runner file from exiting.

## Read first (only these; use the line ranges)
- `internal/factory/runner.go:113-132` (`storeErr`), `:162-164` (`reload`/`reloadErr`), `:236-286` (`retroCandidate`, `readyWithoutPlanning`)
- `internal/factory/scheduler.go:68-115` (`startFeature`)
- `internal/factory/decision.go:26-78` (`apply`)
- `internal/factory/merge.go:9-198` (whole file: `syncFactory`, `setFactoryConflict`, `giveUpRebase`, `mergeJob`, `stageHistory`, `mergeMessage`)
- `internal/factory/integration.go:23-51` (`gateFailedAfterMerge`)
- `internal/factory/agent.go:63-146` (`agent`), `:169-191` (`deleteSession`)
- `internal/factory/cmd_gate.go:52-69` (`envFor`): `check`s its query
- `internal/factory/exit_test.go:12-70` (`exitingCalls` + the test style to copy): the guard counts every function declared in `cmd_must.go` — including `mainBranch`, `mergedSince`, `setMeta`, `check` — as exiting. Later merges put such calls into runner files, so more conversions are needed than this packet used to list.

## Do
1. Delete the old `reload` (runner.go:162) and rename `reloadErr` → `reload` (`sed -i 's/reloadErr(/reload(/g' internal/factory/*.go`); fix the remaining old call sites to take `(Item, error)` and call `storeErr` on error: scheduler.go:101 (`startFeature`), runner.go:268 (`readyWithoutPlanning`), merge.go:149 and :160, integration.go:49 — use the jobs.go pattern `it, err := r.reload(it); if r.storeErr(it, "<what>", err) { return ... }`; decision.go:40 and :68 (`apply`) instead `return nil, err` (the scheduler.go:219 caller already logs it with `storeErr(it, "apply", err)`); groom_test.go:280 and :298 use `it, _ = r.reload(it)` (line 280 nests the call in `nextAction` — split it onto its own line first).
2. `setFactoryConflict` (merge.go:58-64) → `setFactoryConflictErr(note string) error` built on `execErr`/`setMetaErr`. No cmd_must wrapper (no cmd_* file calls it). Update callers: merge.go:16, :29 and :50 (`syncFactory`: `r.storeErr(it, "conflict note", err)` → return false), merge.go:71 (`giveUpRebase`), git.go:352 (`landFactory` already returns errors), land_test.go:78 and :95 and run_summary_test.go:71 (call the Err form; `t.Fatal` on error).
3. merge.go: Err forms for `exec`, `setStatus`, `event`, `tasks`, needsYou (park-like) and `mainBranchErr` (lines 13, 70); `r.storeErr(it, "merge", err)` and return. `syncFactory` returns false on a store error. `giveUpRebase` has no `it`: use `r.storeErr(Item{}, "give up rebase", err)` and set `r.rebaseGaveUp` before returning. `mergeMessage`: on `tasksErr` error use an empty task list (the subject still works).
4. runner.go: `retroCandidate` `mergedSince` → `mergedSinceErr` (`r.storeErr(Item{}, "merged since", err)` → false); `readyWithoutPlanning`: `execErr`/`putDocErr`/`eventErr`/`tasksErr`/`setStatusErr` with `r.storeErr(it, "ready", err)` → false; call `tasksErr` once and reuse the slice for both the `missingPackets` check and the task count in the final log.
5. scheduler.go:74: `check(os.MkdirAll(filepath.Dir(wt), 0o755))` → `if err := os.MkdirAll(filepath.Dir(wt), 0o755); r.storeErr(it, "slots dir", err) { return false }`.
6. cmd_gate.go: `envForErr(c execCtx) ([]string, error)` (return the Query/Scan errors; keep the `os.MkdirAll` line as-is); keep an exiting `envFor` wrapper in cmd_must.go so cmd_gate.go's own call sites (180, 205, 283) stay unchanged.
7. agent.go: `envForErr` error → `storeErr` and run with no extra env; `addAgentSessionErr`/`addRunningJobErr`/`recordAgentRunErr`/`removeAgentSessionErr`/`removeRunningJobErr` errors → `r.log("%s %s: bookkeeping: %v", tag(it), label, err)` and carry on (skip `removeRunningJobErr` if the add failed; `deleteSession` logs `removeAgentSessionErr` in its existing cleanup-log style and never returns it).
8. Add `TestRunnerFilesDoNotExit` in `internal/factory/exit_test.go` over `runner.go scheduler.go agent.go jobs.go merge.go recover.go integration.go` (copy `TestLibraryGitFilesDoNotExit`).
9. `go build ./...`, `gofmt -w`.

## Verify
- Add `TestRunnerFilesDoNotExit` as above.
- Add `TestAgentSurvivesClosedDB` in `internal/factory/factory_test.go` right after `TestAgentDeletesSession` (974-1033; copy its runner setup, lines 981-985): `FACTORY_AGENT_CMD="echo 'STATUS: done'"`, `FACTORY_SESSION_DELETE_CMD=true`, `s.db.Close()` → `out, alive := r.agent("factory-builder", Item{ID: 1, Slug: "x"}, "build T1", "build 1 T1", s.root)` gives `alive` true and `out["STATUS"] == "done"`.
- `factory test internal/factory`, then the full gate.

## Constraints
- ~120 changed lines (up from ~80: merged commits added guarded calls to runner files).
- Don't touch: jobs.go except the `reload` rename; cmd_*.go except cmd_must.go (the `envFor` wrapper) and cmd_gate.go (step 6); git.go only line 352 (step 2).
- Don't change signatures of: `syncFactory`, `mergeJob`, `stageHistory`, `mergeMessage`, `gateFailedAfterMerge`, `agent`, `deleteSession`, `startFeature`, `readyWithoutPlanning`, `retroCandidate`, `giveUpRebase`.

## Assumptions
- DECIDED: `setFactoryConflict` becomes `setFactoryConflictErr` with no cmd_must wrapper — a wrapper of the old name would make the guard test flag git.go:352 via `TestLibraryGitFilesDoNotExit`.
- DECIDED: `apply` propagates reload errors to its caller, which already logs them with `storeErr(it, "apply", err)`.
- DECIDED: agent.go bookkeeping failures are log-only (run carries on); only `envForErr` goes through `storeErr`.
