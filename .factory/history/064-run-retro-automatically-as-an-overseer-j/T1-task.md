## Goal
A pure scheduling check for the retro job, plus the config key, and make a running retro count against the slot limit.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:47-85` (`runner` struct: `groomed` at :68)
- `internal/factory/run.go:355-366` (`inFlightCount`): counts running `plan backlog` jobs
- `internal/factory/run.go:748-766` (`groomCandidate`): shape to copy
- `internal/factory/store.go:237` (config help map: `plan_backlog` entry) and `:699-712` (`docUpdated`, `mergedSince`)
- `internal/factory/retro_test.go:9-26`: how a test saves the map and inserts merge events after it
- `internal/factory/groom_test.go:68-93` (`TestGroomCandidate`)

## Do
1. store.go config help map: add `"retro_after": "during factory run, refresh the code map and lessons with an overseer job once this many items merged since the map was saved (default 5, 0 off)",`.
2. run.go: add `var retroItem = Item{Slug: "retro", Title: "retro"} // id 0: the retro job's key in runner maps` and a field `retroDone bool // retro job launched this run` on `runner`.
3. `inFlightCount`: count running jobs labelled `retro` as well as `plan backlog`.
4. Add after `groomCandidate`:
   ```go
   // retroCandidate reports whether a free slot should run the retro job: at most once per run,
   // when retro_after (default 5, 0 off) items merged since the code map was saved.
   func (r *runner) retroCandidate() bool
   ```
   false if `r.retroDone`, or `r.inFlightCount() >= r.slots`, or `retro_after` ≤ 0 (`strconv.Atoi`; unparsable → 5), or `r.s.docUpdated("map", 0, 0) == 0`; else `len(r.s.mergedSince(ts)) >= n`.

## Verify
- Add test `TestRetroCandidate` in `internal/factory/retro_test.go`: `s.putDoc("map", "m", 0, 0)`, `ts := s.docUpdated(...)`; add 4 items, mark them merged with `INSERT INTO events(ts,item_id,kind,msg) VALUES(?,?,'status','merged')` at `ts+10`. `r := newRunner(s, 1)`:
  - 4 merges → false; a 5th → true
  - `s.setCfg("retro_after", "0")` → false; back to `"5"`
  - `r.retroDone = true` → false; reset
  - `r.running[0] = "retro"` → `r.inFlightCount() == 1` and `retroCandidate()` false
  - fresh store with no map → false
- `factory test internal/factory/retro_test.go`, then `factory gate`.

## Constraints
- Expected size: ~45 changed lines across 3 files.
- Don't launch anything yet (T2).

## Out of scope
- `retroJob`, launch and dry-run wiring (T2).
