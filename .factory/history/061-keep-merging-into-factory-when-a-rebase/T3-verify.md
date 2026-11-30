Verdict: PASS

## AC check
- AC3: ✅ TestLandFactoryRefusesOnConflictNote proves refusal (error contains the note, main's sha unchanged); TestLandFactoryClearsStaleConflictNote proves a stale note (main ancestor of factory) is cleared and land proceeds. Both pass; focused `factory test internal/factory/land_test.go` PASS; full `factory gate --item 61 --task 3` PASS (format, lint, test, build).

## Findings (FAIL only if at least one is blocking)
- None blocking.
- Non-tautology verified statically (mutation clone blocked by permissions): without the new block, RefusesOnConflictNote would see the diverged-rebase path succeed (empty commit on main cannot conflict), so err would be nil and main would move — both assertions fail. ClearsStaleConflictNote reads the note fresh from sqlite meta (run.go:1331), so removing `setFactoryConflict("")` leaves it set and fails.
- Both land entry points (cmdLand via git.go:402, runner via run.go:457) route through landFactory, so the single check covers the goal. Diff is 6 source + 33 test lines, exactly the packet's snippet; cmdLand and syncFactory untouched; no leftover debug code.
- [nit] `internal/factory/git.go:314-319`: a stale note is cleared before the downstream land checks (dirty main worktree, checkout ownership) run; if those then fail, the note is gone anyway. Placement is verbatim from the packet, so no action needed.
