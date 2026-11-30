Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: added `isNeedsYou(it Item) bool` (backlog + `needs you:` note) next to the `needsYou` store method
- `internal/factory/git.go`: `featureWorktree` dropped the `Status == "parked"` case and uses `isNeedsYou` for the needs-you case; `gc`'s param renamed `parked` → `needsYou`, its two parked-status cases became `isNeedsYou(*it)` checks with `reason = "needs-you"`; `cmdGC` reads `a.Bools["needs-you"]`; comments reworded
- `internal/factory/cmd_human.go`: `cleanRemovedLine`/`cleanKeptLine`/`cleanPrompt` say "needs-you" instead of "parked"; `cmdClean` iterates backlog items filtered by `isNeedsYou` and honors `--needs-you`
- `internal/factory/main.go`: `clean` flag list and help now `clean [--needs-you]`
- `internal/factory/run.go`: run summary's `parked (N):` block replaced by red `needs you (N):` listing `fid kindScope: title, reason` for needs-you backlog items (planner notes are excluded by the `needs you:` prefix filter and stay in the block above)
- `internal/factory/cmd_retro.go`: digest section retitled "Needs-you and findings"; data unchanged
## Tests
- `TestCleanMessages` in `clean_style_test.go`: expectations updated to the needs-you wording (failed before, passes now)
- `TestSummaryNeedsYou` in `run_summary_test.go`: an item created with `addItem` + `s.needsYou(it, "boom")` prints under `needs you (1):` with its reason, and no `parked (` section remains (failed before, passes now)
## Follow-ups
- `store.go` waitingNote/requires logic still checks `status == "parked"` (dead since T1); not named in the packet, left alone
- `ui.go` log coloring still highlights the word "parked" (can still appear in `parked-NNN` paths); out of scope
- `cmd_retro.go` line label `%s parked: %s` kept verbatim per the packet's "keep the data"
- `cmdGC` is not registered in the command table, so its `--needs-you` flag rename is currently unreachable (pre-existing)
