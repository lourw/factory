Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: deleted `eventErr` and `setStatusErr` forwarders; rewrote the 4 in-file calls to `s.Event(`/`s.SetStatus(`
- `internal/factory/cmd_must.go`: `event`/`setStatus` panic-wrappers now call `s.Event`/`s.SetStatus` directly (wrappers themselves kept, as in prior items)
- `internal/factory/jobs.go` (8), `stale.go` (1), `runner.go` (2), `integration.go` (2), `decision.go` (1), `merge.go` (1), `recover.go` (1), `git.go` (1), `scheduler.go` (1): call sites rewritten to the embedded `Event`/`SetStatus` (same args)
- `internal/factory/store_err_test.go`: tests now call `s.Event`/`s.SetStatus`; failure-message strings updated to the new names
- `internal/factory/layering_test.go`: `TestNoItemTaskForwarders` forbidden list extended with `func (s *Store) eventErr(` and `func (s *Store) setStatusErr(`; doc comment updated
## Tests
- `TestNoItemTaskForwarders` in `internal/factory/layering_test.go`: fails while the forwarders exist (verified red before implementing), passes after deletion; guards against reintroduction
- `store_err_test.go` event/status tests in `internal/factory/store_err_test.go`: prove `Event`/`SetStatus` behave identically through the embedded store (error prefix, unchanged status, event ordering)
## Follow-ups
- None. Cosmetic-only decision not dictated by the packet: updated three `t.Fatalf` message strings that named the deleted forwarders.
