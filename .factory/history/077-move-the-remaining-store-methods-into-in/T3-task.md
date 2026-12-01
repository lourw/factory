## Goal
Move packet_refs row access (stale.go) and gate-table row reads (`gateRow`/`gateRows`, cmd_doc.go) into internal/store with error results. Ref parsing/classification (git diffing) stays in internal/factory (AC2).

## Read first (only these; use the line ranges)
- `internal/factory/stale.go:14-30`: `packet_refs` DDL and the `packetRef` struct to move.
- `internal/factory/stale.go:136-169`: `storeRefsErr` (DELETE + INSERT rows) and `refsErr` (SELECT) — the row access to move; `parseRefs`, `blobAt`, `refBaseErr` stay.
- `internal/factory/stale.go:241-252`: the `UPDATE packet_refs ...` inside `checkTaskErr` (line 249) — move the statement, keep the loop.
- `internal/factory/cmd_doc.go:227-245`: `gateRow` struct + `gateRows()` to move; `check(err)` exits today.
- `internal/factory/store.go:63-68`: alias pattern — `type Item = store.Item`.
- Callers of `gateRows`: `cmd_gate.go:160,219,251`, `cmd_doc.go:250`.

## Do
- Create `internal/store/refs.go` (package store):
  - `type PacketRef struct` — copy `packetRef` fields verbatim (stale.go:19-…).
  - `DeletePacketRefs(itemID, n int) error`.
  - `InsertPacketRef(r PacketRef) error` — the INSERT from `storeRefsErr:146`.
  - `PacketRefs(itemID, n int) ([]PacketRef, error)` — the SELECT from `refsErr:155` (byte-identical).
  - `UpdatePacketRef(itemID, n int, oldRaw, raw string, start, end int, blob, baseCommit string) error` — the UPDATE from stale.go:249.
- Create `internal/store/gate_rows.go` (or append to gate.go): `type GateRow struct { Name, Cmd string; KnownFailing bool }` and `GateRows() ([]GateRow, error)` — the SELECT from cmd_doc.go:233.
- `stale.go`: `type packetRef = store.PacketRef`; `storeRefsErr` keeps the delete call, `refBaseErr`, `parseRefs`, `blobAt` and calls `InsertPacketRef`; `refsErr` delegates to `PacketRefs`; the UPDATE site calls `UpdatePacketRef`. `classify`, `newRaw`, `checkTaskErr` logic unchanged.
- `cmd_doc.go`: delete the local `gateRow`/`gateRows`; add `type gateRow = store.GateRow` and a `func (s *Store) gateRows() []gateRow { rows, err := s.Store.GateRows(); check(err); return rows }` wrapper so the four call sites stay unchanged (keeps `check(err)` exiting in command context).

## Verify
- Add `TestPacketRefsRoundTrip` in `internal/factory/stale_test.go` (create if absent; fixtures `newTestStore`/`addItem` from factory_test.go): `storeRefsErr` a body containing one `path.ts:1-5` style ref (copy a sample from existing stale tests), assert `refsErr` returns it with path/lines/blob set; `UpdatePacketRef` rewrites raw/lines; `refsErr` reflects it; after `s.db.Close()` `refsErr` returns non-nil error.
- Add `TestGateRowsOrder` in the same or a gate test file: insert two gate rows with distinct `ord` via `s.exec`, assert `gateRows()` returns them ord-then-name with `KnownFailing` mapped.
- `factory test internal/factory/stale_test.go` then the full gate.

## Constraints
- Expected size: ~130 changed lines across 4 files. Much bigger → stop and report.
- SQL text and row order must stay byte-identical; `factory stale`/`brief` output unchanged.
- Don't touch: cmd_gate.go logic beyond nothing (its `s.gateRows()` calls stay), history*.go, cmd_pm.go, store.go schema/migrations.

## Out of scope
- History/project gate queries (history_project.go:47,103) — T7. `TestOnlyStoreGoTouchesDB` — T7. Changing how refs are parsed or classified.
