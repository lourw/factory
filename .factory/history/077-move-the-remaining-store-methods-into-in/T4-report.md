Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/store/store.go`: added `(*Store).ParseRequires(selfID int, v string) (string, error)` and `(*Store).UnmetRequires(it Item) []int` after `Event`, before the tasks section — bodies moved verbatim from factory (SQL and error strings `bad required item id %q`, `item %d cannot require itself`, `no item %d` byte-identical); added `sort` import.
- `internal/factory/store.go`: replaced `parseRequires` and `(*Store).unmetRequires` bodies with one-line delegations to `s.Store.ParseRequires` / `s.Store.UnmetRequires`, keeping names, signatures and doc-comment first lines; removed the now-unused `sort` import. No callers touched.
- `internal/factory/requires_test.go`: added `TestParseRequiresStoreMethod`.
## Tests
- `TestParseRequiresStoreMethod` in `internal/factory/requires_test.go`: calls `s.Store.ParseRequires(0, " 3,1,1 ")` directly and asserts `"1,3"` with nil error — proves the new exported store method (dedupe + sort + whitespace handling).
- `TestRequires` / `TestActivateSkipsUnmetRequires` / `TestWaitingNote` in the same file pass unchanged via the wrappers (dedupe/sort, self-id rejection, unknown-id rejection, unmet ordering).
- Full gate (format, lint, test, build) PASS.
## Follow-ups
- None. Out-of-scope items (error-returning `unmetRequires`/`waitingNote`, cmd_must.go) untouched per packet.
