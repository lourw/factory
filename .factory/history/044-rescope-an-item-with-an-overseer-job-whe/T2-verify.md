Verdict: PASS

## AC check
- AC3 (helper slice, per packet scope): ✅ `TestNeedsYou` proves item lands in `backlog` with `needs you: <reason>` note and `slot=0` (store.go:673-677); `groomCandidate` skips it (run.go:640, asserted in test); `nextFor` renders the needs-you note like the planner one (store.go:518-521, asserted; board renders via nextFor at cmd_human.go:219,250). Branch/worktree kept: `featureWorktree` resolves needs-you backlog items to `parkedPath` (git.go:68-69); `parkWorktree` moves (not deletes) the worktree, same shape as tested `park`. The trigger conditions ("after 2 rescopes", "needs-human return") are the rescope-job wiring, explicitly outside this packet's Do list (helper only); the enabling pieces (`items.rescopes` column, fresh budget on `--replan` via `clearPlannerNote`) are present and tested.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/git.go:68`: the `it.Slot == 0` guard in the new case is unreachable-redundant since case 1 (`it.Slot > 0`) already returned; harmless and matches the packet verbatim.
- [nit] `internal/factory/groom_test.go:20-41`: worktree-keeping (`featureWorktree` needs-you case, `parkWorktree` move) has no direct test — only the DB side is asserted. Packet's Verify section did not require it; `park`'s existing coverage (factory_test.go:464) exercises the shared shape.

Notes:
- All 5 packet Do items implemented exactly; all items selects go through `itemCols`/`scanItem` (store.go:280-289, 347-359), so the appended `COALESCE(rescopes,0)`/`&it.Rescopes` pair is consistent.
- Test is non-tautological: each of the 4 assertions fails if the corresponding behavior (note format, slot release, groom skip, nextFor branch, rescopes reset) breaks.
- Scope respected: `park` and `parked` untouched; ~42 lines changed, within budget; no leftover debug code.
- `factory gate --item 44 --task 2`: PASS (format, lint, test, build). `factory test groom_test.go` / `TestNeedsYou`: PASS fresh.
