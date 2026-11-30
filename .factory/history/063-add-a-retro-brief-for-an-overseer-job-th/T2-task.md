## Goal
`factory brief retro` prints `briefRetro` without needing an item, and the overseer knows the job.

## Read first (only these; use the line ranges)
- `internal/factory/cmd_doc.go:681-715` (`cmdBrief`): `ref := a.need(1, "item")` (line 684) runs before the switch, so retro must return before it
- `internal/factory/cmd_retro.go:26` (`briefRetro(s *Store) string`, added by T1; its output starts `# Retro brief`)
- `internal/factory/main.go:130-137`: `command` struct and the `commands` map
- `internal/factory/main.go:161`: the `brief` help string
- `agents/factory-overseer.md:34-40`: the Jobs intro line and bullets

## Do
1. `cmdBrief`: right after `kind := a.need(0, ...)` (line 683) and before `ref := a.need(1, "item")` (line 684), add `if kind == "retro" { fmt.Println(briefRetro(s)); return }`. Add `retro` to the `need` hint (line 683: `"build|verify|plan|groom|judge|rescope|resolve"`) and to the `default` die message's kind list (line 713: `brief kind must be build, verify, plan, judge, refresh, rescope or resolve`).
2. main.go `brief` help (line 161): append ` | retro` to the usage string.
3. overseer.md: add `retro` to the `factory brief ...|...` list in the Jobs intro line (line 35) and add one bullet after the `groom` bullet (line 37):
   `- **retro**: refresh the code map and lessons from what merged since the map was saved. Rewrite only what changed; add lessons only for recurring friction. Follow the brief.`
   Don't change other bullets (note a `rescope` bullet now sits between `judge` and `resolve`).

## Verify
- Add test `TestBriefRetroCommand` to the existing `internal/factory/retro_test.go` (it already has `TestRetroDigest`, `TestBriefRetro`, `TestShortStat`; add the `os` import): `os.ReadFile("../../agents/factory-overseer.md")` contains `**retro**`, and `commands["brief"].usage` (field `usage`, main.go:134) contains `retro`.
- `factory brief retro` run in the repo prints `# Retro brief` (manual check).
- `factory gate`.

## Constraints
- Expected size: ~15 changed lines across 4 files.
- Don't touch run.go.

## Out of scope
- Launching the job from `factory run` (next item).
