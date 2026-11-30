## Goal
Worktree cleanup and the run summary talk about needs-you items, not parked ones. T1 (5af476a) already dropped the `parked` status: a needs-you item is a backlog item whose note starts with `needs you:`.

## Read first (only these; use the line ranges)
- `internal/factory/git.go:56-72`: `featureWorktree` (drop the `Status == "parked"` case; the needs-you case at 68-69 stays)
- `internal/factory/git.go:407-460`: `gc(s, parked, quiet)`: the `it.Status == "parked"` cases at 441-444 become `isNeedsYou(it)` checks; its comment at 407
- `internal/factory/git.go:486-490`: `cmdGC` passes `a.Bools["parked"]` to `gc`
- `internal/factory/cmd_human.go:453-500`: `cleanRemovedLine`, `cleanKeptLine`, `cleanPrompt`, cmdClean's parked loop
- `internal/factory/main.go:149`: `clean` flags and help
- `internal/factory/run.go:1426-1465`: run summary: the planner `needs you (N), edit the spec...` block (1449-1459) and the `parked (N)` block (1460-1465)
- `internal/factory/cmd_retro.go:73-108`: "parks" wording in the retro digest
- `internal/factory/store.go:679-686`: the `needsYou` store method (add the new helper next to it)
- `internal/factory/clean_style_test.go`, `internal/factory/run_summary_test.go`: tests that assert this output

## Do
1. Add `func isNeedsYou(it Item) bool { return it.Status == "backlog" && strings.HasPrefix(it.ParkReason, "needs you:") }` in store.go and use it in git.go (featureWorktree's needs-you case; gc's two `parked` cases become `isNeedsYou(it)` checks), in cmdClean (its loop iterates backlog items filtered by `isNeedsYou` — `parked` is no longer a status), and in the summary.
2. Rename the flag `parked` → `needs-you` (main.go flag list and help text, `a.Bools["needs-you"]` in cmdClean and cmdGC, gc parameter name). Change the wording: "needs-you worktree" instead of "parked worktree" (cleanRemovedLine/cleanKeptLine/cleanPrompt, gc's comment and `reason = "parked"`).
3. Run summary: replace the parked block (1460-1465) with `needs you (N):` listing `fid kindScope: title, reason`, in red as before. Skip `planner:` notes (already listed by the block above it).
4. Retro digest: label the section "Needs-you and findings"; keep the data.

## Verify
- Update `clean_style_test.go` and `run_summary_test.go` expectations; add a case to the summary test where an item with `needs you: boom` shows up under `needs you (1):` (create it with `it := addItem(r.s, "Boom"); r.s.needsYou(it, "boom")`; the planner block's header has a comma after the count, so asserting the colon-ended `needs you (1):` is unambiguous).
- `factory gate`.

## Constraints
- ~70 lines. Plain (non-TTY) output may change only in the strings named here.
