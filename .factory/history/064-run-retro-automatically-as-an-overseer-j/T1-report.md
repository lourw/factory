Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: added `retro_after` entry to the config help map (default 5, 0 off).
- `internal/factory/run.go`: added `retroItem` package var (runner-map key for the retro job), `retroDone bool` field on `runner`, `inFlightCount` now also counts running jobs labelled `retro`, and added `retroCandidate()` after `groomCandidate()`: false if `retroDone`, no free slot, `retro_after` ≤ 0 (unparsable → 5), or no code map; else true when `len(mergedSince(mapTs)) >= n`.
- `internal/factory/retro_test.go`: added `TestRetroCandidate`.
## Tests
- `TestRetroCandidate` in `internal/factory/retro_test.go`: proves the candidate is false below the threshold (4 merges) and true at 5; `retro_after=0` disables and `=5` re-enables; `retroDone` blocks a second retro; a running `retro` job holds a slot (`inFlightCount()==1`) and suppresses the candidate; no code map → false.
- `factory test internal/factory/retro_test.go` PASS; `factory gate --item 64 --task 1` PASS (first attempt).
## Follow-ups
- Launch wiring (`retroJob`, dry-run) deliberately not done — T2's scope.
- Packet's test sketch wrote `r.running[0]`; used `r.running[retroItem.ID]` (same key, keeps `retroItem` referenced and states intent).
