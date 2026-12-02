Verdict: PASS

## AC check
- AC1: ✅ TestAgentReadOnlyCommands (internal/factory/factory_test.go:445) reads each agents/factory-<name>.md from opencodeFS, derives claudeAllowedTools(front), and asserts every AC1 pattern exists as Bash(<pattern>) — common set for all three, repo set for verifier+overseer. Manually confirmed all patterns present in all three frontmatters (builder pwd pre-existing at factory-builder.md:17; verifier/overseer add it). Removing any pattern makes the test fail; not tautological (real file + production derivation).
- AC2: ✅ Same test asserts verifier's list has no Edit/Write and no Bash entry prefixed git add/commit/reset/checkout (factory_test.go:485-494), and overseer frontmatter still contains "git push*": deny and "git reset*": deny (factory_test.go:501-505). edit: deny intact (factory-verifier.md:7); overseer denials still last in bash map (factory-overseer.md:43-44); "*": deny first in all three. TestAgentPromptsListAllowedCommands passes, pinning each regenerated "Allowed Bash commands" line to shellRule output in frontmatter order.
- Tests: factory test internal/factory/factory_test.go → PASS; factory gate --item 82 --task 1 → PASS (format, lint, test, build).
- Scope: commit touches exactly the 3 agent files + 1 test file (+112/-3); backend.go, shellRule wording and all other prompt text untouched, per constraints.

## Findings
- [nit] internal/factory/factory_test.go:486: "verifier still has edit: deny" is only indirectly pinned — claudeAllowedTools adds Edit only on an explicit `edit: allow`, so deleting the `edit: deny` line (factory-verifier.md:7) would keep the test green. Scenario: a future edit drops the line; opencode-native runs would silently gain edit. Fix: also assert strings.Contains(vfront, "edit: deny"), mirroring the overseer deny check. Packet prescribed the list-based assertion, so non-blocking.
