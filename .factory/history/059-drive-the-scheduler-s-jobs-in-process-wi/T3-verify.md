Verdict: PASS

## AC check
- AC2: ✅ TestNextActionDry is a table covering plan, build, verify, fix, rescope (fixes-exhausted), judge (from building and from judging), merge, and the needs-you row that replaced park; each expected label is a real string comparison against nextAction(it, true), and the post-loop block asserts the rescope dry run left item status `building` and T1 `failed` in the DB — that assertion fails if the `!dry` guard on the blocked-update (run.go:597) is dropped. Packet step 4 satisfied.

## Evidence
- `factory test internal/factory/next_action_test.go` → PASS (its dirname expansion runs the whole internal/factory package).
- `factory gate --item 59 --task 3` → GATE: PASS (format, lint, test, build).
- Commit d88a2e5 is 1 new test file, 95 lines; run.go untouched (test-only constraint met); no debug leftovers.
- Cross-checked labels against run.go:560-651: empty-task list reaches `needs you: no tasks` (allVerified returns false for empty, cmd_task.go:125); blocked task is not runnable (nextRunnable requires todo); Rescopes 0 < maxRescopes 2 → `rescope`.

## Findings
- [nit] `internal/factory/next_action_test.go:84-94`: the post-loop side-effect assertions read a Store created inside the `rescope` subtest; that subtest's t.TempDir() is unlinked when the subtest ends, so the reads depend on sqlite keeping an open handle to the unlinked WAL file (works on POSIX, would break on Windows). Fix: assert inside the subtest, or build the rescope store in the parent test.
- [nit] `internal/factory/next_action_test.go:37-39`: "judge from building" pins only the label; an accidental dry-mode status transition there would still yield "judge". Packet only required the dryness assertion for rescope, so optional.

Note: the literal `factory test internal/factory` fails with `./internal [setup failed]` because the configured test_focused is `go test ./$(dirname {})`; pass a file path or trailing-slash form. Harness quirk, not a code defect.
