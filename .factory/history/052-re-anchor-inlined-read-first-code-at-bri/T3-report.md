Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/budget.go`: claude Reading string is now `"large: ~100-line windows; whole files only under ~200 lines; stay in scope"` (74 chars, ≤90 per brief_pass2_test).
- `internal/factory/budget_test.go`: extended `TestBudgetPlanBrief` with a post-loop assertion that with `FACTORY_BACKEND=claude`, `budgetFor(s).Reading` contains "whole files only under ~200 lines" and does not contain "if useful".
## Tests
- `TestBudgetPlanBrief` in `internal/factory/budget_test.go`: proves the claude Reading rule tells agents to use windows and caps whole-file reads; fails on the old string (verified red before the change).
- Full gate (`factory gate --item 52 --task 3`): format, lint, test, build all pass; `brief_pass2_test`'s ≤90-char reading check still passes.
## Follow-ups
- Out of scope, not done: agent prompt files under agents/ (left untouched per packet).
- Decision the packet didn't dictate: placed the new assertion immediately after the backend loop, setting `FACTORY_BACKEND=claude` explicitly so it doesn't depend on the config-backend checks that follow.
