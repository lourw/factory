Verdict: PASS

## AC check
- AC2: ✅ TestBriefRetroCommand asserts agents/factory-overseer.md contains `**retro**` and commands["brief"].usage contains `retro`; both fail pre-T2. Full gate (test) passes, so it runs and passes. Manual inspection confirms overseer.md:35 intro list and overseer.md:38 bullet, and ` | retro` appended to the brief usage string (main.go:161).

## Findings
- [nit] Environment, not the commit: the installed `factory` binary predates this worktree (its `brief` hint list lacks even `rescope`), so the packet's manual check `factory brief retro` prints `missing <item>` here. The committed code returns before `a.need(1, "item")` (cmd_doc.go:684-687), so a binary built from fb0aabc prints `# Retro brief`; gate `build` compiles it. Rebuild/reinstall before relying on the CLI.
- [nit] internal/factory/retro_test.go:63: the test checks only the `**retro**` bullet, not the intro-line list `plan|groom|judge|resolve|rescope|retro`; a regression deleting just the intro mention would pass. Matches the packet's specified test, so not blocking.

## Notes
- `factory test <pattern>` PASSes even on a non-matching pattern (verified with a bogus name); rely on the gate for proof of execution.
- Scope clean: 4 files, ~15 lines, matches packet exactly (bullet placed after groom, before judge; run.go untouched; no debug code).
