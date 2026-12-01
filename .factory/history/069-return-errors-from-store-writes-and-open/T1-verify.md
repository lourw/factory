Verdict: PASS

## AC check
- AC1: ✅ All nine Err helpers exist in store.go and return errors via s.execErr (or propagate itemErr/tasksErr/setStatusErr): setMetaErr (store.go:317), setCfgErr (store.go:299, both the DELETE path and the setMetaErr call return their error), putDocErr (store.go:792), recordAgentRunErr (store.go:450), addAgentSessionErr (store.go:459), removeAgentSessionErr (store.go:465), removeRunningJobErr (store.go:505), clearRunningJobsErr (store.go:529), refreshItemStatusErr (store.go:678). TestStoreWritesReturnErrors closes the db and asserts non-nil error for each, including setCfgErr's "-" clear branch. Not tautological: reverting any helper to the exiting form or returning nil fails the test. `factory test internal/factory/store_err_test.go` PASS; `factory gate --item 69 --task 1` PASS (format, lint, test, build).

## Findings (FAIL only if at least one is blocking)
- [nit] Packet estimated ~60 changed lines; actual diff is +110/-24. All additions are on-Do-list boilerplate (9 wrappers in cmd_must.go, 9 test blocks); no scope creep observed.
- Notes: old-name wrappers in cmd_must.go keep the exact prior signatures; rg confirms zero callers outside store.go were touched and no store.go code still calls the exiting forms; no debug leftovers.
