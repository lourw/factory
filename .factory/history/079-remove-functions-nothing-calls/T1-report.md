Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/cmd_land.go`: deleted `cmdGC` (was last fn in file; trimmed the blank line so the file still ends with a single `}` + newline).
- `internal/factory/cmd_must.go`: deleted wrappers `Store.removeAgentSession` and `writeRegistry` (kept `removeAgentSessionErr` / `writeRegistryErr`).
- `internal/factory/cmd_pm.go`: deleted `itemLine` (`fmt` still used elsewhere in the file).
- `internal/factory/git.go`: deleted `gitPathExists` and its "see gitx.PathExists" comment (`gitx` still used by other delegations).
- `internal/factory/store.go`: deleted `itemCols`, `scanner`, `scanItem` and `inClause` (`strings` still used elsewhere; the internal/store package has its own live copies).
- `internal/store/store.go`: deleted `Store.Root` and its doc comment (the `root` field stays — `Open` still writes it).
- Pre-delete check: `rg -nw <name>` on each of the 9 names matched only the definition (+doc comment) in internal/cmd; no call sites, no test references. 46 lines removed, 0 added; no imports dropped (all stayed used).
## Tests
- No new test (pure deletion, per packet). Full gate `factory gate --item 79 --task 1`: format/lint/test/build PASS.
## Follow-ups
- `internal/store.Store.root` field is now written by `Open` but never read (`Root()` was its only reader). Left in place: deleting it would change the struct/Open contract beyond this packet's pure-deletion scope.
- `internal/factory/store.go` doc comment above `removeAgentSessionErr` still reads "removeAgentSession forgets..." — it documents a kept function, so untouched here; a future rename pass can update the wording.
