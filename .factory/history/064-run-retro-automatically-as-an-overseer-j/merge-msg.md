Keep the code map and lessons from going stale by having `factory run`
launch the retro overseer job itself once `retro_after` items (config,
default 5, 0 disables) have merged since the map was last saved, at most
once per run and only when a slot is free (lowest priority, so feature
work is never displaced). A `DECISION: unchanged` answer bumps the map
timestamp so quiet runs stop re-triggering, and `--dry-run` prints
`would run retro`.
