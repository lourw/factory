Verdict: PASS

## AC check
- AC1: ⚠️ feature-level AC, only T1's slice applies. run.go still exists (packet explicitly defers runner/scheduler/jobs/merge/recover/cmd_run to later tasks), so "run.go no longer exists" is unprovable at T1. Everything T1 owns is proven: the 12 agent declarations sit verbatim in agent.go (bidirectional `grep -F -x -f` containment: 0 mismatched lines each direction, 171 non-blank lines both sides; order matches packet exactly; `// ---- agents` divider included), run.go lost only those ranges plus 5 now-unused imports (0 added lines; `errors`, `maxAgentRetries`, `retroItem`, `stopOnDie` retained), and the full gate (format, lint, test, build) passes with zero edits to existing tests (diff touches only run.go + 2 new files).

## Test quality
- agent_split_test.go:TestAgentCodeLivesInAgentFile parses the package with go/ast and asserts each of the 11 named declarations is declared in exactly one file, agent.go. Not tautological: it fails if a decl is dropped (0 files), duplicated (2 files), or lives in run.go (wrong file). Verified passing via `factory test internal/factory/agent_split_test.go`.

## Findings
- [nit] `internal/factory/agent_split_test.go:1`: packet constraint said "~180 moved lines, 0 logic lines changed, 2 files" and "don't touch other files"; the builder added a third file (58-line test). Benign and useful (guards later split tasks), but beyond the packet's file budget.
- [nit] `41aabecaa021` is an empty commit (no diff); the actual work is in 2bbce5e + fix commits on the branch. Verified against the tree at 41aabec (= branch tip).

No blocking findings: no logic lines changed, no leftover debug code, no existing test edited.
