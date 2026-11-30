## Problem
Lessons (`factory write lessons`) are only added in a manual retro, so friction a builder hit during fix rounds is forgotten until someone runs one. The judge already sees each task's fix rounds and verdicts; when a feature needed fixes, it's well placed to record the project convention that tripped the builder.

## Acceptance criteria
- **AC1**: when any task of the item has `fixes > 0` or a `- [blocking]` line in its verify doc, the judge brief includes the current project lessons and an instruction to append at most one line with `factory write lessons --append`, only for a project convention a future builder would trip on again
- **AC2**: when no task had fix rounds or blocking findings, the judge brief has no lessons instruction

## Out of scope
- Retro and map changes.
- Deduplicating or pruning lessons.

## Assumptions
- Builds on item 045's judge return block (`needs-human`); this item only adds a section before `## Your job`.
