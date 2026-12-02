Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: deleted `setMetaErr`, `putDocErr` and `execErr` forwarders; rewrote the 3 in-file `execErr` and 1 `setMetaErr` calls to `s.Exec(`/`s.SetMeta(`; `meta` is now `v, _ := s.Store.Meta(key); return v` and `getDoc` is now `body, _ := s.Store.GetDoc(kind, itemID, n); return body` (return-"" on error preserved: store.Meta/GetDoc return ("", nil) on no rows and the error is dropped)
- `internal/factory/cmd_must.go`: `execErr`/`setMetaErr`/`putDocErr` calls in the panic-wrappers now call `s.Exec`/`s.SetMeta`/`s.PutDoc` directly (wrappers themselves kept, as in prior items)
- Call sites rewritten to the embedded store methods (same args): `jobs.go` (9 exec, 1 putDoc), `land_request.go` (5 exec, 2 setMeta), `recover.go` (3 exec), `merge.go` (3 exec, 1 setMeta), `decision.go` (2 exec), `runner.go` (1 exec, 1 putDoc), `integration.go` (1 exec, 1 putDoc), `git.go` (1 exec, 1 setMeta), `stale.go` (1 putDoc), `scheduler.go` (1 exec), `history_project.go` (1 exec, 1 putDoc)
- `internal/factory/store_err_test.go`: tests now call `s.SetMeta`/`s.PutDoc`; failure-message strings updated to the new names
- `internal/factory/layering_test.go`: added `func (s *Store) setMetaErr(`/`putDocErr(`/`execErr(` to the forbidden-forwarder list in `TestNoItemTaskForwarders`; added `TestMetaGetDocDelegate` asserting `"SELECT value FROM meta"` and `"SELECT body FROM docs"` no longer appear in internal/factory/store.go
## Tests
- `TestNoItemTaskForwarders` in `internal/factory/layering_test.go`: proves none of the three forwarders is defined anywhere in internal/factory
- `TestMetaGetDocDelegate` in `internal/factory/layering_test.go`: proves meta/getDoc no longer query `s.db` with the raw meta/docs SQL
- `TestStoreWritesReturnErrors` in `internal/factory/store_err_test.go`: proves `SetMeta`/`PutDoc` still surface errors on a closed db
- Full `factory gate`: format, lint, test, build all pass
## Follow-ups
- none; internal/store untouched as required
