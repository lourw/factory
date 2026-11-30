Shrink skills/factory-feature/SKILL.md under 5.5 KB by moving the Bugs,
Checking the queue, Refresh mode and Retro mode sections into new
templates bug-flow, queue, refresh and retro, served via
`factory internal template <name>` (added to its usage). The Modes list
now points at each mode's template; sections 1-3 and Granularity stay
inline. Tests assert the templates exist with their key commands and
that SKILL.md defers to them within the size budget.
