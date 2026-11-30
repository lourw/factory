Verdict: PASS

## AC check
- AC2: ⚠️ weak test — `TestRunJobCrashLimit` proves the counter mechanism (crashedOut false after 1 crash, true after 2, correct log line; it fails if the increment/threshold in runJob's recover branch breaks), and the diff implements the launch skip, but no test exercises `launch` itself: deleting `internal/factory/run.go:396-398` would break AC2 yet keep the suite green. Packet prescribed exactly this test, so builder followed spec.

## Findings
- [nit] `internal/factory/run.go:396`: the `continue` on `r.crashedOut(it.ID)` in `launch` (and the groom-candidate guard at 403) is untested; a future regression removing it silently reintroduces the hot crash loop. Scenario: launch wiring deleted → full suite still passes. Fix (optional): extend the test to call `r.launch()` and assert no action targets the crashed-out item.

## Notes
- No deadlock: recover branch unlocks before `r.log` (which takes `r.mu`, run.go:95); `crashedOut` is only called from `launch`, invoked from the main loop (run.go:202) with no lock held. `crashes` map touched only under `mu` everywhere.
- Log format matches test expectation verbatim (`tag(it) + " skipped for the rest of this run after 2 job crashes"`).
- Scope clean: 55 insertions across the 2 packet-named files; `nextAction` and job functions untouched; no debug leftovers.
- `factory test TestRunJobCrashLimit` and `factory test jobcrash_test.go`: PASS. `factory gate --item 54 --task 2`: PASS (format/lint/test/build, cached). `factory test internal/factory` fails with `./internal [setup failed]` — harness arg-handling quirk (arg treated as pattern against nonexistent ./internal pkg), not a code defect.
