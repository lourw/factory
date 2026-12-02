## Goal
Delete the two forwarders and rewrite call sites.
## Read first (only these; use the line ranges)
- `internal/factory/store.go (eventErr)`, `(setStatusErr)`: pure forwarders
- `internal/factory/layering_test.go`: the forwarder tests added by item 080; extend the same way
## Do
- `rg -nw eventErr internal/factory` → `.Event(`; `rg -nw setStatusErr internal/factory` → `.SetStatus(` (same args). Include cmd_must.go and tests.
- Delete both wrappers; add both names to the layering test's forbidden-method list.
## Verify
- `factory test internal/factory/layering_test.go`, then `factory gate`.
## Constraints
- ~31 one-line edits plus deletions. No behaviour change.
