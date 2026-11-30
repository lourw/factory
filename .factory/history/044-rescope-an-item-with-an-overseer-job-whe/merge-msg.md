When a task exhausts its fix rounds the item parked and waited for a human.
Instead, nextAction now sends it to the overseer for a rescope job
(`factory brief rescope`): the overseer splits or rewrites the blocked task's
packet so the remaining work is granular enough to pass, and todo tasks get a
fresh fix budget. After 2 rescopes, a needs-human decision, or a still-blocked
task, the item returns to backlog as a "needs you" item (slot freed, branch and
worktree kept) so board and backlog planning treat it like a planner needs-you.
