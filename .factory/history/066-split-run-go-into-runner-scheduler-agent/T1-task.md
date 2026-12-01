## Goal
Create `internal/factory/agent.go` holding everything that starts, parses and cleans up agent processes, moved verbatim from run.go.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:1-45`: package imports, `defaultAgentCmd`, `newSessionID`. The header now also shows `errors` in the import block plus `maxAgentRetries` (29-31) and `retroItem` (47) — those stay in run.go; do not move them.
- `internal/factory/run.go:858-1023`: the `// ---- agents` section: `returnRe`, `parseReturn`, `firstWord`, `firstLine`, `(r *runner) agent`, `parseAgentOutput`, `lastLines`, `deleteSession`, `killAll`. `stopOnDie` (1025-1032) follows `killAll` but is NOT in this task; the section range deliberately stops at 1023.

## Do
How to move code (do NOT retype it):
1. List declarations: `grep -nE '^(func|type|var|const|// -{10,})' internal/factory/run.go`. A declaration runs from its doc comment (the `//` lines directly above it) to the first following line that is exactly `}` (or `)` for a `var (` block).
2. Create `internal/factory/agent.go` containing `package factory`, a blank line and an empty `import ()` block.
3. Append each range with `sed -n 'A,Bp' internal/factory/run.go >> internal/factory/agent.go`, in this order: `defaultAgentCmd`, `newSessionID`, the `// ---- agents` divider line, `returnRe`, `parseReturn`, `firstWord`, `firstLine`, `agent`, `parseAgentOutput`, `lastLines`, `deleteSession`, `killAll`. Skip `maxAgentRetries`, `retroItem` and `stopOnDie`. Keep one blank line between declarations.
4. Delete the same ranges from run.go with `sed -i 'A,Bd' internal/factory/run.go`, bottom-most range first so earlier line numbers stay valid. Re-run the grep from step 1 before each delete.
5. Fix imports: run `go build ./...`; add to agent.go's import block each package reported `undefined` (likely bytes, context, crypto/rand, fmt, io, math/big, os, os/exec, path/filepath, regexp, strconv, strings, syscall, time) and remove from run.go each one reported `imported and not used` (`errors` must stay in run.go).
6. `gofmt -w internal/factory/agent.go internal/factory/run.go`.
7. Check nothing changed but location: `git status --short` shows only run.go modified and agent.go new, and `grep -c . internal/factory/agent.go` is roughly the number of lines run.go lost.

## Verify
- `go build ./... && go vet ./internal/factory/` clean.
- `factory test internal/factory` passes with no test edits, then the full gate.

## Constraints
- ~180 moved lines, 0 logic lines changed, 2 files. If you find yourself editing a function body, stop.
- Don't touch: any other file; don't rename anything.

## Out of scope
- Moving jobs, merge, recovery, cmdRun (later tasks), or the `maxAgentRetries`, `retroItem` and `stopOnDie` declarations.
