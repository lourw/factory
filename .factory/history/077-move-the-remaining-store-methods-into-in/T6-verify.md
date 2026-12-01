Verdict: PASS

## AC check
- AC3: ⚠️ weak test — the T6 half is done and verified by `rg -n 's\.db' internal/factory`: cmd_pm.go, cmd_task.go, cmd_doc.go have zero `s.db` references; only internal/factory/store.go (allowed) plus history.go/history_project.go and test files remain. The packet explicitly defers the history moves and `TestOnlyStoreGoTouchesDB` itself to T7, so no test yet enforces AC3; it cannot pass feature-wide until T7 lands.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/store_err_test.go:238`: `TestItemRowMethods` inserts a task before calling `MaxTaskN`, so the empty-item path (the COALESCE-to-0 guard) is never exercised. Scenario: someone drops `COALESCE(max(n),0)` → NULL-scan error on an item with no tasks → `check(err)` in `cmd_task.go:32` kills `factory task add` for the first task. Fix: assert `MaxTaskN` on a fresh item returns `(0, nil)`.
- [nit] `internal/factory/store_err_test.go:252`: `DocList` is asserted with a single doc, so the `ORDER BY task_n, kind` ordering (which `showItem`'s docs line depends on) is untested, unlike `RecentEvents` which asserts newest-first with two rows. Fix: add a second doc (e.g. kind `verify`, N 1) and assert order.

Verified otherwise: all five store methods (`ItemStatus`, `DocList`, `RecentEvents`, `MaxTaskN`, `TaskAt`) use SQL byte-identical to the removed queries (`internal/store/store.go:361-437,468-480`); `TaskAt` routes through the existing `scanTask` and both `cmd_doc.go` sites keep `_ =`/`err == nil` tolerance; `requiresLine` keeps skip-on-error; events printing still reverses the DESC slice so `factory show` output is unchanged. Removal of `scanTask`/`taskCols` from internal/factory/store.go leaves no dangling references. `factory test internal/factory/store_err_test.go` PASS; `factory gate --item 77 --task 6` PASS (format, lint, test, build).
