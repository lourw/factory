## Goal
After `factory run`, the human sees every assumption the overseer decided on their behalf, per item planned this run.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:46-81` (`runner` struct; `planned []string` at line 65)
- `internal/factory/run.go:952-973` (`groomJob`): the ready branch (959-966) appends to `r.planned` under `r.mu` (lock/unlock at 961-963)
- `internal/factory/run.go:1400-1415` (`summary`): the `planned (N):` block (1410-1415)
- `internal/factory/groom_test.go:70-95` (`TestSummaryPlannedAndNeedsYou`): summary test pattern

## Do
1. Add `func decidedLines(spec string) []string` in run.go just before `groomJob` (line 952): every line containing `DECIDED:`, trimmed, with a leading `- ` removed.
2. Add field `decided []string // "NNN: DECIDED ..." lines from items readied by backlog planning this run` to `runner`, right after `planned` (run.go:65).
3. In `groomJob`'s ready branch (run.go:959-966), inside the existing `r.mu` lock (961-963), append `fid(it.ID)+": "+l` for each `l` in `decidedLines(r.s.getDoc("spec", it.ID, 0))` (`fid` at store.go:114, `getDoc` at store.go:689, both unchanged).
4. In `summary`, right after the `planned (N):` block (run.go:1410-1415): if `len(r.decided) > 0`, log `decided for you (N), check them in the spec:` then each line indented by two spaces, same style as the loop above it.

## Verify
- Add test `TestSummaryDecided` in `internal/factory/groom_test.go`: `decidedLines("## Assumptions\n- DECIDED: use JSON (simplest)\n- other")` returns `["DECIDED: use JSON (simplest)"]`; set `r.decided = []string{"007: DECIDED: use JSON"}`, run `summary()` into a temp log file like `TestSummaryPlannedAndNeedsYou` (groom_test.go:70-95), assert it contains `decided for you (1)` and `use JSON`.
- `factory test internal/factory/groom_test.go`, then `factory gate`.

## Constraints
- Expected size: ~30 changed lines across 2 files.
- Don't touch the retry logic from T2.

## Out of scope
- Showing DECIDED lines in `factory board` or `factory show`.
