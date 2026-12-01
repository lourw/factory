Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: converted write helpers to return `error` via `s.execErr` (Result discarded) with `Err` suffix: `setMetaErr`, `setCfgErr` (DELETE path and the `setMetaErr` call both propagate), `putDocErr`, `recordAgentRunErr`, `addAgentSessionErr`, `removeAgentSessionErr`, `removeRunningJobErr`, `clearRunningJobsErr`; `refreshItemStatusErr` now uses `itemErr`/`tasksErr`/`setStatusErr` and returns their errors (required by AC1 though the packet's Do list omitted it — 068 T2 history flagged it for this item).
- `internal/factory/cmd_must.go`: added exiting wrappers with the old names/signatures at the end (after `mergedSince`): `setMeta`, `setCfg`, `putDoc`, `recordAgentRun`, `addAgentSession`, `removeAgentSession`, `removeRunningJob`, `clearRunningJobs`, `refreshItemStatus`. All callers (cmd files and library files) keep compiling unchanged.
- `internal/factory/store_err_test.go`: added `TestStoreWritesReturnErrors`.
## Tests
- `TestStoreWritesReturnErrors` in `internal/factory/store_err_test.go`: with a closed db (including `setCfgErr`'s clear path), each of the nine converted functions returns a non-nil error instead of exiting. PASS via `factory test internal/factory/store_err_test.go`; full gate PASS.
## Follow-ups
- `factory test internal/factory` (packet wording) still hits the known harness quirk (internal/ has no Go files); used the test-file path, same as 068 T2.
- `markRerun` and `park` still exist only in exiting form and call exiting wrappers internally; converting them (and moving library call-sites off the exiting forms) is future work, not in this packet.
