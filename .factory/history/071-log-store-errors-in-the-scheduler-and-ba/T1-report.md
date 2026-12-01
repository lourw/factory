Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/runner.go`: added `storeBackoff`/`maxStoreErrors` consts; `backoffUntil time.Time` and `storeErrs int` fields (guarded by `r.mu`); `storeErr(it, what, err) bool` (logs, backs off 5s, counts consecutive, sets `stopping` + logs at 5 in a row; tag-prefixed log when `it.ID != 0`), `backingOff() bool`, `storeOK()`.
- `internal/factory/cmd_run.go`: `runLoop` guard extended to `!r.stopping.Load() && !r.backingOff()`; when no job runs but the scheduler is backing off, waits `time.Until(backoffUntil)` (mu-read) in a select with the same sigc handling as the existing case, then `continue` instead of breaking.
- `internal/factory/run_store_err_test.go` (new): `TestStoreErrBacksOffAndStops`.
## Tests
- `TestStoreErrBacksOffAndStops` in `internal/factory/run_store_err_test.go`: proves nil→false/no backoff; error→true, backingOff, log `store error (x): boom`; 5 in a row → `stopping` + log `stopping: 5 store errors in a row`; `storeOK()` resets so the next error leaves `storeErrs == 1`.
## Follow-ups
- T2/T3 (and the next item) will call `storeErr`/`storeOK` from `activate`/`launch` and the scheduling pass; nothing calls them yet outside tests (per packet: don't touch scheduler.go/jobs.go).
- Tooling notes (pre-existing, not touched): `factory test <dir>` drops the last path segment ("no Go files in .../internal"); pass a test file path. The gate format check `test -z "$(gofmt -l .)"` swallows the file list on failure — I diagnosed the offending line with a temporary `go/format`-based test (removed before finishing).
- Process note: two wasted gate attempts on alignment padding in the new const block (I "fixed" already-correct padding). gofmt aligns `=` to 14-char `maxStoreErrors`; count field-name widths carefully before touching aligned blocks.
