Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/agent.go`: new file holding the 12 agent-process declarations moved verbatim from run.go — `defaultAgentCmd`, `newSessionID`, the `// ---- agents` section (`returnRe`, `parseReturn`, `firstWord`, `firstLine`, `(r *runner) agent`, `parseAgentOutput`, `lastLines`, `deleteSession`, `killAll`) — with its own import block (bytes, context, crypto/rand, fmt, io, math/big, os, os/exec, path/filepath, regexp, strconv, strings, syscall, time). 201 lines.
- `internal/factory/run.go`: 188 lines removed; retains `maxAgentRetries`, `retroItem`, `stopOnDie` and all other declarations unchanged. No function bodies touched.

NOTE: This re-run found the task already fully committed on the branch (2bbce5e move, 9707b81 added `agent_split_test.go`; 88ced84 is an empty commit). The working tree was clean and no further edits were needed; this run verified the committed state end-to-end.
## Tests
- `TestAgentCodeLivesInAgentFile` in `internal/factory/agent_split_test.go`: parses the package AST and proves each of the 12 declarations is declared in exactly one file, and that file is agent.go. Passes (`factory test agent_split`).
- Full gate (`factory gate --item 66 --task 1`): PASS on format, lint, test, build — `go test ./...` passes with no existing test edits.
## Follow-ups
- None for this task. Jobs/merge/recovery/cmdRun remain in run.go for the later split tasks, as scoped.
- Note for the packet maintainer: `factory test internal/factory` (path form) resolves to `./internal` in this CLI and fails with "no Go files" — use a test-name pattern or the package path with trailing slash carefully.
