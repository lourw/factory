Verdict: PASS

## AC check
- AC3: ✅ run.sh:95-99 (`needs-you worktree moved out of its slot` / `clean --needs-you` / `needs-you worktree removed` / `needs-you branch kept`) drives the real binary against cmd_human.go:471-501 (flag `needs-you` registered in main.go:149; `parked` flag gone; branch kept). run.sh:61 greps `needs you (1)` from run2.out; run.go:1435-1438 prints `needs you (N):` with each item's reason via r.log→stdout (run.go:135). If the summary reverted to `parked (1)` or clean dropped the flag, both asserts fail — non-tautological. run_summary_test.go:58-65 additionally pins the reason text and the absence of `parked (`.

## Findings (FAIL only if at least one is blocking)
- [nit] `test/e2e/stub-agent.sh:49-50`: stub answers `needs-human` on the first rescope, so the ≤2-rescope budget path is never exercised e2e; covered by unit tests only. Acceptable per packet (it prescribed exactly this stub).

Notes (verification coverage, not builder issues):
- Could not execute `bash test/e2e/run.sh` from the verifier sandbox (shell permission denied for script execution; `factory test test/e2e/run.sh` only routes go-test packages, "[setup failed]" is the no-Go-files dir, not a real failure). `factory gate --item 46 --task 3`: PASS (format, lint, test, build).
- Compensated with a full static trace: verify FAIL → 2 fixes → blocked (run.go:575-581) → rescope (run.go:610) → stub `DECISION: needs-human` → needsYou note `needs you: rescope: stub` (run.go:1110-1133, store.go:675-678); `show` prints `status: backlog`, `note: needs you:`, `worktree:` from parked path (cmd_pm.go:184-192, git.go:62-68); `set --status ready` resume matches README (cmd_human.go:403-408); deleting `set --status parked` is required (not in statuses) and leaves C ready for the board asserts (run.sh:112).
- Docs: only remaining `park` in README is the sanctioned internal dir name `parked-NNN-slug/` (README.md:98); SKILL.md has none. Diff touches only the four instructed files — no scope creep, no debug leftovers.
