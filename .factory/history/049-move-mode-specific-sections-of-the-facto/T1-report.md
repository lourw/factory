Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `templates/bug-flow.md`: new — body of SKILL.md `## Bugs` verbatim, with the packet-prescribed first line; keeps `factory add ... --kind fix`, `factory internal template bug`, and the AC1 regression-test rule.
- `templates/queue.md`: new — body of `## Checking the queue` (sh block + paragraph) verbatim; only change is the cross-reference fix: "(often a refresh, below)" → "(often a refresh: `factory internal template refresh`)". The section had no intro sentence, so it opens with a one-line mode description per the packet's constraint 5.
- `templates/refresh.md`: new — body of `## Refresh mode (stale packets)`: verbatim intro sentence, sh block (`factory stale`, `factory brief refresh 4 T2`, `factory write task 4 T2`), and the "Keep the task's scope identical" paragraph.
- `templates/retro.md`: new — body of `## Retro mode`: "Run it when..." line and steps 1–4 verbatim ("needs-you notes", "same needs-you reason").
- `internal/factory/main.go`: `template` command usage now lists `... init bug-flow queue refresh retro`.
- `internal/factory/factory_test.go`: added `TestSkillModeTemplates` after `TestInitInstructionsSingleSourced`, before `TestOverseerKnowsGroom`.
## Tests
- `TestSkillModeTemplates` in `internal/factory/factory_test.go`: for each of bug-flow/queue/refresh/retro, `tpl(name)` is non-empty and contains its key command (`regression test`, `factory stale`, `factory brief refresh`, `factory internal retro`), and `commands["template"].usage` lists the name. Written first; failed with `templates/bug-flow.md missing "regression test"` before the templates existed.
- Focused run `factory test internal/factory/factory_test.go -run 'TestSkillModeTemplates|TestInitInstructionsSingleSourced|TestSetupHintsMentionBothRoutes'`: PASS. Full gate PASS.
## Follow-ups
- The brief's `go run ./cmd/factory internal template refresh` print check was blocked by the sandbox (only `factory` commands are permitted; the installed `factory` binary predates this change, so `factory internal template refresh` reports "no template"). `TestSkillModeTemplates` covers the same proof against the current tree via the embedded FS; the gate's build+test confirm the embed picks the new files up.
- Brief's focused-test form `factory test ./internal/factory/` hits the known test_focused quirk (`go test ./$(dirname {})` → `./internal` [setup failed], documented in item 059 history); used the file form, which runs the package.
- SKILL.md still contains the moved sections and "(often a refresh, below)"; T2 trims it to reference these templates (explicitly out of scope here).
