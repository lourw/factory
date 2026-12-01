## Goal
The CLI's "next step" wording leaves the store. Pure move.

## Read first (only these; use the line ranges)
- `internal/factory/store.go:52-60`: the `nextStep` entry of the var block (map literal)
- `internal/factory/store.go:542-548`: `next`
- `internal/factory/store.go:568-599`: `nextFor` (doc comment at 568)
- `internal/factory/ui.go:1-46`: destination; keep its style

## Do
1. Cut the `nextStep` map out of store.go's `var (...)` block (keep the other vars where they are) and add it to ui.go as its own `var nextStep = map[string]string{...}` with a one-line doc comment.
2. Move `next` and `nextFor` (with its doc comment) verbatim to the end of ui.go (138 lines). They are no longer adjacent: `waitingNote` (store.go:550-566) sits between them and stays in store.go. Delete highest ranges first (`sed -i '568,600d'`, `sed -i '542,549d'`, `sed -i '52,60d'`), don't retype.
3. Imports: ui.go already imports `fmt` and `strings`, and store.go keeps both in use; just confirm with `go build ./...`, then `gofmt -w`.

## Verify
- `factory test internal/factory` (next_test.go, groom_test.go, requires_test.go unchanged), then the full gate.

## Constraints
- ~50 moved lines, 0 logic changes, 2 files.
- Don't touch: callers of nextFor; `waitingNote` (store.go:550-566), `isAncestor` and `mainBranchErr` (git.go) stay put — same package, reachable from ui.go.
