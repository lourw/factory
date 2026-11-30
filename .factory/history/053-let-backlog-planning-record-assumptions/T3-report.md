Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/run.go`: added `decidedLines(spec string) []string` just before `groomJob` (every line containing `DECIDED:`, trimmed, leading `- ` removed); added `decided []string` field to `runner` right after `planned`; in `groomJob`'s ready branch, inside the existing `r.mu` lock, appends `fid(it.ID)+": "+l` for each DECIDED line of `s.getDoc("spec", it.ID, 0)`; in `summary`, right after the `planned (N):` block, logs `decided for you (N), check them in the spec:` plus each line indented two spaces (same style as the block above).
- `internal/factory/groom_test.go`: added `TestSummaryDecided`.
## Tests
- `TestSummaryDecided` in `internal/factory/groom_test.go`: proves `decidedLines` keeps only the DECIDED line and strips the `- ` marker, and that `summary()` writes `decided for you (1)` and the line body to the run log. Written first and seen failing (build failed: undefined `decidedLines` / `r.decided`) before implementing.
- `factory test internal/factory/groom_test.go`: PASS. `factory gate --item 53 --task 3`: PASS on all four checks.
## Follow-ups
- DECIDED lines are only in the run summary, not in `factory board` / `factory show` (packet's out-of-scope).
- Items readied through the non-groom `planJob` path (planner-written specs) are not scanned for DECIDED lines; AC3 names items "planned and readied this run" by backlog planning, so the groom ready branch is the only hook.
- The summary block prints even when the same item is later re-groomed in a future run; each run's `decided` starts empty, so no cross-run duplication.
