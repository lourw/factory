Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/store/refs.go` (new): `PacketRef` (copies `packetRef` fields verbatim) plus error-returning row methods `DeletePacketRefs`, `InsertPacketRef`, `PacketRefs`, `UpdatePacketRef` (the UPDATE from checkTaskErr). SQL byte-identical; uses `s.db` directly like gate.go/runs.go.
- `internal/store/gate_rows.go` (new): `GateRow` struct + `GateRows()` — the `SELECT name, cmd, known_failing FROM gate ORDER BY ord, name` from cmd_doc.go.
- `internal/factory/stale.go`: `type packetRef = store.PacketRef` alias; `storeRefsErr` now deletes via `DeletePacketRefs`, sets ItemID/TaskN/Blob/Base on each parsed ref and calls `InsertPacketRef`; `refsErr` delegates to `PacketRefs`; the shifted-ref UPDATE calls `UpdatePacketRef`. `parseRefs`, `blobAt`, `refBaseErr`, `classify`, `newRaw` and the checkTaskErr loop untouched — ref classification (git diffing) stays in factory.
- `internal/factory/cmd_doc.go`: deleted the local `gateRow` struct and query; added `type gateRow = store.GateRow` and a `gateRows()` wrapper calling `GateRows()` with `check(err)`, so the four call sites (cmd_gate.go ×3, cmd_human.go, cmd_doc.go) are unchanged and keep exiting in command context.
## Tests
- `TestPacketRefsRoundTrip` in `internal/factory/stale_test.go`: `storeRefsErr` on a `src/a.ts:40-120` ref in a throwaway git repo; asserts `refsErr` returns it with path/lines/raw and non-empty blob+base; `UpdatePacketRef` rewrites raw/lines and `refsErr` reflects it; `refsErr` errors after `s.db.Close()`.
- `TestGateRowsOrder` in `internal/factory/stale_test.go`: three gate rows prove `gateRows()` returns ord-then-name with `KnownFailing` mapped.
## Follow-ups
- Packet wording "storeRefsErr keeps the delete call" was implemented as calling the new `DeletePacketRefs` — keeping the raw `execErr` DELETE would leave that method unused (lint failure); the delete statement itself moved unchanged.
- `refsSchema` (packet_refs DDL) stays in stale.go — the Do list only moved row access, and schema/migrations are off-limits per constraints.
- New store SELECTs copy the originals exactly (no `rows.Err()` added), preserving current behavior.
