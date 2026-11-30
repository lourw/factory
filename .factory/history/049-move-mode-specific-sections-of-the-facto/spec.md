## Problem
`skills/factory-feature/SKILL.md` is ~8.4k bytes (~2.1k tokens) and is loaded in full on every skill invocation. About 40% of it (Bugs, Checking the queue, Refresh mode, Init mode, Retro mode) is only used in its own mode. Init already defers to `factory internal template init`; the other modes should do the same so the default full-plan flow pays only for what it uses.
## Acceptance criteria
- **AC1**: `skills/factory-feature/SKILL.md` is at most 5500 bytes and no longer contains the `## Bugs`, `## Checking the queue`, `## Refresh mode`, `## Init mode` or `## Retro mode` sections (a test checks size and headings)
- **AC2**: `factory internal template bug-flow`, `queue`, `refresh` and `retro` each print the content of the moved section (a test checks each template exists with its key commands, and the `template` usage lists them)
- **AC3**: the SKILL.md Modes list points to each mode's template command (`factory internal template bug-flow|queue|refresh|retro|init`), while sections 1-3 and Granularity stay inline (a test checks the pointers)
## Out of scope
- Changing what any mode does; the moved text stays the same apart from cross-references.
- The README skill section, agents/, commands/, the installer.
- Re-running `factory internal install` on the user's machine.
## Assumptions
- Requires item 040 merged (it edits the same file: import header `requires:`, Granularity "Layer it"). Keep its text and its test strings.
- Template names: `bug-flow` (the `bug` template is already the spec skeleton), `queue`, `refresh`, `retro`. Init keeps its existing `init` template.
- New `templates/*.md` files are embedded automatically by the `//go:embed templates/*.md` in `assets.go`.
