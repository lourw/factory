Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: added `dieError` sentinel type; `die` now panics with `dieError{msg}` instead of printing + `os.Exit(1)`. `check` untouched.
- `internal/factory/main.go`: added `handleDie()` which recovers `dieError` and reproduces the old behavior (`errLine` to stderr, exit 1), re-panicking anything else; `defer handleDie()` is the first line of `Main`.
- `internal/factory/run.go`: added `(r *runner) runJob(it, label, fn)` that sends `it.ID` on `r.done` (deferred first, so it runs last) and recovers panics into `r.log("%s %s: job crashed: %s", ...)`; `launch` now starts jobs with `go r.runJob(a.it, a.label, a.fn)` instead of the inline goroutine.
- `internal/factory/jobcrash_test.go`: new regression test.
## Tests
- `TestRunJobCrashDoesNotExit` in `internal/factory/jobcrash_test.go`: a job that dies (`s.item("999")`) no longer kills the process; it reports on `r.done` and logs `tag(it) + " build T1: job crashed: no item '999'"`. Confirmed it failed (build fail / would os.Exit the binary) before the fix, passes after.
- `factory test internal/factory/...` passes; full gate (format, lint, test, build) passes.
## Follow-ups
- Note: `factory test internal/factory` (as written in the packet) fails with `./internal [setup failed]` — the CLI maps that arg to the non-package dir `./internal`; `factory test internal/factory/...` works. Packet wording, not a code issue.
- Out of scope per packet: crash-retry limit (T2), cmdRun main-goroutine cleanup (T3). Non-dieError panics in jobs are logged via `fmt.Sprint(p)` but not re-raised; Main's `handleDie` re-panics non-dieError values as specified.
