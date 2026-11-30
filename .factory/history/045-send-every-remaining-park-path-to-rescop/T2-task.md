## Goal
Agents are no longer told to park.

## Read first (only these; use the line ranges)
- `internal/factory/cmd_doc.go:491-492`: briefPlan return block (`DECISION: planned | park`)
- `internal/factory/cmd_doc.go:533-537`: briefJudge commands (`- park: when a human is needed.`) and return block (`DECISION: merge | tasks-added | park`)
- `internal/factory/stale.go:365-367`: briefRefresh return block (`DECISION: refreshed | park`)
- `agents/factory-overseer.md:34-45`: the Jobs bullets (judge bullet at :38, "decide merge / tasks-added / park") and the rule at :45 ("When a human is needed, park with a one-line reason. Don't guess.")
- `internal/factory/brief_test.go:78-88`: test pattern (TestBriefGroom)

## Do
1. Replace `park` with `needs-human` in those three return blocks and in the judge's command list (`- needs-human: only when the spec is wrong or ambiguous.`).
2. overseer.md: judge bullet (:38) → "merge / tasks-added / needs-human"; rule (:45) → "When a human is needed, return needs-human with a one-line reason. Don't guess."
3. Fix any existing brief test assertions that expect `| park` (none found at tip; re-check).

## Verify
- Add `TestBriefsOfferNeedsHuman` in `internal/factory/brief_test.go`: briefPlan and briefJudge for a small item (spec with AC1, one task) contain `needs-human` and not `| park`.
- `factory gate`.

## Constraints
- ~20 lines. Text only; no scheduler changes. briefGroom and briefRescope already return `needs-human`; leave them. The `parked` item status is out of scope (a sibling task covers Store.park).
