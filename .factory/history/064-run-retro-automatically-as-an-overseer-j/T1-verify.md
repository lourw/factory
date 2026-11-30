Verdict: PASS

## AC check
- AC1: ✅ TestRetroCandidate proves each sub-condition with discriminating cases:
  threshold (false at 4 merges, true at 5, default 5 with no cfg), `retro_after=0`
  disables (false; back to "5" → true), `retroDone=true` → false, and a running
  `retro` job gives `inFlightCount()==1` with `slots=1` → false. Map-existence
  branch exists in code (run.go:784-786) but its test case is weak (see nit).
  Focused test PASS; `factory gate --item 64 --task 1` PASS (format, lint, test, build).

Implementation matches the packet exactly: `retro_after` help string added verbatim
(store.go configKeys), `retroItem` var + `retroDone` field added, `inFlightCount`
now counts `retro` labels (run.go:365), `retroCandidate` placed after `groomCandidate`
with spec'd order (retroDone/slots → Atoi default-5 → n<=0 → ts==0 → mergedSince>=n).
`mergedSince` (store.go:710-713) filters `status='merged'` with latest merge event > ts,
matching the test's event inserts at ts+10. No launch wiring leaked in (T2 stays out
of scope); no debug leftovers; 76+/2- lines across the 3 packet files.

## Findings
- [nit] `internal/factory/retro_test.go:82-85`: the no-map case uses a fresh store
  with zero merged items, so deleting the `ts == 0` guard in run.go:785 would still
  yield false (`mergedSince(0)` is empty) — the assertion cannot fail if the
  map-existence check regresses. Scenario: map guard removed + 5 merges with no map
  doc → retroCandidate wrongly true, suite still green. Case is as the packet
  prescribed; consider a store with 5 merges but no map doc in T2's test pass.

None blocking.
