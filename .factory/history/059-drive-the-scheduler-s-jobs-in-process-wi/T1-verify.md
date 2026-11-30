Verdict: PASS

## AC check
- AC1: ⚠️ weak test — the named test `TestRunMergesTwoTaskFeature` does not exist in this commit; the packet explicitly puts it out of scope ("The run-to-merge test itself (T2)"). T1 delivers its scaffolding: `TestRunRepoHelper` (runtest_helpers_test.go:109) exercises every piece AC1 needs — built `factory` on PATH, stub-agent env, git repo + store + gate, ready 2-task feature — and passes; the `-short` skip is the first statement of `newRunRepo` (runtest_helpers_test.go:57). AC1 can only be fully proven by T2.

Evidence: `factory test internal/factory/runtest_helpers_test.go` → PASS; `factory gate --item 59 --task 1` → PASS (format, lint, test, build). Since the gate's `go build ./...` passes, the test-internal `go build ./cmd/factory` succeeds too, so the smoke test actually ran rather than skipping on build error. All called helpers verified against real signatures (store.go:250/274/345/471/713, factory_test.go:462/467, cmd_pm.go:44/282); tasks/gate/items columns match the schema; single TestMain in the package; test-only change, `test/e2e/` untouched; assertions are genuine (a broken PATH/env injection fails `exec.Command("factory", "show", ...)` or the "Smoke" match).

## Findings (FAIL only if at least one is blocking)
- [nit] brief vs packet: AC1 names the T2 test; consider retargeting T1's AC to `TestRunRepoHelper` + `-short` skip so the verifier isn't judging T2's deliverable at T1.
- [nit] `internal/factory/runtest_helpers_test.go:61`: `stub, _ := filepath.Abs(...)` swallows the error; a failed abs path surfaces as an opaque stub-agent failure in T2. (Packet prescribed this exact line, so leaving as-is.)
- [nit] `git diff-tree -r --name-status dcc755961698` is empty — the "(fix 2)" commit is a no-op; harmless but squashes to noise.
