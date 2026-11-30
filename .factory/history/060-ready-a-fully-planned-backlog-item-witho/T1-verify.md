Verdict: PASS

## AC check
- AC1: ✅ TestSpecRequires covers both example forms: "- Requires item 006 (ui.go: styled, st) merged." → ids [6] with line removed and other lines kept; "- Requires items 040 and 041 merged" → [40 41], rest "". Also case-insensitivity + comma list + dedupe first-seen ([7 9] from "7, 9" + "7"), and no-match → nil, spec unchanged. Non-tautological: removing dedupe yields [7 9 7], removing line-drop breaks all three rest assertions, returning []int{} instead of nil breaks DeepEqual in case 4.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/cmd_pm.go:301`: a digit string overflowing int (e.g. "- Requires item 99999999999999999999 merged") makes Atoi error; the id is silently skipped but `found` is still true, so the line is dropped with no id recorded. Packet doesn't specify overflow behavior; harmless in practice, could log/keep the line if strictness matters.

Notes: regex identical to packet spec; requiresNumsRe is a faithful "collect every \d+ in group 1"; regexp/strconv/reflect imports pre-existing; run.go and store untouched; `factory test internal/factory/factory_test.go` PASS; `factory gate --item 60 --task 1` PASS (format, lint, test, build).
