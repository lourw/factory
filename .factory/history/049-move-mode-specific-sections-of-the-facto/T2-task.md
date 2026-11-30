## Goal
Delete the mode-specific sections from SKILL.md and point to their templates from the Modes list, bringing the file to at most 5500 bytes.

## Read first (only these; use the line ranges)
- `skills/factory-feature/SKILL.md:12-18`: Modes list (the Bug, Quick, Refresh, Init, Retro bullets; the mode-specific ones point to sections "at the end")
- `skills/factory-feature/SKILL.md:25-26`: section 2 heading and its research paragraph
- `skills/factory-feature/SKILL.md:75-79`: section 3 (Check) — stays, its "If `--ready` complained" sentence is a tightening target
- `skills/factory-feature/SKILL.md:81-117`: the sections to delete (`## Bugs` through end of file: Bugs, Checking the queue, Refresh mode, Init mode, Retro mode)
- `internal/factory/factory_test.go:36-56`: `TestInitInstructionsSingleSourced` (SKILL.md must still contain `factory internal template init`)
- `internal/factory/factory_test.go:58-73`: `TestSkillModeTemplates` (added by 049 T1; the new test goes right after it, before `TestOverseerKnowsGroom` at :75)
- `internal/factory/factory_test.go:91-111`: `TestSkillPlansWithImport` (strings SKILL.md must keep, incl. `requires:`; strings it forbids: `factory task-add 4` and "without `--ready`")
- Line numbers are for the branch as it stands (049 T1 merged on top of factory tip `c269fe2`); find sections by heading if they shifted.

## Do
1. Delete everything from `## Bugs` to the end of the file (Bugs, Checking the queue, Refresh mode, Init mode, Retro mode).
2. Rewrite the Modes bullets so each mode-specific one ends with its pointer. Keep the Feature and Quick bullets. Use:
   - `- **Bug**: same flow, bug template; investigate the cause first. Run \`factory internal template bug-flow\` and follow it.`
   - `- **Refresh**: fix packets gone stale after merges: \`factory internal template refresh\`.`
   - `- **Init**: one-time repo setup: if \`factory board\` says no factory db, run \`factory init\`; then follow \`factory internal template init\`.`
   - `- **Retro**: refresh the code map and lessons after merges (or when \`factory board\` shows \`map stale\`): \`factory internal template retro\`.`
   - Add `- **Queue** (status, needs-you or stale work): \`factory internal template queue\`.` (say needs-you, not "parked": the parked status was removed.)
3. Section 2: keep the sentence "run `factory stale` first if the feature builds on recently merged work" by adding it to the research paragraph (it used to live in Refresh mode).
4. Tighten to fit — this is required, not conditional: with steps 1-3 done the file measures ~5825 bytes, so trim at least ~350 bytes until `wc -c skills/factory-feature/SKILL.md` prints ≤5500. Tighten wording only: the two intro paragraphs, the Modes bullets and the "Decide feature vs bug" line, and section 3's "If `--ready` complained" sentence. Never drop strings the tests check: `factory import - --ready`, `=== spec`, `=== T1:`, `factory cat plan`, `**claude**: may be lighter`, `requires:`, `factory internal template init`, `## 1. Interview`, `## 2. Research`, `## 3. Check`, `### Granularity`; never introduce `factory task-add 4` or "without `--ready`".
5. Add `TestSkillDefersModesToTemplates` in `internal/factory/factory_test.go` right after `TestSkillModeTemplates`:
   - read `skills/factory-feature/SKILL.md` from `opencodeFS`; `len(b) > 5500` → fail with the size
   - must contain `factory internal template ` + each of `bug-flow queue refresh retro init`
   - must not contain any of `## Bugs`, `## Checking the queue`, `## Refresh mode`, `## Init mode`, `## Retro mode`
   - must still contain `## 1. Interview`, `## 2. Research`, `## 3. Check`, `### Granularity`.

## Verify
- `factory test ./internal/factory/ -run 'TestSkillDefersModesToTemplates|TestSkillPlansWithImport|TestInitInstructionsSingleSourced'` passes
- then the full gate

## Constraints
- Expected size: ~70 changed lines (mostly deletions) across 2 files: `skills/factory-feature/SKILL.md`, `internal/factory/factory_test.go`. If it's much bigger, stop and report.
- Don't touch: templates/ (T1 owns them), README, agents/, commands/.

## Out of scope
- Changing sections 1-3 or Granularity beyond step 3 and the tightening in step 4.
