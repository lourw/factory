Verdict: PASS

## AC check
- AC1: ✅ TestDiffSectionCollapsesSameHunks (inline_test.go:222-259) sets up 3 files with an identical echo two→three edit plus a unique c.sh tail edit (separated by 10 filler lines so hunks stay distinct), then asserts: "+echo three" appears exactly once; "# same change in: b.sh, c.sh" present; c.sh's unique hunk and its diff header survive; b.sh's diff header is gone. Removing the collapseHunks call fails the count assertion immediately — not tautological. TestDiffSection passes unchanged; `factory test internal/factory/inline_test.go` PASS; full gate PASS (format/lint/test/build).

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/inline.go:251`: if one file has two hunks whose +/- lines both match an earlier file's hunk, `also` gets the path twice → "# same change in: b.sh, b.sh". Edge of the out-of-scope same-file-dup case; cosmetic. Fix: skip append if path is already last in also[r].
- [nit] 109 changed lines (inline.go 71 + inline_test.go 38) vs the packet's ~80 estimate (~36% over, partly doc comments). Within "not much bigger"; only the two allowed files touched, codeSection/cmd_doc.go untouched.

## Notes
- collapseHunks returns one entry per input chunk ("" for fully-collapsed files), so diffSection's numstat index `i` stays aligned; the `continue` on "" sits before the budget math and collapsed files correctly vanish from the skipped list (per packet step 2).
- Binary/rename chunks (no "\n@@ ") are kept verbatim via the head=="" sentinel; safe since every chunk starts with "diff --git " so a hunked head is never empty. Hunk rebuild is byte-faithful (re-prefixes "@@ ", joins with "\n"). Empty keys (context-only hunks) are kept, matching the packet.
