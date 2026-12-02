## Goal
Delete each function in AC1 and anything only it used. No behaviour change.
## Read first (only these; use the line ranges)
- `internal/factory/cmd_land.go:47-51`: cmdGC
- `internal/factory/cmd_must.go:123-125`: Store.removeAgentSession (keep removeAgentSessionErr in store.go)
- `internal/factory/cmd_must.go:165-167`: writeRegistry (keep writeRegistryErr)
- `internal/factory/cmd_pm.go:38-40`: itemLine
- `internal/factory/git.go:139-142`: gitPathExists and its comment
- `internal/factory/store.go:135-144`: itemCols, scanner, scanItem
- `internal/factory/store.go:164-170`: inClause
- `internal/store/store.go:78`: Store.Root
## Do
- Before each delete, confirm with `rg -nw <name> internal cmd` that only the definition (and its doc comment) matches. If anything else matches, leave that function and mention it in the report.
- Delete the function plus its doc comment; drop imports that become unused (let `factory gate` tell you).
- Line numbers may have shifted after item 078 merged: find each by name with `rg -n`.
## Verify
- `factory gate` passes. No new test (pure deletion).
## Constraints
- Pure deletion, ~45 lines removed across 6 files. Don't touch tests or any function not named in AC1.
