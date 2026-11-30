## Goal
When an edit overlapped a ref's range, or the inlined window doesn't contain the identifier the ref's description names first, inline that identifier's definition instead; if it can't be found and the range was edited, list the ref as `(not inlined: moved)`.

## Read first (only these; use the line ranges)
- `internal/factory/inline.go (codeSection)`: the loop T1 changed (remapRef call, resolveRef, skipped list)
- `internal/factory/inline.go (remapRef)`: returns overlap
- `internal/factory/inline.go (resolveRef)`: symbol refs resolve to a definition block; reuse with `packetRef{Path: p, Symbol: ident}`
- `internal/factory/stale.go:40-68`: parseRefs (Raw includes the backticks; the description is the text after Raw on the same line)
- `internal/factory/inline_test.go (TestCodeSectionRemapsShiftedRange)`: fixture to extend

## Do
1. Add `func descIdent(packet, raw string) string`: find the line of `packet` containing `raw`; take the text after `raw`; match `^[\s:—–-]*` + optional backtick + `([A-Za-z_][\w.]*)` (package-level regexp); return the capture or "". Examples: "`run.go:260-292`: launch (action list)" → "launch"; ": `agent()` signature" → "agent"; ": dryRun (the loop...)" → "dryRun".
2. In codeSection, after `r, overlap := remapRef(...)` and resolving the range (s, e, ok) for line refs:
   - `ident := descIdent(packet, r.Raw)`.
   - `has := ok && ident != "" && ` the window `headLines(dir, r.Path)[s-1:e]` contains ident as a word (`regexp.MustCompile(`\b`+regexp.QuoteMeta(last segment)+`\b`)` or a simple word check).
   - If `overlap || (ident != "" && !has)`: try `resolveRef(dir, packetRef{Path: r.Path, Symbol: ident})` when ident != ""; on success use that range. Otherwise, if overlap, append `"- "+r.Raw+" (not inlined: moved)"` to a `moved` list and skip the ref; if not overlap keep the original window.
3. Emit the moved list together with the existing skipped list (same final block).

## Verify
- Add test `TestCodeSectionMovedRef` in `internal/factory/inline_test.go`: base commit with x.go holding `func A()` (lines 3-5) and `func B() {` ... `}` (lines 7-10) plus filler; record base. Second commit edits a line inside B and inserts a line inside A's range. Assert with bases for all refs:
  - `- `x.go:7-10`: B` → output contains B's new block (has the edited line) under its HEAD range;
  - `- `x.go:3-5`: nosuch thing` → output contains "`x.go:3-5` (not inlined: moved)";
  - an unchanged ref whose description names `A` but whose range is filler → output contains "func A()".
- Add `TestDescIdent` table test for the three examples in Do step 1.
- `factory test internal/factory/inline_test.go` must pass, then the full gate.

## Constraints
- ~75 changed lines across inline.go and inline_test.go. If it's much bigger, stop and report.
- Don't touch stale.go, cmd_doc.go.

## Out of scope
- Rewriting packets or packet_refs; budget.go (T3)
