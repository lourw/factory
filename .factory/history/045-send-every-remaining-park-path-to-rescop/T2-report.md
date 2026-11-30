Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/cmd_doc.go`: plan brief return block now `DECISION: planned | needs-human`; judge brief command bullet is now `- needs-human: only when the spec is wrong or ambiguous.` and its return block `DECISION: merge | tasks-added | needs-human`.
- `internal/factory/stale.go`: refresh brief return block now `DECISION: refreshed | needs-human`.
- `agents/factory-overseer.md`: judge bullet now "decide merge / tasks-added / needs-human"; rule now "When a human is needed, return needs-human with a one-line reason. Don't guess."
## Tests
- `TestBriefsOfferNeedsHuman` in `internal/factory/brief_test.go`: briefPlan and briefJudge for a small item (spec AC1, one task) contain `needs-human` and not `| park`. Failed before the change, passes after.
- No existing test or e2e/skill asserted on `| park` (re-checked with grep; scheduler already accepts both `park` and `needs-human` at run.go:674/929/1164, so older agents still work).
## Follow-ups
- None; text-only change as scoped. `parked` item status and Store.park left to the sibling task.
