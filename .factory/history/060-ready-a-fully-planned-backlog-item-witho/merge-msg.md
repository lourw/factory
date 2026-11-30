Backlog items that are already fully planned (spec with ACs, packets on
every todo task, no stale refs, no ready problems) no longer need a groom
job: the runner readies them directly during activate and prints
"would ready (no planning)" under --dry-run. Legacy "- Requires item NNN"
spec lines are parsed by specRequires and moved into requires first, so
cross-item dependencies keep working without a planner pass. Items with a
planner note or an incomplete plan groom exactly as before.
