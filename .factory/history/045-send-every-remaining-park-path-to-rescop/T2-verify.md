Verdict: PASS

## AC check
- AC2: ✅ TestBriefsOfferNeedsHuman (brief_test.go:90-103) asserts briefPlan and briefJudge contain `needs-human` and not `| park`; both assertions fail if the text is reverted. Refresh brief verified in code: stale.go:367 now reads `DECISION: refreshed | needs-human` (packet scoped the test to plan+judge only). Scheduler still accepts `park`: run.go:674 (refreshJob), :929 (planJob), :1164 (judge) each accept `park || needs-human`, untouched by the diff. overseer.md: zero `park` matches; judge bullet and the human-needed rule now say needs-human.

## Findings
- [nit] `internal/factory/stale.go:367`: the refresh brief's `needs-human` return line has no test; reverting it would not fail TestBriefsOfferNeedsHuman. Packet explicitly scoped the test to plan+judge, and the change is a one-line text swap verified by rg, so non-blocking.

## Tests
- `factory test internal/factory/brief_test.go`: PASS
- `factory gate --item 45 --task 2`: PASS (format, lint, test, build)

## Notes
- Diff touches only the 4 packet-listed files; no scheduler changes; briefGroom/briefRescope still return needs-human (existing tests at brief_test.go:83, :114); `parked` item status untouched.
