Verdict: PASS

## AC check
- AC1: ✅ `TestOnlyCommandsExit` (exit_test.go:59-74) globs `*.go`, skips `_test.go`/`cmd_*`/`main.go`, collects `exitingCalls(t, f)` for the rest, and `t.Errorf`s one hit per line. `factory test internal/factory/exit_test.go` passes (go test ./internal/factory, cached for this content). Falsifiable: same untouched `exitingCalls` helper that the old per-file tests used; adding `check(` to any library file fails it.
- AC2: ✅ `TestStoreGoDoesNotExit`, `TestLibraryGitFilesDoNotExit`, `TestRunnerFilesDoNotExit` are gone (`rg` finds zero hits repo-wide); no duplicated exit-check file lists remain (layout_test.go's list is the pre-existing file-size test, unrelated).

## Evidence
- `factory gate --item 73 --task 1`: PASS (format, lint, test, build — all cached at this commit).
- `factory test internal/factory` failing with `FAIL ./internal [setup failed]` is a harness quirk: the configured test_focused cmd is `go test ./$(dirname {})`, so a bare directory arg resolves to `./internal` (no Go files). Not a code failure; use a file arg.
- Stragglers handled per packet step 3: `cmdAttach` moved attach.go→cmd_attach.go, `detachRun` moved detach.go→cmd_detach.go verbatim (both print-and-exit command flows). land_request.go switched to `execErr`/`setMetaErr` with error returns; callers updated (cmd_land `check(rerr)` is legal in a cmd_ file; scheduler logs via nil-safe `storeErr`). `errors.Join(errRunEnded, cerr)` preserves `errors.Is` matching. cmd_must.go untouched. land_request_test.go updates are mechanical signature adaptations; assertions preserved, not tautological.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/land_request_test.go:9-110`: counting gross churn, straggler fixes run ~41 prod lines + ~50 test lines vs the packet's "~30 lines of straggler fixes"; the builder completed rather than stopping to report. Net production additions are ~25 lines and the test churn is forced by the signature change, so within the spirit of "~", but worth flagging for packet-budget discipline.
- [nit] `internal/factory/land_request.go:50-54`: on `setMetaErr` failure `serveLandRequest` returns `(true, err)` without clearing the request, so land re-runs on the next 1s tick. Retry is benign here (ticker-paced, storeErr backs off) but silently re-executes land; a comment would help.

No leftover debug code, no scope creep beyond the packet's move/fix options.
