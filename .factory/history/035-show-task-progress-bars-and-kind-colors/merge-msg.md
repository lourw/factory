Render per-task progress as colored cells (green verified, yellow built,
red failed/blocked, gray todo) plus an n/m count, falling back to counts
alone past 10 tasks, so board rows show completion at a glance.

Color kinds on the styled board (feat cyan, fix red, perf magenta,
refactor blue, rest gray) to make item type scannable; both helpers are
no-ops when not styled.
