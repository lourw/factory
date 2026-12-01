## Goal
Create package `factory/internal/store` holding the DB layer: Open, schema+migrations, Item/Task types, and exported error-returning Item/Items/ItemsWithStatus/Event/Meta/SetMeta/Exec. Purely additive — internal/factory is NOT modified in this task.

## Read first (only these; use the line ranges; if lines drifted, locate by name)
- `internal/factory/store.go:1-125`: imports, `schema` const, `Item`/`Task`/`Store` types, `now`, `contains`, `dbPath`, `openStoreErr` — copy sources
- `internal/factory/stale.go:13-18`: `refsSchema` (packet_refs table) — fold its CREATE TABLE into your `schema` const
- `internal/factory/store.go:127-233`: `migration`, `execSQL`, `addColumn`, `migrations`, `migrate`, `runMigrations`, `hasColumn` — copy verbatim
- `internal/factory/store.go:281-294` (`meta`, `setMetaErr`, `execErr`), `298-310` (`itemCols`, `scanner`, `scanItem`), `361-408` (`itemErr`, `itemsErr`, `inClause`, `itemsWithStatusErr`, `eventErr`) — copy sources
- `internal/factory/store_err_test.go:85-93`: the missing-db error message contract to preserve

## Do
1. New `internal/store/store.go`, package `store`. Copy from store.go with these renames/exports; keep SQL, query strings and error messages byte-identical:
   - `schema` const = the current schema text plus the packet_refs CREATE TABLE from `refsSchema` (one const).
   - `Item` and `Task` structs: same names and fields as store.go:61-73.
   - `type Store struct { db *sql.DB; root string }` plus accessors `func (s *Store) DB() *sql.DB` and `func (s *Store) Root() string` (factory will keep its own db/root pointing at the same conn).
   - `func Open(root string, create bool) (*Store, error)` = body of `openStoreErr` verbatim (same "no factory db in %s (run `factory init`)" message, MkdirAll, DSN pragmas busy_timeout(15000)/journal_mode(WAL), `SetMaxOpenConns(1)`, migrate, db.Close on migrate failure).
   - Migration machinery verbatim: `migration`, `execSQL`, `addColumn`, `migrations` (step 1 becomes `execSQL(schema)` since packet_refs is now in schema), `migrate` (unexported, called by Open), `runMigrations`, `hasColumn`.
   - Helpers: `now()`, `contains()`, `dbPath()`.
   - Exported error-returning methods (bodies of the Err forms):
     `Exec(q string, args ...any) (sql.Result, error)`
     `Meta(key string) (string, error)` — sql.ErrNoRows → `("", nil)`; any other error → propagated (return `""` with it)
     `SetMeta(key, val string) error`
     `Item(ref string) (Item, error)` (error `no item '%s'`)
     `Items(where string, args ...any) ([]Item, error)`
     `ItemsWithStatus(sts []string) ([]Item, error)`
     `Event(itemID int, kind, msg string, n int) error`
   - Support code copied too: `itemCols`, `scanner`, `scanItem`, `inClause`.
   - Imports: stdlib + blank `modernc.org/sqlite` only.
2. New `internal/store/store_test.go`, package `store` (see Verify).

## Verify
- Add `TestOpenAndItemLookups` in `internal/store/store_test.go`:
  - `Open(t.TempDir(), true)` succeeds; `PRAGMA user_version` via `s.DB()` equals `len(migrations)`.
  - `Open(t.TempDir(), false)` returns an error containing "no factory db in".
  - Insert an item: `s.Exec("INSERT INTO items(slug,title,status,created,updated) VALUES(?,?,?,?,?)", "alpha", "Alpha", "backlog", now(), now())`; take LastInsertId.
  - `s.Item(strconv.FormatInt(id,10))` → Slug "alpha"; `s.Item("alpha")` → same ID.
  - `s.Items("WHERE status='backlog'")` → 1 item; `s.ItemsWithStatus([]string{"backlog","ready"})` → 1.
  - `s.Item("999")` → error containing `no item '999'`.
  - `s.Event(1, "status", "ready", 0)` → nil; events row count via `s.DB()` is 1.
  - `s.SetMeta("k","v")` → nil; `s.Meta("k")` → "v", nil; `s.Meta("nope")` → "", nil error.
- `factory test internal/store/store_test.go` must pass, then the full gate (internal/factory untouched).

## Constraints
- Expected size: ~230 new lines across 2 new files (copy-heavy task). Stop and report if much bigger.
- Do NOT modify any file under internal/factory.
- Error strings and SQL byte-identical to the originals — factory tests and e2e parse them.
- No imports of factory/internal/gitx, factory/internal/tui or os/exec; no os.Exit.
- gofmt clean (`gofmt -l .` empty).

## Out of scope
- Task/Tasks/SetStatus/GetDoc/PutDoc (task T4).
- Embedding into factory.Store, delegations, deleting factory code (T2/T5/T6).
- Layering test (T3).
