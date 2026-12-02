Verdict: PASS

## AC check
- AC2: ✅ Wrappers gone (`rg -nw 'setMetaErr|putDocErr|execErr' internal/factory` matches only the forbidden-list string literals in layering_test.go:86-88). Callers rewritten to `SetMeta`/`PutDoc`/`Exec` across all 14 touched files; build compiles. `meta`/`getDoc` in store.go now call `s.Store.Meta`/`s.Store.GetDoc` with no `s.db` use; both store methods return `""` on `ErrNoRows` and on error (internal/store/store.go:228,498), and the adapters discard the error, preserving the old return-"" behavior exactly. Guard tests are real: TestNoItemTaskForwarders errors if any `func (s *Store) execErr(`-style definition reappears; TestMetaGetDocDelegate errors if `SELECT value FROM meta`/`SELECT body FROM docs` reappear in store.go. `factory test internal/factory/layering_test.go` PASS; `factory gate --item 81 --task 2` PASS (format, lint, test, build).

## Findings
- [nit] `internal/factory/layering_test.go:104`: TestMetaGetDocDelegate matches the two query strings verbatim; a reformatted raw query (e.g. different spacing) would slip past the guard. Packet explicitly sanctioned this simpler check, so not blocking.

Constraint check: diff touches only internal/factory/* (git show --stat); internal/store untouched. No leftover debug code; store_err_test.go updates are mechanical renames to the embedded methods, still asserting non-nil errors on a closed db.
