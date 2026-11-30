## Goal
Copy the four mode-specific sections of the skill into new templates so `factory internal template <name>` prints them. SKILL.md itself is not changed in this task.

## Read first (only these; use the line ranges)
- `skills/factory-feature/SKILL.md:81-117`: the sections to copy: `## Bugs` (81-85), `## Checking the queue` (87-93), `## Refresh mode` (95-104), `## Retro mode` (112-117). Skip `## Init mode` (106-110); it already has `templates/init.md`. Line numbers may have shifted; find the sections by heading.
- `templates/init.md:1-6`: style of a mode template (opens with a one-line description, plain instructions, no front matter)
- `assets.go:7-10`: `//go:embed templates/*.md` (new files embed automatically)
- `internal/factory/main.go:28`: `tpl(name)` reads a template from the embedded FS (tests use it)
- `internal/factory/main.go:131-138,168`: the `command` struct (`usage` field) and the `template` command usage string listing the template names
- `internal/factory/cmd_doc.go:210-223` (`cmdTemplate`): prints `tpl(name)`; no change needed
- `internal/factory/factory_test.go:36-56`: `TestInitInstructionsSingleSourced`, test style to copy (uses `tpl(...)`); the next test, `TestOverseerKnowsGroom`, starts at :58

## Do
1. Create `templates/bug-flow.md` with the body of `## Bugs` (the numbered list). First line: `Bug flow for the factory-feature skill: same as the full-plan flow, with these differences.` Keep every step's text, including `factory add "..." --kind fix`, `factory internal template bug`, and the AC1 regression-test rule.
2. Create `templates/queue.md` with the body of `## Checking the queue` (the sh block and paragraph), copying the current wording verbatim (the section now says `needs-you note` in the `factory show` comment and "Needs-you items sit in backlog..." in the paragraph; there is no "parked" wording). Replace "(often a refresh, below)" with "(often a refresh: `factory internal template refresh`)".
3. Create `templates/refresh.md` with the body of `## Refresh mode (stale packets)`: intro sentence, sh block (`factory stale`, `factory brief refresh 4 T2`, `factory write task 4 T2`), and the "Keep the task's scope identical" paragraph.
4. Create `templates/retro.md` with the body of `## Retro mode`: the "Run it when..." line and steps 1-4 (`factory internal retro`, `factory write map`, `factory write lessons --append`, report). Current wording: step 1 says "needs-you notes" and step 3 "same needs-you reason" (not "park reason").
5. Do not include the `## ...` heading line itself in the templates; start each with a one-line description of the mode.
6. `internal/factory/main.go:168`: change the usage to `"template <name>: spec bug task report verify map lessons init bug-flow queue refresh retro"`.
7. Add `TestSkillModeTemplates` in `internal/factory/factory_test.go` right after `TestInitInstructionsSingleSourced` (which ends at :56), before `TestOverseerKnowsGroom`:
   - table `map[string]string{"bug-flow": "regression test", "queue": "factory stale", "refresh": "factory brief refresh", "retro": "factory internal retro"}`
   - for each: `tpl(name)` non-empty and contains the string, else `t.Fatalf("templates/%s.md missing %q", ...)`
   - `commands["template"].usage` contains `" "+name`.

## Verify
- `factory test ./internal/factory/ -run 'TestSkillModeTemplates|TestInitInstructionsSingleSourced|TestSetupHintsMentionBothRoutes'` passes
- `go run ./cmd/factory internal template refresh` prints the refresh text
- then the full gate

## Constraints
- Expected size: ~70 changed lines across 6 files (4 new templates, main.go, factory_test.go). If it's much bigger, stop and report.
- Don't touch: `skills/factory-feature/SKILL.md` (T2 trims it), `templates/bug.md`, `templates/init.md`, README.

## Out of scope
- Rewording the moved instructions beyond the cross-reference fix.
- Any change to `cmdTemplate` or the embed directive.
