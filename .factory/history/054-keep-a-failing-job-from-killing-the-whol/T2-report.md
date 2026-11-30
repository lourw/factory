Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/run.go`: added `crashes map[int]int` field to `runner` (mu-guarded, next to `groomed`) and initialised it in `newRunner`; in `runJob`'s recover branch, increment `r.crashes[it.ID]` under `r.mu` after the crash log and, once the count reaches 2, log `"%s skipped for the rest of this run after %d job crashes"` (after unlocking, since `log` takes `r.mu`); added `crashedOut(id int) bool` between `runJob` and `launch`; in `launch`, `continue` on `r.crashedOut(it.ID)` next to the `busy` check in the in-flight loop, and only append the groom-candidate `plan backlog` action when `!r.crashedOut(it.ID)`.
- `internal/factory/jobcrash_test.go`: added `TestRunJobCrashLimit`.
## Tests
- `TestRunJobCrashLimit` in `internal/factory/jobcrash_test.go`: runs `r.runJob` twice on an item whose job panics via `r.s.item("999")` (draining `r.done` each time); proves `crashedOut` is false after the first crash, true after the second, and the log contains `skipped for the rest of this run after 2 job crashes`. Failed to compile before the change (undefined: crashedOut), passes after.
- `factory test internal/factory/...` passes; `factory gate --item 54 --task 2` PASS on all four checks.
## Follow-ups
- Out of scope per packet: persisting crash counts across runs or parking the item.
- Note: `factory test internal/factory` (bare dir arg) resolves to `./internal` and reports `[setup failed]` (no Go files there); used `internal/factory/...` for the package run instead. CLI arg-handling quirk, not related to this change.
