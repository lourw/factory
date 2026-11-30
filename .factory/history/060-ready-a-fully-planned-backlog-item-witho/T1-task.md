## Goal
A pure helper that finds the old-convention "Requires item NNN merged" lines, returns their ids, and returns the spec without them.

## Read first (only these; use the line ranges)
- `internal/factory/cmd_pm.go:281-325` (`readyProblems`): the file and style to add the helper next to
- `internal/factory/store.go:296-328` (`parseRequires`): how requires ids are later validated (don't call it here)
- `internal/factory/factory_test.go:473-485` (`TestReadyAndStatusTransitions`): test style

## Do
1. In `cmd_pm.go` add:
   ```go
   var requiresLineRe = regexp.MustCompile(`(?i)^\s*-\s*requires items?\s+(\d+(?:\s*(?:,|and|&)\s*\d+)*)`)

   // specRequires returns the item ids named by "- Requires item NNN ..." lines (the old
   // convention for cross-item dependencies) and the spec without those lines.
   func specRequires(spec string) (ids []int, rest string)
   ```
   For each line: if `requiresLineRe` matches, collect every `\d+` in group 1 (`strconv.Atoi`, so `006` → 6), skip the line; otherwise keep it. Join kept lines with `\n`. Dedupe ids, keep first-seen order. If no line matched, return `nil, spec` unchanged.
2. Add `regexp`/`strconv` imports only if missing.

## Verify
- Add test `TestSpecRequires` in `internal/factory/factory_test.go`, table-driven:
  - `"## Assumptions\n- Requires item 006 (ui.go: styled, st) merged.\n- other"` → ids `[6]`, rest `"## Assumptions\n- other"`
  - `"- Requires items 040 and 041 merged"` → `[40 41]`, rest `""`
  - `"- requires item 7, 9 merged\n- Requires item 7 merged"` → `[7 9]`
  - `"No Requires item here"` (not a list line) → `nil`, rest unchanged
- `factory test internal/factory/factory_test.go`, then `factory gate`.

## Constraints
- Expected size: ~40 changed lines across 2 files.
- Don't touch run.go or the store.

## Out of scope
- Writing requires or the spec (T2).
