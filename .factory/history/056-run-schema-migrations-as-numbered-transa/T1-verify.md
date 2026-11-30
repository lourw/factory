Verdict: PASS

## AC check
- AC1: ✅ `runMigrations` (store.go:238) reads `PRAGMA user_version`, runs steps `v..len-1`, each in its own `tx` with the version bump inside the same tx, rollback + `migration %d: %w` on any error. `TestRunMigrationsTransactional` (factory_test.go:515) proves: fresh db ends at `user_version == len(migrations)`; injected failing step (ALTER + `errors.New("boom")`) returns non-nil; version stays `len(migrations)`; `hasColumn(s.db,"items","zz")` false (DDL rolled back — SQLite DDL is transactional); `runMigrations(migrations)` on the up-to-date store returns nil. `TestMigrateV1`/`TestMigrateParkedToReady` set `user_version=0` and replay, proving the start-at-v path and old-db upgrade.

Packet conformance: step order and `// N:` comments match (scope, park_reason, merged_sha, slot, tools, tree, rerun_from, requires, rescopes, then v1→v2, then parked→ready tasks-then-items); `schema` const drops scope/park_reason/merged_sha only; `hasColumn` is a free func over a `Query` interface returning errors, used only via `addColumn(tx,…)` (no `s.db` query while a tx is open — no MaxOpenConns(1) deadlock); `openStore` no longer pre-execs the schema; `migrate()` is `check(s.runMigrations(migrations))`; `errors`+`database/sql` imports added; three-index `append` keeps the global slice unmutated. No reader of the `schema` meta key remains, so dropping the `v < "2"` check is safe.

Tests run: focused `factory test internal/factory/factory_test.go` PASS; `factory test ./...` PASS; `factory gate --item 56 --task 1` PASS (format/lint/test/build).

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/factory_test.go:542`: "up-to-date db runs no steps" only asserts a nil error; since every step is idempotent, a regression that restarted the loop from 0 would still pass. Scenario: someone changes `for i := v` to `for i := 0` — all tests stay green. Fix: assert the failing-step error identifies its index (e.g. `strings.Contains(err.Error(), fmt.Sprintf("migration %d", len(migrations)+1))`), which proves iteration starts at `user_version`.
- [nit] diff is ~162 changed lines vs the packet's ~80 estimate; the excess is entirely packet-prescribed rewrites (hasColumn error handling, runMigrations wrapping) — no scope creep, noting only for the estimate.
