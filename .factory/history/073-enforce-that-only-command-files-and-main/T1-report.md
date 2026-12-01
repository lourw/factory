Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/exit_test.go`: replaced `TestStoreGoDoesNotExit`, `TestLibraryGitFilesDoNotExit` and `TestRunnerFilesDoNotExit` with one `TestOnlyCommandsExit` that globs `*.go`, skips `_test.go`, `cmd_*` and `main.go`, and `t.Errorf`s every `exitingCalls` hit (one per line).
- `internal/factory/cmd_attach.go` (new): moved `cmdAttach` here from attach.go — it is a command (prints, uses `cur`/`check`); attach.go keeps the non-exiting helpers (attachOut, attachIdle, latestRunLog, followLog, lineWriter).
- `internal/factory/cmd_detach.go` (new): moved `detachRun` here from detach.go — it prints and calls `os.Exit` directly; detach.go keeps isTerminal, shouldDetach and spawnDetached (all error-returning).
- `internal/factory/land_request.go`: `requestLand` now returns `(string, error)`, `serveLandRequest` returns `(bool, error)`; all `exec`/`setMeta` calls switched to `execErr`/`setMetaErr` with propagation. In `waitLand` the cleanup deletes propagate too; on the sentinel paths the cleanup error is combined via `errors.Join` so `errors.Is(err, errRunEnded/errLandTimeout)` still matches.
- `internal/factory/cmd_land.go`: call site updated (`check(rerr)` after `requestLand`).
- `internal/factory/scheduler.go`: `maybeServeLand` logs a `serveLandRequest` store error via `r.storeErr(retroItem, ...)` (logs + backs off) and still returns served.
- `internal/factory/runstatus.go`: `runStatusLines` uses `runningJobsErr`/`itemErr`; on failure the attach status block renders a yellow store-error line instead of exiting (signature unchanged).
- `internal/factory/land_request_test.go`: mechanical call-site updates for the new signatures; all original assertions kept, error checks added.
## Tests
- `TestOnlyCommandsExit` in `internal/factory/exit_test.go`: proves no non-cmd library file in internal/factory calls die/check/os.Exit or any cmd_must.go exiting helper; passes.
- `factory test internal/factory` (full package) and `factory gate --item 73 --task 1`: PASS.
## Follow-ups
- `land_request_test.go` needed ~10 extra lines beyond the packet's ~30-line straggler estimate because requestLand/serveLandRequest signatures changed; the moves (cmd_attach.go, cmd_detach.go) are pure relocations with no logic change.
- `runStatusLines` reports store errors by rendering them into the live status block (a visual log); if a stricter logging channel is wanted later, that's a follow-up.
- Chose `errors.Join(sentinel, cleanupErr)` in waitLand so cleanup failures are visible without breaking `errors.Is` on the sentinels.
