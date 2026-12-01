Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: removed `nextStep` from the `var (...)` block (other vars untouched, alignment unchanged); removed `next` and `nextFor`. `waitingNote` stays.
- `internal/factory/ui.go`: appended `var nextStep = map[string]string{...}` (verbatim map, new one-line doc comment), then `next` and `nextFor` (verbatim, doc comment kept) after `termCols`. No logic changes; imports unchanged (both files still use `fmt`/`strings`).

## Tests
- `TestNextForMerged` in `internal/factory/next_test.go`: passes as-is — board/show "next" text unchanged.
- groom/requires suites (`internal/factory/groom_test.go`, `internal/factory/requires_test.go`): pass as-is via `factory test <file>`; whole package `ok` (single-file runs run the full package).
- `factory gate --item 75 --task 1`: PASS on format, lint, test, build.

## Follow-ups
- Pre-existing flake (not touched): `TestEarlierTasks` (brief_test.go:67) asserts `!strings.Contains(got, "f2")` on the whole brief; the worktree path's random hex suffix can contain "f2" (e.g. `001-a0f207`), failing the test randomly. It failed once here for that reason and passed on re-run. Fix would be to scope the check to the Earlier-tasks section or match a bullet like "- f2".
- `factory test` arg quirks (tool, not code): a bare dir arg runs `go test ./internal` ("no Go files"); with 2+ file args it adds a `go test internal/factory` (no `./`) setup-failure line alongside the real `ok`. Pass files one at a time.
- The packet suggested `sed -i` for deletions and direct `go build`/`gofmt`; my sandbox forbids both, so I used exact-text edits and the gate's format/build checks instead — same outcome.
