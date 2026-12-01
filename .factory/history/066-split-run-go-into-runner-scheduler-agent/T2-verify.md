Verdict: PASS

## AC check
- AC1: ✅ for T2 scope — proven mechanically, not by spot-check:
  - jobs.go[9..314] == parent run.go[846..1138] byte-for-byte, with refreshJob (parent 678..690) inserted verbatim after the `// ---- jobs` divider (git diff --no-index on ranged process substitutions; only that one insertion shows).
  - merge.go[9..198] == parent run.go[1140..1329] byte-for-byte (empty diff).
  - Current run.go == parent minus exactly the moved ranges: [1..677]≡[1..677], [678..832]≡[691..845], [833..960]≡[1331..1458], all empty diffs. Zero logic lines changed; run.go diff is +0/-498.
  - Declaration order in jobs.go/merge.go matches the packet exactly; `// ---- jobs` divider deleted from run.go; stays-in-run.go decls (staleGate, markRefreshed, wasRefreshed, stopOnDie, agentDied, agentAnswered, runner, recover→) all present.
  - `factory gate --item 66 --task 2`: PASS format/lint/test/build. Focused runs (run_test.go, sync_conflict_test.go, jobcrash_test.go) PASS. No test files touched (stat: only 3 files).
  - Constraints: jobs.go 314 / merge.go 198 lines (<400); agent.go untouched; 3 files changed.
  - Caveat: AC1's "run.go no longer exists / runner.go, scheduler.go, recover.go, cmd_run.go" is the epic end-state; the T2 packet explicitly keeps those in run.go for the next task, so run.go existing at this commit is correct per packet.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/run.go:1`: AC1 wording vs packet scope — run.go still exists (960 lines, runner/recover/entry) by design; confirm the final split task updates AC1 verification so the epic AC isn't marked done prematurely.
- [nit] brief Verify section: `factory test internal/factory` (bare directory, as the brief's Verify line suggests) fails with `FAIL ./internal [setup failed]`; `factory test internal/factory/run_test.go` passes. Tooling UX, not this commit's code.
