## Goal
Prove a v1 database migrated by `openStore` ends with exactly the schema a fresh database gets, with its rows kept and mapped.

## Read first (only these; use the line ranges)
- `internal/factory/store.go:18-44`: `schema` const after T1 (the v1 base layout), and the `migrations` slice + `runMigrations` added by T1 (find by name)
- `internal/factory/store.go:157-174`: `dbPath`, `openStore(root, create)`
- `internal/factory/factory_test.go:502-510`: `TestMigrateV1` (v1 statuses/kinds to insert and expected mapping)
- `internal/factory/factory_test.go:1-20`: imports (`database/sql`, `reflect`, sqlite driver already imported by the package)

## Do
1. Add `TestFreshAndV1SchemasMatch` in `internal/factory/factory_test.go` after `TestRunMigrationsTransactional`.
2. Build a v1 database by hand (don't reuse `migrations` or `schema`, so the test pins the real old layout): `root := t.TempDir()`, `os.MkdirAll(filepath.Join(root, ".factory"), 0o755)`, `db, _ := sql.Open("sqlite", dbPath(root))`, exec a literal v1 schema:
   - `meta(key TEXT PRIMARY KEY, value TEXT)`
   - `items(id INTEGER PRIMARY KEY, slug TEXT NOT NULL, title TEXT NOT NULL, kind TEXT DEFAULT 'feat', priority INTEGER DEFAULT 2, status TEXT DEFAULT 'backlog', base TEXT, created REAL, updated REAL)`
   - `tasks`, `docs`, `events`, `gate` (with `known_failing`) exactly as in the current `schema` const
   - `gate_runs` without `tree`, `agent_runs` without `tools` (copy their CREATEs from `schema`)
   - no `factory_tags`, `agent_sessions`, `running_jobs`, `packet_refs` (step 1 creates them)
   - `INSERT INTO meta VALUES('schema','1')`; `INSERT INTO items(slug,title,kind,status) VALUES('a','A','feature','plan-approved'),('b','B','bug','done')`; `db.Close()`.
3. `old := openStore(root, false)`; `fresh := openStore(t.TempDir(), true)`.
4. Helper `schemaOf(t, s *Store) map[string][]string`: tables from `SELECT name FROM sqlite_master WHERE type='table' ORDER BY name`; for each, scan every `PRAGMA table_info(<name>)` row (cid, name, type, notnull, dflt_value as `any`, pk) into `fmt.Sprint(...)` strings in cid order.
5. `reflect.DeepEqual(schemaOf(old), schemaOf(fresh))`, else `t.Fatalf` printing both.
6. Assert `old.item("1")` is `ready`/`feat`, `old.item("2")` is `merged`/`fix`, and `PRAGMA user_version` on both equals `len(migrations)`.
7. If the comparison fails, fix the cause in `store.go` (step order or a column definition in `schema` / an `addColumn` call), not the test.

## Verify
- `factory test ./internal/factory/ -run 'TestFreshAndV1SchemasMatch|TestMigrateV1'` passes, then the full gate

## Constraints
- Expected size: ~60 changed lines in `internal/factory/factory_test.go` (plus small fixes in `store.go` only if step 7 applies). If it's much bigger, stop and report.
- Don't touch: history.go, `itemCols`.

## Out of scope
- Testing every historical intermediate schema; v1 and fresh are enough.
