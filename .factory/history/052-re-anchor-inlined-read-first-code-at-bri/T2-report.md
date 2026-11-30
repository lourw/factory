Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/inline.go`: added `descIdentRe` (package regexp, `^[-:\s—–]*`?([A-Za-z_][\w.]*)`), `descIdent(packet, raw)` (first identifier after raw on the ref's line), and `windowHas(lines, s, e, name)` (last segment of name as a word). In `codeSection`: capture `overlap` from `remapRef`; for line refs, when `overlap || (ident != "" && !has)` try `resolveRef(dir, packetRef{Path, Symbol: ident})`; on success inline that definition, else if overlap list `- <raw> (not inlined: moved)` and skip (non-overlap keeps the original window). Moved list is emitted with the skipped list in the final block. Doc comment updated.
- `internal/factory/inline_test.go`: added `TestCodeSectionMovedRef` and `TestDescIdent`; adjusted `TestCodeSectionRemapsShiftedRange` (see follow-ups).
## Tests
- `TestCodeSectionMovedRef` in `internal/factory/inline_test.go`: base commit has `func A()` at 3-5 and `func B() {}` block at 7-10; second commit edits a line inside B and inserts a line inside A's range. Proves: overlapped B ref re-anchors to B's definition at its HEAD range `x.go:8-11` including the edited line; overlapped ref whose named identifier (`nosuch`) can't be found is listed as "- `x.go:3-5` (not inlined: moved)"; unchanged filler ref whose description names `A` inlines "func A() {" (its definition, `x.go:3-6`).
- `TestDescIdent` in `internal/factory/inline_test.go`: table for the packet's three examples (`launch`, `agent`, `dryRun`) plus em-dash separator, comma (no match), empty description, and raw not in packet.
- `factory test internal/factory/inline_test.go`: PASS. `factory gate --item 52 --task 2`: PASS (format, lint, test, build).
## Follow-ups
- Out of scope, not done: packet_refs/budget.go work (T3); stale.go and cmd_doc.go untouched.
- Decision the packet didn't dictate: the re-anchor applies only to line refs (`r.Start > 0`); symbol refs already resolve to their identifier's definition, and re-anchoring on a description word could hijack them.
- Decision: under the new unconditional re-anchor, `TestCodeSectionRemapsShiftedRange`'s descriptions ": B" (window `package y` + blank) and the nil-bases check (window = prepended comments) would legitimately move, so those descriptions now name identifiers their windows contain (`package`, `prepended`) to keep that test's intent — verifying remapping, not re-anchoring. Re-anchoring is covered by the new test.
- Diff is ~120 changed lines vs the packet's ~75 estimate; the overage is test fixtures (each git fixture needs full repo setup) — all lines map to packet Do steps.
