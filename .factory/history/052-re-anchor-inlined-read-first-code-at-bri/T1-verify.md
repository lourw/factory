Verdict: PASS

## AC check
- AC1: ✅ TestCodeSectionRemapsShiftedRange (inline_test.go:88-131) sets up base commit with x.go:3-5 = func A, prepends 10 lines, commits, then asserts codeSection with `map[string]string{"`x.go:3-5`": base}` contains "`x.go:13-15`" AND body "func A() {" (the stale window at HEAD would be "// prepended" comments, so this genuinely proves the shift). Also asserts nil bases keeps "`x.go:3-5`" (no remap) and y.go (absent at base) stays unmapped. Not tautological: if remapRef passed r through unchanged, the 13-15 assertion fails.

## Implementation review
- remapRef (inline.go:89-101) matches spec: guards on Start==0 / base=="" / blobAt==""; git diff -U0 base HEAD; reuses remapRange/parseHunks from stale.go without copying; overlap → (r, true).
- codeSection signature + in-loop `r, _ = remapRef(dir, bases[r.Raw], r)` + doc comment as specified; all 5 test call sites pass nil; sole production caller (cmd_doc.go:427) passes bases built from s.refs (Raw keys carry backticks on both sides — parseRefs stale.go:48-49 and storeRefs — so lookups match).
- Edge: remap shifting Start to ≤0 falls into resolveRef's symbol path (no symbol → not ok), so no negative-index slice panic. stale.go untouched; diff is 72 lines across the three allowed files, within budget; no leftover debug code.

## Tests
- `factory test internal/factory/inline_test.go`: PASS
- `factory gate --item 52 --task 1`: PASS (format, lint, test, build)

## Findings
None blocking.
- [nit] inline.go:117: overlap result is discarded, so an overlapping edit still inlines the stale window silently; acceptable per packet (T2 handles overlap) but worth not forgetting.
