Make `factory run` detach by default when stdout is a terminal: it re-execs
itself as `<exe> <args> --foreground` in a new session (setsid), with stdio on
/dev/null and stderr appended to .factory/logs/run-detached.err, then attaches
a log follower (Ctrl-C detaches without stopping the run). Non-terminal stdout
and --dry-run keep the old blocking behavior, so the e2e suite is unaffected.
Adds shouldDetach/spawnDetached helpers plus attach support, with tests.
