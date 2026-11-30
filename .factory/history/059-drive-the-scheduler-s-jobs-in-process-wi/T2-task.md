## Goal
Run the real scheduler loop in-process against the stub agent and assert the feature merges as one conventional squash commit on `factory`.

## Read first (only these; use the line ranges)
- `internal/factory/runtest_helpers_test.go:55-107` (`newRunRepo`:55-88, `readyFeature`:92-107): helpers from T1
- `internal/factory/run.go:167-298`: `cmdRun` (167-204; finds the store via `cur()` from the cwd, builds the runner, delegates to `runLoop` at 210-298, which schedules until nothing is in flight). New since this packet was written: `cmdRun` detaches when stdout is a TTY (run.go:197) and re-execs after a drained loop only when the binary on disk changed (run.go:201-203; `fileVersion` just reads buildinfo, version.go:53-59). Neither fires under `go test`: stdout is a pipe and the version check reads the same running binary.
- `test/e2e/run.sh:55-69`: e2e assertions for merged items and squash commits to mirror (merged status, main untouched, conventional squash subject, squash count, committed feature files)
- `internal/factory/main.go:46-89` (`parseArgs`): building an `Args` value

## Do
1. New file `internal/factory/run_inproc_test.go`, test `TestRunMergesTwoTaskFeature`:
   - `s := newRunRepo(t)`; `it := readyFeature(t, s, "Two tasks", 2)`.
   - `cmdRun(parseArgs([]string{"--slots", "1"}))`. Do not add `--foreground` handling: under `go test` stdout is not a terminal so `shouldDetach` (detach.go:24) is false and the loop runs in-process.
   - Reload: `got := s.item(strconv.Itoa(it.ID))`; assert `got.Status == "merged"` (on failure include `got.ParkReason` and the newest file under `s.root/.factory/logs/` in the message to make failures debuggable; the `parked` status is gone — a stuck item is `backlog` with a `needs you: ...` note in `ParkReason`).
   - Assert every task in `s.tasks(got)` has status `verified`.
   - With a small git helper (copy from next_test.go:12-18) in `s.root`: `git log -1 --format=%s factory` equals `feat(core): Two tasks`; `git rev-list --count main..factory` equals `1`; `git show factory:feature-<id>.txt` (id as the decimal `it.ID`, what the stub writes) contains `T1` and `T2`.
   - Assert `main` didn't move: record `git rev-parse main` before `cmdRun` and compare after.
2. If `cmdRun` hits `die` the test will fail loudly; don't add recovery here.

## Verify
- `TestRunMergesTwoTaskFeature` in `internal/factory/run_inproc_test.go` passes; it skips under `-short`.
- `factory test internal/factory` must pass, then the full gate.

## Constraints
- Expected size: ~60 changed lines in 1 new file.
- Test-only change. Don't touch `run.go` or the stub agent. If the run marks the item needs-you, report the needs-you reason instead of changing scheduler code.

## Out of scope
- Conflicts, needs-you/verify-fail paths, land.
