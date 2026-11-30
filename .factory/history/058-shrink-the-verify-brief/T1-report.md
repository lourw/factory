Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/inline.go`: added `collapseHunks(chunks []string) []string` — keys each hunk by its +/- lines (after the @@ line), drops a hunk whose key already appeared in an earlier chunk, annotates the first occurrence with `# same change in: <paths>`, and returns one entry per input chunk ("" for fully-collapsed files) so the numstat index stays aligned. `diffSection` now calls it before the budget loop and skips "" chunks.
- `internal/factory/inline_test.go`: added `TestDiffSectionCollapsesSameHunks`.
## Tests
- `TestDiffSectionCollapsesSameHunks` in `internal/factory/inline_test.go`: three files with the identical `echo two` → `echo three` hunk (plus a unique trailing hunk in c.sh separated by filler lines) — proves the hunk prints once, the `# same change in: b.sh, c.sh` note appears, c.sh keeps its unique hunk and header, and b.sh disappears entirely. Failed before the change (3 copies), passes after.
- `TestDiffSection` unchanged and still passes; full gate (format/lint/test/build) passes.
## Follow-ups
- Same-file duplicate hunks and fuzzy matching left out of scope per the packet.
- Dropped hunks are marked with a "" sentinel inside the hunk slice; safe because stored hunks always begin with "@@ ".
