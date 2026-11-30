Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/inline.go`: added `remapRef(dir, base string, r packetRef) (packetRef, bool)` — returns `(r, false)` when `r.Start == 0`, `base == ""`, or the file didn't exist at base (`blobAt` empty); otherwise shifts the range through `git diff -U0 base..HEAD` via `remapRange`/`parseHunks` (stale.go, untouched), returning `(r, true)` unchanged on overlap. Changed `codeSection` to take `bases map[string]string` (Raw → base commit; nil = no remap) and applies `r, _ = remapRef(dir, bases[r.Raw], r)` before `resolveRef`; doc comment updated.
- `internal/factory/cmd_doc.go`: `briefBuild` builds `bases` from `s.refs(it.ID, t.N)` (`bases[r.Raw] = r.Base`) and passes it to `codeSection`.
- `internal/factory/inline_test.go`: added `TestCodeSectionRemapsShiftedRange`; updated the existing `codeSection` calls to pass `nil` bases (there were four, not three as the packet said).

## Tests
- `TestCodeSectionRemapsShiftedRange` in `internal/factory/inline_test.go`: ref `x.go:3-5` written at a base commit is inlined at the shifted `x.go:13-15` (with `func A() {` body) after 10 lines are prepended above it; a ref to `y.go` (added only after base) stays unmapped as `y.go:1-2`; `nil` bases keeps the old unmapped `x.go:3-5` window. Failed before the change (build failure), passes after.
- Existing `TestInlineRefs`, `TestCodeSectionDedupe`, `TestDiffSection` still pass with `nil` bases.

## Follow-ups
- Overlap from `remapRef` is deliberately ignored in `codeSection` (T2 will surface "(not inlined: moved)" and handle description identifiers).
- budget.go untouched (T3).
