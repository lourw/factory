Verdict: PASS

## AC check
- AC3: ✅ Flag renamed end-to-end (main.go:149 declares `needs-you`; cmdClean cmd_human.go:487 and cmdGC git.go:486 read `a.Bools["needs-you"]`); removal keeps branches (git.go:450 deletes branches only for merged/dropped; orphan sweep git.go:470-471 keeps backlog-item branches). Summary parked block replaced by red `needs you (N):` list (run.go:1427-1439); planner: items excluded since `isNeedsYou` requires the `needs you:` prefix, disjoint from `planner:`. Proven by TestSummaryNeedsYou (drives real store state; fails if the block or header is removed/renamed) and updated TestCleanMessages.

## Findings (FAIL only if at least one is blocking)
- [nit] `test/e2e/run.sh:97`: still calls `factory clean --parked`; parseArgs (main.go:79-81) now dies ("flag --parked needs a value"), so the e2e script aborts until updated. T3 ("Update README, skill docs and the e2e run script") is explicitly scoped to this; T2's packet excluded it. Same for README.md:51.
- [nit] `cmd_human.go:479-499`: the flag-driven removal path (worktree gone, branch kept) has no behavioral test — clean_style_test only asserts the string helpers (pre-existing gap, same as the old `--parked`). isNeedsYou itself is covered via TestSummaryNeedsYou; T3's e2e refresh closes the loop.
- Checked, clean: gc case ordering (merged/dropped before needs-you, slot case after); parkWorktree no-op for Slot==0 keeps the new test honest; retro label changed with data kept (cmd_retro.go:108, packet said keep data); no leftover debug code; diff 57/28 across only packet-listed files.
- Tests: `factory test run_summary_test.go` PASS; `factory gate --item 46 --task 2` PASS (format/lint/test/build, cached at this commit).
