Verdict: PASS

## AC check
- AC3: ✅ shellRule's last line (backend.go:370) names `factory fmt` with the packet's exact text; TestShellRule (factory_test.go:396) now asserts "factory fmt" and fails if it's dropped. All three agents match: TestAgentPromptsListAllowedCommands (factory_test.go:416-428) compares each embedded agent file's body suffix against the live-rendered shellRule(front) — real consistency test, fails on drift in either direction, not tautological. templates/init.md:7 adds the `format_fix` (write-mode) entry in the command list after `format` (check mode). Builder step-4 sentence present at agents/factory-builder.md:38.

## Evidence
- `factory test internal/factory/factory_test.go`: PASS
- `factory gate --item 83 --task 2`: PASS (format, lint, test, build)
- `git show --stat`: 6 files, +7/-6 — within the ~15-line scope; no behaviour change beyond prompt text; no leftover debug code.
- Confirmed opencodeFS = assets.Opencode (embed of repo agents/), so the test reads the edited files, not stale copies.

## Findings
- [nit] `templates/init.md:7`: the `format_fix` line has no automated test (other init.md lines do, e.g. factory_test.go:47-57); a future edit could silently drop it. Packet did not require a test here.
