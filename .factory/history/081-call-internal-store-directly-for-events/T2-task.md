## Goal
Delete three forwarders and make `meta`/`getDoc` thin adapters over `store.Meta`/`store.GetDoc`.
## Read first (only these; use the line ranges)
- `internal/factory/store.go (meta)`, `(setMetaErr)`, `(execErr)`, `(getDoc)`, `(putDocErr)`
- `internal/store/store.go (Meta)`, `(GetDoc)`: both return ("", nil) on no rows
## Do
- Rewrite call sites: setMetaErr→SetMeta, putDocErr→PutDoc, execErr→Exec (`rg -nw <name> internal/factory`, include tests and cmd_must.go). Delete the three wrappers.
- `meta(key)`: `v, _ := s.Store.Meta(key); return v`. `getDoc(kind, itemID, n)`: `body, _ := s.Store.GetDoc(kind, itemID, n); return body`.
- Add the three names to the layering test's forbidden list, and add a check that store.go's `meta`/`getDoc` bodies don't contain `s.db.QueryRow` (or simply that `"SELECT value FROM meta"` and `"SELECT body FROM docs"` don't appear in internal/factory/store.go).
## Verify
- `factory test internal/factory/layering_test.go`, then `factory gate`.
## Constraints
- ~50 one-line edits plus the two body changes. Don't touch internal/store.
