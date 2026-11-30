Verdict: PASS

## AC check
- AC2: ✅ TestCodeSectionMovedRef proves all three legs: overlap+ident-found → B's ref re-anchors to HEAD `x.go:8-11` containing the edited line (header `x.go:8-11` is only reachable via symbol re-anchor, not remap, so the test fails if re-anchoring is removed); overlap+ident-not-found → `- \`x.go:3-5\` (not inlined: moved)`; no-overlap-but-window-lacks-ident → filler ref re-anchors to `func A()` at `x.go:3-6`. TestDescIdent covers the three spec examples plus non-identifier/empty/dash cases. Focused test and full gate (format, lint, test, build) pass.

## Findings
- [nit] commit 7f6a40e: 122 insertions/3 deletions vs packet budget "~75 changed lines … if much bigger, stop and report" (~125 total). inline.go alone is ~60; the overage is almost entirely the packet-prescribed TestCodeSectionMovedRef fixture + TestDescIdent table. Soft constraint, behavior unaffected.
- [nit] `internal/factory/inline.go:111-124`: descIdent uses strings.Index on the first packet line containing raw; if raw is also mentioned earlier (e.g., in Goal) without a description, ident becomes "" and an overlapped ref gets listed moved instead of re-anchored. Matches the packet's prescribed algorithm; edge case only.
- [nit] `internal/factory/inline.go:132,161`: windowHas recompiles its regexp per call and headLines is re-fetched per ref (resolveRef + has check); correctness fine, minor redundancy.

Notes: builder edited two descriptions in the pre-existing TestCodeSectionRemapsShiftedRange ("B"→"package", "A"→"prepended"); verified necessary and correct — under AC2 those windows genuinely lack the named idents, and the adapted test still asserts remap behavior (`x.go:13-15`). stale.go and cmd_doc.go untouched (git show --stat). No leftover debug code; moved list emitted in the same final skipped block per spec.
