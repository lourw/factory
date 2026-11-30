The runner parked items whenever it hit a failure it couldn't retry
(worktree/setup, planner, judge, merge, squash, integration gate) or a
packet that stayed stale after a refresh. Parked items silently left the
automation loop with no path back.

Route every remaining park call in run.go/integration.go to needsYou (a
needs-you state a human sees and resumes) or, for refresh failures, to
blocking the task so it gets rescoped. Briefs and the overseer agent now
offer needs-human instead of park; the scheduler still accepts park from
older agents.
