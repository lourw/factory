Agents had to leave formatting failures to the gate with no way to
fix them, since calling gofmt/formatters directly was banned.

Add `factory fmt`, which runs the new `format_fix` gate command in
the current worktree and records the run; `_fix` rows are excluded
from the gate itself. Point shellRule, the three agent files, and
the init template at it so setup records a write-mode formatter.
