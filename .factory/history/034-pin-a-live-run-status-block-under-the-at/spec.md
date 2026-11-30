## Problem
While attached to a run, you can only tell what's running right now by scrolling back through the log. On a terminal, a block pinned below the streaming log should show the run's state and every running job with how long it has been going, refreshed every second. The data comes from the DB so the block works from any terminal.

## Acceptance criteria
- **AC1**: `runStatusLines(s, pid, now)` returns a header line `factory run · pid N · B/S slots busy · up <elapsed>` followed by one line per running job (from `runningJobs`) in item-id order: a spinner frame, the item tag `[NNN slug]`, the job label, the agent and the elapsed time (`42s`, `1m05s`, `1h02m`); with no running jobs, it shows the header plus `  idle`
- **AC2**: when `styled`, cmdAttach and detachRun stream log lines through a `tui.Live` and refresh its block with `runStatusLines` every second; the block is cleared (`Live.Stop`) before the follower returns or detaches on Ctrl-C; when not styled, no Live or ticker is used
## Out of scope
- Live status in `--foreground` runs (item 014 covers the in-process runner)
- Per-job cost/tokens
## Assumptions
- The spinner frame is chosen from `now` (`now.UnixMilli()/250 % 10` over the braille frames ⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏), so redraws animate it.
