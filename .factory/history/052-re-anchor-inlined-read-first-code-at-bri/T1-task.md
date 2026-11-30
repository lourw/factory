## Goal
`codeSection` shifts each `path:A-B` ref through the diff between the commit the packet was written against (packet_refs.base_commit) and the worktree HEAD before inlining it.

## Read first (only these; use the line ranges)
- `internal/factory/inline.go:18-60`: headLines, resolveRef (how a ref becomes a range today)
- `internal/factory/inline.go:89-138`: codeSection (the loop you change)
- `internal/factory/stale.go:70-112`: remapRange and parseHunks (reuse as is; don't copy)
- `internal/factory/stale.go:124-153`: blobAt, storeRefs, refs (each stored ref has Raw and Base)
- `internal/factory/cmd_doc.go:407-425`: briefBuild (the only caller)
- `internal/factory/inline_test.go:12-59`: test style (temp git repo) and the existing codeSection calls

## Do
1. In inline.go add:
   ```go
   // remapRef moves a line-ranged ref written at base to dir's HEAD.
   // overlap is true when an edit since base touched the range (r is then unchanged).
   func remapRef(dir, base string, r packetRef) (packetRef, bool)
   ```
   - Return `r, false` if `r.Start == 0`, `base == ""`, or `blobAt(dir, base, r.Path) == ""` (file didn't exist at base, e.g. a file an earlier task created).
   - `diff, _ := gitRun(dir, "diff", "-U0", base, "HEAD", "--", r.Path)`; `ns, ne, overlap := remapRange(r.Start, r.End, parseHunks(diff))`.
   - If overlap return `r, true`; else set `r.Start, r.End = ns, ne` and return `r, false`.
2. Change the signature to `func codeSection(dir, packet string, bases map[string]string, budget int) string` (bases maps a ref's Raw to its base commit; nil means no remap). In the parseRefs loop, before `resolveRef`, do `r, _ = remapRef(dir, bases[r.Raw], r)` (ignore overlap for now; T2 handles it). Update the doc comment.
3. In briefBuild build the map from stored refs and pass it:
   ```go
   bases := map[string]string{}
   for _, r := range s.refs(it.ID, t.N) { bases[r.Raw] = r.Base }
   ```
4. Update the three existing `codeSection(dir, packet, N)` calls in inline_test.go to pass `nil` as bases.

## Verify
- Add test `TestCodeSectionRemapsShiftedRange` in `internal/factory/inline_test.go`: temp repo (copy the setup in TestInlineRefs) with x.go = `package x\n\nfunc A() {\n\treturn\n}\n` plus ~20 filler lines; commit, record `base, _ := gitOut(dir, "rev-parse", "HEAD")`. Prepend 10 comment lines to x.go and commit. Packet `## Read first\n- `x.go:3-5`: A\n`. Assert `codeSection(dir, packet, map[string]string{"`x.go:3-5`": base}, 400)` contains "`x.go:13-15`" and "func A() {"; and with `nil` bases it contains "`x.go:3-5`" (the old, unmapped window).
- Also assert a ref to a file absent at base stays unmapped (add y.go only in the second commit; ref `y.go:1-2` with base → "`y.go:1-2`").
- `factory test internal/factory/inline_test.go` must pass, then the full gate.

## Constraints
- ~70 changed lines across inline.go, cmd_doc.go, inline_test.go. If it's much bigger, stop and report.
- Don't touch stale.go (call its functions; don't change them).

## Out of scope
- Overlapping edits, description identifiers, "(not inlined: moved)" (T2)
- budget.go (T3)
